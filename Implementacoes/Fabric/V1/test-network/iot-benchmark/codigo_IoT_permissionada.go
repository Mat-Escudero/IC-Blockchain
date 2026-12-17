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

	return math.Sqrt(sum / float64(len(values)-1))
}

// Calcula o intervalo de confiança de 95%.
//
// O valor crítico t = 2.0096 corresponde a 49 graus
// de liberdade, ou seja, 50 repetições experimentais.
//
// Para evitar apresentar um IC estatisticamente incorreto,
// a função só calcula o intervalo quando existem exatamente
// 50 repetições.
func intervaloConfianca95(
	mean float64,
	std float64,
	n int,
) (float64, float64, bool) {

	if n != 50 {
		return 0, 0, false
	}

	const tCritical = 2.0096

	margin := tCritical *
		std /
		math.Sqrt(float64(n))

	return mean - margin, mean + margin, true
}

func main() {

	// ============================================================
	// LEITURA DOS PARÂMETROS
	// ============================================================

	if len(os.Args) < 5 {
		fmt.Println(
			"Use: go run codigo_IoT_permissionada.go " +
				"[transactions] [goroutines] [last ID] [quantidade testes]",
		)
		return
	}

	transactions, err1 := strconv.Atoi(os.Args[1])
	goroutines, err2 := strconv.Atoi(os.Args[2])
	lastID, err3 := strconv.Atoi(os.Args[3])
	testes, err4 := strconv.Atoi(os.Args[4])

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

	// ============================================================
	// VETORES COM UM RESULTADO POR REPETIÇÃO EXPERIMENTAL
	// ============================================================

	var tpsValues []float64

	// Cada posição contém a latência média
	// das transações de uma repetição.
	var meanLatencyValues []float64

	// Tempo total de cada repetição.
	var executionTimeValues []float64

	// ============================================================
	// REPETIÇÕES EXPERIMENTAIS
	// ============================================================

	for teste := 1; teste <= testes; teste++ {

		var wg sync.WaitGroup

		/*
			Mutex utilizado porque várias goroutines
			podem tentar alterar simultaneamente:

			- transactionLatencies
			- successfulTransactions
			- failedTransactions
		*/
		var mu sync.Mutex

		// Armazena a latência individual
		// de cada transação confirmada.
		var transactionLatencies []float64

		successfulTransactions := 0
		failedTransactions := 0

		// ========================================================
		// INÍCIO DA MEDIÇÃO DO TEMPO TOTAL
		// ========================================================

		testStart := time.Now()

		/*
			As transações são executadas em lotes.

			Exemplo:

			goroutines = 5

			Transações 1-5   -> simultaneamente
			aguarda todas
			Transações 6-10  -> simultaneamente
			aguarda todas
			...
		*/

		for i := 1; i <= transactions; {

			for j := 0;
				i <= transactions && j < goroutines;
				j++ {

				wg.Add(1)

				go func(i int, j int) {

					defer wg.Done()

					// ============================================
					// CRIAÇÃO DOS DADOS DA TRANSAÇÃO
					// ============================================

					ID := fmt.Sprintf(
						"data%d",
						i+lastID,
					)

					DeviceID := fmt.Sprintf(
						"sensor%d",
						j,
					)

					SensorType := "temperature"

					Value := "23.5"

					Timestamp :=
						"2026-02-27T08:00:00Z"

					OwnerOrg := fmt.Sprintf(
						"org%d",
						(i%2)+1,
					)

					AccessPolicy :=
						"Org1,Org2"

					payload := fmt.Sprintf(
						`{"function":"CreateAsset","Args":["%s","%s","%s","%s","%s","%s","%s"]}`,
						ID,
						AccessPolicy,
						DeviceID,
						OwnerOrg,
						SensorType,
						Timestamp,
						Value,
					)

					// ============================================
					// COMANDO HYPERLEDGER FABRIC
					// ============================================

					cmd := exec.Command(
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
							"/organizations/ordererOrganizations/"+
							"example.com/orderers/"+
							"orderer.example.com/msp/"+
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
							"/organizations/peerOrganizations/"+
							"org1.example.com/peers/"+
							"peer0.org1.example.com/"+
							"tls/ca.crt",

						// Peer da Organização 2
						"--peerAddresses",
						"localhost:9051",

						"--tlsRootCertFiles",
						os.Getenv("PWD")+
							"/organizations/peerOrganizations/"+
							"org2.example.com/peers/"+
							"peer0.org2.example.com/"+
							"tls/ca.crt",

						/*
							Faz o comando aguardar
							a confirmação do commit.
						*/
						"--waitForEvent",

						/*
							Timeout máximo para aguardar
							o evento de commit.
						*/
						"--waitForEventTimeout",
						"60s",

						"-c",
						payload,
					)

					// ============================================
					// LATÊNCIA INDIVIDUAL DE CONFIRMAÇÃO
					// ============================================

					/*
						O cronômetro começa imediatamente
						antes da execução da transação.
					*/
					txStart := time.Now()

					/*
						CombinedOutput é utilizado para que,
						em caso de erro, a mensagem do Fabric
						possa ser mostrada.
					*/
					output, err := cmd.CombinedOutput()

					/*
						Como --waitForEvent está habilitado,
						o comando só retorna normalmente
						após receber o evento de commit.
					*/
					txLatency := time.Since(txStart)

					// ============================================
					// TRATAMENTO DE ERROS
					// ============================================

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

					// ============================================
					// REGISTRO DA LATÊNCIA
					// ============================================

					/*
						Converte para milissegundos.

						Seconds() retorna segundos com
						precisão de ponto flutuante.

						Multiplicando por 1000 temos ms.
					*/
					latencyMs :=
						txLatency.Seconds() * 1000.0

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
				Espera todas as transações do
				lote atual serem confirmadas antes
				de iniciar o próximo lote.
			*/
			wg.Wait()
		}

		// ========================================================
		// FIM DA MEDIÇÃO DO TEMPO TOTAL
		// ========================================================

		elapsed := time.Since(testStart)

		// ========================================================
		// VERIFICAÇÃO DAS TRANSAÇÕES
		// ========================================================

		/*
			Uma repetição com falha NÃO deve entrar
			nos resultados experimentais.

			O programa é interrompido para evitar
			misturar uma repetição incompleta com
			as demais.

			Antes de executar novamente, a blockchain
			deve ser limpa/resetada conforme o
			procedimento experimental.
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
			Verificação adicional.

			Se nenhuma transação apresentou erro,
			o total de confirmadas deve ser exatamente
			igual ao número solicitado.
		*/
		if successfulTransactions != transactions {

			fmt.Printf(
				"ERRO: eram esperadas %d transações confirmadas, mas foram obtidas %d.\n",
				transactions,
				successfulTransactions,
			)

			os.Exit(1)
		}

		// ========================================================
		// TPS DA REPETIÇÃO
		// ========================================================

		/*
			TPS = transações confirmadas / tempo total
		*/
		TPS :=
			float64(successfulTransactions) /
				elapsed.Seconds()

		// ========================================================
		// LATÊNCIA MÉDIA DA REPETIÇÃO
		// ========================================================

		/*
			L_C da repetição:

			        1
			Lc = ------- Σ Lc_i
			        N
		*/
		meanLatency :=
			media(transactionLatencies)

		// ========================================================
		// ARMAZENAMENTO DO RESULTADO DA REPETIÇÃO
		// ========================================================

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

		// ========================================================
		// RESULTADO DA REPETIÇÃO
		// ========================================================

		fmt.Printf(
			"Teste %d/%d | TPS: %.3f | Latência média de confirmação: %.3f ms | Tempo total: %.3f s | Confirmadas: %d\n",
			teste,
			testes,
			TPS,
			meanLatency,
			elapsed.Seconds(),
			successfulTransactions,
		)

		/*
			Os IDs da próxima repetição começam
			após os IDs utilizados na repetição atual.
		*/
		lastID += transactions
	}

	// ============================================================
	// ESTATÍSTICAS FINAIS
	// ============================================================

	// ----------------------------
	// TPS
	// ----------------------------

	meanTPS :=
		media(tpsValues)

	stdTPS :=
		desvioPadrao(
			tpsValues,
			meanTPS,
		)

	// ----------------------------
	// LATÊNCIA
	// ----------------------------

	/*
		Cada elemento deste vetor corresponde
		à latência média de UMA repetição.

		Com 50 testes:

		n = 50
	*/
	meanLatency :=
		media(meanLatencyValues)

	stdLatency :=
		desvioPadrao(
			meanLatencyValues,
			meanLatency,
		)

	// ----------------------------
	// TEMPO TOTAL
	// ----------------------------

	meanExecutionTime :=
		media(executionTimeValues)

	stdExecutionTime :=
		desvioPadrao(
			executionTimeValues,
			meanExecutionTime,
		)

	// ============================================================
	// INTERVALOS DE CONFIANÇA DE 95%
	// ============================================================

	tpsInf,
		tpsSup,
		tpsCIAvailable :=
		intervaloConfianca95(
			meanTPS,
			stdTPS,
			len(tpsValues),
		)

	latInf,
		latSup,
		latCIAvailable :=
		intervaloConfianca95(
			meanLatency,
			stdLatency,
			len(meanLatencyValues),
		)

	// ============================================================
	// RESULTADOS
	// ============================================================

	fmt.Println()
	fmt.Println(
		"======================================",
	)

	fmt.Println(
		"RESULTADOS FINAIS",
	)

	fmt.Println(
		"======================================",
	)

	fmt.Printf(
		"Número de repetições válidas: %d\n",
		len(tpsValues),
	)

	fmt.Println()

	// ----------------------------
	// TPS
	// ----------------------------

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

	// ----------------------------
	// LATÊNCIA
	// ----------------------------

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

	// ----------------------------
	// TEMPO DE EXECUÇÃO
	// ----------------------------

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