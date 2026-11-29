# Sprint 0 · T0.2 · Linha de base da suíte

> Medição sem nenhuma alteração de código. Commit medido: `05317fc`. `go version go1.25.4 windows/amd64`, Windows 11, `CGO_ENABLED=1`.
> Data: 29/11/2026.

## Resumo

| Verificação | Resultado |
| :--- | :--- |
| `go vet ./...` | sem avisos (código 0) |
| `go build ./...` | sem erros (código 0) |
| `go test -race -count=1 -cover ./...`, 3 execuções seguidas | 13 pacotes passam, 1 falha (`test/integration`), **idênticas** nas 3 execuções (fora tempos, horários e portas efêmeras) |
| Data races | **0** (nas 3 execuções e nas 60 repetições abaixo) |
| `go test -race -count=20` em `pkg/crc` (38 testes), `pkg/crc/portico/transport` (4) e `test/integration` (3) | nenhuma instabilidade: todo teste deu o mesmo resultado nas 20 repetições |
| Falhas | 1 teste: `TestHLA4_WebProfile_11Stages`, 20 de 20 e 3 de 3 |
| Pulados | 1 teste: `TestIntegration_LivePortico_HandshakeAndProbe`, esperado (exige Portico ao vivo; decisão D5, `scripts/test-live-portico.*`) |

## Cobertura por pacote (execução 1)

| Pacote | Resultado | Cobertura |
| :--- | :--- | :--- |
| `cmd/valhalla-crc` | ok | 66.7% of statements |
| `pkg/common` | ok | 64.0% of statements |
| `pkg/crc` | ok | 30.3% of statements |
| `pkg/crc/core` | ok | 58.2% of statements |
| `pkg/crc/portico/transport` | ok | 71.5% of statements |
| `pkg/crc/portico/wire` | ok | 65.2% of statements |
| `pkg/crc/portico/wire/metamodel` | ok | 84.9% of statements |
| `pkg/logger` | ok | 70.4% of statements |
| `pkg/metamodel` | ok | 71.4% of statements |
| `scripts/tools/distguard` | ok | [no statements] |
| `scripts/tools/pendingsuite` | ok | 85.3% of statements |
| `scripts/tools/scriptguard` | ok | [no statements] |
| `test` | ok | [no statements] |
| `test/integration` | FAIL |  |

## Triagem

Classes da decomposição: (a) regressão no código de produção; (b) teste instável; (c) testa algo removido pelo plano; (d) teste que parece normativamente errado.

| # | Item | Classe | Causa verificada | Encaminhamento |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `test/integration/web_gateway_test.go`: `TestHLA4_WebProfile_11Stages` falha no estágio 2 com `createFederationExecution failed with status ERROR: file does not exist` | nenhuma das quatro: **recurso de teste removido** na reestruturação | O teste aponta `crc.CanonicalFOMDir = "../../examples/java-federate/foms"` (`web_gateway_test.go:147`) e pede `foms/ValhallaAdvanced.xml` (`:156`); a pasta `examples/` foi removida no commit `93eb07f`. O CRC registra `Could not resolve FOM file 'foms/ValhallaAdvanced.xml'`. O arquivo existe hoje em `test/foms/ValhallaAdvanced.xml` (commit `37cf82b`). Não é defeito do CRC: a resolução de FOM por `CanonicalFOMDir` passa nos outros testes que a usam (`pkg/crc/fom_service_test.go:11-66`; `test/resources_test.go:176-178`, com `CanonicalFOMDir = "resources"`). | **T0.2.1** (proposta abaixo; mudança de recurso já aprovada pelo desenvolvedor, sem alterar asserção). Observação: o teste exercita o gateway Web em JSON, fora da norma (decisão A3 em aberto, antes da Sprint 12). |
| 2 | `TestIntegration_LivePortico_HandshakeAndProbe` pulado | — | Exige `PORTICO_LIVE_TEST=true` e um executivo Portico; roda por `scripts/test-live-portico.*` (T0.1.3) | Nenhum: comportamento decidido (D5); obrigatório nos portões das Sprints 4 e 13 |

Achados da verificação de dependências (T0.1.1), sem falha na suíte, encaminhados como aprovado:

