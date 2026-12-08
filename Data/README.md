# Dados Experimentais

Esta pasta contém os dados produzidos durante os experimentos das diferentes implementações avaliadas no projeto.

O objetivo desta organização é preservar os resultados individuais das execuções e permitir que as estatísticas, tabelas e gráficos possam ser reproduzidos independentemente.

---

# 1. Estrutura

Uma organização recomendada é:

```text
Data/
├── Permissionada/
├── Agregada/
├── Lightweight/
│   ├── V0/
│   ├── V1/
│   └── V2/
│
├── Falhas/
└── README.md
```

Dependendo da origem dos arquivos, podem existir resultados em:

```text
.md
.csv
.txt
.log
```

---

# 2. Permissionada

A pasta:

```text
Permissionada/
```

contém os resultados da blockchain permissionada baseada em Hyperledger Fabric.

Cada transação corresponde a uma leitura IoT:

```text
1 transação = 1 leitura IoT
```

Os resultados podem incluir:

- TPS;
- latência de confirmação;
- tempo total;
- quantidade de transações confirmadas;
- goroutines;
- número de transações;
- número da repetição.

---

# 3. Agregada

A pasta:

```text
Agregada/
```

contém os resultados do experimento com agregação no gateway.

Nos experimentos:

```text
10 leituras IoT
        ↓
1 transação blockchain
```

Assim, além do TPS blockchain, pode ser calculado o throughput efetivo de leituras IoT:

```text
T_IoT = TPS × 10
```

Os dados devem preservar o fator de agregação utilizado durante cada execução.

---

# 4. Lightweight

Os resultados da blockchain leve devem ser separados pela versão do código.

```text
Lightweight/
├── V0/
├── V1/
└── V2/
```

Essa separação é necessária porque as três versões possuem comportamentos diferentes.

Entre as mudanças estão:

- existência ou não de blocos;
- SHA-256;
- replicação;
- persistência;
- quantidade de transações por bloco;
- política de reset;
- medição de latência;
- forma de cálculo do TPS.

Resultados de versões diferentes não devem ser combinados em um mesmo conjunto experimental sem identificação explícita.

---

# 5. Repetições

As configurações finais dos experimentos são executadas:

```text
50 vezes
```

Sempre que possível, os dados individuais das 50 repetições devem ser preservados.

Um conjunto de resultados deve permitir recuperar, para cada repetição:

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

Nem todas as versões antigas produzem automaticamente todos esses campos.

Nesse caso, deve-se preservar a saída original disponível, sem tentar preencher posteriormente informações que não foram registradas.

---

# 6. Dados brutos

Arquivos contendo a saída direta do benchmark devem ser tratados como **dados brutos**.

Exemplos:

```text
Teste 1/50 | TPS: ... | Latência média de confirmação: ...
Teste 2/50 | TPS: ... | Latência média de confirmação: ...
...
Teste 50/50 | TPS: ... | Latência média de confirmação: ...
```

Esses arquivos não devem ser sobrescritos após a execução.

Caso seja necessário corrigir formatação, gerar tabelas ou converter os resultados, deve-se criar um novo arquivo derivado.

---

# 7. Dados processados

Resultados calculados a partir dos dados brutos podem ser armazenados separadamente.

Exemplos:

```text
processed/
summary/
tables/
```

Dados processados podem incluir:

- média de TPS;
- desvio-padrão;
- IC95%;
- média da latência;
- tabelas comparativas;
- dados preparados para gráficos.

É recomendável manter clara a relação entre o arquivo processado e o arquivo bruto que o originou.

---

# 8. Métricas

## TPS

TPS representa:

```text
transações confirmadas
----------------------
tempo da execução
```

Nas versões mais recentes dos benchmarks, apenas transações efetivamente confirmadas são consideradas no numerador.

---

## Latência de confirmação

Corresponde ao intervalo entre o envio da transação e a resposta considerada confirmação pela implementação.

Essa métrica deve ser denominada:

```text
latência de confirmação
```

quando esse for efetivamente o intervalo medido.

---

## Throughput IoT

Nas soluções sem agregação:

```text
T_IoT = TPS
```

Na solução agregada:

```text
T_IoT = TPS × 10
```

---

# 9. Estatísticas

Os experimentos finais utilizam:

