package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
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
// FUNÇÕES ESTATÍSTICAS
// ============================================================

func media(values []float64) float64 {

	if len(values) == 0 {
		return 0
	}

	var sum float64

	for _, value := range values {
		sum += value
	}

	return sum / float64(len(values))
}

func desvioPadrao(
	values []float64,
	mean float64,
) float64 {

	if len(values) < 2 {
		return 0
	}

	var sum float64

	for _, value := range values {

		diff := value - mean

		sum += diff * diff
	}

	return math.Sqrt(
		sum / float64(len(values)-1),
	)
}

// IC bilateral de 95%.
//
// Para os experimentos finais:
//
// n = 50
// df = 49
// t = 2.0096
func intervaloConfianca95(
	mean float64,
	std float64,
	n int,
) (float64, float64, bool) {

	if n != 50 {
		return 0, 0, false
	}

	const tCritical = 2.0096

	margin :=
		tCritical *
			std /
			math.Sqrt(float64(n))

	return mean - margin,
		mean + margin,
		true
}

// ============================================================
// RESET AUTOMÁTICO
// ============================================================

func resetBlockchain(
	client *http.Client,
) error {

	request, err :=
		http.NewRequest(
			http.MethodPost,
			"http://localhost:8001/reset",
			nil,
		)

	if err != nil {
		return err
	}

	response, err :=
		client.Do(request)

	if err != nil {
		return fmt.Errorf(
			"erro ao solicitar reset: %v",
			err,
		)
	}

	defer response.Body.Close()

	body, _ :=
		io.ReadAll(response.Body)

	if response.StatusCode != http.StatusOK {

		return fmt.Errorf(
			"reset falhou: status=%d resposta=%s",
			response.StatusCode,
			string(body),
		)
	}

	return nil
}

// ============================================================
// CONSULTA STATUS DE UM NODE
// ============================================================