| Item | Encaminhamento |
| :--- | :--- |
| `pkg/crc/portico/wire/testdata/` contém `response_message_base.bin` e `welcome_pack_base.bin`, que nenhum teste lê (o teste de `WelcomePack` lê `test/resources/welcome_pack_base.bin`) | T0.3 (classificação junto com a triagem do `audit3`; remoção ou uso só com aprovação) |
| `pkg/crc/fom_service.go:60`: `_ = filepath.WalkDir(...)` descarta o erro da busca de FOM, e o callback também descarta o erro de cada entrada (`:61-63`, `if walkErr != nil { return nil }`) | T0.3 (candidato ao `audit3` 4.1) |

## Proposta: T0.2.1 Caminho do FOM no `TestHLA4_WebProfile_11Stages`

- **Objetivo:** o teste volta a encontrar `ValhallaAdvanced.xml`, agora em `test/foms/`.
- **Mudança:** `test/integration/web_gateway_test.go:147`: `crc.CanonicalFOMDir = "../../examples/java-federate/foms"` → `crc.CanonicalFOMDir = "../foms"`. Só o caminho do recurso; nenhuma asserção, estágio ou dado do teste muda. O pedido `foms/ValhallaAdvanced.xml` (`:156`) continua igual: o `ResolveFOMPath` tira o prefixo `foms/` e procura primeiro o caminho direto dentro de `CanonicalFOMDir` (`pkg/crc/fom_service.go:41-50`), o que acha `test/foms/ValhallaAdvanced.xml`; só depois faria a busca recursiva pelo nome (`:52-72`).
- **Teste de reprodução:** o próprio `TestHLA4_WebProfile_11Stages`, vermelho hoje (evidência acima).
- **Critério de aceite:** os 11 estágios passam; suíte completa verde pela primeira vez na Sprint 0.
- **Evidência:** `go test -race -count=1 -v -run TestHLA4_WebProfile_11Stages ./test/integration/` antes e depois; `scripts	est-all.bat`; `git diff`.
- **Risco:** se algum estágio depois do 2 falhar, é defeito novo e paro (6.5) antes de qualquer outra mudança.
- **Estimativa de linhas de produção:** 0 (1 linha de teste).

## Saídas completas

### `go vet ./...`

```
(sem saída; código 0)
```

### `go build ./...`

```
(sem saída; código 0)
```

### `go test -race -count=1 -cover ./...` · execução 1 (código 1)

```
ok  	github.com/icemagno/valhalla/cmd/valhalla-crc	2.504s	coverage: 66.7% of statements
ok  	github.com/icemagno/valhalla/pkg/common	1.974s	coverage: 64.0% of statements
ok  	github.com/icemagno/valhalla/pkg/crc	5.910s	coverage: 30.3% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/core	5.375s	coverage: 58.2% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/transport	4.894s	coverage: 71.5% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/wire	4.638s	coverage: 65.2% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/wire/metamodel	4.553s	coverage: 84.9% of statements
ok  	github.com/icemagno/valhalla/pkg/logger	5.395s	coverage: 70.4% of statements
ok  	github.com/icemagno/valhalla/pkg/metamodel	4.845s	coverage: 71.4% of statements
ok  	github.com/icemagno/valhalla/scripts/tools/distguard	5.954s	coverage: [no statements]
ok  	github.com/icemagno/valhalla/scripts/tools/pendingsuite	62.958s	coverage: 85.3% of statements
ok  	github.com/icemagno/valhalla/scripts/tools/scriptguard	5.031s	coverage: [no statements]
ok  	github.com/icemagno/valhalla/test	5.686s	coverage: [no statements]
[04:03:55.516] [INFO ] [CRC] Valhalla RTI Executive active on 127.0.0.1:64691
[04:03:55.527] [INFO ] [CRC-Web] HLA-4 Web Profile Gateway (WebSocket & Dashboard) active on 127.0.0.1:64692
[04:03:55.544] [INFO ] [CRC] Connection from 127.0.0.1:64693 identified as: Portico-Legacy(JOS)
[04:03:55.550] [INFO ] [CRC-Portico] Ingested in-memory FOM XML module (11914 bytes)
[04:03:55.550] [INFO ] [CRC-Portico] Federation [RestaurantFederation] created with handle [1]
[04:03:55.552] [INFO ] [CRC-Portico] Federate [ThorWaitstaff] joined with handle [1] to federation [RestaurantFederation]
[04:03:55.553] [INFO ] [CRC-Portico] Federate [1] resigned gracefully
[04:03:55.553] [INFO ] [CRC] Valhalla RTI Executive shut down successfully.
[04:03:55.553] [INFO ] [CRC] Valhalla RTI Executive active on 127.0.0.1:64695
[04:03:55.553] [INFO ] [CRC-Web] HLA-4 Web Profile Gateway (WebSocket & Dashboard) active on 127.0.0.1:64696
[04:03:55.554] [INFO ] [CRC-Web] New HLA-4 WebSocket client connected from 127.0.0.1:64697
[04:03:55.555] [WARN ] [FOM-Service] Could not resolve FOM file 'foms/ValhallaAdvanced.xml' on disk for federation [WebTestFed]
--- FAIL: TestHLA4_WebProfile_11Stages (0.01s)
    web_gateway_test.go:142: [Stage 1/11] Connect action...
    web_gateway_test.go:153: [Stage 2/11] Create & Join Federation...
    web_gateway_test.go:91: Action createFederationExecution failed with status ERROR: file does not exist
FAIL
[04:03:55.566] [INFO ] [CRC] Valhalla RTI Executive shut down successfully.
coverage: [no statements]
FAIL	github.com/icemagno/valhalla/test/integration	4.026s
FAIL
```

