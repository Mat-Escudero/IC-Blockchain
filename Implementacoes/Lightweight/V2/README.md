# Lightweight Blockchain — V2

## Visão geral

Esta pasta contém a **V2, versão mais recente da blockchain leve**.

A V2 evolui a arquitetura da V1 principalmente em dois aspectos:

1. **persistência do ledger em disco**, utilizando bbolt;
2. **formação de blocos com múltiplas transações**, utilizando parâmetros equivalentes aos utilizados no experimento com Hyperledger Fabric:

```text
MaxTransactionsPerBlock = 10
BatchTimeout = 2 s
```

O objetivo dessas alterações é remover a dependência de armazenamento integral em RAM e tornar a formação de blocos mais comparável à configuração experimental utilizada no Fabric.

## Arquivos principais

```text
main.go
benchmark_lightweight.go
```

A implementação também depende do módulo:

```text
go.etcd.io/bbolt
```

A versão exata da dependência deve ser preservada no `go.mod` e `go.sum` do repositório.

## Arquitetura

A rede continua composta por:

```text
node1 — líder
node2 — validador
node3 — validador
```

Variáveis utilizadas:

```text
NODE_ID
IS_LEADER
LEDGER_DB_PATH
```

Se `LEDGER_DB_PATH` não for definido, é utilizado:

```text
data/node<id>/ledger.db
```

Cada nó mantém seu próprio banco persistente.

## Armazenamento persistente

A V2 utiliza bbolt.

O ledger não é mais mantido integralmente em uma estrutura `[]Block` na RAM.

Cada banco possui três buckets principais:

```text
blocks
txids
meta
```

### `blocks`

Armazena os blocos, indexados pela altura.

### `txids`

Mantém um índice:

```text
TransactionID → BlockIndex
```

permitindo detectar duplicidades e consultar transações sem percorrer toda a cadeia.

### `meta`

Armazena metadados como:

```text
height
latest_hash
```

Em memória permanecem apenas dados de estado reduzidos:

```text
último bloco
altura atual
indicador de validade
```

O tamanho do ledger completo deixa, portanto, de crescer diretamente dentro do heap da aplicação.

## Persistência após reinicialização

Ao iniciar um nó, a V2 abre o `ledger.db` existente.

Se o banco estiver vazio, cria um bloco gênese.

Caso contrário, carrega o estado existente e continua a cadeia anterior.

Assim:

```text
reiniciar container/processo ≠ resetar blockchain
```

Essa é uma diferença importante em relação à V1.

## Estrutura dos blocos

Cada bloco contém:

```go
type Block struct {
    Index        int
    Timestamp    int64
    Transactions []Transaction
    PreviousHash string
    Hash         string
    Proposer     string
}
```

Um bloco pode conter de:

```text
1 a 10 transações
```

## Formação dos blocos

O líder mantém uma fila de transações pendentes.

Quando a primeira transação de um novo bloco chega, inicia-se um temporizador de:

```text
2 segundos
```

O bloco é fechado quando ocorrer primeiro:

```text
10 transações recebidas
OU
2 segundos desde a primeira transação
```

Portanto:

```text
carga suficiente
→ bloco fecha ao atingir 10 transações

carga baixa
→ bloco fecha após BatchTimeout = 2 s
```

Esses parâmetros foram escolhidos para corresponder aos valores experimentais de formação de bloco utilizados no Fabric.

## Consequência do batching

Com uma única requisição em voo:

```text
1 goroutine
```

não existem outras transações disponíveis para completar o bloco.

A transação pode, portanto, aguardar aproximadamente o `BatchTimeout` antes da confirmação.

Com:

```text
10 goroutines
```

é possível preencher imediatamente um bloco de 10 transações, evitando a espera do timeout.

Esse comportamento é esperado e faz parte da política de batching.

## Encadeamento SHA-256

Assim como na V1, o SHA-256 é calculado sobre:

```text
Index
Timestamp
Transactions
PreviousHash
Proposer
```

O campo `Hash` não participa de seu próprio cálculo.

Cada novo bloco deve possuir:

```text
PreviousHash = Hash do último bloco
```

## Validação

Antes de aceitar um bloco, cada nó verifica:

- próximo índice esperado;
- `PreviousHash`;
- bloco não vazio;
- no máximo 10 transações;
- campos obrigatórios das transações;
- IDs duplicados dentro do próprio bloco;
- IDs já existentes no ledger;
- SHA-256 recalculado.

