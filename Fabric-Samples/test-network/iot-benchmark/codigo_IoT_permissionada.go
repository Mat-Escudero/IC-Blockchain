package main

import (
	"fmt"
	"math"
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

	if len(os.Args) < 5 {
		fmt.Println("Use: go run codigo_IoT_permissionada.go [transactions] [goroutines] [last ID] [quantidade testes]")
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
		for i := 1; i <= transactions; {
	
			for j := 0; i <= transactions && j < goroutines; j++ {
				wg.Add(1)
		
				go func(i int, j int) {
					defer wg.Done()
					ID := fmt.Sprintf("data%d", i + lastID)
					DeviceID := fmt.Sprintf("sensor%d", j)
					SensorType := fmt.Sprintf("temperature")
					Value := fmt.Sprintf("23.5")
					Timestamp := fmt.Sprintf("2026-02-27T08:00:00Z")
					OwnerOrg := fmt.Sprintf("org%d", (i % 2) + 1)
					AccessPolicy := fmt.Sprintf("Org1,Org2")
		
					payload := fmt.Sprintf(`{"function":"CreateAsset","Args":["%s","%s","%s","%s","%s","%s","%s"]}`, ID, AccessPolicy, DeviceID, OwnerOrg, SensorType, Timestamp, Value)
		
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
		fmt.Println("Total de transacoes:", transactions)
		fmt.Println("Tempo total:", elapsed)
		fmt.Println("TPS:", TPS)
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