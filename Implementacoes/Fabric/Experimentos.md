# Rastreabilidade dos Experimentos — Hyperledger Fabric

Este documento registra a correspondência entre as versões do código Fabric, a configuração experimental, os comandos de execução e os resultados.

---

## 1. Versões preservadas

### V0

```text
Implementacoes/Fabric/V0/
```

Função:

```text
versão histórica anteriormente publicada
```

Os benchmarks V0 não possuem todas as regras utilizadas nos experimentos mais recentes, incluindo `--waitForEvent`, timeout de 60 s e invalidação completa de repetições com falha.

A V0 não deve ser utilizada para atribuir origem aos resultados dos novos experimentos Fabric.

### V1

```text
Implementacoes/Fabric/V1/
```

Função:

```text
versão utilizada nos novos experimentos Fabric
```

Arquivos principais:

```text
codigo_IoT_permissionada.go
codigo_IoT_gateway.go
PermissionedChainCode.go
GatewayChainCode.go
config/
```

Os chaincodes de V0 e V1 possuem o mesmo conteúdo. A diferença relevante entre as versões está principalmente nos benchmarks e na configuração experimental preservada em V1.

---

## 2. Correspondência com os dados

Resultados da configuração permissionada:

```text
Data/...
    ↕
Implementacoes/Fabric/V1/codigo_IoT_permissionada.go
Implementacoes/Fabric/V1/PermissionedChainCode.go
Implementacoes/Fabric/V1/config/
```

Resultados da configuração agregada:

```text
Data/...
    ↕
Implementacoes/Fabric/V1/codigo_IoT_gateway.go
Implementacoes/Fabric/V1/GatewayChainCode.go
Implementacoes/Fabric/V1/config/
```

Os nomes exatos dos arquivos de dados devem ser mantidos consistentes com a pasta `Data/`.

---

## 3. Ambiente

```text
Go:                    1.23.12
Docker Engine:         28.5.2
Docker Desktop:        4.51.0
Docker Compose:        v2.40.3-desktop.1
Hyperledger Fabric:    2.5.14
Fabric peer commit:    24767ba
Fabric CA:             1.5.17
```

Imagens:

```text
fabric-peer:      2.5.14
fabric-orderer:   2.5.14
fabric-ccenv:     2.5.14
fabric-baseos:    2.5.14
fabric-ca:        1.5.17
```

`fabric-samples`:

```text
commit: 385a35b744f3647a423ae41dc6896ccd5b54086f
git describe: v2.4.0-192-g385a35b
```

---

## 4. Configuração da rede

```text
Canal:                 mychannel
Chaincode:             basic
Organizações:          2
Peers:                 1 por organização
Orderer:               1
Ordenação:             etcdraft / Raft
TLS:                   habilitado
BatchTimeout:          2 s
MaxMessageCount:       10
AbsoluteMaxBytes:      99 MB
PreferredMaxBytes:     512 KB
```

Os arquivos de configuração preservados para a versão experimental estão em:

```text
V1/config/
```

---

## 5. Cenários

### Cenário 1 — Cultivo extensivo

| Goroutines | Carga |
|---:|---:|
| 1 | 1.000 |
| 5 | 5.000 |
| 10 | 10.000 |

### Cenário 2 — Pecuária inteligente

| Goroutines | Carga |
|---:|---:|
| 1 | 100 |
| 5 | 500 |
| 10 | 1.000 |
| 20 | 2.000 |
| 30 | 3.000 |
| 50 | 5.000 |

Cada configuração foi executada com 50 repetições.

Na configuração agregada, cada transação blockchain representa 10 leituras IoT. Para reproduzir um resultado, deve-se conferir no próprio arquivo de dados se a carga indicada representa transações blockchain ou leituras IoT equivalentes.

---

## 6. Comando — permissionada

Versão:

```text
Fabric/V1
```

Benchmark:

```text
codigo_IoT_permissionada.go
```

Formato:

```bash
go run codigo_IoT_permissionada.go \
  [transações] \
  [goroutines] \
  [últimoID] \
  50
```

Exemplo:

```bash
go run codigo_IoT_permissionada.go 10000 10 0 50
```

Caso IDs anteriores ainda existam no World State, o parâmetro `últimoID` deve ser ajustado para evitar colisões.

O benchmark V1 utiliza:

```text
--waitForEvent
--waitForEventTimeout 60s
```

Somente transações confirmadas são contabilizadas como sucesso.

---

## 7. Comando — agregada

Versão:

```text
Fabric/V1
```

Benchmark:

```text
codigo_IoT_gateway.go
```

Formato:

```bash
go run codigo_IoT_gateway.go \
  [transações_blockchain] \
  [goroutines] \
  [últimoID] \
  50 \
  10
```

O último argumento corresponde a:

```text
10 leituras IoT por transação blockchain
```

O benchmark calcula:

```text
T_IoT = TPS × 10
```

Para reproduzir exatamente uma configuração histórica, o número de transações blockchain deve ser obtido do registro individual correspondente em `Data/`, pois o arquivo de resultados também apresenta a carga equivalente em leituras IoT.

---

## 8. Confirmação e latência na V1

A latência individual é iniciada imediatamente antes de:

```text
peer chaincode invoke
```

O processo utiliza `--waitForEvent` e timeout máximo de 60 s.

Após o retorno normal do comando, a transação é contabilizada em `successfulTransactions` e sua latência é registrada.

Se o comando falhar, `failedTransactions` é incrementado.

Uma repetição com falha é interrompida e não deve ser incorporada ao conjunto válido.

O TPS é calculado como:

```text
TPS = successfulTransactions / elapsed
```

---

## 9. Ordem das repetições e resets

Dentro de um único comando:

```text
Teste 1/50
Teste 2/50
...
Teste 50/50
```

correspondem à ordem cronológica das repetições naquele processo.

O procedimento experimental informado foi:

```text
inicia configuração
        ↓
executa 50 repetições
        ↓
termina o comando
        ↓
reset/limpeza
        ↓
inicia próxima configuração
```

Portanto, o reset era realizado entre configurações, e não entre as 50 repetições de uma mesma configuração.

Os logs históricos completos dos comandos de reset não foram preservados. Assim, este documento não atribui retroativamente um comando específico quando ele não pode ser comprovado.

---

## 10. Falhas

Nenhuma execução com falha foi incorporada às 50 repetições válidas dos resultados finais.

Foi descartada uma execução interrompida por falta de espaço em disco no ambiente Docker.

O log bruto dessa execução não foi preservado.

---

## 11. Dados brutos

Não foram preservados logs brutos completos de terminal dos experimentos Fabric.

Os resultados individuais das repetições que permaneceram disponíveis encontram-se em:

```text
Data/
```

Arquivos reconstruídos posteriormente não devem ser apresentados como registros brutos originais.

---

## 12. Commit do repositório

Além da identificação por `V0` e `V1`, recomenda-se registrar o commit do repositório que contém a versão final documentada.

Após realizar o commit final:

```bash
git rev-parse HEAD
```

Registrar aqui:

```text
Commit IC-Blockchain da versão documentada:
<preencher com o hash do commit final>
```
