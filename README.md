# Avaliação Experimental de Estratégias de Escalabilidade para Blockchain e IoT em Fazendas Inteligentes

Este repositório contém os códigos, configurações, benchmarks e dados experimentais desenvolvidos para a avaliação de diferentes estratégias de integração entre **Blockchain e dispositivos IoT em cenários de agricultura inteligente**.

O objetivo principal é permitir a reprodução dos experimentos utilizados no trabalho, preservando tanto as implementações utilizadas originalmente quanto versões posteriores desenvolvidas durante a revisão e evolução do projeto.

---

## Implementações avaliadas

Foram estudadas três estratégias principais:

1. **Blockchain Permissionada com Hyperledger Fabric**
2. **Blockchain Permissionada com agregação de dados no gateway**
3. **Blockchain Leve desenvolvida em Go**

A implementação baseada em Hyperledger Fabric utiliza o `fabric-samples` como infraestrutura de execução.

A blockchain leve foi desenvolvida especificamente para este projeto e possui diferentes versões preservadas no repositório para documentar sua evolução.

---

## Estrutura do repositório

```text
.
├── Implementacoes/
│   ├── Fabric/
│   └── Lightweight/
│
├── Data/
│
├── Scripts/
│
└── README.md
```

### `Implementacoes/`

Contém o código das arquiteturas avaliadas.

```text
Implementacoes/
├── Fabric/
└── Lightweight/
```

A pasta `Fabric/` contém os arquivos desenvolvidos especificamente para:

- blockchain permissionada;
- blockchain permissionada com agregação no gateway.

A pasta `Lightweight/` contém as diferentes versões da blockchain leve:

```text
Lightweight/
├── V0/
├── V1/
└── V2/
```

Cada versão possui seu próprio README descrevendo arquitetura, armazenamento, confirmação, limitações e benchmark correspondente.

---

### `Data/`

Contém os resultados obtidos durante os experimentos.

Os dados são organizados por implementação e configuração experimental.

Quando disponíveis, são preservados:

- resultados individuais das repetições;
- TPS;
- latência de confirmação;
- tempos de execução;
- número de transações confirmadas;
- intervalos de confiança;
- registros de falhas experimentais;
- arquivos CSV gerados pelos benchmarks.

Os dados originais devem ser preservados sem alterações.

---

### `Scripts/`

Contém scripts auxiliares utilizados para:

- processamento dos resultados;
- cálculo de estatísticas;
- cálculo de intervalos de confiança de 95%;
- geração de tabelas;
- geração de gráficos utilizados na análise experimental.

---

# Blockchain Permissionada

A implementação permissionada utiliza **Hyperledger Fabric**.

São avaliadas duas formas de utilização da mesma infraestrutura.

## Permissionada sem agregação

Cada leitura IoT corresponde a uma transação blockchain:

```text
1 transação = 1 leitura IoT
```

## Permissionada com agregação

Um gateway agrega múltiplas leituras antes do envio para a blockchain.

Nos experimentos:

```text
1 transação = 10 leituras IoT
```

O gateway calcula informações agregadas como:

- média;
- valor mínimo;
- valor máximo;
- número de amostras.

A documentação completa de instalação, configuração e execução está disponível em:

```text
Implementacoes/Fabric/README.md
```

---

# Blockchain Leve

A blockchain leve foi implementada em Go e utiliza uma rede composta por:

```text
1 líder
2 validadores
```

O código foi desenvolvido progressivamente e três versões principais são preservadas.

## V0

Primeiro protótipo da solução.

Principais características:

- armazenamento simples em memória;
- votação 2 de 3;
- ausência de blocos encadeados;
- ausência de SHA-256;
- validadores sem cópia do ledger;
- espera artificial de validação.

Esta versão é mantida exclusivamente para rastreabilidade histórica.

## V1

Primeira versão que implementa efetivamente uma blockchain.

Principais características:

- blocos encadeados;
- SHA-256;
- bloco gênese;
- quórum 2 de 3;
- replicação para os validadores;
- validação real;
- ledger mantido em RAM;
- uma transação por bloco.

## V2

Versão mais recente.

Principais características:

- armazenamento persistente com bbolt;
- uma cópia persistente do ledger em cada nó;
- SHA-256;
- quórum 2 de 3;
- batching de transações;
- até 10 transações por bloco;
- `BatchTimeout = 2 s`;
- reset manual;
- persistência após reinicialização;
- geração de arquivos CSV pelos benchmarks.

A documentação detalhada de cada versão está disponível dentro de sua respectiva pasta.

---

# Cenários experimentais

