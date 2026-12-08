package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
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
	Status          string `json:"status"`
	BlockIndex      int    `json:"block_index"`
	BlockHash       string `json:"block_hash"`
	ValidationVotes int    `json:"validation_votes"`
	Confirmations   int    `json:"confirmations"`
}

type StatusResponse struct {
	NodeID     string `json:"node_id"`
	IsLeader   bool   `json:"is_leader"`
	Height     int    `json:"height"`
	LatestHash string `json:"latest_hash"`
	Valid      bool   `json:"valid"`
}

// ============================================================
// VARIÁVEIS GLOBAIS
// ============================================================

var blockchain []Block

// Índice auxiliar para detectar IDs duplicados sem precisar
// percorrer toda a blockchain.
var transactionIDs map[string]bool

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

	isLeader =
		os.Getenv("IS_LEADER") == "true"

	initializeBlockchain()

	if isLeader {
		fmt.Printf(
			"Node %s iniciado como líder\n",
			nodeID,
		)
	} else {
		fmt.Printf(
			"Node %s iniciado como validador\n",
			nodeID,
		)
	}

	http.HandleFunc(
		"/transaction",
		handleTransaction,
	)

	http.HandleFunc(
		"/validateBlock",
		handleValidateBlock,
	)

	http.HandleFunc(
		"/commitBlock",
		handleCommitBlock,
	)

	http.HandleFunc(
		"/getAll",
		handleGetAll,
	)

	http.HandleFunc(
		"/get",
		handleGetByID,
	)

	http.HandleFunc(
		"/status",
		handleStatus,
	)

	http.HandleFunc(
		"/validateChain",
		handleValidateChain,
	)

	http.HandleFunc(
		"/reset",
		handleReset,
	)

	http.HandleFunc(
		"/resetReplica",
		handleResetReplica,
	)

	fmt.Println(
		"Servidor iniciado na porta 8000",
	)

	err :=
		http.ListenAndServe(
			":8000",
			nil,
		)

	if err != nil {
		panic(err)
	}
}

// ============================================================
// BLOCKCHAIN
// ============================================================

func initializeBlockchain() {

	genesis :=
		createGenesisBlock()

	blockchain =
		[]Block{
			genesis,
		}

	transactionIDs =
		make(map[string]bool)
}

func createGenesisBlock() Block {

	block :=
		Block{
			Index:        0,
			Timestamp:    0,
			Transactions: []Transaction{},
			PreviousHash: "0",
			Proposer:     "GENESIS",
		}

	block.Hash =
		calculateBlockHash(block)

	return block
}

// ============================================================
// HASH
// ============================================================

/*
	Calcula SHA-256 sobre os campos relevantes do bloco.

	O campo Hash não participa do próprio cálculo.
*/
func calculateBlockHash(
	block Block,
) string {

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

	jsonData, err :=
		json.Marshal(data)

	if err != nil {
		return ""
	}

	hash :=
		sha256.Sum256(jsonData)

	return hex.EncodeToString(
		hash[:],
	)
}

// ============================================================
// VALIDAÇÃO DA TRANSAÇÃO
// ============================================================

func validateTransaction(
	tx Transaction,
) error {

	if tx.ID == "" {
		return fmt.Errorf(
			"ID vazio",
		)
	}

	if tx.DeviceID == "" {
		return fmt.Errorf(
			"DeviceID vazio",
		)
	}

	if tx.SensorType == "" {
		return fmt.Errorf(
			"SensorType vazio",
		)
	}

	if tx.Value == "" {
		return fmt.Errorf(
			"Value vazio",
		)
	}

	if tx.Timestamp == "" {
		return fmt.Errorf(
			"Timestamp vazio",
		)
	}

	if tx.OwnerOrg == "" {
		return fmt.Errorf(
			"OwnerOrg vazio",
		)
	}

	if tx.AccessPolicy == "" {
		return fmt.Errorf(
			"AccessPolicy vazio",
		)
	}

	return nil
}

// ============================================================
// VALIDAÇÃO DE BLOCO
// ============================================================