### Execução 2 (código 1)

```
ok  	github.com/icemagno/valhalla/cmd/valhalla-crc	5.169s	coverage: 66.7% of statements
ok  	github.com/icemagno/valhalla/pkg/common	4.038s	coverage: 64.0% of statements
ok  	github.com/icemagno/valhalla/pkg/crc	6.001s	coverage: 30.3% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/core	4.785s	coverage: 58.2% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/transport	5.007s	coverage: 71.5% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/wire	4.891s	coverage: 65.2% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/wire/metamodel	4.669s	coverage: 84.9% of statements
ok  	github.com/icemagno/valhalla/pkg/logger	5.682s	coverage: 70.4% of statements
ok  	github.com/icemagno/valhalla/pkg/metamodel	5.197s	coverage: 71.4% of statements
ok  	github.com/icemagno/valhalla/scripts/tools/distguard	6.384s	coverage: [no statements]
ok  	github.com/icemagno/valhalla/scripts/tools/pendingsuite	58.220s	coverage: 85.3% of statements
ok  	github.com/icemagno/valhalla/scripts/tools/scriptguard	5.213s	coverage: [no statements]
ok  	github.com/icemagno/valhalla/test	5.979s	coverage: [no statements]
[04:05:12.052] [INFO ] [CRC] Valhalla RTI Executive active on 127.0.0.1:49457
[04:05:12.070] [INFO ] [CRC-Web] HLA-4 Web Profile Gateway (WebSocket & Dashboard) active on 127.0.0.1:49458
[04:05:12.088] [INFO ] [CRC] Connection from 127.0.0.1:49459 identified as: Portico-Legacy(JOS)
[04:05:12.096] [INFO ] [CRC-Portico] Ingested in-memory FOM XML module (11914 bytes)
[04:05:12.096] [INFO ] [CRC-Portico] Federation [RestaurantFederation] created with handle [1]
[04:05:12.099] [INFO ] [CRC-Portico] Federate [ThorWaitstaff] joined with handle [1] to federation [RestaurantFederation]
[04:05:12.103] [INFO ] [CRC-Portico] Federate [1] resigned gracefully
[04:05:12.103] [INFO ] [CRC] Valhalla RTI Executive shut down successfully.
[04:05:12.103] [INFO ] [CRC] Valhalla RTI Executive active on 127.0.0.1:49462
[04:05:12.103] [INFO ] [CRC-Web] HLA-4 Web Profile Gateway (WebSocket & Dashboard) active on 127.0.0.1:49464
[04:05:12.105] [INFO ] [CRC-Web] New HLA-4 WebSocket client connected from 127.0.0.1:49465
[04:05:12.107] [WARN ] [FOM-Service] Could not resolve FOM file 'foms/ValhallaAdvanced.xml' on disk for federation [WebTestFed]
--- FAIL: TestHLA4_WebProfile_11Stages (0.01s)
    web_gateway_test.go:142: [Stage 1/11] Connect action...
    web_gateway_test.go:153: [Stage 2/11] Create & Join Federation...
    web_gateway_test.go:91: Action createFederationExecution failed with status ERROR: file does not exist
[04:05:12.108] [INFO ] [CRC] Valhalla RTI Executive shut down successfully.
FAIL
coverage: [no statements]
FAIL	github.com/icemagno/valhalla/test/integration	4.089s
FAIL
```