func getNodeStatus(
	client *http.Client,
	url string,
) (StatusResponse, error) {

	var status StatusResponse

	response, err :=
		client.Get(url)

	if err != nil {
		return status, err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {

		return status,
			fmt.Errorf(
				"status HTTP %d",
				response.StatusCode,
			)
	}

	err =
		json.NewDecoder(
			response.Body,
		).Decode(&status)

	if err != nil {
		return status, err
	}

	return status, nil
}

// ============================================================
// VERIFICA SE OS 3 NODES FORAM RESETADOS
// ============================================================

func verificarReset(
	client *http.Client,
) error {

	nodes :=
		[]string{
			"http://localhost:8001/status",
			"http://localhost:8002/status",
			"http://localhost:8003/status",
		}

	/*
		Tenta várias vezes porque pode existir
		um pequeno intervalo entre o reset do líder
		e a atualização das réplicas.
	*/
	for tentativa := 1;
		tentativa <= 20;
		tentativa++ {

		todosOK := true

		for _, url := range nodes {

			status, err :=
				getNodeStatus(
					client,
					url,
				)

			if err != nil {
				todosOK = false
				break
			}

			/*
				Após reset:

				height = 1

				porque permanece apenas
				o bloco gênese.

				A cadeia também deve
				estar válida.
			*/
			if status.Height != 1 ||
				!status.Valid {

				todosOK = false
				break
			}
		}

		if todosOK {
			return nil
		}

		time.Sleep(
			100 * time.Millisecond,
		)
	}

	return fmt.Errorf(
		"os três nodes não retornaram ao estado inicial",
	)
}

// ============================================================
// MAIN
// ============================================================

func main() {

	// ========================================================
	// ARGUMENTOS
	// ========================================================

	if len(os.Args) < 5 {

		fmt.Println(
			"Uso: go run benchmark_lightweight.go " +
				"[transactions] [goroutines] [lastID] [testes]",
		)

		return
	}

	transactions, err1 :=
		strconv.Atoi(os.Args[1])

	goroutines, err2 :=
		strconv.Atoi(os.Args[2])

	lastID, err3 :=
		strconv.Atoi(os.Args[3])

	testes, err4 :=
		strconv.Atoi(os.Args[4])

	if err1 != nil ||
		err2 != nil ||
		err3 != nil ||
		err4 != nil {

		fmt.Println(
			"Os argumentos devem ser números inteiros",
		)

		return
	}

	if transactions < goroutines {

		fmt.Println(
			"Transactions deve ser >= goroutines",
		)

		return
	}

	if transactions <= 0 ||
		goroutines <= 0 ||
		testes <= 0 {

		fmt.Println(
			"Transactions, goroutines e testes devem ser > 0",
		)

		return
	}

	/*
		IMPORTANTE:

		Como a blockchain será resetada antes
		de cada repetição, os mesmos IDs podem
		ser usados novamente.

		Isso também faz com que todas as
		repetições utilizem exatamente
		a mesma carga experimental.
	*/
	baseLastID :=
		lastID

	// ========================================================
	// CLIENTE HTTP
	// ========================================================

	client :=
		&http.Client{
			Timeout:
				30 * time.Second,
		}

	// ========================================================
	// RESULTADOS DAS REPETIÇÕES
	// ========================================================

	var tpsValues []float64

	var meanLatencyValues []float64

	var executionTimeValues []float64

	// ========================================================
	// REPETIÇÕES EXPERIMENTAIS
	// ========================================================

	for teste := 1;
		teste <= testes;
		teste++ {

		fmt.Printf(
			"\nPreparando teste %d/%d...\n",
			teste,
			testes,
		)

		// ====================================================
		// RESET ANTES DA REPETIÇÃO
		// ====================================================

		/*
			O reset acontece ANTES do cronômetro.

			Portanto, o tempo de reset NÃO entra:
			- no TPS;
			- na latência;
			- no tempo de execução experimental.
		*/
		err :=
			resetBlockchain(client)

		if err != nil {

			fmt.Printf(
				"Erro no reset antes do teste %d: %v\n",
				teste,
				err,
			)

			os.Exit(1)
		}

		// ====================================================
		// VERIFICA OS TRÊS NODES
		// ====================================================

		err =
			verificarReset(client)

		if err != nil {

			fmt.Printf(
				"Erro ao verificar reset antes do teste %d: %v\n",
				teste,
				err,
			)

			os.Exit(1)
		}

		fmt.Println(
			"Blockchain resetada: node1, node2 e node3 com height = 1.",
		)

		/*
			Cooldown após o reset.

			O reset já foi confirmado nos três nodes.
			Este intervalo serve para estabilizar o ambiente
			(Docker, conexões HTTP, sockets e runtime)
			antes da próxima medição.

			O tempo NÃO entra no benchmark.
		*/
		client.CloseIdleConnections()

		time.Sleep(5 * time.Second)

		// ====================================================
		// VARIÁVEIS DA REPETIÇÃO
		// ====================================================

		var wg sync.WaitGroup

		var mu sync.Mutex

		var transactionLatencies []float64

		successfulTransactions :=
			0

		failedTransactions :=
			0

		// ====================================================
		// INÍCIO DO CRONÔMETRO
		// ====================================================

		testStart :=
			time.Now()

		// ====================================================
		// TRANSAÇÕES
		// ====================================================

		for i := 1;
			i <= transactions; {

			for j := 0;
				i <= transactions &&
					j < goroutines;
				j++ {

				wg.Add(1)

				go func(
					i int,
					j int,
				) {

					defer wg.Done()

					// ========================================
					// TRANSAÇÃO
					// ========================================

					tx :=
						Transaction{

							ID:
								fmt.Sprintf(
									"data%d",
									i+baseLastID,
								),

							DeviceID:
								fmt.Sprintf(
									"sensor%d",
									j,
								),

							SensorType:
								"temperature",

							Value:
								"23.5",

							Timestamp:
								"2026-02-27T08:00:00Z",

							OwnerOrg:
								fmt.Sprintf(
									"Org%d",
									(i%2)+1,
								),

							AccessPolicy:
								"Org1,Org2",
						}

					jsonData, err :=
						json.Marshal(tx)

					if err != nil {

						mu.Lock()
						failedTransactions++
						mu.Unlock()

						return
					}

					// ========================================
					// REQUISIÇÃO
					// ========================================

					request, err :=
						http.NewRequest(
							http.MethodPost,
							"http://localhost:8001/transaction",
							bytes.NewReader(jsonData),
						)

					if err != nil {

						mu.Lock()
						failedTransactions++
						mu.Unlock()

						return
					}

					request.Header.Set(
						"Content-Type",
						"application/json",
					)

					// ========================================
					// LATÊNCIA INDIVIDUAL
					// ========================================

					/*
						O cronômetro individual começa
						imediatamente antes do envio.

						A resposta CONFIRMED ocorre
						somente após:

						1. criação do bloco;
						2. validação;
						3. quorum;
						4. commit no líder;
						5. replicação.
					*/

					txStart :=
						time.Now()

					response, err :=
						client.Do(request)

					if err != nil {

						mu.Lock()
						failedTransactions++
						mu.Unlock()

						fmt.Printf(
							"Erro na transação %s: %v\n",
							tx.ID,
							err,
						)

						return
					}

					body, err :=
						io.ReadAll(
							response.Body,
						)

					response.Body.Close()

					if err != nil {

						mu.Lock()
						failedTransactions++
						mu.Unlock()

						return
					}

					// ========================================
					// VERIFICA RESPOSTA
					// ========================================

					if response.StatusCode !=
						http.StatusOK {

						mu.Lock()
						failedTransactions++
						mu.Unlock()

						fmt.Printf(
							"Transação %s rejeitada: %s\n",
							tx.ID,
							string(body),
						)

						return
					}

					var result TransactionResponse

					err =
						json.Unmarshal(
							body,
							&result,
						)

					if err != nil {

						mu.Lock()
						failedTransactions++
						mu.Unlock()

						fmt.Printf(
							"Resposta inválida para %s\n",
							tx.ID,
						)

						return
					}

					if result.Status !=
						"CONFIRMED" {

						mu.Lock()
						failedTransactions++
						mu.Unlock()

						return
					}

					// ========================================
					// FIM DA LATÊNCIA
					// ========================================

					txLatency :=
						time.Since(
							txStart,
						)

					latencyMs :=
						txLatency.Seconds() *
							1000.0

					mu.Lock()

					transactionLatencies =
						append(
							transactionLatencies,
							latencyMs,
						)

					successfulTransactions++

					mu.Unlock()

				}(i, j)

				i++
			}

			/*
				Mesmo modelo utilizado no Fabric:

				envia até G transações concorrentes,
				espera todas terminarem,
				depois envia o próximo lote.
			*/
			wg.Wait()
		}

		// ====================================================
		// FIM DO CRONÔMETRO
		// ====================================================

		elapsed :=
			time.Since(
				testStart,
			)

		// ====================================================
		// VALIDAÇÃO DO TESTE
		// ====================================================

		if failedTransactions > 0 {

			fmt.Println()

			fmt.Println(
				"======================================",
			)

			fmt.Printf(
				"TESTE %d INVÁLIDO\n",
				teste,
			)

			fmt.Printf(
				"Confirmadas: %d\n",
				successfulTransactions,
			)

			fmt.Printf(
				"Falhas: %d\n",
				failedTransactions,
			)

			fmt.Println(
				"A execução foi interrompida.",
			)

			fmt.Println(
				"======================================",
			)

			os.Exit(1)
		}

		if successfulTransactions !=
			transactions {

			fmt.Printf(
				"ERRO: esperadas %d confirmações; obtidas %d.\n",
				transactions,
				successfulTransactions,
			)

			os.Exit(1)
		}

		// ====================================================
		// TPS
		// ====================================================

		TPS :=
			float64(
				successfulTransactions,
			) /
				elapsed.Seconds()

		// ====================================================
		// LATÊNCIA MÉDIA
		// ====================================================

		meanLatency :=
			media(
				transactionLatencies,
			)

		// ====================================================
		// ARMAZENA RESULTADO
		// ====================================================

		tpsValues =
			append(
				tpsValues,
				TPS,
			)

		meanLatencyValues =
			append(
				meanLatencyValues,
				meanLatency,
			)

		executionTimeValues =
			append(
				executionTimeValues,
				elapsed.Seconds(),
			)

		// ====================================================
		// RESULTADO DA REPETIÇÃO
		// ====================================================

		fmt.Printf(
			"Teste %d/%d | TPS: %.3f | T_IoT: %.3f leituras/s | Latência média: %.3f ms | Tempo: %.3f s | Confirmadas: %d\n",
			teste,
			testes,
			TPS,
			TPS,
			meanLatency,
			elapsed.Seconds(),
			successfulTransactions,
		)
	}

	// ========================================================
	// ESTATÍSTICAS FINAIS
	// ========================================================

	meanTPS :=
		media(
			tpsValues,
		)

	stdTPS :=
		desvioPadrao(
			tpsValues,
			meanTPS,
		)

	meanLatency :=
		media(
			meanLatencyValues,
		)

	stdLatency :=
		desvioPadrao(
			meanLatencyValues,
			meanLatency,
		)

	meanExecutionTime :=
		media(
			executionTimeValues,
		)

	stdExecutionTime :=
		desvioPadrao(
			executionTimeValues,
			meanExecutionTime,
		)

	// ========================================================
	// IC 95%
	// ========================================================

	tpsInf,
		tpsSup,
		tpsCI :=
		intervaloConfianca95(
			meanTPS,
			stdTPS,
			len(tpsValues),
		)

	latInf,
		latSup,
		latCI :=
		intervaloConfianca95(
			meanLatency,
			stdLatency,
			len(meanLatencyValues),
		)

	// ========================================================
	// RESULTADOS
	// ========================================================

	fmt.Println()

	fmt.Println(
		"======================================",
	)

	fmt.Println(
		"RESULTADOS FINAIS - LIGHTWEIGHT",
	)

	fmt.Println(
		"======================================",
	)

	fmt.Printf(
		"Repetições válidas: %d\n",
		len(tpsValues),
	)

	fmt.Println()

	// ========================================================
	// TPS
	// ========================================================

	fmt.Println(
		"--- TPS ---",
	)

	fmt.Printf(
		"TPS médio: %.3f transações/s\n",
		meanTPS,
	)

	fmt.Printf(
		"Desvio padrão amostral do TPS: %.3f transações/s\n",
		stdTPS,
	)

	if tpsCI {

		fmt.Printf(
			"IC 95%% do TPS: [%.3f, %.3f] transações/s\n",
			tpsInf,
			tpsSup,
		)

	} else {

		fmt.Println(
			"IC 95% do TPS não calculado: são necessárias 50 repetições.",
		)
	}

	fmt.Println()

	// ========================================================
	// THROUGHPUT IoT
	// ========================================================

	fmt.Println(
		"--- THROUGHPUT IoT ---",
	)

	fmt.Printf(
		"T_IoT médio: %.3f leituras IoT/s\n",
		meanTPS,
	)

	fmt.Println(
		"1 transação Lightweight = 1 leitura IoT",
	)

	fmt.Println()

	// ========================================================
	// LATÊNCIA
	// ========================================================

	fmt.Println(
		"--- LATÊNCIA DE CONFIRMAÇÃO ---",
	)

	fmt.Printf(
		"Latência média de confirmação: %.3f ms\n",
		meanLatency,
	)

	fmt.Printf(
		"Desvio padrão amostral da latência média: %.3f ms\n",
		stdLatency,
	)

	if latCI {

		fmt.Printf(
			"IC 95%% da latência: [%.3f, %.3f] ms\n",
			latInf,
			latSup,
		)

	} else {

		fmt.Println(
			"IC 95% da latência não calculado: são necessárias 50 repetições.",
		)
	}

	fmt.Println()

	// ========================================================
	// TEMPO
	// ========================================================

	fmt.Println(
		"--- TEMPO DE EXECUÇÃO ---",
	)

	fmt.Printf(
		"Tempo médio: %.3f s\n",
		meanExecutionTime,
	)

	fmt.Printf(
		"Desvio padrão amostral do tempo: %.3f s\n",
		stdExecutionTime,
	)

	fmt.Println()

	fmt.Printf(
		"IDs usados em cada repetição: data%d até data%d\n",
		baseLastID+1,
		baseLastID+transactions,
	)

	fmt.Println(
		"======================================",
	)
}