Foram definidos dois cenários representativos de aplicações IoT em fazendas inteligentes.

## Cenário 1 — Cultivo extensivo

Representa aplicações com grande número de sensores e frequência de geração de dados baixa ou moderada.

Entre as configurações avaliadas estão:

```text
1 goroutine
5 goroutines
10 goroutines
```

---

## Cenário 2 — Pecuária inteligente

Representa aplicações com maior frequência de geração de dados e maior concorrência.

Foram utilizadas configurações progressivamente maiores, incluindo:

```text
1 goroutine
5 goroutines
10 goroutines
20 goroutines
30 goroutines
50 goroutines
```

As configurações exatas utilizadas em cada implementação devem ser consultadas nos dados experimentais e nos READMEs correspondentes.

---

# Repetições experimentais

Cada configuração utilizada na avaliação final é executada:

```text
50 vezes
```

Os resultados individuais são preservados para permitir o recálculo independente das métricas estatísticas.

---

# Métricas

As principais métricas analisadas são:

## TPS

Número de transações blockchain confirmadas por segundo:

```text
TPS =
transações confirmadas
----------------------
tempo de execução
```

---

## Latência de confirmação

Tempo decorrido entre o envio de uma transação e a confirmação utilizada pela respectiva implementação.

Sempre que aplicável, a métrica deve ser denominada:

```text
latência de confirmação
```

e não "tempo de autenticação".

---

## Throughput IoT

Representa a quantidade efetiva de leituras IoT processadas por segundo.

Para as implementações sem agregação:

```text
T_IoT = TPS
```

Na solução agregada:

```text
T_IoT = TPS × fator de agregação
```

Nos experimentos:

```text
fator de agregação = 10
```

---

# Estatísticas

Para as configurações finais com 50 repetições são calculados:

- média;
- desvio-padrão amostral;
- intervalo de confiança de 95%.

Para:

```text
n = 50
graus de liberdade = 49
```

é utilizado o valor crítico da distribuição t de Student correspondente ao intervalo bilateral de 95%.

---

# Preservação das versões

Uma preocupação importante deste repositório é preservar a correspondência entre:

```text
código
↓
configuração
↓
execução
↓
resultado experimental
```

Por esse motivo, versões antigas não devem ser sobrescritas por versões corrigidas.

A blockchain leve possui diretórios separados para V0, V1 e V2.

Resultados produzidos por uma versão devem ser identificados como pertencentes àquela versão específica.

---

# Dados experimentais

Os dados utilizados nas análises encontram-se em:

```text
Data/
```

Cada conjunto deve conter, quando disponível:

- identificação do cenário;
- número de transações;
- número de goroutines;
- número da repetição;
- TPS;
- latência média de confirmação;
- tempo total;
- número de transações confirmadas;
- número de falhas;
- estatísticas finais.

Consulte:

```text
Data/README.md
```

para detalhes.

---

# Falhas experimentais

Quando uma execução apresentou falha relevante, o registro correspondente deve ser preservado sempre que disponível.

Exemplos incluem:

- indisponibilidade de nós;
- timeout;
- falha de comunicação;
- falha de container;
- interrupção do orderer;
- execução invalidada pelo benchmark.

Resultados provenientes de execuções incompletas ou inválidas não devem ser misturados às repetições consideradas válidas.

---

# Reprodutibilidade

Os resultados dependem do ambiente de execução, incluindo:

- CPU;
- memória RAM;
- armazenamento;
- sistema operacional;
- WSL2;
- Docker;
- versões do Go;
- versões do Hyperledger Fabric;
- carga concorrente no sistema.

Diferenças nos valores absolutos de TPS e latência podem ocorrer em outro hardware.

Para reproduzir os resultados com maior fidelidade, recomenda-se utilizar:

1. a mesma versão do código;
2. os mesmos parâmetros;
3. as mesmas versões das dependências;
4. a mesma quantidade de repetições;
5. configuração de hardware e software tão próxima quanto possível da utilizada nos experimentos.

---

# Organização da documentação

A documentação está dividida entre os diferentes níveis do projeto:

```text
README.md
    → visão geral do projeto

Implementacoes/README.md
    → visão geral das implementações

Implementacoes/Fabric/README.md
    → Hyperledger Fabric

Implementacoes/Lightweight/V0/README.md
    → blockchain leve V0

Implementacoes/Lightweight/V1/README.md
    → blockchain leve V1

Implementacoes/Lightweight/V2/README.md
    → blockchain leve V2

Data/README.md
    → dados experimentais
```

Essa separação permite preservar o histórico do projeto sem misturar versões ou resultados produzidos por implementações diferentes.
