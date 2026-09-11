package main

import (
	"math"
	"bytes"
	"encoding/json"
	"fmt"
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

func main() {

	var wg sync.WaitGroup
	var meanTps float64 = 0
	var meanTime time.Duration

	var tpsValues []float64
	var timeValues []float64 // tempo em segundos

	if len(os.Args) < 5 {
		fmt.Println("Uso: go run benchmark_lightweight.go [transactions] [goroutines] [lastID] [testes]")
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
	} else if transactions <= 0 || goroutines <= 0 {
		fmt.Println("Transactions e goroutines devem ser > 0")
		return
	}

	for teste := 1; teste <= testes; teste++ {

		start := time.Now()

		//var totalLatency int64
		//var mu sync.Mutex

		for i := 1; i <= transactions; {

			for j := 0; i <= transactions && j < goroutines; j++ {

				wg.Add(1)

				go func(i int, j int) {
					defer wg.Done()

					tx := Transaction{
						ID:           fmt.Sprintf("data%d", i+lastID),
						DeviceID:     fmt.Sprintf("sensor%d", j),
						SensorType:   "temperature",
						Value:        "23.5",
						Timestamp:    "2026-02-27T08:00:00Z",
						OwnerOrg:     fmt.Sprintf("Org%d", (i%2)+1),
						AccessPolicy: "Org1,Org2",
					}

					jsonData, _ := json.Marshal(tx)

					resp, err := http.Post(
						"http://localhost:8001/transaction",
						"application/json",
						bytes.NewBuffer(jsonData),
					)

					if err != nil {
						fmt.Println("Erro:", err)
						return
					}

					var result map[string]interface{}
					json.NewDecoder(resp.Body).Decode(&result)
					resp.Body.Close()
					if err != nil {
						fmt.Println("Erro ao decodificar resposta:", err)
						return
					}
					/*
					if latency, ok := result["latency"].(float64); ok {
						mu.Lock()
						totalLatency += int64(latency)
						mu.Unlock()
					}
					*/
				}(i, j)

				i++
			}

			wg.Wait()
		}

		elapsed := time.Since(start)
		TPS := float64(transactions)/elapsed.Seconds()
		tpsValues = append(tpsValues, TPS)
		timeValues = append(timeValues, elapsed.Seconds())

		/*
		fmt.Println("Teste:", teste)
		fmt.Println("Total de transacoes:", transactions)
		fmt.Println("Tempo total:", elapsed)
		fmt.Println("TPS:", TPS)

		avgLatency := float64(totalLatency) / float64(transactions)
		fmt.Println("Latencia media (ms):", avgLatency)
		fmt.Println("----------------")
		*/

		meanTps += TPS
		meanTime += elapsed
		lastID += transactions
	}

	meanTps = meanTps / float64(testes)
	meanTime = meanTime / time.Duration(testes)

	// Variância e desvio padrão do TPS
	var varianceTPS float64
	for _, tps := range tpsValues {
		diff := tps - meanTps
		varianceTPS += diff * diff
	}
	varianceTPS /= float64(len(tpsValues))
	stdTPS := math.Sqrt(varianceTPS)

	// Média do tempo em segundos
	meanTimeSeconds := meanTime.Seconds()

	// Variância e desvio padrão do tempo
	var varianceTime float64
	for _, t := range timeValues {
		diff := t - meanTimeSeconds
		varianceTime += diff * diff
	}
	varianceTime /= float64(len(timeValues))
	stdTime := math.Sqrt(varianceTime)

	fmt.Println("last ID:", lastID)

	fmt.Println("TPS medio:", meanTps)
	fmt.Println("Variancia TPS:", varianceTPS)
	fmt.Println("Desvio padrao TPS:", stdTPS)

	fmt.Println()

	fmt.Println("Tempo medio:", meanTime)
	fmt.Println("Variancia Tempo (s²):", varianceTime)
	fmt.Println("Desvio padrao Tempo (s):", stdTime)

	fmt.Println("----------------")
}