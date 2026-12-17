# Implementações

Esta pasta contém as implementações utilizadas ao longo do projeto.

A organização por versões preserva o histórico experimental e evita que correções posteriores sejam confundidas com o código que produziu resultados anteriores.

```text
Implementacoes/
├── README.md
├── Fabric/
│   ├── README.md
│   ├── Experimentos.md
│   ├── V0/
│   └── V1/
│       └── config/
│
└── Lightweight/
    ├── README.md
    ├── Experimentos.md
    ├── V0/
    ├── V1/
    └── V2/
```

---

## Fabric

A implementação Fabric contempla:

1. blockchain permissionada;
2. blockchain permissionada com agregação no gateway.

### V0

A V0 preserva a versão histórica dos programas anteriormente disponibilizados.

Os benchmarks dessa versão não implementavam todas as verificações utilizadas nos experimentos mais recentes, como espera explícita pelo evento de commit e medição individual da latência de confirmação.

### V1

A V1 corresponde à versão utilizada nos novos experimentos Fabric.

Os benchmarks V1:

- utilizam `--waitForEvent`;
- utilizam `--waitForEventTimeout 60s`;
- medem a latência individual de confirmação;
- contam separadamente transações confirmadas e falhas;
- calculam TPS a partir das transações confirmadas;
- invalidam a repetição quando ocorre falha.

A pasta:

```text
Fabric/V1/config/
```

preserva os arquivos de configuração relacionados ao ambiente experimental.

Consulte:

```text
Fabric/README.md
Fabric/Experimentos.md
```

---

## Lightweight

A blockchain leve possui três versões preservadas.

### V0

Protótipo inicial, com ledger simples em memória no líder, votação simplificada e espera artificial de 20 ms nos validadores.

### V1

Introduz:

- blocos;
- bloco gênese;
- SHA-256;
- `PreviousHash`;
- validação real;
- quórum 2 de 3;
- replicação do ledger para os validadores.

O ledger ainda é mantido em memória.

### V2

Introduz:

- persistência em bbolt;
- replicação persistente;
- até 10 transações por bloco;
- `BatchTimeout = 2 s`;
- reset manual;
- geração de CSV pelo benchmark.

Consulte:

```text
Lightweight/README.md
Lightweight/Experimentos.md
```

---

## Regra de versionamento

Os resultados de uma versão não devem ser atribuídos a outra.

Sempre que houver alteração que modifique confirmação, persistência, reset, batching, cálculo de TPS, cálculo de latência ou tratamento de falhas, a versão anterior deve permanecer preservada no histórico ou em diretório próprio.