/*
	Esta função pressupõe que chainMutex já está
	travado para leitura ou escrita.
*/
func validateBlockLocked(
	block Block,
) error {

	if len(blockchain) == 0 {
		return fmt.Errorf(
			"blockchain vazia",
		)
	}

	lastBlock := blockchain[len(blockchain)-1]

	// Próximo índice esperado
	if block.Index !=
		lastBlock.Index+1 {

		return fmt.Errorf(
			"índice inválido: esperado %d, recebido %d",
			lastBlock.Index+1,
			block.Index,
		)
	}

	// Verifica ligação com bloco anterior
	if block.PreviousHash !=
		lastBlock.Hash {

		return fmt.Errorf(
			"PreviousHash inválido",
		)
	}

	// Neste protótipo cada bloco contém
	// exatamente uma transação.
	if len(block.Transactions) != 1 {
		return fmt.Errorf(
			"bloco deve possuir exatamente uma transação",
		)
	}

	tx :=
		block.Transactions[0]

	if err :=
		validateTransaction(tx);
		err != nil {

		return err
	}

	// Verifica duplicidade
	if transactionIDs[tx.ID] {
		return fmt.Errorf(
			"transação %s já existe",
			tx.ID,
		)
	}

	// Recalcula hash
	calculatedHash :=
		calculateBlockHash(block)

	if calculatedHash !=
		block.Hash {

		return fmt.Errorf(
			"hash inválido",
		)
	}

	return nil
}

// ============================================================
// VALIDAÇÃO DA CADEIA COMPLETA
// ============================================================

func validateBlockchainLocked() bool {

	if len(blockchain) == 0 {
		return false
	}

	// Valida bloco gênese
	genesis :=
		blockchain[0]

	if genesis.Hash !=
		calculateBlockHash(genesis) {

		return false
	}

	seenIDs :=
		make(map[string]bool)

	for i := 1;
		i < len(blockchain);
		i++ {

		current :=
			blockchain[i]

		previous :=
			blockchain[i-1]

		if current.Index != i {
			return false
		}

		if current.PreviousHash !=
			previous.Hash {

			return false
		}

		if current.Hash !=
			calculateBlockHash(current) {

			return false
		}

		for _, tx :=
			range current.Transactions {

			if err :=
				validateTransaction(tx);
				err != nil {

				return false
			}

			if seenIDs[tx.ID] {
				return false
			}

			seenIDs[tx.ID] =
				true
		}
	}

	return true
}

// ============================================================
// RECEBIMENTO DA TRANSAÇÃO
// ============================================================