## Commit atômico

O bloco, os índices de TransactionID e os metadados são gravados dentro da mesma transação bbolt.

Assim, a operação procura garantir que:

```text
bloco
+ índices
+ metadados
```

sejam atualizados em conjunto.

Após o commit, é executado:

```go
ledgerDB.Sync()
```

antes que o nó considere a gravação concluída.

## Quórum

A rede possui:

```text
3 nós
quorum = 2
```

O líder conta inicialmente como um voto.

Portanto:

```text
líder + pelo menos 1 validador = 2/3
```

## Processo de confirmação

O fluxo simplificado é:

```text
transações chegam ao líder
        ↓
formação do batch
        ↓
criação do bloco
        ↓
SHA-256
        ↓
validação distribuída
        ↓
quórum >= 2
        ↓
commit persistente no líder
        ↓
Sync()
        ↓
replicação persistente
        ↓
Sync() nos validadores
        ↓
pelo menos 2 cópias persistentes
        ↓
CONFIRMED
```

## Significado de `CONFIRMED`

Um bloco somente gera resposta:

```text
CONFIRMED
```

quando:

```text
ValidationVotes >= 2
```

e:

```text
Confirmations >= 2
```

`Confirmations` é definido como:

```text
1 cópia do líder
+
número de validadores que confirmaram persistência
```

Portanto, `CONFIRMED` significa que o bloco:

- atingiu quórum de validação;
- foi persistido no líder;
- foi persistido em pelo menos um validador.

Todas as transações pertencentes ao bloco recebem a confirmação correspondente ao mesmo bloco.

## Replicação nos validadores

Os validadores recebem o bloco por:

```text
POST /commitBlock
```

Antes de responder HTTP 200, o validador:

1. valida o bloco;
2. grava o bloco em seu próprio banco bbolt;
3. grava os TransactionIDs;
4. atualiza os metadados;
5. executa a sincronização persistente.

Assim, os validadores realmente mantêm cópias persistentes do ledger.

## Idempotência e retries

O commit nos validadores é idempotente para o mesmo bloco já armazenado.

Durante a replicação, o líder pode realizar até:

```text
3 tentativas
```

com intervalo de:

```text
50 ms
```

entre tentativas.

Esse intervalo pertence apenas ao mecanismo de retry após falha de comunicação.

Ele **não é uma espera artificial de validação**.

## Espera artificial de 20 ms

A V2 não utiliza a espera artificial presente na V0.

Não existe:

```go
time.Sleep(20 * time.Millisecond)
```

no processo normal de validação.

O validador responde após executar as verificações reais do bloco.

## Falha de replicação

Se o líder persistir um bloco, mas não obtiver o número mínimo de confirmações das réplicas:

```text
Confirmations < 2
```

a implementação tenta remover o último bloco persistido localmente no líder.

A transação não recebe `CONFIRMED`.

## Limitações de tolerância a falhas

A V2 é um protótipo experimental e não implementa um protocolo completo de consenso distribuído.

Em particular, não possui:

- eleição automática de novo líder;
- recuperação automática de nós divergentes;
- sincronização completa após partições prolongadas;
- garantias de consenso Bizantino;
- protocolo distribuído de commit equivalente a Raft/PBFT.

O timeout HTTP entre nós é de:

```text
10 segundos
```

## Endpoints

### Inserir transação

```text
POST /transaction
```

### Consultar ledger

```text
GET /getAll
```

A leitura é realizada diretamente do banco persistente sem montar todo o ledger em RAM.

### Consultar por TransactionID

```text
GET /get?id=data1
```

A consulta utiliza o índice persistente `txids`.

### Status

```text
GET /status
```

O status retorna, entre outros:

```text
node_id
is_leader
height
latest_hash
valid
storage_backend
```

O endpoint `/status` utiliza metadados e não percorre a blockchain inteira.

### Validar cadeia completa

```text
GET /validateChain
```

A validação percorre os blocos armazenados em disco.

## Reset manual

A V2 **não é resetada automaticamente ao iniciar os nós**.

O benchmark também **não executa reset entre as repetições**.

Para resetar manualmente toda a rede:

```bash
curl -X POST http://localhost:8001/reset
```

O líder primeiro solicita o reset dos validadores e somente retorna sucesso se as réplicas responderem corretamente.

Após o reset:

```text
height = 1
```

pois permanece apenas o bloco gênese.

