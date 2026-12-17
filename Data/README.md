# Dados Experimentais

Esta pasta contém os resultados produzidos pelas implementações avaliadas no projeto.

Os dados são mantidos separadamente do código para facilitar a correspondência entre:

```text
implementação → versão → configuração → execução → resultado
```

---

## Organização

Os dois cenários experimentais de uma mesma implementação são mantidos no mesmo arquivo de resultados.

Os conjuntos de dados devem ser identificados de acordo com a implementação e, no caso da blockchain leve, com a versão correspondente.

Exemplos de identificação:

```text
Permissionada
Agregada
Lightweight V0
Lightweight V1
Lightweight V2
```

---

## Repetições

Cada configuração final contém:

```text
50 repetições
```

A numeração `Teste 1/50` até `Teste 50/50` representa a ordem das repetições dentro daquela execução do benchmark.

Os resultados preservados incluem, quando disponíveis:

- TPS;
- latência média de confirmação;
- tempo de execução;
- número de transações confirmadas;
- throughput efetivo de leituras IoT;
- média;
- desvio-padrão amostral;
- intervalo de confiança de 95%.

---

## Cenários

### Cenário 1 — Cultivo extensivo

```text
1 goroutine   → 1.000
5 goroutines  → 5.000
10 goroutines → 10.000
```

### Cenário 2 — Pecuária inteligente

```text
1 goroutine   → 100
5 goroutines  → 500
10 goroutines → 1.000
20 goroutines → 2.000
30 goroutines → 3.000
50 goroutines → 5.000
```

Na solução agregada, deve-se distinguir o número de transações blockchain do número de leituras IoT representadas. Cada transação agregada representa 10 leituras.

---

## Métricas

### TPS

```text
TPS = transações confirmadas / tempo da execução
```

Nas versões experimentais mais recentes, uma repetição com falhas não deve ser incorporada às estatísticas finais.

### Latência de confirmação

A latência de confirmação representa o intervalo observado pelo cliente entre a submissão da requisição e a confirmação definida pela implementação.

A expressão utilizada na documentação é:

```text
latência de confirmação
```

### Throughput efetivo IoT

Para a configuração agregada:

```text
T_IoT = TPS × 10
```

---

## Dados brutos preservados e limitações

Os arquivos Markdown preservam os resultados individuais das repetições que permaneceram disponíveis após os experimentos.

Entretanto:

- os CSVs originais gerados pela V2 da blockchain leve não foram preservados;
- os logs brutos completos de terminal dos experimentos Fabric não foram preservados;
- o registro bruto de uma execução Fabric descartada por falta de espaço em disco também não foi preservado.

Esses arquivos não devem ser recriados posteriormente e apresentados como originais.

Caso uma configuração seja repetida, os novos resultados devem ser identificados explicitamente como uma nova execução.

---

## Observação sobre a V2 com 30 goroutines

O conjunto de resultados da V2 no Cenário 2 com 30 goroutines está sob verificação devido a uma inconsistência identificada entre TPS, latência média e o limite de concorrência do benchmark.

Como o CSV original dessa execução não foi preservado, a origem da inconsistência não pode ser determinada retrospectivamente apenas a partir dos registros atuais.

Uma eventual repetição dessa configuração deve preservar o CSV bruto e ser identificada como nova execução, sem substituir silenciosamente os dados anteriores.

---

## Preservação

Os arquivos de dados utilizados na análise devem permanecer imutáveis.

Quando for necessário corrigir formatação, recalcular estatísticas ou repetir uma configuração:

1. preserve o arquivo anterior;
2. gere um novo arquivo;
3. identifique a origem e a versão do código utilizada;
4. não apresente dados reconstruídos como dados brutos originais.

A rastreabilidade do código e dos comandos está documentada em:

```text
../Implementacoes/Fabric/Experimentos.md
../Implementacoes/Lightweight/Experimentos.md
```
