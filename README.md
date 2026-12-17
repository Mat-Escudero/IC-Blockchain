# Avaliação Experimental de Estratégias de Escalabilidade para Blockchain e IoT em Fazendas Inteligentes

Este repositório reúne as implementações e os dados experimentais utilizados na avaliação de estratégias de integração entre Blockchain e IoT em cenários de Fazendas Inteligentes.

São consideradas três estratégias:

1. Blockchain permissionada baseada em Hyperledger Fabric;
2. Blockchain permissionada com agregação de leituras IoT no gateway;
3. Blockchain leve desenvolvida em Go.

O repositório preserva versões anteriores dos programas para manter a correspondência entre código, configuração e resultados experimentais.

---

## Estrutura

```text
.
├── Data/
│   └── README.md
│
├── Implementacoes/
│   ├── README.md
│   │
│   ├── Fabric/
│   │   ├── README.md
│   │   ├── Experimentos.md
│   │   ├── V0/
│   │   └── V1/
│   │       └── config/
│   │
│   └── Lightweight/
│       ├── README.md
│       ├── Experimentos.md
│       ├── V0/
│       ├── V1/
│       └── V2/
│
└── README.md
```

---

## Implementações

### Hyperledger Fabric

A pasta `Implementacoes/Fabric/` contém duas versões.

- **V0**: versão histórica anteriormente publicada.
- **V1**: versão utilizada nos experimentos mais recentes do Fabric.

A V1 contém os benchmarks efetivamente utilizados nos novos experimentos e a pasta `config/`, destinada a preservar a configuração experimental utilizada.

Os chaincodes das versões V0 e V1 foram preservados separadamente mesmo quando o conteúdo é idêntico, para manter a rastreabilidade de cada versão.

Consulte:

```text
Implementacoes/Fabric/README.md
Implementacoes/Fabric/Experimentos.md
```

### Blockchain leve

A pasta `Implementacoes/Lightweight/` preserva três versões.

- **V0**: protótipo inicial;
- **V1**: blockchain com blocos, SHA-256 e replicação em memória;
- **V2**: versão persistente com bbolt e formação de blocos em lote.

A documentação das três versões está centralizada em:

```text
Implementacoes/Lightweight/README.md
Implementacoes/Lightweight/Experimentos.md
```

Não são utilizados READMEs separados dentro de `V0/`, `V1/` e `V2/`.

---

## Dados experimentais

Os resultados estão armazenados em `Data/`.

Os arquivos de resultados reúnem, no mesmo arquivo, os dois cenários experimentais de cada implementação.

Cada configuração final contém 50 repetições.

Os CSVs originais gerados pela V2 da blockchain leve não foram preservados. Para os experimentos Fabric também não foram preservados logs brutos completos de terminal. Os resultados individuais que permaneceram disponíveis são mantidos na pasta `Data/`.

Consulte:

```text
Data/README.md
```

---

## Cenários

### Cenário 1 — Cultivo extensivo

| Goroutines | Carga |
|---:|---:|
| 1 | 1.000 |
| 5 | 5.000 |
| 10 | 10.000 |

### Cenário 2 — Pecuária inteligente

| Goroutines | Carga |
|---:|---:|
| 1 | 100 |
| 5 | 500 |
| 10 | 1.000 |
| 20 | 2.000 |
| 30 | 3.000 |
| 50 | 5.000 |

Cada configuração é executada 50 vezes.

Na solução agregada, cada transação blockchain representa 10 leituras IoT; por isso, a interpretação da carga e do throughput efetivo deve considerar o fator de agregação.

---

## Métricas

As métricas principais são:

- TPS;
- latência de confirmação;
- throughput efetivo de leituras IoT na solução agregada.

Para a estratégia agregada:

```text
T_IoT = TPS × 10
```

Os resultados finais utilizam média, desvio-padrão amostral e intervalo de confiança bilateral de 95% quando aplicável.

---

## Ambiente dos novos experimentos

- Ubuntu 24.04.3 LTS sob WSL2;
- Go 1.23.12;
- Docker Engine 28.5.2;
- Docker Desktop 4.51.0;
- Docker Compose v2.40.3-desktop.1;
- Hyperledger Fabric peer 2.5.14;
- Fabric CA 1.5.17.

O checkout utilizado de `fabric-samples` foi:

```text
commit: 385a35b744f3647a423ae41dc6896ccd5b54086f
git describe: v2.4.0-192-g385a35b
```

Os binários e imagens Fabric utilizados nos novos experimentos são documentados separadamente em `Implementacoes/Fabric/README.md`.

---

## Rastreabilidade

A correspondência entre versão de código, configuração, comandos de execução e resultados é documentada em:

```text
Implementacoes/Fabric/Experimentos.md
Implementacoes/Lightweight/Experimentos.md
```

Versões históricas não devem ser sobrescritas por versões corrigidas. Quando uma alteração modificar o comportamento experimental, deve ser criada uma nova versão ou preservado o estado anterior no histórico Git.
