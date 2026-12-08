package main

import (
	"bytes"
	"encoding/csv"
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

type RepetitionResult struct {
	Repetition     int
	Transactions   int
	Goroutines     int
	Confirmed      int
	Failed         int
	TPS            float64
	MeanLatencyMs  float64
	ElapsedSeconds float64
}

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

func desvioPadrao(values []float64, mean float64) float64 {
	if len(values) < 2 {
		return 0
	}

	var sum float64
	for _, value := range values {
		diff := value - mean
		sum += diff * diff
	}

	return math.Sqrt(sum / float64(len(values)-1))
}

func intervaloConfianca95(
	mean float64,
	std float64,
	n int,
) (float64, float64, bool) {
	if n != 50 {
		return 0, 0, false
	}

	const tCritical = 2.0096
	margin := tCritical * std / math.Sqrt(float64(n))

	return mean - margin, mean + margin, true
}

func saveCSV(
	path string,
	results []RepetitionResult,
) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{
		"repetition",
		"transactions",
		"goroutines",
		"confirmed",
		"failed",
		"tps",
		"mean_latency_ms",
		"elapsed_seconds",
	}); err != nil {
		return err
	}

	for _, result := range results {
		if err := writer.Write([]string{
			strconv.Itoa(result.Repetition),
			strconv.Itoa(result.Transactions),
			strconv.Itoa(result.Goroutines),
			strconv.Itoa(result.Confirmed),
			strconv.Itoa(result.Failed),
			fmt.Sprintf("%.9f", result.TPS),
			fmt.Sprintf("%.9f", result.MeanLatencyMs),
			fmt.Sprintf("%.9f", result.ElapsedSeconds),
		}); err != nil {
			return err
		}
	}

	writer.Flush()
	return writer.Error()
}

