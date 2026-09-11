# Análise de Soluções de Escalabilidade da Blockchain para Fazendas Inteligentes baseadas em IoT

Este repositório contém os códigos e instruções utilizados no trabalho **"Análise de Soluções de Escalabilidade da Blockchain para Fazendas Inteligentes baseadas em IoT"**, desenvolvido no contexto de uma Iniciação Científica na Universidade Federal do ABC (UFABC).

O projeto investiga diferentes estratégias para melhorar a escalabilidade da integração entre **Blockchain e Internet das Coisas (IoT)** em aplicações de Fazendas Inteligentes.

São avaliadas três arquiteturas:

1. **Blockchain Permissionada** utilizando Hyperledger Fabric;
2. **Blockchain Permissionada com agregação de dados**, utilizando um gateway para consolidar múltiplas leituras IoT antes do registro na blockchain;
3. **Blockchain Leve (Lightweight Blockchain)**, desenvolvida especificamente para este trabalho em Go.

As arquiteturas são avaliadas em dois cenários de geração de dados:

- **Cultivo extensivo inteligente**;
- **Pecuária inteligente**.

As principais métricas analisadas são:

- **Taxa de Transações por Segundo (TPS)**;
- **Tempo médio de autenticação por transação**.

---

## Estrutura do repositório

```text
│
├── README.md
│
├── fabric-samples/
│   └── README.md
│
└── lightweight/
    └── README.md
```

### `fabric-samples/`

Contém os arquivos desenvolvidos para os experimentos utilizando **Hyperledger Fabric**, incluindo os chaincodes e programas de benchmark.

Essa pasta depende da instalação do repositório oficial `fabric-samples` do Hyperledger Fabric. Os arquivos e scripts pertencentes originalmente ao projeto Hyperledger não são reproduzidos neste repositório.

Consulte [`fabric-samples/README.md`](./fabric-samples/README.md) para as instruções específicas.

### `lightweight/`

Contém a implementação da **Blockchain Leve** e o programa utilizado para executar os benchmarks.

Consulte [`lightweight/README.md`](./lightweight/README.md) para as instruções específicas.

---

# 1. Arquiteturas avaliadas

## 1.1 Blockchain Permissionada

A primeira arquitetura utiliza o **Hyperledger Fabric** como plataforma de blockchain permissionada.

A rede é composta por organizações e peers responsáveis pelo processamento e validação das transações. Os sensores IoT são representados pelos programas de benchmark, que enviam os dados para a infraestrutura blockchain.

O fluxo geral é:

```text
Sensores IoT
     │
     ▼
Programa de benchmark
     │
     ▼
Hyperledger Fabric
     │
     ├── Endosso
     ├── Ordenação
     ├── Validação
     └── Registro no ledger
```

Essa arquitetura representa o cenário no qual cada leitura dos sensores é enviada individualmente para a blockchain.

---

## 1.2 Blockchain Permissionada com agregação

A segunda arquitetura utiliza a mesma infraestrutura Hyperledger Fabric, mas adiciona uma etapa de processamento no gateway.

Em vez de registrar cada leitura individualmente, o gateway reúne um conjunto de leituras e envia uma única transação contendo informações agregadas.

Neste trabalho, cada transação agregada representa **10 leituras IoT**.

O fluxo é:

```text
Sensores IoT
     │
     ▼
Gateway
     │
     ├── Agregação
     ├── Média
     ├── Mínimo
     ├── Máximo
     └── Quantidade de amostras
     │
     ▼
Hyperledger Fabric
     │
     ▼
Ledger
```

Essa abordagem reduz a quantidade de transações blockchain necessárias para representar um determinado conjunto de leituras.

**Importante:** a agregação não aumenta o TPS da blockchain em si. Ela aumenta a quantidade de leituras IoT representadas por cada transação blockchain.

---

## 1.3 Blockchain Leve

A terceira arquitetura consiste em uma implementação simplificada de blockchain desenvolvida em **Go** especificamente para este trabalho.

A implementação é executada em nós simulados por contêineres Docker e utiliza mecanismos simplificados de validação e propagação dos registros.

O objetivo é avaliar o desempenho que pode ser obtido por uma arquitetura com menor complexidade computacional do que uma plataforma permissionada completa.

```text
Sensores IoT
     │
     ▼
Benchmark
     │
     ▼
Nó Blockchain
     │
     ├── Validação
     ├── Registro
     └── Propagação
     │
     ▼
Outros nós
```

A implementação leve possui características diferentes da infraestrutura do Hyperledger Fabric. Portanto, os resultados de desempenho devem ser interpretados considerando também as diferenças de mecanismos de segurança, autenticação, consenso e validação entre as arquiteturas.

---

# 2. Cenários experimentais

## Cultivo extensivo inteligente

