# Implementações Hyperledger Fabric

Esta pasta contém as implementações utilizadas nos experimentos baseados em Hyperledger Fabric.

São avaliadas duas estratégias sobre a mesma infraestrutura:

1. **Blockchain Permissionada** — cada leitura IoT é enviada individualmente como uma transação;
2. **Blockchain Permissionada com agregação** — o gateway agrega 10 leituras IoT antes do envio.

As versões históricas e experimentais são preservadas separadamente em `V0/` e `V1/`.

---

## Estrutura

```text
Fabric/
├── README.md
├── Experimentos.md
├── V0/
│   ├── codigo_IoT_permissionada.go
│   ├── codigo_IoT_gateway.go
│   ├── PermissionedChainCode.go
│   └── GatewayChainCode.go
│
└── V1/
    ├── codigo_IoT_permissionada.go
    ├── codigo_IoT_gateway.go
    ├── PermissionedChainCode.go
    ├── GatewayChainCode.go
    └── config/
```

---

## Versões

### V0 — versão histórica

A V0 preserva os arquivos anteriormente publicados.

Nos benchmarks V0:

- o comando `peer chaincode invoke` não utiliza `--waitForEvent`;
- não há timeout de commit de 60 s;
- não há medição individual da latência de confirmação;
- o TPS é calculado a partir do número solicitado de transações;
- erros de execução são exibidos, mas a repetição não é invalidada de forma equivalente à V1.

Essa versão é mantida para rastreabilidade histórica.

### V1 — versão utilizada nos novos experimentos

A V1 contém os programas utilizados nos novos experimentos.

Os benchmarks V1:

- executam `peer chaincode invoke`;
- utilizam `--waitForEvent`;
- utilizam `--waitForEventTimeout 60s`;
- iniciam o cronômetro imediatamente antes da execução individual da transação;
- registram a latência após o retorno do evento de commit;
- contam `successfulTransactions` e `failedTransactions`;
- calculam TPS com base apenas nas transações confirmadas;
- interrompem a execução quando uma repetição apresenta falha.

Os chaincodes de V0 e V1 foram verificados como idênticos. Eles permanecem separados por versão para manter a correspondência com o código experimental.

---

## Ambiente utilizado nos novos experimentos

```text
Go:                    1.23.12
Docker Engine:         28.5.2
Docker Desktop:        4.51.0
Docker Compose:        v2.40.3-desktop.1
Hyperledger peer:      2.5.14
Fabric CA:             1.5.17
```

Imagens principais:

```text
hyperledger/fabric-peer      2.5.14
hyperledger/fabric-orderer   2.5.14
hyperledger/fabric-ccenv     2.5.14
hyperledger/fabric-baseos    2.5.14
hyperledger/fabric-ca        1.5.17
```

Checkout de `fabric-samples`:

```text
commit: 385a35b744f3647a423ae41dc6896ccd5b54086f
git describe: v2.4.0-192-g385a35b
```

O checkout de `fabric-samples` e a versão dos binários/imagens são registrados separadamente porque representam componentes diferentes do ambiente.

---

## Rede

A rede experimental utiliza o `test-network` do `fabric-samples`, com:

- duas organizações;
- um peer por organização;
- um orderer;
- canal `mychannel`;
- TLS;
- ordenação `etcdraft`/Raft.

O chaincode é invocado pelo nome:

```text
basic
```

---

## Formação de blocos

A configuração utilizada nos novos experimentos é preservada em:

```text
V1/config/
```

Os valores experimentais são:

```text
BatchTimeout      = 2 s
MaxMessageCount   = 10
AbsoluteMaxBytes  = 99 MB
PreferredMaxBytes = 512 KB
```

Para reprodução, os arquivos de `V1/config/` devem ser considerados a referência da configuração utilizada.

---

## Inicialização da rede

A partir de `fabric-samples/test-network`:

```bash
./network.sh down
./network.sh up
./network.sh createChannel
```

O canal utilizado é:

```text
mychannel
```

O deploy deve utilizar o chaincode correspondente à estratégia testada e o nome `basic`.

Exemplo genérico:

```bash
./network.sh deployCC \
  -ccn basic \
  -ccp <caminho-do-chaincode> \
  -ccl go
```

---

## Blockchain permissionada

Benchmark V1:

```text
V1/codigo_IoT_permissionada.go
```

Uso:

```bash
go run codigo_IoT_permissionada.go \
  [transações] \
  [goroutines] \
  [últimoID] \
  [quantidade_testes]
```

Nos experimentos finais:

```text
quantidade_testes = 50
```

---

## Blockchain permissionada com agregação

Benchmark V1:

```text
V1/codigo_IoT_gateway.go
```

Uso:

```bash
go run codigo_IoT_gateway.go \
  [transações_blockchain] \
  [goroutines] \
  [últimoID] \
  [quantidade_testes] \
  [leituras_por_agregação]
```

Nos experimentos:

```text
leituras_por_agregação = 10
```

O throughput efetivo é:

```text
T_IoT = TPS × 10
```

---

## Repetições e limpeza

Cada comando de configuração executa 50 repetições automaticamente.

Não há recriação completa da rede entre cada uma das 50 repetições.

Ao terminar uma configuração completa, era realizado um reset/limpeza antes da configuração seguinte.

É importante distinguir:

```text
DeleteAllAssets
```

remove os ativos atuais do World State, mas não apaga o histórico de blocos.

Já:

```bash
./network.sh down
./network.sh up
./network.sh createChannel
```

recria a rede local.

Como os logs históricos completos dos comandos de reset não foram preservados, a documentação registra com segurança o momento do reset entre configurações, mas não atribui retroativamente um comando específico que não possa ser comprovado.

---

## Falhas

Nenhuma execução com falha foi incorporada aos resultados finais.

Houve uma execução Fabric interrompida por falta de espaço em disco no ambiente Docker. Essa execução foi descartada e repetida.

O log bruto dessa execução não foi preservado.

---

## Dados e rastreabilidade

Os dados correspondentes estão em:

```text
../../Data/
```

A relação entre código, versão, configuração e comandos está documentada em:

```text
Experimentos.md
```
