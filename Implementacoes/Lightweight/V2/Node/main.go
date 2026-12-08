package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	bolt "go.etcd.io/bbolt"
)

// ============================================================
// ESTRUTURAS
// ============================================================

type Transaction struct {
	ID           string `json:"ID"`
	DeviceID     string `json:"DeviceID"`
	SensorType   string `json:"SensorType"`
	Value        string `json:"Value"`
	Timestamp    string `json:"Timestamp"`
	OwnerOrg     string `json:"OwnerOrg"`
	AccessPolicy string `json:"AccessPolicy"`
}

type Block struct {
	Index        int           `json:"index"`
	Timestamp    int64         `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
	PreviousHash string        `json:"previous_hash"`
	Hash         string        `json:"hash"`
	Proposer     string        `json:"proposer"`
}

type TransactionResponse struct {
	Status              string `json:"status"`
	BlockIndex          int    `json:"block_index"`
	BlockHash           string `json:"block_hash"`
	ValidationVotes     int    `json:"validation_votes"`
	Confirmations       int    `json:"confirmations"`
	TransactionsInBlock int    `json:"transactions_in_block"`
}

type StatusResponse struct {
	NodeID         string `json:"node_id"`
	IsLeader       bool   `json:"is_leader"`
	Height         int    `json:"height"`
	LatestHash     string `json:"latest_hash"`
	Valid          bool   `json:"valid"`
	StorageBackend string `json:"storage_backend"`
}

type pendingTransaction struct {
	tx     Transaction
	result chan transactionResult
}

type transactionResult struct {
	response   TransactionResponse
	statusCode int
	err        error
}

// ============================================================
// ARMAZENAMENTO PERSISTENTE
// ============================================================
//
// O ledger NÃO é mantido integralmente em RAM.
//
// O arquivo BoltDB de cada node contém:
//   - bucket "blocks": blocos persistentes, indexados por altura;
//   - bucket "txids": índice persistente TransactionID -> BlockIndex;
//   - bucket "meta": metadados do ledger.
//
// Em RAM permanecem apenas:
//   - último bloco;
//   - altura;
//   - indicador de validade da cadeia.
//
// Assim, o consumo de RAM não cresce linearmente com o número de blocos.
// ============================================================

var ledgerDB *bolt.DB
var ledgerDBPath string

var bucketBlocks = []byte("blocks")
var bucketTxIDs = []byte("txids")
var bucketMeta = []byte("meta")

var keyHeight = []byte("height")
var keyLatestHash = []byte("latest_hash")

var latestBlock Block
var blockchainHeight int
var chainValid bool

var chainMutex sync.RWMutex

/*
Garante que o líder produza apenas um bloco por vez.

As requisições HTTP podem chegar simultaneamente,
mas a ordem dos blocos precisa ser determinística.
*/
var consensusMutex sync.Mutex

var isLeader bool
var nodeID string

const quorum = 2

// Mesmos parâmetros de formação de bloco usados no Fabric test-network.
const maxTransactionsPerBlock = 10
const batchTimeout = 2 * time.Second

// Fila de transações ainda não incluídas em bloco.
// Ela contém apenas requisições pendentes; o ledger completo permanece no disco.
var transactionQueue chan pendingTransaction

// Evita que o mesmo ID seja aceito duas vezes enquanto ainda aguarda formação do bloco.
// O tamanho deste mapa é limitado às transações pendentes, não ao tamanho do ledger.
var pendingTransactionIDs map[string]bool
var pendingMutex sync.Mutex

var validatorNodes = []string{
	"http://node2:8000",
	"http://node3:8000",
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// ============================================================
// MAIN
// ============================================================

func main() {
	nodeID = os.Getenv("NODE_ID")
	if nodeID == "" {
		panic("NODE_ID não definido")
	}

	isLeader = os.Getenv("IS_LEADER") == "true"

	ledgerDBPath = os.Getenv("LEDGER_DB_PATH")
	if ledgerDBPath == "" {
		ledgerDBPath = filepath.Join("data", "node"+nodeID, "ledger.db")
	}

	if err := initializePersistentLedger(); err != nil {
		panic(fmt.Errorf("falha ao inicializar ledger persistente: %w", err))
	}
	defer ledgerDB.Close()

	if isLeader {
		transactionQueue = make(chan pendingTransaction, 10000)
		pendingTransactionIDs = make(map[string]bool)
		go batchWorker()

		fmt.Printf("Node %s iniciado como líder\n", nodeID)
		fmt.Printf(
			"Batching: máximo %d transações/bloco, timeout %s\n",
			maxTransactionsPerBlock,
			batchTimeout,
		)
	} else {
		fmt.Printf("Node %s iniciado como validador\n", nodeID)
	}

	fmt.Printf("Ledger persistente: %s\n", ledgerDBPath)
	fmt.Printf("Altura carregada: %d\n", blockchainHeight)

	http.HandleFunc("/transaction", handleTransaction)
	http.HandleFunc("/validateBlock", handleValidateBlock)
	http.HandleFunc("/commitBlock", handleCommitBlock)
	http.HandleFunc("/getAll", handleGetAll)
	http.HandleFunc("/get", handleGetByID)
	http.HandleFunc("/status", handleStatus)
	http.HandleFunc("/validateChain", handleValidateChain)
	http.HandleFunc("/reset", handleReset)
	http.HandleFunc("/resetReplica", handleResetReplica)

	fmt.Println("Servidor iniciado na porta 8000")

	if err := http.ListenAndServe(":8000", nil); err != nil {
		panic(err)
	}
}

// ============================================================
// INICIALIZAÇÃO DO LEDGER
// ============================================================

func initializePersistentLedger() error {
	if err := os.MkdirAll(filepath.Dir(ledgerDBPath), 0755); err != nil {
		return err
	}

	db, err := bolt.Open(
		ledgerDBPath,
		0600,
		&bolt.Options{Timeout: 5 * time.Second},
	)
	if err != nil {
		return err
	}

	ledgerDB = db

	err = ledgerDB.Update(func(tx *bolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists(bucketBlocks); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists(bucketTxIDs); err != nil {
			return err
		}
		if _, err := tx.CreateBucketIfNotExists(bucketMeta); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		ledgerDB.Close()
		return err
	}

	// Se o banco estiver vazio, cria e persiste o bloco gênese.
	var empty bool
	err = ledgerDB.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketBlocks)
		_, v := b.Cursor().First()
		empty = v == nil
		return nil
	})
	if err != nil {
		return err
	}

	if empty {
		genesis := createGenesisBlock()

		if err := writeFreshLedger(genesis); err != nil {
			return err
		}
	}

	// Carrega somente o último bloco e a altura para RAM.
	if err := loadLedgerMetadata(); err != nil {
		return err
	}

	// Validação completa é feita por streaming diretamente do DB.
	valid, err := validateBlockchainFromDisk()
	if err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("ledger persistente inválido")
	}

	chainValid = true
	return nil
}

func createGenesisBlock() Block {
	block := Block{
		Index:        0,
		Timestamp:    0,
		Transactions: []Transaction{},
		PreviousHash: "0",
		Proposer:     "GENESIS",
	}

	block.Hash = calculateBlockHash(block)
	return block
}

func writeFreshLedger(genesis Block) error {
	genesisJSON, err := json.Marshal(genesis)
	if err != nil {
		return err
	}

	err = ledgerDB.Update(func(tx *bolt.Tx) error {
		// Recria os buckets para garantir reset completo.
		for _, name := range [][]byte{bucketBlocks, bucketTxIDs, bucketMeta} {
			_ = tx.DeleteBucket(name)
			if _, err := tx.CreateBucket(name); err != nil {
				return err
			}
		}

		blocks := tx.Bucket(bucketBlocks)
		meta := tx.Bucket(bucketMeta)

		if err := blocks.Put(blockKey(0), genesisJSON); err != nil {
			return err
		}
		if err := meta.Put(keyHeight, intToBytes(1)); err != nil {
			return err
		}
		if err := meta.Put(keyLatestHash, []byte(genesis.Hash)); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	// Força sincronização do arquivo do banco antes de retornar sucesso.
	return ledgerDB.Sync()
}

func loadLedgerMetadata() error {
	return ledgerDB.View(func(tx *bolt.Tx) error {
		blocks := tx.Bucket(bucketBlocks)
		meta := tx.Bucket(bucketMeta)

		heightBytes := meta.Get(keyHeight)
		if heightBytes == nil {
			return fmt.Errorf("metadado height ausente")
		}

		height := bytesToInt(heightBytes)
		if height <= 0 {
			return fmt.Errorf("height inválido: %d", height)
		}

		raw := blocks.Get(blockKey(height - 1))
		if raw == nil {
			return fmt.Errorf("último bloco não encontrado")
		}

		var last Block
		if err := json.Unmarshal(raw, &last); err != nil {
			return err
		}

		latestBlock = last
		blockchainHeight = height
		return nil
	})
}

// ============================================================
// HASH
// ============================================================

func calculateBlockHash(block Block) string {
	data := struct {
		Index        int
		Timestamp    int64
		Transactions []Transaction
		PreviousHash string
		Proposer     string
	}{
		Index:        block.Index,
		Timestamp:    block.Timestamp,
		Transactions: block.Transactions,
		PreviousHash: block.PreviousHash,
		Proposer:     block.Proposer,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return ""
	}

	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:])
}

// ============================================================
// VALIDAÇÃO DA TRANSAÇÃO
// ============================================================

func validateTransaction(tx Transaction) error {
	if tx.ID == "" {
		return fmt.Errorf("ID vazio")
	}
	if tx.DeviceID == "" {
		return fmt.Errorf("DeviceID vazio")
	}
	if tx.SensorType == "" {
		return fmt.Errorf("SensorType vazio")
	}
	if tx.Value == "" {
		return fmt.Errorf("Value vazio")
	}
	if tx.Timestamp == "" {
		return fmt.Errorf("Timestamp vazio")
	}
	if tx.OwnerOrg == "" {
		return fmt.Errorf("OwnerOrg vazio")
	}
	if tx.AccessPolicy == "" {
		return fmt.Errorf("AccessPolicy vazio")
	}
	return nil
}

// ============================================================
// ÍNDICE PERSISTENTE DE TRANSAÇÕES
// ============================================================

func transactionExists(txID string) (bool, error) {
	var exists bool

	err := ledgerDB.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketTxIDs)
		exists = b.Get([]byte(txID)) != nil
		return nil
	})

	return exists, err
}

// ============================================================
// VALIDAÇÃO DO PRÓXIMO BLOCO
// ============================================================
//
// Pressupõe que chainMutex já está travado para leitura ou escrita.
// O ledger completo não é carregado; somente latestBlock é usado.
// ============================================================

func validateBlockLocked(block Block) error {
	if blockchainHeight <= 0 {
		return fmt.Errorf("blockchain vazia")
	}

	if block.Index != latestBlock.Index+1 {
		return fmt.Errorf(
			"índice inválido: esperado %d, recebido %d",
			latestBlock.Index+1,
			block.Index,
		)
	}

	if block.PreviousHash != latestBlock.Hash {
		return fmt.Errorf("PreviousHash inválido")
	}

	if len(block.Transactions) == 0 {
		return fmt.Errorf("bloco sem transações")
	}

	if len(block.Transactions) > maxTransactionsPerBlock {
		return fmt.Errorf(
			"bloco excede MaxMessageCount: máximo %d, recebido %d",
			maxTransactionsPerBlock,
			len(block.Transactions),
		)
	}

	seenInBlock := make(map[string]bool, len(block.Transactions))

	for _, txData := range block.Transactions {
		if err := validateTransaction(txData); err != nil {
			return err
		}

		if seenInBlock[txData.ID] {
			return fmt.Errorf(
				"transação %s duplicada dentro do bloco",
				txData.ID,
			)
		}
		seenInBlock[txData.ID] = true

		exists, err := transactionExists(txData.ID)
		if err != nil {
			return fmt.Errorf(
				"falha ao consultar índice persistente: %w",
				err,
			)
		}
		if exists {
			return fmt.Errorf(
				"transação %s já existe",
				txData.ID,
			)
		}
	}

	calculatedHash := calculateBlockHash(block)
	if calculatedHash != block.Hash {
		return fmt.Errorf("hash inválido")
	}

	return nil
}

// ============================================================
// COMMIT PERSISTENTE
// ============================================================
//
// O bloco, o índice de TransactionID e os metadados são gravados na
// MESMA transação BoltDB. Assim, ou tudo é persistido, ou nada é.
//
// Somente depois do commit persistente + Sync os metadados em RAM
// são atualizados.
// ============================================================

func commitBlockPersistentLocked(block Block) error {
	if err := validateBlockLocked(block); err != nil {
		return err
	}

	blockJSON, err := json.Marshal(block)
	if err != nil {
		return err
	}

	err = ledgerDB.Update(func(tx *bolt.Tx) error {
		blocks := tx.Bucket(bucketBlocks)
		txids := tx.Bucket(bucketTxIDs)
		meta := tx.Bucket(bucketMeta)

		// Reconfere duplicidade dentro da transação de escrita.
		for _, transaction := range block.Transactions {
			if txids.Get([]byte(transaction.ID)) != nil {
				return fmt.Errorf("transação %s já existe", transaction.ID)
			}
		}

		if err := blocks.Put(blockKey(block.Index), blockJSON); err != nil {
			return err
		}

		for _, transaction := range block.Transactions {
			if err := txids.Put(
				[]byte(transaction.ID),
				blockKey(block.Index),
			); err != nil {
				return err
			}
		}

		if err := meta.Put(keyHeight, intToBytes(block.Index+1)); err != nil {
			return err
		}

		if err := meta.Put(keyLatestHash, []byte(block.Hash)); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	// bbolt já sincroniza commits por padrão. Sync explícito é mantido
	// para deixar a semântica experimental clara: não confirmar antes
	// da solicitação de sincronização do arquivo persistente.
	if err := ledgerDB.Sync(); err != nil {
		return err
	}

	latestBlock = block
	blockchainHeight = block.Index + 1
	chainValid = true

	return nil
}

// ============================================================
// ROLLBACK DO ÚLTIMO BLOCO
// ============================================================
//
// Usado apenas quando o líder persistiu localmente, mas nenhuma réplica
// confirmou o commit e, portanto, o quórum de persistência não foi atingido.
// ============================================================

func rollbackLastBlockPersistentLocked(expectedHash string) error {
	if blockchainHeight <= 1 {
		return nil
	}

	if latestBlock.Hash != expectedHash {
		return fmt.Errorf("último bloco mudou; rollback cancelado")
	}

	blockToRemove := latestBlock
	previousIndex := blockToRemove.Index - 1

	var previousBlock Block

	err := ledgerDB.Update(func(tx *bolt.Tx) error {
		blocks := tx.Bucket(bucketBlocks)
		txids := tx.Bucket(bucketTxIDs)
		meta := tx.Bucket(bucketMeta)

		rawPrevious := blocks.Get(blockKey(previousIndex))
		if rawPrevious == nil {
			return fmt.Errorf("bloco anterior não encontrado")
		}
		if err := json.Unmarshal(rawPrevious, &previousBlock); err != nil {
			return err
		}

		for _, transaction := range blockToRemove.Transactions {
			if err := txids.Delete([]byte(transaction.ID)); err != nil {
				return err
			}
		}

		if err := blocks.Delete(blockKey(blockToRemove.Index)); err != nil {
			return err
		}

		if err := meta.Put(keyHeight, intToBytes(previousBlock.Index+1)); err != nil {
			return err
		}

		if err := meta.Put(keyLatestHash, []byte(previousBlock.Hash)); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	if err := ledgerDB.Sync(); err != nil {
		return err
	}

	latestBlock = previousBlock
	blockchainHeight = previousBlock.Index + 1
	return nil
}

// ============================================================
// VALIDAÇÃO COMPLETA DA CADEIA DIRETAMENTE DO DISCO
// ============================================================
//
// Não carrega todos os blocos em RAM.
// Percorre o bucket "blocks" sequencialmente.
// ============================================================

func validateBlockchainFromDisk() (bool, error) {
	var previous *Block
	expectedIndex := 0
	valid := true

	err := ledgerDB.View(func(tx *bolt.Tx) error {
		blocks := tx.Bucket(bucketBlocks)
		txids := tx.Bucket(bucketTxIDs)

		cursor := blocks.Cursor()

		for key, value := cursor.First(); key != nil; key, value = cursor.Next() {
			var current Block

			if err := json.Unmarshal(value, &current); err != nil {
				valid = false
				return nil
			}

			if current.Index != expectedIndex {
				valid = false
				return nil
			}

			if current.Hash != calculateBlockHash(current) {
				valid = false
				return nil
			}

			if current.Index == 0 {
				if current.PreviousHash != "0" {
					valid = false
					return nil
				}
			} else {
				if previous == nil || current.PreviousHash != previous.Hash {
					valid = false
					return nil
				}

				if len(current.Transactions) == 0 ||
					len(current.Transactions) > maxTransactionsPerBlock {
					valid = false
					return nil
				}

				seenInBlock := make(map[string]bool, len(current.Transactions))

				for _, transaction := range current.Transactions {
					if err := validateTransaction(transaction); err != nil {
						valid = false
						return nil
					}

					if seenInBlock[transaction.ID] {
						valid = false
						return nil
					}
					seenInBlock[transaction.ID] = true

					indexValue := txids.Get([]byte(transaction.ID))
					if indexValue == nil ||
						bytesToInt(indexValue) != current.Index {
						valid = false
						return nil
					}
				}
			}

			tmp := current
			previous = &tmp
			expectedIndex++
		}

		meta := tx.Bucket(bucketMeta)
		heightBytes := meta.Get(keyHeight)
		if heightBytes == nil || bytesToInt(heightBytes) != expectedIndex {
			valid = false
			return nil
		}

		if expectedIndex > 0 && previous != nil {
			if string(meta.Get(keyLatestHash)) != previous.Hash {
				valid = false
				return nil
			}
		}

		return nil
	})

	return valid, err
}

// ============================================================
// RECEBIMENTO DA TRANSAÇÃO
// ============================================================
//
// A requisição HTTP é colocada na fila e permanece aguardando até que:
//   - o bloco atinja 10 transações; OU
//   - decorram 2 s desde a primeira transação do bloco.
//
// Isso reproduz a semântica principal de MaxMessageCount=10 e
// BatchTimeout=2s usada no Fabric test-network.
// ============================================================

func handleTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST", http.StatusMethodNotAllowed)
		return
	}

	if !isLeader {
		http.Error(w, "Este node não é o líder", http.StatusForbidden)
		return
	}

	var txData Transaction

	if err := json.NewDecoder(r.Body).Decode(&txData); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if err := validateTransaction(txData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Reserva o ID enquanto a transação estiver pendente.
	// O ledger completo continua persistido no bbolt.
	pendingMutex.Lock()

	if pendingTransactionIDs[txData.ID] {
		pendingMutex.Unlock()
		http.Error(
			w,
			"Transação já está pendente",
			http.StatusConflict,
		)
		return
	}

	exists, err := transactionExists(txData.ID)
	if err != nil {
		pendingMutex.Unlock()
		http.Error(
			w,
			"Falha ao consultar índice persistente",
			http.StatusInternalServerError,
		)
		return
	}

	if exists {
		pendingMutex.Unlock()
		http.Error(w, "Transação já existe", http.StatusConflict)
		return
	}

	pendingTransactionIDs[txData.ID] = true
	pendingMutex.Unlock()

	resultChannel := make(chan transactionResult, 1)

	pending := pendingTransaction{
		tx:     txData,
		result: resultChannel,
	}

	select {
	case transactionQueue <- pending:
		// Enfileirada com sucesso.

	case <-r.Context().Done():
		pendingMutex.Lock()
		delete(pendingTransactionIDs, txData.ID)
		pendingMutex.Unlock()

		http.Error(
			w,
			"Requisição cancelada antes do enfileiramento",
			http.StatusRequestTimeout,
		)
		return
	}

	select {
	case result := <-resultChannel:
		if result.err != nil {
			http.Error(
				w,
				result.err.Error(),
				result.statusCode,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(result.response)

	case <-r.Context().Done():
		// O worker continua processando a transação para preservar
		// consistência do bloco mesmo que o cliente desconecte.
		return
	}
}

// ============================================================
// FORMAÇÃO DE BLOCOS
// ============================================================

func batchWorker() {
	for {
		first := <-transactionQueue

		batch := []pendingTransaction{first}
		timer := time.NewTimer(batchTimeout)

	collect:
		for len(batch) < maxTransactionsPerBlock {
			select {
			case pending := <-transactionQueue:
				batch = append(batch, pending)

				if len(batch) == maxTransactionsPerBlock {
					break collect
				}

			case <-timer.C:
				break collect
			}
		}

		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}

		processBatch(batch)
	}
}

func processBatch(batch []pendingTransaction) {
	if len(batch) == 0 {
		return
	}

	// Apenas um bloco é ordenado/confirmado por vez.
	consensusMutex.Lock()
	defer consensusMutex.Unlock()

	transactions := make(
		[]Transaction,
		0,
		len(batch),
	)

	for _, pending := range batch {
		transactions = append(
			transactions,
			pending.tx,
		)
	}

	chainMutex.RLock()
	lastBlock := latestBlock
	chainMutex.RUnlock()

	block := Block{
		Index:        lastBlock.Index + 1,
		Timestamp:    time.Now().UnixNano(),
		Transactions: transactions,
		PreviousHash: lastBlock.Hash,
		Proposer:     nodeID,
	}

	block.Hash = calculateBlockHash(block)

	// ========================================================
	// VALIDAÇÃO DISTRIBUÍDA
	// ========================================================

	votes := 1
	validationResults := make(
		chan bool,
		len(validatorNodes),
	)

	for _, node := range validatorNodes {
		go func(node string) {
			ok := sendBlock(
				node+"/validateBlock",
				block,
			)
			validationResults <- ok
		}(node)
	}

	for range validatorNodes {
		if <-validationResults {
			votes++
		}
	}

	if votes < quorum {
		finishBatch(
			batch,
			transactionResult{
				statusCode: http.StatusServiceUnavailable,
				err: fmt.Errorf(
					"bloco rejeitado: quorum de validação não alcançado",
				),
			},
		)
		return
	}

	// ========================================================
	// COMMIT PERSISTENTE NO LÍDER
	// ========================================================

	chainMutex.Lock()

	if err := commitBlockPersistentLocked(block); err != nil {
		chainMutex.Unlock()

		finishBatch(
			batch,
			transactionResult{
				statusCode: http.StatusConflict,
				err: fmt.Errorf(
					"falha no commit persistente local: %w",
					err,
				),
			},
		)
		return
	}

	chainMutex.Unlock()

	// ========================================================
	// REPLICAÇÃO PERSISTENTE
	// ========================================================

	commitResults := make(
		chan bool,
		len(validatorNodes),
	)

	for _, node := range validatorNodes {
		go func(node string) {
			ok := sendBlockWithRetries(
				node+"/commitBlock",
				block,
				3,
				50*time.Millisecond,
			)
			commitResults <- ok
		}(node)
	}

	replicaCommits := 0

	for range validatorNodes {
		if <-commitResults {
			replicaCommits++
		}
	}

	confirmations := 1 + replicaCommits

	if confirmations < quorum {
		chainMutex.Lock()
		rollbackErr := rollbackLastBlockPersistentLocked(
			block.Hash,
		)
		chainMutex.Unlock()

		if rollbackErr != nil {
			finishBatch(
				batch,
				transactionResult{
					statusCode: http.StatusInternalServerError,
					err: fmt.Errorf(
						"falha na replicação e no rollback local: %w",
						rollbackErr,
					),
				},
			)
			return
		}

		finishBatch(
			batch,
			transactionResult{
				statusCode: http.StatusServiceUnavailable,
				err: fmt.Errorf(
					"falha na replicação persistente do bloco",
				),
			},
		)
		return
	}

	response := TransactionResponse{
		Status:              "CONFIRMED",
		BlockIndex:          block.Index,
		BlockHash:           block.Hash,
		ValidationVotes:     votes,
		Confirmations:       confirmations,
		TransactionsInBlock: len(block.Transactions),
	}

	finishBatch(
		batch,
		transactionResult{
			response:   response,
			statusCode: http.StatusOK,
		},
	)
}

func finishBatch(
	batch []pendingTransaction,
	result transactionResult,
) {
	// Libera os IDs pendentes antes de responder aos clientes.
	pendingMutex.Lock()
	for _, pending := range batch {
		delete(
			pendingTransactionIDs,
			pending.tx.ID,
		)
	}
	pendingMutex.Unlock()

	for _, pending := range batch {
		pending.result <- result
	}
}

// ============================================================
// VALIDAÇÃO PELOS NODES
// ============================================================

func handleValidateBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST", http.StatusMethodNotAllowed)
		return
	}

	var block Block

	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		http.Error(w, "Bloco inválido", http.StatusBadRequest)
		return
	}

	chainMutex.RLock()
	err := validateBlockLocked(block)
	chainMutex.RUnlock()

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Não há espera artificial.
	w.WriteHeader(http.StatusOK)
}

// ============================================================
// COMMIT NAS RÉPLICAS
// ============================================================

func handleCommitBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST", http.StatusMethodNotAllowed)
		return
	}

	var block Block

	if err := json.NewDecoder(r.Body).Decode(&block); err != nil {
		http.Error(w, "Bloco inválido", http.StatusBadRequest)
		return
	}

	chainMutex.Lock()
	defer chainMutex.Unlock()

	// Idempotência:
	// se o mesmo bloco já foi persistido, retorna sucesso.
	if blockchainHeight > 0 &&
		block.Index == latestBlock.Index &&
		block.Hash == latestBlock.Hash {
		w.WriteHeader(http.StatusOK)
		return
	}

	if err := commitBlockPersistentLocked(block); err != nil {
		http.Error(
			w,
			"Falha no commit persistente do validador: "+err.Error(),
			http.StatusConflict,
		)
		return
	}

	// Só responde OK após persistência + Sync.
	w.WriteHeader(http.StatusOK)
}

// ============================================================
// ENVIO ENTRE NODES
// ============================================================

func sendBlock(url string, block Block) bool {
	data, err := json.Marshal(block)
	if err != nil {
		return false
	}

	request, err := http.NewRequest(
		http.MethodPost,
		url,
		bytes.NewReader(data),
	)
	if err != nil {
		return false
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := httpClient.Do(request)
	if err != nil {
		return false
	}
	defer response.Body.Close()

	return response.StatusCode == http.StatusOK
}

func sendBlockWithRetries(
	url string,
	block Block,
	attempts int,
	delay time.Duration,
) bool {
	for attempt := 1; attempt <= attempts; attempt++ {
		if sendBlock(url, block) {
			return true
		}

		if attempt < attempts {
			time.Sleep(delay)
		}
	}

	return false
}

// ============================================================
// CONSULTA DA BLOCKCHAIN
// ============================================================
//
// Faz streaming do banco persistente, sem criar []Block em RAM.
// ============================================================

func handleGetAll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	w.Write([]byte("["))

	first := true

	err := ledgerDB.View(func(tx *bolt.Tx) error {
		blocks := tx.Bucket(bucketBlocks)
		cursor := blocks.Cursor()

		for _, value := cursor.First(); value != nil; _, value = cursor.Next() {
			if !first {
				w.Write([]byte(","))
			}
			first = false

			if _, err := w.Write(value); err != nil {
				return err
			}
		}

		return nil
	})

	w.Write([]byte("]"))

	if err != nil {
		fmt.Printf("Erro em /getAll: %v\n", err)
	}
}

// ============================================================
// CONSULTA POR ID
// ============================================================
//
// Usa índice persistente txID -> blockIndex.
// Complexidade da busca não depende de percorrer todo o ledger.
// ============================================================

func handleGetByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id == "" {
		http.Error(w, "id obrigatório", http.StatusBadRequest)
		return
	}

	var block Block
	found := false

	err := ledgerDB.View(func(tx *bolt.Tx) error {
		txids := tx.Bucket(bucketTxIDs)
		blocks := tx.Bucket(bucketBlocks)

		blockIndex := txids.Get([]byte(id))
		if blockIndex == nil {
			return nil
		}

		raw := blocks.Get(blockIndex)
		if raw == nil {
			return fmt.Errorf("índice aponta para bloco inexistente")
		}

		if err := json.Unmarshal(raw, &block); err != nil {
			return err
		}

		found = true
		return nil
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if !found {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	for _, transaction := range block.Transactions {
		if transaction.ID == id {
			response := map[string]interface{}{
				"block_index": block.Index,
				"block_hash":  block.Hash,
				"transaction": transaction,
			}

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(response)
			return
		}
	}

	http.Error(w, "Not found", http.StatusNotFound)
}

// ============================================================
// STATUS
// ============================================================
//
// /status é O(1): não percorre milhões de blocos.
// A validação completa está disponível em /validateChain.
// ============================================================

func handleStatus(w http.ResponseWriter, r *http.Request) {
	chainMutex.RLock()

	response := StatusResponse{
		NodeID:         nodeID,
		IsLeader:       isLeader,
		Height:         blockchainHeight,
		LatestHash:     latestBlock.Hash,
		Valid:          chainValid,
		StorageBackend: "bbolt-persistent",
	}

	chainMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// ============================================================
// VALIDAÇÃO COMPLETA
// ============================================================

func handleValidateChain(w http.ResponseWriter, r *http.Request) {
	valid, err := validateBlockchainFromDisk()

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	chainMutex.Lock()
	chainValid = valid
	height := blockchainHeight
	chainMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(
		map[string]interface{}{
			"valid":  valid,
			"height": height,
		},
	)
}

// ============================================================
// RESET MANUAL
// ============================================================
//
// O reset NÃO é executado automaticamente na inicialização nem pelo
// benchmark. Ele só ocorre quando o endpoint POST /reset do líder é
// chamado explicitamente.
// ============================================================

func resetLocalBlockchain() error {
	chainMutex.Lock()
	defer chainMutex.Unlock()

	genesis := createGenesisBlock()

	if err := writeFreshLedger(genesis); err != nil {
		return err
	}

	latestBlock = genesis
	blockchainHeight = 1
	chainValid = true

	return nil
}

func handleReset(w http.ResponseWriter, r *http.Request) {
	// Execute reset apenas quando não houver benchmark/requisições em andamento.
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST", http.StatusMethodNotAllowed)
		return
	}

	if !isLeader {
		http.Error(
			w,
			"Apenas o líder pode iniciar reset",
			http.StatusForbidden,
		)
		return
	}

	consensusMutex.Lock()
	defer consensusMutex.Unlock()

	// Primeiro solicita o reset das réplicas. Se algum validador falhar,
	// o líder não retorna sucesso silenciosamente.
	for _, node := range validatorNodes {
		resp, err := httpClient.Post(
			node+"/resetReplica",
			"application/json",
			nil,
		)

		if err != nil {
			http.Error(
				w,
				"Falha ao resetar réplica "+node+": "+err.Error(),
				http.StatusServiceUnavailable,
			)
			return
		}

		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(
				w,
				fmt.Sprintf(
					"Réplica %s retornou status %d durante reset",
					node,
					resp.StatusCode,
				),
				http.StatusServiceUnavailable,
			)
			return
		}
	}

	if err := resetLocalBlockchain(); err != nil {
		http.Error(
			w,
			"Falha ao resetar líder: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Blockchain persistente resetada manualmente nos 3 nodes"))
}

func handleResetReplica(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST", http.StatusMethodNotAllowed)
		return
	}

	if err := resetLocalBlockchain(); err != nil {
		http.Error(
			w,
			"Falha ao resetar réplica: "+err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// ============================================================
// UTILITÁRIOS
// ============================================================

func blockKey(index int) []byte {
	key := make([]byte, 8)
	binary.BigEndian.PutUint64(key, uint64(index))
	return key
}

func intToBytes(value int) []byte {
	return blockKey(value)
}

func bytesToInt(data []byte) int {
	if len(data) != 8 {
		return 0
	}
	return int(binary.BigEndian.Uint64(data))
}