func handleTransaction(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method !=
		http.MethodPost {

		http.Error(
			w,
			"Use POST",
			http.StatusMethodNotAllowed,
		)

		return
	}

	if !isLeader {

		http.Error(
			w,
			"Este node não é o líder",
			http.StatusForbidden,
		)

		return
	}

	var tx Transaction

	err :=
		json.NewDecoder(
			r.Body,
		).Decode(&tx)

	if err != nil {

		http.Error(
			w,
			"JSON inválido",
			http.StatusBadRequest,
		)

		return
	}

	if err :=
		validateTransaction(tx);
		err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	/*
		Serializa a criação e ordenação dos blocos.

		As requisições continuam podendo chegar
		concorrentemente, mas apenas um bloco é
		ordenado/confirmado por vez.
	*/
	consensusMutex.Lock()
	defer consensusMutex.Unlock()

	// ========================================================
	// VERIFICA DUPLICIDADE NO LÍDER
	// ========================================================

	chainMutex.RLock()

	if transactionIDs[tx.ID] {

		chainMutex.RUnlock()

		http.Error(
			w,
			"Transação já existe",
			http.StatusConflict,
		)

		return
	}

	lastBlock := blockchain[len(blockchain)-1]

	chainMutex.RUnlock()

	// ========================================================
	// CRIA BLOCO CANDIDATO
	// ========================================================

	block :=
		Block{
			Index:
				lastBlock.Index + 1,

			Timestamp:
				time.Now().UnixNano(),

			Transactions:
				[]Transaction{
					tx,
				},

			PreviousHash:
				lastBlock.Hash,

			Proposer:
				nodeID,
		}

	block.Hash =
		calculateBlockHash(block)

	// ========================================================
	// VALIDAÇÃO DISTRIBUÍDA
	// ========================================================

	/*
		O líder conta como um voto.

		Depois solicita validação aos outros
		dois nodes.

		Quorum = 2 de 3.
	*/
	votes :=
		1

	validationResults :=
		make(chan bool, len(validatorNodes))

	for _, node :=
		range validatorNodes {

		go func(
			node string,
		) {

			ok :=
				sendBlock(
					node+
						"/validateBlock",
					block,
				)

			validationResults <-
				ok

		}(node)
	}

	for range validatorNodes {

		if <-validationResults {
			votes++
		}
	}

	if votes < quorum {

		http.Error(
			w,
			"Bloco rejeitado: quorum de validação não alcançado",
			http.StatusServiceUnavailable,
		)

		return
	}

	// ========================================================
	// COMMIT LOCAL NO LÍDER
	// ========================================================

	chainMutex.Lock()

	/*
		Verifica novamente antes do commit.

		Normalmente sempre será válido porque
		consensusMutex impede outro bloco concorrente.
	*/
	if err :=
		validateBlockLocked(block);
		err != nil {

		chainMutex.Unlock()

		http.Error(
			w,
			"Falha no commit local: "+
				err.Error(),
			http.StatusConflict,
		)

		return
	}

	blockchain =
		append(
			blockchain,
			block,
		)

	transactionIDs[tx.ID] =
		true

	chainMutex.Unlock()

	// ========================================================
	// REPLICAÇÃO
	// ========================================================

	commitResults :=
		make(chan bool, len(validatorNodes))

	for _, node :=
		range validatorNodes {

		go func(
			node string,
		) {

			ok :=
				sendBlock(
					node+
						"/commitBlock",
					block,
				)

			commitResults <-
				ok

		}(node)
	}

	replicaCommits :=
		0

	for range validatorNodes {

		if <-commitResults {
			replicaCommits++
		}
	}

	/*
		O líder já possui uma cópia.

		Para confirmação exigimos pelo menos
		uma réplica adicional:

		2 cópias de 3 nodes.
	*/
	confirmations :=
		1 +
			replicaCommits

	if confirmations < quorum {

		/*
			Neste caso nenhum validador confirmou.

			Como consensusMutex está bloqueado,
			podemos desfazer com segurança
			o commit local.
		*/

		chainMutex.Lock()


		
		if len(blockchain) > 1 &&
			blockchain[len(blockchain)-1].Hash == block.Hash {

			blockchain = blockchain[:len(blockchain)-1]

			delete(
				transactionIDs,
				tx.ID,
			)
		}

		chainMutex.Unlock()

		http.Error(
			w,
			"Falha na replicação do bloco",
			http.StatusServiceUnavailable,
		)

		return
	}

	// ========================================================
	// CONFIRMADO
	// ========================================================

	response :=
		TransactionResponse{
			Status:
				"CONFIRMED",

			BlockIndex:
				block.Index,

			BlockHash:
				block.Hash,

			ValidationVotes:
				votes,

			Confirmations:
				confirmations,
		}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(
		http.StatusOK,
	)

	json.NewEncoder(w).
		Encode(response)
}

// ============================================================
// VALIDAÇÃO PELOS NODES
// ============================================================

func handleValidateBlock(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method !=
		http.MethodPost {

		http.Error(
			w,
			"Use POST",
			http.StatusMethodNotAllowed,
		)

		return
	}

	var block Block

	err :=
		json.NewDecoder(
			r.Body,
		).Decode(&block)

	if err != nil {

		http.Error(
			w,
			"Bloco inválido",
			http.StatusBadRequest,
		)

		return
	}

	chainMutex.RLock()

	err =
		validateBlockLocked(
			block,
		)

	chainMutex.RUnlock()

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	/*
		Não existe mais time.Sleep artificial.

		O node realmente verifica:
		- estrutura;
		- hash;
		- PreviousHash;
		- índice;
		- transação;
		- duplicidade.
	*/

	w.WriteHeader(
		http.StatusOK,
	)
}

// ============================================================
// COMMIT NAS RÉPLICAS
// ============================================================

func handleCommitBlock(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method !=
		http.MethodPost {

		http.Error(
			w,
			"Use POST",
			http.StatusMethodNotAllowed,
		)

		return
	}

	var block Block

	err :=
		json.NewDecoder(
			r.Body,
		).Decode(&block)

	if err != nil {

		http.Error(
			w,
			"Bloco inválido",
			http.StatusBadRequest,
		)

		return
	}

	chainMutex.Lock()
	defer chainMutex.Unlock()

	err =
		validateBlockLocked(block)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusConflict,
		)

		return
	}

	blockchain =
		append(
			blockchain,
			block,
		)

	for _, tx :=
		range block.Transactions {

		transactionIDs[tx.ID] =
			true
	}

	w.WriteHeader(
		http.StatusOK,
	)
}