```text
n = 50 repetições
```

São calculados:

- média;
- desvio-padrão amostral;
- intervalo de confiança bilateral de 95%.

Para 50 amostras:

```text
graus de liberdade = 49
```

e é utilizado o valor crítico correspondente da distribuição t de Student.

Os scripts ou programas responsáveis por esses cálculos devem ser preservados na pasta:

```text
../Scripts/
```

---

# 10. Cenários

Os resultados são divididos em dois cenários experimentais.

Os dados dos **Cenários 1 e 2 são armazenados no mesmo arquivo de resultados de cada implementação**, identificados por seções internas.

## Cenário 1 — Cultivo extensivo

Configurações incluem cargas menores e intermediárias, como:

```text id="kq3mda"
1 goroutine
5 goroutines
10 goroutines
```

## Cenário 2 — Pecuária inteligente

Inclui níveis adicionais de concorrência, podendo utilizar:

```text id="ddrjwa"
1 goroutine
5 goroutines
10 goroutines
20 goroutines
30 goroutines
50 goroutines
```

Os valores exatos utilizados em cada configuração são registrados dentro do arquivo de resultados correspondente.

---

# 11. Nomenclatura recomendada

Cada arquivo reúne os resultados dos dois cenários experimentais da respectiva implementação.

Os nomes utilizados são:

```text id="1pcc89"
permissionada.md
agregada.md

lightweight_v0.md
lightweight_v1.md
lightweight_v2.md
```

Dentro de cada arquivo, os resultados são separados por seções correspondentes ao **Cenário 1** e ao **Cenário 2**.

---

# 12. Falhas experimentais

A pasta:

```text
Falhas/
```

deve preservar registros de execuções que não foram consideradas válidas, sempre que esses registros estiverem disponíveis.

Podem ser armazenados:

```text
.log
.txt
.md
```

Exemplos de falhas:

- timeout;
- node indisponível;
- erro de comunicação;
- container encerrado;
- falha do orderer;
- número de confirmações inferior ao esperado;
- interrupção manual da execução.

Um exemplo de organização:

```text
Falhas/
├── fabric_orderer_failure.log
└── README.md
```

---

# 13. Execuções inválidas

Uma execução que apresentou falha não deve ser silenciosamente removida do histórico caso o registro esteja disponível.

Entretanto, seus valores não devem ser misturados às 50 repetições válidas utilizadas no cálculo final.

O procedimento recomendado é:

```text
execução inválida
        ↓
preserva log
        ↓
identifica motivo
        ↓
repete configuração
        ↓
utiliza apenas 50 execuções válidas nas estatísticas finais
```

---

# 14. Preservação dos dados

Os dados brutos utilizados no trabalho devem permanecer imutáveis.

Evite:

```text
editar valores manualmente;
substituir resultados antigos;
apagar execuções problemáticas sem registro;
misturar resultados de versões diferentes.
```

Caso seja necessário gerar uma versão corrigida ou processada:

```text
arquivo original
      ↓
permanece preservado

novo arquivo
      ↓
recebe os ajustes necessários
```

---

# 15. Relação com as implementações

Cada conjunto de dados deve ser associado à versão de código que o produziu.

A correspondência esperada é:

```text
Data/Permissionada/
    ↔ Implementacoes/Fabric/

Data/Agregada/
    ↔ Implementacoes/Fabric/

Data/Lightweight/V0/
    ↔ Implementacoes/Lightweight/V0/

Data/Lightweight/V1/
    ↔ Implementacoes/Lightweight/V1/

Data/Lightweight/V2/
    ↔ Implementacoes/Lightweight/V2/
```

Isso evita que resultados produzidos por uma implementação sejam associados incorretamente a outra.

---

# 16. Reprodução

Para reproduzir um resultado específico:

1. identifique o arquivo de dados;
2. verifique a implementação correspondente;
3. utilize a versão exata do código;
4. utilize o mesmo número de transações;
5. utilize o mesmo número de goroutines;
6. utilize o mesmo número de repetições;
7. utilize os mesmos parâmetros de rede;
8. execute os scripts estatísticos correspondentes.

Os resultados absolutos podem variar de acordo com o hardware e o ambiente de execução, mas a estrutura dos testes deve permanecer reproduzível.