Representa uma fazenda com grande quantidade de sensores distribuídos espacialmente.

Os dispositivos realizam leituras periódicas de variáveis ambientais e agrícolas, resultando em grande quantidade de dispositivos, porém com menor frequência individual de transmissão.

Para esse cenário foram avaliadas:

```text
1 goroutine
5 goroutines
10 goroutines
```

---

## Pecuária inteligente

Representa um ambiente com menor quantidade de dispositivos, porém com maior frequência de geração de dados.

Foram avaliadas:

```text
1 goroutine
5 goroutines
10 goroutines
20 goroutines
30 goroutines
50 goroutines
```

As `goroutines` são utilizadas para representar diferentes níveis de concorrência na geração e envio das transações.

---

# 3. Requisitos gerais

Para reproduzir os experimentos são necessários:

- Ubuntu/WSL;
- Docker;
- Docker Compose;
- Go;
- Git;
- Hyperledger Fabric e `fabric-samples` para as duas arquiteturas permissionadas.

A implementação da Blockchain Leve possui requisitos próprios descritos em [`lightweight/README.md`](./lightweight/README.md).

---

# 4. Reprodução dos experimentos

A reprodução deve ser realizada separadamente para cada arquitetura.

## Hyperledger Fabric

Entre na pasta:

```bash
cd fabric-samples
```

A configuração detalhada da rede, instalação do chaincode e execução dos benchmarks está disponível em:

[`fabric-samples/README.md`](./fabric-samples/README.md)

Os dois experimentos realizados sobre o Fabric são:

```text
Blockchain Permissionada
Blockchain Permissionada + Gateway de Agregação
```

---

## Blockchain Leve

Entre na pasta:

```bash
cd lightweight
```

As instruções para iniciar os nós, executar os benchmarks e consultar os dados estão disponíveis em:

[`lightweight/README.md`](./lightweight/README.md)

---

# 5. Execução dos benchmarks

Os programas de benchmark recebem parâmetros para controlar a quantidade de transações, o nível de concorrência e o número de repetições.

De forma geral:

```text
[transações] [goroutines] [últimoID] [quantidade de testes]
```

Na implementação com agregação existe ainda um parâmetro adicional:

```text
[leituras por agregação]
```

Exemplo:

```bash
go run codigo_IoT_permissionada.go 1000 10 0 50
```

Os valores específicos utilizados nos experimentos estão descritos nos respectivos READMEs.

---

# 6. Repetições e tratamento estatístico

Cada configuração experimental é executada **50 vezes**.

Os resultados são posteriormente utilizados para calcular:

- média;
- desvio padrão;

Essa repetição busca reduzir a influência de variações ocasionais do ambiente computacional e permitir uma avaliação estatística do desempenho das arquiteturas.

---

# 7. Métricas

## TPS

A Taxa de Transações por Segundo representa a quantidade média de transações processadas por segundo durante a execução do experimento.

```text
TPS = número de transações / tempo total de execução
```

Quanto maior o TPS, maior a capacidade de processamento transacional observada no experimento.

## Tempo médio de autenticação

Representa o tempo médio associado ao processamento de autenticação de uma transação, expresso em milissegundos.

Quanto menor o valor, menor é a latência observada para essa etapa.

---

# 8. Observação sobre os resultados

Os resultados das arquiteturas não devem ser interpretados apenas pela comparação direta de TPS.

No caso da solução com agregação, uma única transação blockchain representa múltiplas leituras IoT. Assim, além do TPS blockchain, deve-se considerar a quantidade de dados IoT representada por cada transação.

Na configuração utilizada neste trabalho:

```text
1 transação blockchain = 10 leituras IoT
```

Portanto, caso uma arquitetura processe uma quantidade semelhante de transações por segundo, a solução com agregação pode representar uma quantidade significativamente maior de leituras IoT por segundo.

---

# 9. Reprodutibilidade

Os experimentos foram desenvolvidos para serem executados em ambiente local utilizando Docker, permitindo reproduzir as diferentes arquiteturas em um ambiente controlado.

Para obter resultados comparáveis, recomenda-se:

1. utilizar as versões das ferramentas especificadas nos READMEs;
2. executar as arquiteturas em condições computacionais semelhantes;
3. realizar todas as repetições previstas;
4. evitar outros processos computacionalmente intensivos durante os testes;
5. utilizar os mesmos parâmetros de carga utilizados no experimento original.

---

# 10. Organização dos códigos

Os códigos específicos de cada arquitetura possuem documentação própria.

- [Experimentos com Hyperledger Fabric](./fabric-samples/README.md)
- [Experimentos com Blockchain Leve](./lightweight/README.md)

Este README fornece apenas a visão geral do projeto e o relacionamento entre as três arquiteturas.
