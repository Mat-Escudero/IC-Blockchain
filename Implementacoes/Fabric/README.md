# Experimentos com Hyperledger Fabric

Esta pasta contém os arquivos desenvolvidos para os experimentos realizados utilizando o **Hyperledger Fabric**.

São avaliadas duas arquiteturas:

1. **Blockchain Permissionada**;
2. **Blockchain Permissionada com agregação de dados no gateway**.

O repositório oficial `fabric-samples` do Hyperledger Fabric é utilizado como infraestrutura de referência. Os arquivos originais do Hyperledger Fabric não são reproduzidos neste projeto.

---

# 1. Requisitos

Antes de iniciar, instale:

- Ubuntu ou WSL2;
- Docker Desktop;
- Docker Compose;
- Git;
- Go;
- ferramentas do Hyperledger Fabric.

Recomenda-se utilizar as versões especificadas no trabalho experimental para facilitar a reprodução dos resultados.

O Docker Desktop deve estar configurado para funcionar com o WSL2.

Verifique o Docker:

```bash
docker --version
docker compose version
```

Verifique o Go:

```bash
go version
```

---

# 2. Obtenção do Fabric Samples

O `fabric-samples` deve ser obtido a partir do projeto oficial do Hyperledger Fabric.

Após a instalação, a estrutura deverá conter a pasta:

```text
fabric-samples/
```

Dentro dela está a rede de testes utilizada nos experimentos:

```text
fabric-samples/
└── test-network/
```

---

# 3. Inicialização da rede

Entre em:

```bash
cd fabric-samples/test-network
```

Caso exista uma rede anterior em execução, encerre-a:

```bash
./network.sh down
```

Inicialize a rede:

```bash
./network.sh up
```

Crie o canal utilizado pelos experimentos:

```bash
./network.sh createChannel
```

O canal utilizado nos experimentos é:

```text
mychannel
```

---

# 4. Blockchain Permissionada

A primeira arquitetura utiliza o Hyperledger Fabric sem agregação prévia dos dados.

Cada leitura IoT é enviada individualmente como uma transação.

## 4.1 Chaincode

O chaincode utilizado no experimento está localizado em:

```text
chaincode/
└── iotcc/
```

O chaincode é desenvolvido em Go.

Para realizar o deploy:

```bash
./network.sh deployCC \
  -ccn iotcc \
  -ccp <caminho-do-chaincode> \
  -ccl go
```

O caminho deve ser ajustado conforme a localização do código no ambiente utilizado.

---

# 5. Blockchain Permissionada com agregação

A segunda arquitetura utiliza a mesma rede Hyperledger Fabric, mas adiciona uma etapa de agregação realizada no gateway.

Cada transação blockchain representa:

```text
10 leituras IoT
```

O gateway calcula informações agregadas antes de enviar a transação, incluindo:

- média;
- valor mínimo;
- valor máximo;
- quantidade de amostras.

O benchmark utilizado para essa arquitetura está disponível nos arquivos do projeto.

---

# 6. Configuração da organização

Para executar comandos como usuário da Organização 1, configure as variáveis de ambiente da rede.

Caso os aliases utilizados no ambiente experimental estejam configurados, pode-se utilizar:

```bash
setOrg1
```

Para consultar os dados:

```bash
queryCC GetAllAssets
```

Os comandos podem variar conforme a configuração do ambiente e dos scripts auxiliares.

---

# 7. Execução do benchmark

Os benchmarks são executados a partir dos programas Go disponibilizados no projeto.

## Blockchain permissionada

```bash
go run codigo_IoT_permissionada.go \
  [transações] \
  [goroutines] \
  [últimoID] \
  [quantidade testes]
```

Exemplo:

```bash
go run codigo_IoT_permissionada.go 1000 10 0 50
```

Os parâmetros representam:

| Parâmetro           | Descrição                                            |
| ------------------- | ---------------------------------------------------- |
| `transações`        | Número de transações executadas em cada teste        |
| `goroutines`        | Número de execuções concorrentes                     |
| `últimoID`          | Identificador inicial/final utilizado pelo benchmark |
| `quantidade testes` | Número de repetições                                 |

---

# 8. Benchmark com agregação

Para a solução com gateway, utilize:

```bash
go run gateway_agregado.go \
  [transações] \
  [goroutines] \
  [últimoID] \
  [quantidade testes] \
  [leituras por agregação]
```

Exemplo:

```bash
go run gateway_agregado.go 1000 10 0 50 10
```

O último parâmetro define quantas leituras IoT são agrupadas em cada transação blockchain.

No experimento:

```text
leituras por agregação = 10
```

---

# 9. Configurações de carga

## Cenário 1 — Cultivo extensivo

Foram avaliadas:

```text
1 goroutine
5 goroutines
10 goroutines
```

## Cenário 2 — Pecuária

Foram avaliadas:

```text
1 goroutine
5 goroutines
10 goroutines
20 goroutines
30 goroutines
50 goroutines
```

Cada configuração é executada 50 vezes.

---

# 10. Consulta dos dados

Para consultar os ativos registrados:

```bash
queryCC GetAllAssets
```

Também é possível consultar o ledger diretamente utilizando as ferramentas do Fabric.

Por exemplo:

```bash
peer channel fetch newest mychannel.block -c mychannel
```

O bloco pode posteriormente ser convertido para JSON:

```bash
configtxlator proto_decode \
  --input mychannel.block \
  --type common.Block \
  --output mychannel.json
```

E visualizado com:

```bash
cat mychannel.json | jq .
```

---

# 11. Limpeza dos dados

O chaincode utilizado no experimento possui uma função para remover os ativos atualmente registrados no World State:

```bash
invokeCC DeleteAllAssets
```

É importante destacar que essa operação **não apaga o histórico de blocos da blockchain**.

Para recriar completamente a rede de testes local, utilize:

```bash
./network.sh down
```

e depois inicialize novamente:

```bash
./network.sh up
./network.sh createChannel
```

---

# 12. Encerramento

Ao finalizar os experimentos:

```bash
./network.sh down
```

Caso seja necessário encerrar também os ambientes WSL relacionados ao Docker:

```bash
wsl -t Ubuntu
wsl -t docker-desktop
```

ou:

```bash
wsl --shutdown
```

---

# 13. Arquivos desenvolvidos neste trabalho

Os arquivos específicos deste experimento incluem:

```text
chaincode/
    └── iotcc/

benchmark/
    ├── codigo_IoT_permissionada.go
    └── gateway_agregado.go
```

Os demais componentes do Hyperledger Fabric utilizados na execução são obtidos a partir do projeto oficial `fabric-samples`.

---

# 14. Observações sobre reprodução

Os resultados experimentais dependem das características do computador utilizado, incluindo:

- CPU;
- memória;
- armazenamento;
- configuração do Docker;
- número de contêineres em execução;
- processos concorrentes no sistema.

Portanto, diferenças nos valores absolutos de TPS e latência podem ocorrer em diferentes ambientes.

Para comparação com os resultados apresentados no trabalho, recomenda-se utilizar as mesmas configurações de hardware, software e carga sempre que possível.
