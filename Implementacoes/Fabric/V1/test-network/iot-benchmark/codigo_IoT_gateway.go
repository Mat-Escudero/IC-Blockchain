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

// ============================================================
// FUNÇÕES ESTATÍSTICAS
// ============================================================

// Calcula a média de um conjunto de valores.
func media(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	var sum float64

	for _, v := range values {
		sum += v
	}

	return sum / float64(len(values))
}

// Calcula o desvio padrão amostral.
func desvioPadrao(values []float64, mean float64) float64 {
	if len(values) < 2 {
		return 0
	}

	var sum float64

	for _, v := range values {
		diff := v - mean
		sum += diff * diff
	}

	return math.Sqrt(
		sum / float64(len(values)-1),
	)
}

// Calcula o intervalo de confiança de 95%.
//
// Para 50 repetições:
// graus de liberdade = 49
// t(0,975;49) ≈ 2.0096
//
// O intervalo só é calculado quando existem
// exatamente 50 repetições válidas.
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
// PROGRAMA PRINCIPAL
// ============================================================

func main() {

	// ========================================================
	// LEITURA DOS PARÂMETROS
	// ========================================================

	if len(os.Args) < 6 {
		fmt.Println(
			"Uso: go run codigo_IoT_gateway.go " +
				"[transactions] [goroutines] [lastID] " +
				"[testes] [samples_por_agregacao]",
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

	samplesPerAgg, err5 :=
		strconv.Atoi(os.Args[5])

	if err1 != nil ||
		err2 != nil ||
		err3 != nil ||
		err4 != nil ||
		err5 != nil {

		fmt.Println(
			"Todos os argumentos devem ser números inteiros.",
		)

		return
	}

	if transactions < goroutines {
		fmt.Println(
			"Transactions deve ser >= goroutines.",
		)

		return
	}

	if transactions <= 0 ||
		goroutines <= 0 ||
		testes <= 0 ||
		samplesPerAgg <= 0 {

		fmt.Println(
			"Transactions, goroutines, testes e samples_por_agregacao devem ser > 0.",
		)

		return
	}

	// ========================================================
	// RESULTADOS DAS REPETIÇÕES
	// ========================================================

	/*
		Cada vetor contém UM valor por repetição experimental.

		Por exemplo, com 50 repetições:

		tpsValues -> 50 valores
		iotThroughputValues -> 50 valores
		meanLatencyValues -> 50 valores
		executionTimeValues -> 50 valores
	*/

	var tpsValues []float64

	var iotThroughputValues []float64

	var meanLatencyValues []float64

	var executionTimeValues []float64

	// ========================================================
	// REPETIÇÕES EXPERIMENTAIS
	// ========================================================

	for teste := 1; teste <= testes; teste++ {

		var wg sync.WaitGroup

		/*
			Protege variáveis compartilhadas pelas goroutines.
		*/
		var mu sync.Mutex

		/*
			Armazena a latência individual de cada
			transação blockchain agregada.
		*/
		var transactionLatencies []float64

		successfulTransactions := 0

		failedTransactions := 0

		// ====================================================
		// INÍCIO DA REPETIÇÃO
		// ====================================================

		testStart := time.Now()

		/*
			As transações são executadas em lotes.

			Exemplo:

			goroutines = 5

			transações 1-5
			↓
			executadas simultaneamente
			↓
			wg.Wait()
			↓
			transações 6-10
			↓
			...
		*/

		for i := 1; i <= transactions; {

			for j := 0;
				i <= transactions &&
					j < goroutines;
				j++ {

				wg.Add(1)

				go func(i int, j int) {

					defer wg.Done()

					// ========================================
					// SIMULAÇÃO DAS LEITURAS IoT
					// ========================================

					/*
						Cada transação blockchain representa
						samplesPerAgg leituras IoT.

						Nos experimentos deste trabalho:

						samplesPerAgg = 10
					*/

					values :=
						make(
							[]float64,
							samplesPerAgg,
						)

					var sum float64

					minValue :=
						9999.0

					maxValue :=
						-9999.0

					for k := 0;
						k < samplesPerAgg;
						k++ {

						/*
							Simula temperatura
							entre 20 e 30 graus.
						*/
						v :=
							20 +
								rand.Float64()*10

						values[k] = v

						sum += v

						if v < minValue {
							minValue = v
						}

						if v > maxValue {
							maxValue = v
						}
					}

					// ========================================
					// PRÉ-PROCESSAMENTO / AGREGAÇÃO
					// ========================================

					avg :=
						sum /
							float64(
								samplesPerAgg,
							)

					// ========================================
					// CAMPOS DA TRANSAÇÃO AGREGADA
					// ========================================

					ID :=
						fmt.Sprintf(
							"data%d",
							i+lastID,
						)

					GatewayID :=
						fmt.Sprintf(
							"gateway%d",
							j,
						)

					SensorType :=
						"temperature"

					/*
						Os timestamps simulam o intervalo
						representado pelas leituras.

						Não existe time.Sleep().
						Portanto, essas leituras são
						geradas imediatamente durante
						o benchmark.
					*/
					StartTime :=
						time.Now().
							Add(
								-time.Duration(
									samplesPerAgg,
								) *
									time.Second,
							).
							Format(
								time.RFC3339,
							)

					EndTime :=
						time.Now().
							Format(
								time.RFC3339,
							)

					OwnerOrg :=
						fmt.Sprintf(
							"Org%d",
							(i%2)+1,
						)

					AccessPolicy :=
						"Org1,Org2"

					// ========================================
					// PAYLOAD AGREGADO
					// ========================================

					payload :=
						fmt.Sprintf(
							`{"function":"CreateAsset","Args":["%s","%s","%s","%s","%s","%.2f","%.2f","%.2f","%d","%s","%s"]}`,
							ID,
							GatewayID,
							SensorType,
							StartTime,
							EndTime,
							avg,
							minValue,
							maxValue,
							samplesPerAgg,
							OwnerOrg,
							AccessPolicy,
						)

					// ========================================
					// COMANDO HYPERLEDGER FABRIC
					// ========================================

					cmd :=
						exec.Command(
							"peer",
							"chaincode",
							"invoke",

							"-o",
							"localhost:7050",

							"--ordererTLSHostnameOverride",
							"orderer.example.com",

							"--tls",

							"--cafile",
							os.Getenv("PWD")+
								"/organizations/"+
								"ordererOrganizations/"+
								"example.com/"+
								"orderers/"+
								"orderer.example.com/"+
								"msp/"+
								"tlscacerts/"+
								"tlsca.example.com-cert.pem",

							"-C",
							"mychannel",

							"-n",
							"basic",

							// Peer da Organização 1
							"--peerAddresses",
							"localhost:7051",

							"--tlsRootCertFiles",
							os.Getenv("PWD")+
								"/organizations/"+
								"peerOrganizations/"+
								"org1.example.com/"+
								"peers/"+
								"peer0.org1.example.com/"+
								"tls/ca.crt",

							// Peer da Organização 2
							"--peerAddresses",
							"localhost:9051",

							"--tlsRootCertFiles",
							os.Getenv("PWD")+
								"/organizations/"+
								"peerOrganizations/"+
								"org2.example.com/"+
								"peers/"+
								"peer0.org2.example.com/"+
								"tls/ca.crt",

							/*
								Aguarda o evento de commit.

								Assim, a latência termina
								somente após a confirmação
								da transação.
							*/
							"--waitForEvent",

							/*
								Tempo máximo permitido
								para aguardar o commit.
							*/
							"--waitForEventTimeout",
							"60s",

							"-c",
							payload,
						)

					// ========================================
					// LATÊNCIA INDIVIDUAL DE CONFIRMAÇÃO
					// ========================================

					/*
						O cronômetro começa imediatamente
						antes da execução da transação.
					*/
					txStart :=
						time.Now()

					/*
						CombinedOutput permite obter a
						mensagem retornada pelo Fabric
						caso ocorra algum erro.
					*/
					output, err :=
						cmd.CombinedOutput()

					/*
						Como --waitForEvent está ativo,
						o cronômetro termina após o
						peer retornar o evento de commit.
					*/
					txLatency :=
						time.Since(
							txStart,
						)

					// ========================================
					// TRATAMENTO DE ERROS
					// ========================================

					if err != nil {

						mu.Lock()

						failedTransactions++

						mu.Unlock()

						fmt.Printf(
							"\nErro na transação %s:\n%s\nErro: %v\n",
							ID,
							string(output),
							err,
						)

						return
					}

					// ========================================
					// LATÊNCIA EM MILISSEGUNDOS
					// ========================================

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
				Espera todas as transações do lote
				atual serem confirmadas antes de
				iniciar o próximo lote.
			*/
			wg.Wait()
		}

		// ====================================================
		// FIM DA REPETIÇÃO
		// ====================================================

		elapsed :=
			time.Since(
				testStart,
			)

		// ====================================================
		// VERIFICAÇÃO DE FALHAS
		// ====================================================

		/*
			Uma repetição com qualquer falha é
			considerada inválida.

			Nesse caso, o programa é interrompido
			e a repetição NÃO entra nos resultados.
		*/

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
				"Transações confirmadas: %d\n",
				successfulTransactions,
			)

			fmt.Printf(
				"Transações com falha: %d\n",
				failedTransactions,
			)

			fmt.Println(
				"A execução será interrompida.",
			)

			fmt.Println(
				"Resete a blockchain antes de repetir o experimento.",
			)

			fmt.Println(
				"======================================",
			)

			os.Exit(1)
		}

		/*
			Garante que todas as transações
			solicitadas foram confirmadas.
		*/
		if successfulTransactions !=
			transactions {

			fmt.Printf(
				"ERRO: eram esperadas %d transações confirmadas, mas foram obtidas %d.\n",
				transactions,
				successfulTransactions,
			)

			os.Exit(1)
		}

		// ====================================================
		// TPS REAL DA BLOCKCHAIN
		// ====================================================

		/*
			TPS blockchain:

				transações blockchain confirmadas
			------------------------------------------
			            tempo total
		*/

		TPS :=
			float64(
				successfulTransactions,
			) /
				elapsed.Seconds()

		// ====================================================
		// THROUGHPUT EFETIVO DE LEITURAS IoT
		// ====================================================

		/*
			Cada transação blockchain representa
			samplesPerAgg leituras IoT.

			Portanto:

			T_IoT =
				TPS × samplesPerAgg

			Exemplo:

			TPS = 70
			samplesPerAgg = 10

			T_IoT = 700 leituras IoT/s

			IMPORTANTE:

			Isso NÃO significa que o Fabric possui
			700 TPS.

			O TPS continua sendo 70 transações/s.

			700 é a quantidade de leituras IoT
			representadas por segundo.
		*/

		iotThroughput :=
			TPS *
				float64(
					samplesPerAgg,
				)

		// ====================================================
		// LATÊNCIA MÉDIA DA REPETIÇÃO
		// ====================================================

		/*
			Calcula a média das latências
			individuais das transações blockchain
			agregadas desta repetição.

			                1
			L_C = ---------------------- Σ L_C,i
			      número de transações
		*/

		meanLatency :=
			media(
				transactionLatencies,
			)

		// ====================================================
		// ARMAZENAMENTO DOS RESULTADOS
		// ====================================================

		tpsValues =
			append(
				tpsValues,
				TPS,
			)

		iotThroughputValues =
			append(
				iotThroughputValues,
				iotThroughput,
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

		totalIoTReadings :=
			successfulTransactions *
				samplesPerAgg

		fmt.Printf(
			"Teste %d/%d | TPS Blockchain: %.3f | T_IoT: %.3f leituras/s | Latência média: %.3f ms | Tempo: %.3f s | Transações: %d | Leituras IoT: %d\n",
			teste,
			testes,
			TPS,
			iotThroughput,
			meanLatency,
			elapsed.Seconds(),
			successfulTransactions,
			totalIoTReadings,
		)

		/*
			Os IDs da próxima repetição começam
			após aqueles utilizados na repetição atual.
		*/
		lastID +=
			transactions
	}

	// ========================================================
	// ESTATÍSTICAS FINAIS
	// ========================================================

	// ========================================================
	// TPS BLOCKCHAIN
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

	// ========================================================
	// THROUGHPUT IoT
	// ========================================================

	meanIoTThroughput :=
		media(
			iotThroughputValues,
		)

	stdIoTThroughput :=
		desvioPadrao(
			iotThroughputValues,
			meanIoTThroughput,
		)

	// ========================================================
	// LATÊNCIA
	// ========================================================

	/*
		Cada elemento corresponde à latência
		média de UMA repetição experimental.

		Com seu protocolo:

		n = 50
	*/

	meanLatency :=
		media(
			meanLatencyValues,
		)

	stdLatency :=
		desvioPadrao(
			meanLatencyValues,
			meanLatency,
		)

	// ========================================================
	// TEMPO TOTAL
	// ========================================================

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
	// INTERVALOS DE CONFIANÇA DE 95%
	// ========================================================

	tpsInf,
		tpsSup,
		tpsCIAvailable :=
		intervaloConfianca95(
			meanTPS,
			stdTPS,
			len(tpsValues),
		)

	iotInf,
		iotSup,
		iotCIAvailable :=
		intervaloConfianca95(
			meanIoTThroughput,
			stdIoTThroughput,
			len(iotThroughputValues),
		)

	latInf,
		latSup,
		latCIAvailable :=
		intervaloConfianca95(
			meanLatency,
			stdLatency,
			len(meanLatencyValues),
		)

	// ========================================================
	// RESULTADOS FINAIS
	// ========================================================

	fmt.Println()

	fmt.Println(
		"======================================",
	)

	fmt.Println(
		"RESULTADOS FINAIS - GATEWAY AGREGADO",
	)

	fmt.Println(
		"======================================",
	)

	fmt.Printf(
		"Número de repetições válidas: %d\n",
		len(tpsValues),
	)

	fmt.Printf(
		"Leituras IoT por transação blockchain: %d\n",
		samplesPerAgg,
	)

	fmt.Println()

	// ========================================================
	// TPS
	// ========================================================

	fmt.Println(
		"--- TPS BLOCKCHAIN ---",
	)

	fmt.Printf(
		"TPS médio: %.3f transações/s\n",
		meanTPS,
	)

	fmt.Printf(
		"Desvio padrão amostral do TPS: %.3f transações/s\n",
		stdTPS,
	)

	if tpsCIAvailable {

		fmt.Printf(
			"IC 95%% do TPS: [%.3f, %.3f] transações/s\n",
			tpsInf,
			tpsSup,
		)

	} else {

		fmt.Println(
			"IC 95% do TPS não calculado: o protocolo utiliza 50 repetições.",
		)
	}

	fmt.Println()

	// ========================================================
	// T_IoT
	// ========================================================

	fmt.Println(
		"--- THROUGHPUT EFETIVO IoT ---",
	)

	fmt.Printf(
		"T_IoT médio: %.3f leituras IoT/s\n",
		meanIoTThroughput,
	)

	fmt.Printf(
		"Desvio padrão amostral do T_IoT: %.3f leituras IoT/s\n",
		stdIoTThroughput,
	)

	if iotCIAvailable {

		fmt.Printf(
			"IC 95%% do T_IoT: [%.3f, %.3f] leituras IoT/s\n",
			iotInf,
			iotSup,
		)

	} else {

		fmt.Println(
			"IC 95% do T_IoT não calculado: o protocolo utiliza 50 repetições.",
		)
	}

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

	if latCIAvailable {

		fmt.Printf(
			"IC 95%% da latência: [%.3f, %.3f] ms\n",
			latInf,
			latSup,
		)

	} else {

		fmt.Println(
			"IC 95% da latência não calculado: o protocolo utiliza 50 repetições.",
		)
	}

	fmt.Println()

	// ========================================================
	// TEMPO TOTAL
	// ========================================================

	fmt.Println(
		"--- TEMPO DE EXECUÇÃO ---",
	)

	fmt.Printf(
		"Tempo médio de execução: %.3f s\n",
		meanExecutionTime,
	)

	fmt.Printf(
		"Desvio padrão amostral do tempo de execução: %.3f s\n",
		stdExecutionTime,
	)

	fmt.Println()

	fmt.Println(
		"Last ID:",
		lastID,
	)

	fmt.Println(
		"======================================",
	)
}