func main() {
	if len(os.Args) < 5 {
		fmt.Println(
			"Uso: go run benchmark_lightweight.go " +
				"[transactions] [goroutines] [lastID] [testes] [csv_opcional]",
		)
		return
	}

	transactions, err1 := strconv.Atoi(os.Args[1])
	goroutines, err2 := strconv.Atoi(os.Args[2])
	lastID, err3 := strconv.Atoi(os.Args[3])
	testes, err4 := strconv.Atoi(os.Args[4])

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		fmt.Println("Os argumentos devem ser números inteiros")
		return
	}

	if transactions < goroutines {
		fmt.Println("Transactions deve ser >= goroutines")
		return
	}

	if transactions <= 0 || goroutines <= 0 || testes <= 0 {
		fmt.Println("Transactions, goroutines e testes devem ser > 0")
		return
	}

	outputCSV := fmt.Sprintf(
		"lightweight_tx%d_g%d_%s.csv",
		transactions,
		goroutines,
		time.Now().Format("20060102_150405"),
	)

	if len(os.Args) >= 6 {
		outputCSV = os.Args[5]
	}

	baseLastID := lastID

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	var tpsValues []float64
	var meanLatencyValues []float64
	var executionTimeValues []float64
	var repetitionResults []RepetitionResult

	for teste := 1; teste <= testes; teste++ {
		fmt.Printf(
			"\nPreparando teste %d/%d...\n",
			teste,
			testes,
		)

		// A blockchain NÃO é resetada entre repetições.
		// Cada repetição continua a partir do ledger persistido
		// pela repetição anterior.

		var wg sync.WaitGroup
		var mu sync.Mutex

		var transactionLatencies []float64
		successfulTransactions := 0
		failedTransactions := 0

		testStart := time.Now()

		// Como o ledger não é resetado, cada repetição precisa usar
		// IDs inéditos para evitar conflito com transações anteriores.
		repetitionLastID := baseLastID + (teste-1)*transactions

		for i := 1; i <= transactions; {
			for j := 0; i <= transactions && j < goroutines; j++ {
				wg.Add(1)

				go func(i int, j int) {
					defer wg.Done()

					txData := Transaction{
						ID:           fmt.Sprintf("data%d", i+repetitionLastID),
						DeviceID:     fmt.Sprintf("sensor%d", j),
						SensorType:   "temperature",
						Value:        "23.5",
						Timestamp:    "2026-02-27T08:00:00Z",
						OwnerOrg:     fmt.Sprintf("Org%d", (i%2)+1),
						AccessPolicy: "Org1,Org2",
					}

					jsonData, err := json.Marshal(txData)
					if err != nil {
						mu.Lock()
						failedTransactions++
						mu.Unlock()
						return
					}

					request, err := http.NewRequest(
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

					txStart := time.Now()

					response, err := client.Do(request)
					if err != nil {
						mu.Lock()
						failedTransactions++
						mu.Unlock()

						fmt.Printf(
							"Erro na transação %s: %v\n",
							txData.ID,
							err,
						)
						return
					}

					body, err := io.ReadAll(response.Body)
					response.Body.Close()

					if err != nil {
						mu.Lock()
						failedTransactions++
						mu.Unlock()
						return
					}

					if response.StatusCode != http.StatusOK {
						mu.Lock()
						failedTransactions++
						mu.Unlock()

						fmt.Printf(
							"Transação %s rejeitada: %s\n",
							txData.ID,
							string(body),
						)
						return
					}

					var result TransactionResponse

					if err := json.Unmarshal(body, &result); err != nil {
						mu.Lock()
						failedTransactions++
						mu.Unlock()

						fmt.Printf(
							"Resposta inválida para %s\n",
							txData.ID,
						)
						return
					}

					// O benchmark só considera sucesso quando o servidor
					// afirma CONFIRMED e informa quorum de validação e
					// persistência >= 2/3.
					if result.Status != "CONFIRMED" ||
						result.ValidationVotes < 2 ||
						result.Confirmations < 2 {

						mu.Lock()
						failedTransactions++
						mu.Unlock()
						return
					}

					txLatency := time.Since(txStart)
					latencyMs := txLatency.Seconds() * 1000.0

					mu.Lock()
					transactionLatencies = append(
						transactionLatencies,
						latencyMs,
					)
					successfulTransactions++
					mu.Unlock()

				}(i, j)

				i++
			}

			wg.Wait()
		}

		elapsed := time.Since(testStart)

		if failedTransactions > 0 {
			fmt.Println()
			fmt.Println("======================================")
			fmt.Printf("TESTE %d INVÁLIDO\n", teste)
			fmt.Printf("Confirmadas: %d\n", successfulTransactions)
			fmt.Printf("Falhas: %d\n", failedTransactions)
			fmt.Println("A execução foi interrompida.")
			fmt.Println("======================================")
			os.Exit(1)
		}

		if successfulTransactions != transactions {
			fmt.Printf(
				"ERRO: esperadas %d confirmações; obtidas %d.\n",
				transactions,
				successfulTransactions,
			)
			os.Exit(1)
		}

		TPS := float64(successfulTransactions) / elapsed.Seconds()
		meanLatency := media(transactionLatencies)

		tpsValues = append(tpsValues, TPS)
		meanLatencyValues = append(meanLatencyValues, meanLatency)
		executionTimeValues = append(
			executionTimeValues,
			elapsed.Seconds(),
		)

		repetitionResults = append(
			repetitionResults,
			RepetitionResult{
				Repetition:     teste,
				Transactions:   transactions,
				Goroutines:     goroutines,
				Confirmed:      successfulTransactions,
				Failed:         failedTransactions,
				TPS:            TPS,
				MeanLatencyMs:  meanLatency,
				ElapsedSeconds: elapsed.Seconds(),
			},
		)

		// Salva as repetições já concluídas fora da janela medida.
		// Assim, uma interrupção posterior não perde os resultados anteriores.
		if err := saveCSV(outputCSV, repetitionResults); err != nil {
			fmt.Printf("Erro ao salvar CSV: %v\n", err)
			os.Exit(1)
		}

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

	meanTPS := media(tpsValues)
	stdTPS := desvioPadrao(tpsValues, meanTPS)

	meanLatency := media(meanLatencyValues)
	stdLatency := desvioPadrao(
		meanLatencyValues,
		meanLatency,
	)

	meanExecutionTime := media(executionTimeValues)
	stdExecutionTime := desvioPadrao(
		executionTimeValues,
		meanExecutionTime,
	)

	tpsInf, tpsSup, tpsCI := intervaloConfianca95(
		meanTPS,
		stdTPS,
		len(tpsValues),
	)

	latInf, latSup, latCI := intervaloConfianca95(
		meanLatency,
		stdLatency,
		len(meanLatencyValues),
	)

	fmt.Println()
	fmt.Println("======================================")
	fmt.Println("RESULTADOS FINAIS - LIGHTWEIGHT")
	fmt.Println("======================================")
	fmt.Printf("Repetições válidas: %d\n", len(tpsValues))
	fmt.Printf("CSV: %s\n", outputCSV)
	fmt.Println()

	fmt.Println("--- TPS ---")
	fmt.Printf("TPS médio: %.3f transações/s\n", meanTPS)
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
	fmt.Println("--- THROUGHPUT IoT ---")
	fmt.Printf("T_IoT médio: %.3f leituras IoT/s\n", meanTPS)
	fmt.Println("1 transação Lightweight = 1 leitura IoT")

	fmt.Println()
	fmt.Println("--- LATÊNCIA DE CONFIRMAÇÃO ---")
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
	fmt.Println("--- TEMPO DE EXECUÇÃO ---")
	fmt.Printf("Tempo médio: %.3f s\n", meanExecutionTime)
	fmt.Printf(
		"Desvio padrão amostral do tempo: %.3f s\n",
		stdExecutionTime,
	)

	fmt.Println()
	fmt.Printf(
		"IDs usados no experimento completo: data%d até data%d\n",
		baseLastID+1,
		baseLastID+(transactions*testes),
	)
	fmt.Println("======================================")
}
