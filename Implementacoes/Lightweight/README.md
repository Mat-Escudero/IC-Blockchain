# Blockchain Leve

Esta pasta contém as três versões preservadas da blockchain leve desenvolvida em Go.

A documentação foi centralizada neste README; as pastas `V0/`, `V1/` e `V2/` não precisam de READMEs individuais.

---

## Estrutura

```text
Lightweight/
├── README.md
├── Experimentos.md
├── V0/
├── V1/
└── V2/
```

Cada diretório deve preservar o código correspondente àquela versão, incluindo o servidor blockchain e o benchmark utilizado.

---

## Visão geral

| Versão | Blocos | SHA-256 | Réplicas | Persistência | Batching |
|---|---|---|---|---|---|
| V0 | Não | Não | Não | Não | Não |
| V1 | Sim | Sim | Sim | RAM | 1 transação/bloco |
| V2 | Sim | Sim | Sim | bbolt | até 10 transações/bloco |

---

## V0 — protótipo inicial

Características:

- um líder e dois validadores;
- ledger como `[]Transaction` em memória no líder;
- líder inicia com um voto;
- resposta HTTP 200 de um validador acrescenta um voto;
- confirmação com pelo menos 2 votos;
- validadores não armazenam a transação;
- não existem blocos, bloco gênese, `PreviousHash` ou SHA-256;
- existe `time.Sleep(20 * time.Millisecond)` no endpoint de validação;
- o reset limpa apenas o ledger em memória do líder.

O status `CONFIRMED` nessa versão significa que o líder obteve pelo menos 2 votos e adicionou a transação ao próprio ledger.

A V0 não fornece replicação real do livro-razão.

### Benchmark V0

```bash
go run benchmark_lightweight.go \
  [transactions] \
  [goroutines] \
  [lastID] \
  [testes]
```

Limitações históricas:

- a coleta de latência no benchmark está comentada;
- o TPS utiliza o número solicitado de transações;
- não há verificação robusta de `CONFIRMED`;
- não há reset automático entre repetições.

---

## V1 — blocos e replicação em memória

A V1 introduz:

- bloco gênese;
- estrutura `Block`;
- `PreviousHash`;
- hash SHA-256;
- validação da cadeia;
- detecção de IDs duplicados;
- quórum 2 de 3;
- replicação dos blocos para os validadores;
- uma transação por bloco;
- ledger mantido em memória em cada nó.

Os validadores verificam estrutura, índice, hash, `PreviousHash`, transação e duplicidade.

Não existe mais a espera artificial de 20 ms.

### Significado de CONFIRMED

Para prosseguir:

```text
ValidationVotes >= 2
```

Após o commit local, o bloco é enviado aos validadores.

A confirmação exige:

```text
Confirmations >= 2
```

ou seja:

```text
líder + pelo menos um validador
```

Se não houver replicação suficiente, o líder desfaz o commit local correspondente e retorna erro.

### Persistência

A V1 mantém o ledger em RAM. Ao reiniciar os processos, o conteúdo é perdido e a blockchain volta ao estado inicial.

### Benchmark V1

```bash
go run benchmark_lightweight.go \
  [transactions] \
  [goroutines] \
  [lastID] \
  [testes]
```

O benchmark:

- reseta os três nós antes de cada repetição;
- verifica `height = 1` e cadeia válida;
- encerra conexões HTTP ociosas;
- aguarda 5 s antes da medição;
- mede a latência da requisição até a resposta `CONFIRMED`;
- considera somente transações confirmadas;
- invalida a execução se houver falha.

---

## V2 — persistência e batching

A V2 é a versão mais recente preservada.

Características:

- blocos encadeados por SHA-256;
- armazenamento persistente com bbolt;
- índice persistente de TransactionID;
- ledger persistente em cada nó;
- quórum 2 de 3;
- replicação persistente;
- até 10 transações por bloco;
- timeout de formação de bloco de 2 s;
- reset manual;
- benchmark com geração de CSV.

Parâmetros:

```text
maxTransactionsPerBlock = 10
batchTimeout            = 2 s
quorum                  = 2
```

Dependência principal:

```text
go.etcd.io/bbolt v1.3.11
```

### CONFIRMED

Na V2, uma requisição só é aceita pelo benchmark como sucesso quando:

```text
Status == "CONFIRMED"
ValidationVotes >= 2
Confirmations >= 2
```

O bloco precisa atingir quórum de validação e persistência suficiente no líder e em pelo menos um validador.

### Reset

O benchmark V2 não reseta automaticamente a blockchain entre repetições.

No procedimento experimental utilizado, uma configuração corresponde a 50 repetições. Após o término das 50 repetições, era realizado um reset manual antes da configuração seguinte.

### Benchmark V2

```bash
go run benchmark_lightweight.go \
  [transactions] \
  [goroutines] \
  [lastID] \
  [testes] \
  [csv_opcional]
```

O CSV contém:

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

Os CSVs originais dos experimentos já realizados não foram preservados.

---

## Cenários

### Cenário 1

| Goroutines | Transações |
|---:|---:|
| 1 | 1.000 |
| 5 | 5.000 |
| 10 | 10.000 |

### Cenário 2

| Goroutines | Transações |
|---:|---:|
| 1 | 100 |
| 5 | 500 |
| 10 | 1.000 |
| 20 | 2.000 |
| 30 | 3.000 |
| 50 | 5.000 |

Cada configuração final utiliza 50 repetições.

---

## Falhas e comunicação

### V0

Se o líder não alcançar 2 votos, a transação não recebe `CONFIRMED`.

Como os validadores não mantêm o ledger, a confirmação da V0 não representa replicação persistente.

### V1

Se o quórum de validação não for atingido, o bloco é rejeitado.

Se o líder fizer o commit local mas nenhuma réplica confirmar, o commit local é desfeito.

### V2

A lógica mantém o requisito de pelo menos duas confirmações e utiliza persistência em disco.

O protótipo não implementa todos os mecanismos de uma blockchain de produção, como eleição dinâmica de líder e sincronização completa automática após partições prolongadas.

---

## Dados e rastreabilidade

Os resultados estão em:

```text
../../Data/
```

A correspondência entre versão, comando, reset e dados está em:

```text
Experimentos.md
```

Existe uma inconsistência sob investigação no conjunto V2 do Cenário 2 com 30 goroutines. Como o CSV original não foi preservado, essa configuração deve ser tratada como pendente de verificação até uma nova execução devidamente registrada.
