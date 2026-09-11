package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

func main() {

	var wg sync.WaitGroup
	var meanTps float64 = 0
	var meanTime time.Duration

	var tpsValues []float64
	var timeValues []float64 // tempo em segundos

	if len(os.Args) < 6 {
		fmt.Println("Uso: go run gateway_agregado.go [transactions] [goroutines] [lastID] [testes] [samples_por_agregacao]")
		return
	}

	transactions, _ := strconv.Atoi(os.Args[1])
	goroutines, _ := strconv.Atoi(os.Args[2])
	lastID, _ := strconv.Atoi(os.Args[3])
	testes, _ := strconv.Atoi(os.Args[4])
	samplesPerAgg, _ := strconv.Atoi(os.Args[5])

	if transactions < goroutines {
		fmt.Println("transactions >= goroutines")
		return
	}

	for teste := 1; teste <= testes; teste++ {

		start := time.Now()

		for i := 1; i <= transactions; {

			for j := 0; i <= transactions && j < goroutines; j++ {

				wg.Add(1)

				go func(i int, j int) {
					defer wg.Done()

					// SIMULA LEITURAS DE SENSOR (ALTA FREQUENCIA)
					values := make([]float64, samplesPerAgg)

					var sum float64
					min := 9999.0
					max := -9999.0

					for k := 0; k < samplesPerAgg; k++ {
						v := 20 + rand.Float64()*10 // valores 20-30
						values[k] = v

						sum += v
						if v < min {
							min = v
						}
						if v > max {
							max = v
						}
					}

					avg := sum / float64(samplesPerAgg)

					// CAMPOS AGREGADOS
					ID := fmt.Sprintf("data%d", i+lastID)
					GatewayID := fmt.Sprintf("gateway%d", j)
					SensorType := "temperature"
					StartTime := time.Now().Add(-time.Duration(samplesPerAgg) * time.Second).Format(time.RFC3339)
					EndTime := time.Now().Format(time.RFC3339)

					OwnerOrg := fmt.Sprintf("Org%d", (i%2)+1)
					AccessPolicy := "Org1,Org2"

					// PAYLOAD AGREGADO
					payload := fmt.Sprintf(
						`{"function":"CreateAsset","Args":["%s","%s","%s","%s","%s","%.2f","%.2f","%.2f","%d","%s","%s"]}`,
						ID,
						GatewayID,
						SensorType,
						StartTime,
						EndTime,
						avg,
						min,
						max,
						samplesPerAgg,
						OwnerOrg,
						AccessPolicy,
					)

					cmd := exec.Command("peer", "chaincode", "invoke",
						"-o", "localhost:7050",
						"--ordererTLSHostnameOverride", "orderer.example.com",
						"--tls",
						"--cafile", os.Getenv("PWD")+"/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem",
						"-C", "mychannel",
						"-n", "basic",
						"--peerAddresses", "localhost:7051",
						"--tlsRootCertFiles", os.Getenv("PWD")+"/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt",
						"--peerAddresses", "localhost:9051",
						"--tlsRootCertFiles", os.Getenv("PWD")+"/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt",
						"-c", payload,
					)

					err := cmd.Run()
					if err != nil {
						fmt.Println("Erro:", err)
					}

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
		fmt.Println("Total transações (AGREGADAS):", transactions)
		fmt.Println("Samples por transação:", samplesPerAgg)
		fmt.Println("Tempo total:", elapsed)
		fmt.Println("TPS (real blockchain):", TPS)
		fmt.Println("TPS efetivo (sensores):", TPS*float64(samplesPerAgg))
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