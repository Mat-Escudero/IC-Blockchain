# Lightweight Blockchain — V0

## Visão geral

Esta pasta preserva a **versão inicial (V0)** do protótipo de blockchain leve utilizado durante o desenvolvimento do projeto.

A V0 representa uma implementação preliminar do mecanismo distribuído. Ela possui três nós — um líder e dois validadores — e implementa uma votação simples antes da aceitação de uma transação. Entretanto, esta versão **ainda não implementa uma blockchain completa**: não existem estruturas de blocos, hashes SHA-256, encadeamento entre blocos ou replicação do livro-razão entre os validadores.

Esta versão é mantida no repositório para preservar o histórico de desenvolvimento e permitir a identificação exata das diferenças entre o protótipo inicial e as versões posteriores.

## Arquivos principais

```text
main.go
benchmark_lightweight.go
```

- `main.go`: implementação dos três nós e do mecanismo de validação.
- `benchmark_lightweight.go`: programa utilizado para geração de carga e medição de TPS nesta versão.

## Arquitetura

A rede é composta por três nós:

```text
node1 — líder
node2 — validador
node3 — validador
```

O papel de cada nó é definido pela variável de ambiente:

```text
IS_LEADER=true
```

O líder recebe as transações pelo endpoint:

```text
POST /transaction
```

e solicita validação aos dois demais nós por:

```text
POST /validate
```

O quórum configurado implicitamente corresponde a **2 votos entre 3 nós**.

O líder conta inicialmente como um voto. Cada resposta HTTP 200 recebida de um validador adiciona um voto.

Uma transação é aceita quando:

```text
votes >= 2
```

## Armazenamento

Nesta versão, as transações aceitas são armazenadas apenas pelo líder em uma estrutura em memória:

```go
[]Transaction
```

Não existe persistência em disco.

Consequentemente:

- o ledger é perdido quando o processo é reiniciado;
- os validadores não mantêm uma cópia do ledger;
- não existe replicação real das transações;
- não há recuperação automática de estado após reinicialização.

## Blocos e SHA-256

A V0 **não possui estrutura de bloco**.

Portanto, esta versão também não implementa:

- `PreviousHash`;
- hash de bloco;
- SHA-256;
- bloco gênese;
- validação de encadeamento;
- altura da blockchain.

Ela deve ser entendida como um protótipo preliminar de validação distribuída, e não como a versão final da blockchain leve.

## Validação e espera artificial de 20 ms

O endpoint de validação dos nós executa:

```go
time.Sleep(20 * time.Millisecond)
```

antes de responder HTTP 200.

Essa espera de **20 ms é artificial** e foi introduzida para simular um custo de validação.

O validador não verifica o conteúdo da transação e não registra a transação em seu próprio ledger.

Assim, nesta versão, uma resposta positiva do validador significa apenas que a espera artificial terminou e o endpoint retornou HTTP 200.

## Significado de `CONFIRMED`

Na V0, o líder retorna:

```json
{
  "status": "CONFIRMED",
  "latency": ...
}
```

quando recebe pelo menos dois votos, considerando seu próprio voto.

Na prática:

```text
líder = 1 voto
+
pelo menos 1 validador respondendo HTTP 200
=
quórum atingido
```

Após atingir o quórum, a transação é adicionada ao ledger em memória do líder.

É importante observar que `CONFIRMED` nesta versão **não significa que a transação foi replicada para dois nós**, pois os validadores não armazenam a transação.

## Falhas de nós e comunicação

Se um dos dois validadores estiver indisponível, ainda é possível atingir quórum:

```text
líder + 1 validador = 2 votos
```

Se os dois validadores estiverem indisponíveis, a transação não atinge o quórum e é rejeitada.

Como não existe replicação do ledger, a falha ou reinicialização do líder implica perda do estado mantido em memória.

Esta versão não possui mecanismos de:

- sincronização de estado;
- eleição de novo líder;
- recuperação de réplicas;
- persistência;
- tolerância a partições de rede.

## Reset

O líder disponibiliza:

```text
POST /reset
```

Esse endpoint limpa o ledger em memória do líder:

```go
ledger = []Transaction{}
```

Como os validadores não armazenam transações nesta versão, não existe um processo de reset distribuído do ledger.

Exemplo:

```bash
curl -X POST http://localhost:8001/reset
```

## Benchmark

O benchmark aceita:

```bash
go run benchmark_lightweight.go [transactions] [goroutines] [lastID] [testes]
```

Exemplo:

```bash
go run benchmark_lightweight.go 1000 10 0 50
```

onde:

- `transactions`: número de transações por repetição;
- `goroutines`: número máximo de requisições concorrentes;
- `lastID`: último identificador utilizado anteriormente;
- `testes`: número de repetições.

As transações têm o formato:

```json
{
    "ID": "data1",
    "DeviceID": "sensor0",
    "SensorType": "temperature",
    "Value": "23.5",
    "Timestamp": "2026-02-27T08:00:00Z",
    "OwnerOrg": "Org1",
    "AccessPolicy": "Org1,Org2"
}
```

## Métricas da V0

O TPS é calculado como:

```text
TPS = transactions / tempo_total
```

### Limitação importante

Nesta versão, o benchmark não verifica se todas as transações foram efetivamente confirmadas antes de utilizar `transactions` como numerador do TPS.

Assim, o valor representa a taxa de requisições previstas para o teste e não possui a mesma garantia de confirmação utilizada nas versões posteriores.

A implementação de latência individual também está comentada no benchmark da V0. Portanto, embora o servidor devolva um campo `latency`, o benchmark publicado desta versão não utiliza efetivamente esse valor no cálculo final.

A V0 também não calcula intervalo de confiança de 95%.

## Concorrência

O benchmark envia até `G` transações simultaneamente, onde `G` corresponde ao número de goroutines, e aguarda o término desse grupo antes de enviar o próximo.

## Limitações conhecidas

Esta versão possui deliberadamente várias simplificações:

- não possui blocos;
- não possui SHA-256;
- não possui encadeamento criptográfico;
- ledger somente em RAM;
- validadores não armazenam transações;
- validação simulada por `sleep(20 ms)`;
- ausência de replicação real;
- ausência de persistência;
- latência individual não é utilizada pelo benchmark;
- TPS não é baseado explicitamente no número de confirmações;
- ausência de recuperação após falhas.

Essas limitações motivaram a implementação da V1.

## Status histórico

A V0 é preservada **sem alterações de comportamento** para manter a rastreabilidade do desenvolvimento e dos experimentos realizados com esta versão.

Correções ou melhorias não devem ser aplicadas diretamente sobre este código histórico. Mudanças arquiteturais posteriores encontram-se nas versões V1 e V2.