### Execução 3 (código 1)

```
ok  	github.com/icemagno/valhalla/cmd/valhalla-crc	4.995s	coverage: 66.7% of statements
ok  	github.com/icemagno/valhalla/pkg/common	4.174s	coverage: 64.0% of statements
ok  	github.com/icemagno/valhalla/pkg/crc	5.857s	coverage: 30.3% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/core	4.542s	coverage: 58.2% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/transport	4.827s	coverage: 71.5% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/wire	4.432s	coverage: 65.2% of statements
ok  	github.com/icemagno/valhalla/pkg/crc/portico/wire/metamodel	4.362s	coverage: 84.9% of statements
ok  	github.com/icemagno/valhalla/pkg/logger	4.782s	coverage: 70.4% of statements
ok  	github.com/icemagno/valhalla/pkg/metamodel	4.765s	coverage: 71.4% of statements
ok  	github.com/icemagno/valhalla/scripts/tools/distguard	5.884s	coverage: [no statements]
ok  	github.com/icemagno/valhalla/scripts/tools/pendingsuite	54.631s	coverage: 85.3% of statements
ok  	github.com/icemagno/valhalla/scripts/tools/scriptguard	5.023s	coverage: [no statements]
ok  	github.com/icemagno/valhalla/test	5.547s	coverage: [no statements]
[04:06:21.848] [INFO ] [CRC] Valhalla RTI Executive active on 127.0.0.1:63137
[04:06:21.858] [INFO ] [CRC-Web] HLA-4 Web Profile Gateway (WebSocket & Dashboard) active on 127.0.0.1:63138
[04:06:21.876] [INFO ] [CRC] Connection from 127.0.0.1:63139 identified as: Portico-Legacy(JOS)
[04:06:21.881] [INFO ] [CRC-Portico] Ingested in-memory FOM XML module (11914 bytes)
[04:06:21.882] [INFO ] [CRC-Portico] Federation [RestaurantFederation] created with handle [1]
[04:06:21.884] [INFO ] [CRC-Portico] Federate [ThorWaitstaff] joined with handle [1] to federation [RestaurantFederation]
[04:06:21.886] [INFO ] [CRC-Portico] Federate [1] resigned gracefully
[04:06:21.887] [INFO ] [CRC] Valhalla RTI Executive shut down successfully.
[04:06:21.887] [INFO ] [CRC] Valhalla RTI Executive active on 127.0.0.1:63140
[04:06:21.887] [INFO ] [CRC-Web] HLA-4 Web Profile Gateway (WebSocket & Dashboard) active on 127.0.0.1:63141
[04:06:21.888] [INFO ] [CRC-Web] New HLA-4 WebSocket client connected from 127.0.0.1:63142
[04:06:21.889] [WARN ] [FOM-Service] Could not resolve FOM file 'foms/ValhallaAdvanced.xml' on disk for federation [WebTestFed]
--- FAIL: TestHLA4_WebProfile_11Stages (0.02s)
    web_gateway_test.go:142: [Stage 1/11] Connect action...
    web_gateway_test.go:153: [Stage 2/11] Create & Join Federation...
    web_gateway_test.go:91: Action createFederationExecution failed with status ERROR: file does not exist
[04:06:21.906] [INFO ] [CRC] Valhalla RTI Executive shut down successfully.
FAIL
coverage: [no statements]
FAIL	github.com/icemagno/valhalla/test/integration	4.053s
FAIL
```

### `go test -race -count=20 -json` (resumo por teste; só testes que não passaram 20 de 20)

Códigos de saída: `./pkg/crc` 0, `./pkg/crc/portico/transport` 0, `./test/integration` 1.

```
== count20__pkg_crc.json testes: 38 races: 0
== count20__pkg_crc_portico_transport.json testes: 4 races: 0
== count20__test_integration.json testes: 3 races: 0
    TestHLA4_WebProfile_11Stages {'fail': 20}
    TestIntegration_LivePortico_HandshakeAndProbe {'skip': 20}
```
