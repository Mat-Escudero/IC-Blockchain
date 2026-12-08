# Implementações

Esta pasta contém as implementações utilizadas nos experimentos do projeto.

As soluções são organizadas em dois grupos principais:

```text
Implementacoes/
├── Fabric/
└── Lightweight/
```

A documentação específica de instalação, arquitetura, execução e limitações encontra-se dentro de cada diretório.

---

# 1. Hyperledger Fabric

A pasta:

```text
Fabric/
```

contém os códigos desenvolvidos para os experimentos baseados em **Hyperledger Fabric**.

São avaliadas duas arquiteturas utilizando a mesma infraestrutura.

## 1.1 Blockchain Permissionada

Cada leitura produzida por um dispositivo IoT é enviada individualmente para a blockchain.

```text
1 transação blockchain = 1 leitura IoT
```

Os principais componentes desenvolvidos para essa implementação incluem:

- chaincode para armazenamento das leituras;
- benchmark para geração de transações;
- código de medição de TPS e latência de confirmação.

---

## 1.2 Blockchain Permissionada com agregação

Utiliza a mesma rede Hyperledger Fabric, mas adiciona uma camada de pré-processamento no gateway.

O gateway agrega:

```text
10 leituras IoT
```

antes de gerar uma transação blockchain.

Assim:

```text
1 transação blockchain = 10 leituras IoT
```

O gateway calcula informações como:

- média;
- valor mínimo;
- valor máximo;
- número de amostras.

Essa solução permite avaliar o impacto da redução da quantidade de transações enviadas à blockchain.

---

## 1.3 Infraestrutura Fabric

O projeto utiliza o `fabric-samples` oficial como infraestrutura de referência.

Os arquivos originais do Hyperledger Fabric não são duplicados nesta pasta.

São mantidos no repositório apenas os componentes específicos desenvolvidos para o experimento, como:

```text
chaincode/
benchmark/
scripts auxiliares
configurações
```

Para instruções completas de instalação e execução, consulte:

```text
Fabric/README.md
```

---

# 2. Blockchain Leve

A pasta:

```text
Lightweight/
```

contém a blockchain leve implementada em Go especificamente para este projeto.

Por razões de rastreabilidade e reprodutibilidade, versões anteriores não são sobrescritas.

A estrutura recomendada é:

```text
Lightweight/
├── V0/
│   ├── main.go
│   ├── benchmark_lightweight.go
│   └── README.md
│
├── V1/
│   ├── main.go
│   ├── benchmark_lightweight.go
│   └── README.md
│
└── V2/
    ├── main.go
    ├── benchmark_lightweight.go
    ├── README.md
    ├── go.mod
    └── go.sum
```

---

# 3. Versões da blockchain leve

## V0 — protótipo inicial

A V0 representa a primeira implementação experimental.

Características principais:

- três nós;
- um líder;
- dois validadores;
- votação 2/3;
- transações mantidas em RAM;
- ausência de blocos;
- ausência de SHA-256;
- ausência de replicação real do ledger;
- espera artificial de validação de 20 ms.

Essa versão é preservada para registrar o estado inicial do protótipo.

---

## V1 — blockchain encadeada em memória

A V1 introduz os principais elementos de uma blockchain.

Características:

- estrutura de blocos;
- bloco gênese;
- SHA-256;
- `PreviousHash`;
- validação da cadeia;
- detecção de TransactionIDs duplicados;
- quórum 2/3;
- replicação dos blocos para os validadores;
- um bloco por transação;
- ledger integralmente mantido em RAM.

Os validadores mantêm sua própria cópia do ledger, porém essas cópias são perdidas ao reiniciar os processos.

---

## V2 — persistência e batching

A V2 corresponde à versão mais recente.

Principais alterações:

- armazenamento persistente em bbolt;
- ledger separado em cada nó;
- persistência após restart;
- índice persistente por TransactionID;
- batching;
- até 10 transações por bloco;
- timeout de formação de bloco de 2 segundos;
- replicação persistente;
- reset somente quando solicitado explicitamente;
- CSV dos resultados experimentais.

Na V2:

```text
MaxTransactionsPerBlock = 10
BatchTimeout = 2 s
```

Esses valores foram adotados para aproximar a política de formação de blocos da configuração utilizada no experimento Fabric.

---

# 4. Rede lightweight

As versões V1 e V2 utilizam conceitualmente:

```text
node1
  └── líder

node2
  └── validador

node3
  └── validador
```

O quórum é:

```text
2 de 3
```

A confirmação exige pelo menos o líder e um validador.

A semântica exata de confirmação varia entre as versões e está documentada em cada README.

---

# 5. Versionamento

Cada versão deve ser tratada como uma implementação experimental independente.

Não se deve substituir:

```text
V0 → V1
```

ou:

```text
V1 → V2
```

dentro do mesmo diretório sem preservar o código anterior.

Isso é necessário porque alterações entre versões modificam:

- armazenamento;
- persistência;
- formação de blocos;
- replicação;
- latência;
- throughput;
- política de reset;
- comportamento diante de falhas.

Consequentemente, resultados obtidos com uma versão não devem ser atribuídos a outra.

---

# 6. Benchmarks

Cada implementação possui o benchmark correspondente à versão utilizada.

Os benchmarks recebem parâmetros como:

```text
número de transações
número de goroutines
último TransactionID
quantidade de repetições
```

Algumas versões também permitem informar o arquivo CSV de saída.

Consulte o README da implementação correspondente antes de executar um benchmark.

---

# 7. Dados experimentais

Os resultados obtidos pelas implementações são armazenados fora desta pasta, em:

```text
../Data/
```

Essa separação evita misturar:

```text
código-fonte
```

com:

```text
resultados experimentais
```

Os dados devem indicar claramente qual implementação e versão foram utilizadas.

Por exemplo:

```text
Permissionada
Agregada
Lightweight_V0
Lightweight_V1
Lightweight_V2
```

---

# 8. Relação entre código e resultados

Para garantir a reprodutibilidade, cada conjunto de resultados deve estar associado a:

- implementação;
- versão do código;
- cenário;
- número de transações;
- goroutines;
- número de repetições;
- configuração da rede.

A documentação da pasta `Data/` descreve a organização utilizada para preservar essas informações.

---

# 9. Documentação específica

Consulte:

```text
Fabric/README.md
```

para detalhes sobre:

- obtenção do `fabric-samples`;
- criação da rede;
- deploy do chaincode;
- configuração da Org1;
- execução dos benchmarks;
- limpeza do World State;
- consulta do ledger.

Para a blockchain leve, consulte:

```text
Lightweight/V0/README.md
Lightweight/V1/README.md
Lightweight/V2/README.md
```

Cada documento descreve a arquitetura e as limitações específicas daquela versão.
