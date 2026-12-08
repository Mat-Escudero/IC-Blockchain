# Lightweight Blockchain — V1

## Visão geral

Esta pasta contém a **versão V1** da blockchain leve.

A V1 substitui o protótipo simplificado da V0 por uma implementação efetiva de blockchain, introduzindo:

- estrutura de blocos;
- bloco gênese;
- encadeamento por `PreviousHash`;
- SHA-256;
- validação de blocos;
- detecção de transações duplicadas;
- quórum 2 de 3;
- replicação do ledger para os validadores;
- validação completa da cadeia;
- medição individual de latência de confirmação.

O principal limite desta versão é o armazenamento: **todo o ledger permanece em memória RAM**. A persistência em disco é introduzida somente na V2.

## Arquivos principais

```text
main.go
benchmark_lightweight.go
```

- `main.go`: implementação da blockchain e dos três nós.
- `benchmark_lightweight.go`: benchmark de TPS e latência de confirmação.

## Arquitetura da rede

A rede utiliza três nós:

```text
node1 — líder
node2 — validador
node3 — validador
```

As variáveis de ambiente utilizadas são:

```text
NODE_ID
IS_LEADER
```

O líder recebe as transações por:

```text
POST /transaction
```

Os validadores disponibilizam:

```text
POST /validateBlock
POST /commitBlock
```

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

Na V1, cada bloco possui **exatamente uma transação**.

A cadeia começa com um bloco gênese de índice zero.

## Encadeamento SHA-256

O hash de cada bloco é calculado utilizando SHA-256 sobre:

```text
Index
Timestamp
Transactions
PreviousHash
Proposer
```

O campo `Hash` não participa do cálculo do próprio hash.

Cada bloco referencia o hash do bloco anterior:

```text
PreviousHash = Hash do bloco anterior
```

Durante a validação são verificados:

- índice esperado;
- `PreviousHash`;
- quantidade de transações;
- campos obrigatórios da transação;
- duplicidade do ID;
- hash SHA-256 recalculado.

## Armazenamento

O ledger é mantido em:

```go
[]Block
```

e existe também um índice em memória:

```go
map[string]bool
```

para detectar IDs duplicados.

### Limitação

Todo o estado está em RAM.

Consequentemente, ao reiniciar um nó:

```text
ledger anterior → perdido
```

e um novo bloco gênese é criado.

A V1 possui replicação real entre os nós, porém essa replicação também é volátil.

## Processo de confirmação

O líder utiliza um `consensusMutex` para garantir que apenas um bloco seja ordenado e confirmado por vez.

O fluxo é:

```text
transação
    ↓
validação dos campos
    ↓
criação do bloco
    ↓
SHA-256
    ↓
validação distribuída
    ↓
quórum
    ↓
commit no líder
    ↓
replicação para node2 e node3
    ↓
confirmação de pelo menos uma réplica
    ↓
CONFIRMED
```

## Quórum

A constante utilizada é:

```go
quorum = 2
```

em uma rede de três nós.

O líder conta como um voto inicial.

Assim:

```text
líder + pelo menos 1 validador = quórum 2/3
```

O líder solicita validação aos dois validadores.

Se:

```text
ValidationVotes < 2
```

o bloco é rejeitado.

## Replicação do ledger

Após o quórum de validação, o líder registra o bloco em sua própria blockchain em memória.

Em seguida envia o bloco aos validadores por:

```text
POST /commitBlock
```

Os validadores validam novamente o bloco antes de adicioná-lo às suas próprias cópias do ledger.

Portanto, diferentemente da V0, **os validadores da V1 realmente armazenam os blocos e as transações**.

## Significado de `CONFIRMED`

A resposta `CONFIRMED` somente ocorre quando duas condições são atendidas:

### 1. Quórum de validação

```text
ValidationVotes >= 2
```

### 2. Quórum de cópias

Após o commit local do líder:

```text
Confirmations = 1 + número de réplicas que confirmaram o commit
```

É necessário:

```text
Confirmations >= 2
```

Portanto, `CONFIRMED` significa que:

- o bloco atingiu quórum de validação;
- o líder registrou o bloco;
- pelo menos um dos dois validadores também registrou o bloco.

Em outras palavras, existem no mínimo **duas cópias do bloco entre os três nós**.

## Espera artificial de 20 ms

