# Rastreabilidade dos Experimentos — Blockchain Leve

Este documento registra a correspondência entre as versões V0, V1 e V2, os respectivos benchmarks, os comandos utilizados e o comportamento de reset.

---

## 1. Versões

### V0

```text
Implementacoes/Lightweight/V0/
```

Arquivos principais:

```text
main.go
benchmark_lightweight.go
```

Características experimentais relevantes:

- sem blocos encadeados;
- sem SHA-256;
- sem replicação real do ledger;
- espera artificial de 20 ms nos validadores;
- latência do benchmark original comentada;
- TPS calculado com o número solicitado de transações.

### V1

```text
Implementacoes/Lightweight/V1/
```

Arquivos principais:

```text
main.go
benchmark_lightweight.go
```

Características:

- blocos;
- SHA-256;
- `PreviousHash`;
- bloco gênese;
- ledger replicado em RAM;
- quórum 2/3;
- uma transação por bloco;
- sem espera artificial de 20 ms.

### V2

```text
Implementacoes/Lightweight/V2/
```

Arquivos principais:

```text
main.go
benchmark_lightweight.go
go.mod
go.sum
```

Características:

- persistência em bbolt;
- replicação persistente;
- até 10 transações por bloco;
- timeout de 2 s;
- reset manual;
- CSV de resultados.

Dependência:

```text
go.etcd.io/bbolt v1.3.11
```

---

## 2. Correspondência com os dados

```text
dados V0 ↔ Implementacoes/Lightweight/V0/
dados V1 ↔ Implementacoes/Lightweight/V1/
dados V2 ↔ Implementacoes/Lightweight/V2/
```

Resultados de versões diferentes não devem ser combinados sem identificação explícita.

---

## 3. Cenários

### Cenário 1

| Goroutines | Transações | Repetições |
| ---------: | ---------: | ---------: |
|          1 |      1.000 |         50 |
|          5 |      5.000 |         50 |
|         10 |     10.000 |         50 |

### Cenário 2

| Goroutines | Transações | Repetições |
| ---------: | ---------: | ---------: |
|          1 |        100 |         50 |
|          5 |        500 |         50 |
|         10 |      1.000 |         50 |
|         20 |      2.000 |         50 |
|         30 |      3.000 |         50 |
|         50 |      5.000 |         50 |

---

## 4. Comando V0

```bash
go run benchmark_lightweight.go \
  [transactions] \
  [goroutines] \
  [lastID] \
  50
```

A V0 não realiza reset automático entre as repetições.

O benchmark V0 não deve ser utilizado para justificar resultados de latência das versões posteriores.

---

## 5. Comando V1

```bash
go run benchmark_lightweight.go \
  [transactions] \
  [goroutines] \
  [lastID] \
  50
```

Antes de cada repetição, o benchmark:

1. solicita reset;
2. verifica os três nós;
3. exige `height = 1`;
4. exige cadeia válida;
5. fecha conexões ociosas;
6. aguarda 5 s;
7. inicia a medição.

O reset e o período de 5 s não entram no tempo experimental.

---

## 6. Comando V2

```bash
go run benchmark_lightweight.go \
  [transactions] \
  [goroutines] \
  [lastID] \
  50 \
  [csv_opcional]
```

Exemplo para 30 goroutines no Cenário 2:

```bash
go run benchmark_lightweight.go 3000 30 0 50 lightweight_c2_g30.csv
```

O valor de `lastID` deve ser ajustado caso o ledger já contenha IDs anteriores.

O benchmark não faz reset automático entre as 50 repetições.

Dentro da mesma execução, utiliza IDs inéditos para cada repetição.

---

## 7. Procedimento de reset utilizado na V2

```text
executa configuração
        ↓
Teste 1/50
...
Teste 50/50
        ↓
fim do comando
        ↓
reset manual
        ↓
próxima configuração
```

Portanto:

- não havia reset entre as repetições 1 a 50;
- havia reset depois que a configuração completa terminava;
- a próxima configuração começava após esse reset.

---

## 8. Confirmação

### V0

`CONFIRMED` significa que o líder alcançou pelo menos dois votos e armazenou a transação no próprio ledger.

Os validadores não registram a transação.

### V1

Para confirmação:

```text
ValidationVotes >= 2
Confirmations >= 2
```

O bloco deve existir no líder e em pelo menos um validador.

### V2

O benchmark só contabiliza uma transação quando:

```text
Status == "CONFIRMED"
ValidationVotes >= 2
Confirmations >= 2
```

O TPS utiliza apenas as transações aceitas por esse critério.

---

## 9. Latência

### V0

A coleta de latência no benchmark histórico está comentada.

### V1 e V2

A medição começa imediatamente antes da requisição HTTP ao líder e termina após a resposta de confirmação utilizada pelo benchmark.

Somente transações consideradas confirmadas entram no cálculo da latência média.

---

## 10. CSVs originais

A V2 possui suporte para salvar CSV após as repetições.

Os CSVs originais dos experimentos já executados não foram preservados.

Os arquivos de resultados que permaneceram disponíveis estão em:

```text
Data/
```

Arquivos gerados posteriormente não devem ser apresentados como os CSVs originais.

---

## 11. Configuração V2 com 30 goroutines

Foi identificada uma inconsistência no conjunto do Cenário 2 com 30 goroutines.

Exemplo observado:

```text
TPS = 291,982
latência média = 111,527 ms
```

O produto aproximado:

```text
TPS × latência(s) ≈ 32,56
```

ultrapassa o limite de 30 requisições concorrentes imposto pelo modelo do benchmark baseado em lotes com `wg.Wait()`.

Como o CSV original não foi preservado, não é possível determinar retrospectivamente se a origem foi transcrição, mistura de saídas ou outra divergência de execução.

Essa configuração deve ser repetida com preservação do CSV bruto antes de ser considerada verificada.

---

## 12. Falhas

Não houve execuções com falha incorporadas aos resultados finais da blockchain leve.

Uma eventual execução interrompida ou inválida deve ser preservada separadamente e não incorporada às 50 repetições válidas.

---

## 13. Commit do repositório

Após consolidar os arquivos finais:

```bash
git rev-parse HEAD
```

Registrar aqui:

```text
Commit IC-Blockchain da versão documentada:
<preencher com o hash do commit final>
```

Isso complementa a identificação por diretório `V0`, `V1` e `V2`.