O reset deve ser executado somente quando não houver benchmark ou transações em andamento.

## Benchmark

Uso:

```bash
go run benchmark_lightweight.go \
    [transactions] \
    [goroutines] \
    [lastID] \
    [testes] \
    [csv_opcional]
```

Exemplo:

```bash
go run benchmark_lightweight.go 10000 10 0 50
```

Também é possível indicar explicitamente o CSV:

```bash
go run benchmark_lightweight.go \
    10000 10 0 50 resultados.csv
```

## Repetições sem reset

Como o ledger permanece persistido entre as repetições, o benchmark precisa gerar IDs diferentes em cada uma delas.

Para a repetição `r`, o intervalo de IDs é deslocado automaticamente.

Assim, em uma execução com:

```text
100 transações
50 repetições
lastID = 0
```

são utilizados IDs ao longo do experimento de:

```text
data1
até
data5000
```

Uma nova execução sobre o mesmo ledger deve utilizar um `lastID` que não conflite com IDs já existentes, ou o ledger deve ser resetado manualmente antes do teste.

## Modelo de concorrência

Para `G` goroutines:

```text
envia até G transações simultaneamente
            ↓
espera as G requisições terminarem
            ↓
envia o próximo grupo
```

Esse comportamento interage diretamente com o batching.

Por exemplo:

```text
1 goroutine
→ bloco normalmente fecha pelo timeout

5 goroutines
→ bloco pode fechar com 5 transações pelo timeout

10 goroutines
→ bloco pode atingir o limite de 10 imediatamente
```

## Latência de confirmação

A medição individual começa imediatamente antes de:

```go
client.Do(request)
```

e termina somente após a resposta ser validada como `CONFIRMED`.

O benchmark exige:

```text
Status = CONFIRMED
ValidationVotes >= 2
Confirmations >= 2
```

Somente então a transação é contabilizada como bem-sucedida.

A métrica registrada é, portanto, **latência de confirmação fim a fim**.

## TPS

O TPS utiliza exclusivamente transações efetivamente confirmadas:

```text
TPS =
successfulTransactions
----------------------
elapsedSeconds
```

Se alguma transação falhar, for rejeitada, ultrapassar timeout ou retornar uma resposta inválida, a repetição é marcada como inválida e a execução é interrompida.

## Timeout do benchmark

O cliente HTTP do benchmark utiliza:

```text
30 segundos
```

## Dados individuais

A V2 grava os resultados concluídos em CSV.

As colunas são:

```text
repetition
transactions
goroutines
confirmed
failed
tps
mean_latency_ms
elapsed_seconds
```

O CSV é atualizado após cada repetição concluída, permitindo preservar resultados já obtidos caso uma execução posterior seja interrompida.

## Estatísticas

São calculados:

- TPS médio;
- desvio-padrão amostral do TPS;
- latência média;
- desvio-padrão amostral da latência;
- tempo médio;
- desvio-padrão amostral do tempo.

Para 50 repetições:

```text
n = 50
df = 49
t crítico = 2,0096
```

é utilizado para calcular o IC bilateral de 95%.

## Throughput IoT

Na blockchain leve:

```text
1 transação = 1 leitura IoT
```

portanto:

```text
T_IoT = TPS
```

## Principais diferenças em relação à V1

| Característica             | V1                          | V2                |
| -------------------------- | --------------------------- | ----------------- |
| Armazenamento              | RAM                         | bbolt persistente |
| Ledger após restart        | Perdido                     | Preservado        |
| Transações por bloco       | 1                           | 1–10              |
| BatchTimeout               | Não                         | 2 s               |
| Limite por bloco           | 1                           | 10                |
| Índice de IDs              | RAM                         | Persistente       |
| Replicação                 | RAM                         | Persistente       |
| Reset do benchmark         | Automático a cada repetição | Não               |
| Reset manual               | Sim                         | Sim               |
| CSV de resultados          | Não                         | Sim               |
| Espera artificial de 20 ms | Não                         | Não               |

## Observação metodológica

A V2 altera significativamente o comportamento da V1.

Consequentemente, resultados obtidos com V0 ou V1 não devem ser atribuídos à V2.

Os resultados experimentais devem ser armazenados e identificados juntamente com a versão exata do código utilizada para produzi-los.

## Status

A V2 corresponde à versão atual da blockchain leve e deve permanecer separada das versões históricas V0 e V1 para garantir rastreabilidade e reprodutibilidade dos experimentos.