A espera artificial utilizada na V0 foi removida.

A V1 **não executa**:

```go
time.Sleep(20 * time.Millisecond)
```

durante a validação.

O validador responde somente depois de verificar efetivamente:

- estrutura;
- índice;
- `PreviousHash`;
- transação;
- duplicidade;
- SHA-256.

## Falhas de comunicação e de nós

As comunicações internas utilizam um cliente HTTP com timeout de:

```text
10 segundos
```

Como o quórum é 2/3, uma transação pode ser confirmada mesmo com um validador indisponível, desde que:

```text
líder + outro validador
```

consigam validar e armazenar o bloco.

Se nenhum validador confirmar a replicação após o commit local, o líder desfaz seu próprio commit.

A implementação é um protótipo experimental e não implementa:

- eleição dinâmica de líder;
- sincronização automática de um nó que ficou para trás;
- protocolo completo de recuperação após partições;
- consenso Bizantino completo.

## Endpoints

### Enviar transação

```text
POST /transaction
```

### Consultar blockchain

```text
GET /getAll
```

### Consultar transação por ID

```text
GET /get?id=data1
```

### Consultar estado do nó

```text
GET /status
```

### Validar a cadeia completa

```text
GET /validateChain
```

### Reset

```text
POST /reset
```

O reset deve ser enviado ao líder.

Exemplo:

```bash
curl -X POST http://localhost:8001/reset
```

O líder reinicializa sua blockchain e solicita a reinicialização dos dois validadores por `/resetReplica`.

## Benchmark

Execução:

```bash
go run benchmark_lightweight.go [transactions] [goroutines] [lastID] [testes]
```

Exemplo:

```bash
go run benchmark_lightweight.go 10000 10 0 50
```

## Modelo de concorrência do benchmark

Para `G` goroutines, o benchmark:

```text
envia até G transações simultaneamente
            ↓
aguarda todas terminarem
            ↓
envia o próximo grupo de G
```

## Latência de confirmação

A latência individual começa imediatamente antes do envio HTTP:

```go
txStart := time.Now()
```

e termina somente após a resposta `CONFIRMED`.

Portanto, ela inclui:

```text
envio HTTP
+ criação do bloco
+ validação
+ quórum
+ commit no líder
+ replicação
+ resposta HTTP
```

A métrica deve ser denominada **latência de confirmação**.

## TPS

Somente transações com resposta:

```text
CONFIRMED
```

são contabilizadas como bem-sucedidas.

O TPS é calculado como:

```text
TPS =
transações confirmadas
----------------------
tempo total da repetição
```

Se qualquer transação falhar, a repetição é considerada inválida e a execução é interrompida.

## Reset entre repetições

Na V1, o benchmark executa automaticamente um reset **antes de cada repetição**.

O reset ocorre fora da janela medida.

Depois do reset, o benchmark verifica os três nós e exige:

```text
height = 1
valid = true
```

Após a confirmação do reset, existe ainda um cooldown de:

```text
5 segundos
```

também fora da janela de medição.

Como cada repetição começa novamente do bloco gênese, os mesmos IDs podem ser reutilizados.

## Estatísticas

O benchmark calcula:

- TPS médio;
- desvio-padrão amostral do TPS;
- latência média de confirmação;
- desvio-padrão amostral da latência;
- tempo médio de execução;
- desvio-padrão do tempo.

Para exatamente 50 repetições, o intervalo de confiança bilateral de 95% utiliza:

```text
n = 50
graus de liberdade = 49
t crítico = 2,0096
```

## Throughput IoT

Nesta versão:

```text
1 transação = 1 leitura IoT
```

portanto:

```text
T_IoT = TPS
```

## Principais limitações da V1

- ledger integralmente armazenado em RAM;
- perda do ledger ao reiniciar o processo;
- um único bloco por transação;
- criação/ordenação de blocos serializada;
- ausência de sincronização automática após divergência;
- ausência de eleição de líder;
- armazenamento não adequado para crescimento indefinido do ledger.

Essas limitações motivaram a criação da V2.

## Status histórico

A V1 deve permanecer preservada no repositório para documentar a etapa intermediária do desenvolvimento.

Ela não deve ser substituída silenciosamente pela V2, pois possui comportamento, armazenamento e metodologia de reset diferentes.
