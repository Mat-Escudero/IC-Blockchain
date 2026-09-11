# Blockchain Leve — Experimentos IoT

Esta pasta contém a implementação experimental de uma **Blockchain Leve (Lightweight Blockchain)** desenvolvida em Go para avaliar uma alternativa de menor complexidade computacional à utilização de plataformas de blockchain permissionadas tradicionais em aplicações IoT agrícolas.

A implementação é utilizada nos mesmos dois cenários experimentais do projeto:

- cultivo extensivo inteligente;
- pecuária inteligente.

---

# 1. Estrutura

A implementação está organizada em duas partes principais:

```text
lightweight/
│
├── Node/
│   ├── ...
│   └── docker-compose.yml
│
└── Benchmark/
    ├── benchmark_lightweight.go
    └── ...
```

### `Node`

Contém os nós da blockchain e os arquivos necessários para executá-los em contêineres Docker.

### `Benchmark`

Contém o programa responsável por gerar as transações e medir o desempenho da blockchain.

---

# 2. Requisitos

São necessários:

- Ubuntu ou WSL2;
- Docker;
- Docker Compose;
- Go;
- Git.

Verifique as instalações:

```bash
docker --version
docker compose version
go version
```

O Docker deve estar em execução antes de iniciar os nós.

---

# 3. Inicialização dos nós

Abra um terminal Ubuntu e entre na pasta dos nós:

```bash
cd lightweight/Node
```

Antes de iniciar uma nova execução, encerre contêineres anteriores:

```bash
docker-compose down
```

Em seguida, construa as imagens e inicie os nós:

```bash
docker-compose up --build
```

Os contêineres permanecerão em execução enquanto o terminal estiver ativo.

---

# 4. Verificação da blockchain

Com os nós em execução, é possível consultar as transações armazenadas por meio da API HTTP.

Para consultar todas as transações:

```bash
curl http://localhost:8001/getAll
```

Para consultar uma transação específica:

```bash
curl http://localhost:8001/get?id=data1
```

Substitua `data1` pelo identificador da transação desejada.

---

# 5. Limpeza da blockchain

Para limpar os dados utilizados durante os experimentos, utilize:

```bash
curl -X POST http://localhost:8001/reset
```

Essa operação reinicializa os dados armazenados pela implementação experimental.

---

# 6. Execução do benchmark

Abra outro terminal Ubuntu, mantendo os nós em execução no primeiro terminal.

Entre na pasta do benchmark:

```bash
cd lightweight/Benchmark
```

Execute:

```bash
go run benchmark_lightweight.go \
  [transações] \
  [goroutines] \
  [últimoID] \
  [quantidade testes]
```

Exemplo:

```bash
go run benchmark_lightweight.go 1000 10 0 50
```

Os parâmetros são:

| Parâmetro           | Descrição                                     |
| ------------------- | --------------------------------------------- |
| `transações`        | Número de transações executadas em cada teste |
| `goroutines`        | Número de execuções concorrentes              |
| `últimoID`          | Identificador utilizado pelo benchmark        |
| `quantidade testes` | Número de repetições                          |

---

# 7. Cenários experimentais

## Cenário 1 — Cultivo extensivo

Utilize:

```text
1 goroutine
5 goroutines
10 goroutines
```

Esse cenário representa uma grande quantidade de sensores distribuídos com menor frequência individual de transmissão.

---

## Cenário 2 — Pecuária

Utilize:

```text
1 goroutine
5 goroutines
10 goroutines
20 goroutines
30 goroutines
50 goroutines
```

Esse cenário representa uma carga transacional mais intensa.

---

# 8. Repetições

Cada configuração experimental deve ser executada:

```text
50 vezes
```

Os resultados são posteriormente utilizados para calcular:

- média;
- desvio padrão;

---

# 9. Métricas

O benchmark avalia principalmente:

## TPS

Taxa de Transações por Segundo.

```text
TPS = número de transações / tempo total
```

Quanto maior o valor, maior a quantidade de transações processadas por segundo no experimento.

## Tempo médio de autenticação

Tempo médio associado ao processamento de uma transação, expresso em milissegundos.

Quanto menor o valor, menor o tempo observado por transação.

---

# 10. Fluxo experimental

A execução completa pode ser resumida da seguinte forma:

```text
Terminal 1
    │
    ├── docker-compose down
    └── docker-compose up --build
             │
             ▼
       Nós blockchain
             │
             │
Terminal 2  │
    │        │
    ├── benchmark_lightweight.go
    │
    └── geração das transações
             │
             ▼
       Blockchain Leve
             │
             ▼
       Resultados do benchmark
```

---

# 11. Consulta e limpeza durante os testes

Para verificar os registros:

```bash
curl http://localhost:8001/getAll
```

Para consultar um registro:

```bash
curl http://localhost:8001/get?id=data1
```

Para limpar os registros:

```bash
curl -X POST http://localhost:8001/reset
```

Após o `reset`, o benchmark pode ser executado novamente.

---

# 12. Encerramento

Quando os experimentos forem concluídos, volte ao terminal onde o Docker Compose está sendo executado e pressione:

```text
CTRL + C
```

Depois execute:

```bash
docker-compose down
```

---

# 13. Observações

Esta implementação é um **protótipo experimental desenvolvido especificamente para este trabalho**.

Ela não deve ser interpretada como uma implementação completa de uma blockchain de produção ou como equivalente funcional ao Hyperledger Fabric.

A simplificação da arquitetura tem como objetivo permitir a avaliação experimental do impacto da redução da complexidade de processamento sobre métricas de desempenho, especialmente TPS e tempo médio de autenticação.

Consequentemente, diferenças observadas entre esta implementação e o Hyperledger Fabric devem ser interpretadas considerando também as diferenças arquiteturais e funcionais entre as duas implementações.

---

# 14. Reprodutibilidade

Para obter resultados comparáveis:

1. mantenha os nós Docker em execução durante todo o benchmark;
2. utilize as mesmas quantidades de transações;
3. utilize as mesmas quantidades de `goroutines`;
4. execute 50 repetições por configuração;
5. evite processos computacionalmente intensivos simultâneos;
6. utilize, sempre que possível, o mesmo ambiente computacional.

Diferenças de hardware e configuração do Docker podem alterar os valores absolutos de TPS e latência.