// ============================================================
// ENVIO ENTRE NODES
// ============================================================

func sendBlock(
	url string,
	block Block,
) bool {

	data, err :=
		json.Marshal(block)

	if err != nil {
		return false
	}

	request, err :=
		http.NewRequest(
			http.MethodPost,
			url,
			bytes.NewReader(data),
		)

	if err != nil {
		return false
	}

	request.Header.Set(
		"Content-Type",
		"application/json",
	)

	response, err :=
		httpClient.Do(request)

	if err != nil {
		return false
	}

	defer response.Body.Close()

	return response.StatusCode ==
		http.StatusOK
}

// ============================================================
// CONSULTA DA BLOCKCHAIN
// ============================================================

func handleGetAll(
	w http.ResponseWriter,
	r *http.Request,
) {

	chainMutex.RLock()
	defer chainMutex.RUnlock()

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).
		Encode(blockchain)
}

// ============================================================
// CONSULTA POR ID
// ============================================================

func handleGetByID(
	w http.ResponseWriter,
	r *http.Request,
) {

	id :=
		r.URL.Query().
			Get("id")

	chainMutex.RLock()
	defer chainMutex.RUnlock()

	for _, block :=
		range blockchain {

		for _, tx :=
			range block.Transactions {

			if tx.ID == id {

				response :=
					map[string]interface{}{
						"block_index":
							block.Index,

						"block_hash":
							block.Hash,

						"transaction":
							tx,
					}

				json.NewEncoder(w).
					Encode(response)

				return
			}
		}
	}

	http.Error(
		w,
		"Not found",
		http.StatusNotFound,
	)
}

// ============================================================
// STATUS
// ============================================================

func handleStatus(
	w http.ResponseWriter,
	r *http.Request,
) {

	chainMutex.RLock()
	defer chainMutex.RUnlock()

	latestHash :=
		""

	if len(blockchain) > 0 {

		latestHash = blockchain[len(blockchain)-1].Hash
	}

	response :=
		StatusResponse{
			NodeID:
				nodeID,

			IsLeader:
				isLeader,

			Height:
				len(blockchain),

			LatestHash:
				latestHash,

			Valid:
				validateBlockchainLocked(),
		}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).
		Encode(response)
}

// ============================================================
// VALIDAÇÃO COMPLETA
// ============================================================

func handleValidateChain(
	w http.ResponseWriter,
	r *http.Request,
) {

	chainMutex.RLock()

	valid :=
		validateBlockchainLocked()

	height :=
		len(blockchain)

	chainMutex.RUnlock()

	json.NewEncoder(w).
		Encode(
			map[string]interface{}{
				"valid":  valid,
				"height": height,
			},
		)
}

// ============================================================
// RESET
// ============================================================

func resetLocalBlockchain() {

	chainMutex.Lock()
	defer chainMutex.Unlock()

	initializeBlockchain()
}

func handleReset(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method !=
		http.MethodPost {

		http.Error(
			w,
			"Use POST",
			http.StatusMethodNotAllowed,
		)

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

	resetLocalBlockchain()

	// Também limpa os validadores.
	for _, node := range validatorNodes {

		resp, err :=
			httpClient.Post(
				node+"/resetReplica",
				"application/json",
				nil,
			)

		if err != nil {

			fmt.Printf(
				"Erro ao resetar %s: %v\n",
				node,
				err,
			)

			continue
		}

		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {

			fmt.Printf(
				"Node %s retornou status %d durante o reset\n",
				node,
				resp.StatusCode,
			)
		}
	}

	w.Write(
		[]byte(
			"Blockchain resetada nos nodes",
		),
	)
}

func handleResetReplica(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method !=
		http.MethodPost {

		http.Error(
			w,
			"Use POST",
			http.StatusMethodNotAllowed,
		)

		return
	}

	resetLocalBlockchain()

	w.WriteHeader(
		http.StatusOK,
	)
}