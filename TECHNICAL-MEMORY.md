# Memória técnica: Valhalla (HLA Evolved, IEEE 1516-2010)

> Registro obrigatório do portão de cada tarefa (`PLANO-HLA-EVOLVED.md`, seção 6.3, item 8).
> Uma entrada por tarefa, em ordem cronológica. Entradas aprovadas não são reescritas; correções entram como entrada nova que cita a anterior.

## Formato das entradas

```
## TM-NNN · <data> · <tarefa> · <título>

- **O que foi feito:**
- **Decisões tomadas:**
- **Cláusulas usadas:** IEEE 1516.1-2010 / 1516.2-2010 (seção e página do PDF quando consultado)
- **Decisões pela regra 2 do plano (prática de fabricante):** lacuna da norma, prática adotada, fonte. "Nenhuma" quando não houver.
- **Interpretações:** pontos em que a norma admitia mais de uma leitura e a leitura escolhida.
- **Evidência:** comandos executados e onde está a saída.
```

---

## TM-001 · 29/11/2026 · T0.0 · Histórico anterior e marcos que ainda descrevem o CRC

**Histórico completo:** a memória técnica anterior (56 marcos, em inglês) está no commit `55bc12d` (`git show 55bc12d:TECHNICAL-MEMORY.md`); o conteúdo é idêntico no commit `5a8d9b6`. Ela descreve também o LRC, os SDKs, a C-ABI, o SDK Web e o roteiro de criptografia pós-quântica, todos removidos, e contém afirmações contestadas pelo `audit3` (seção 3.10). **Não é fonte de verdade do estado atual.**

Abaixo, só os marcos antigos que ainda descrevem o código atual do CRC. Cada um foi conferido contra o código nesta data, com o `arquivo:linha` que o comprova. Os números de desempenho do documento antigo **não** foram repetidos: não foram medidos de novo e não valem como evidência (o novo `BENCHMARK.md` é da Sprint 12).

| Marco antigo | O que ainda vale | Evidência no código atual |
| :--- | :--- | :--- |
| 7, 18 (fluxos separados) | Uma única porta TCP (`:52295` por padrão) atende dialetos diferentes: o CRC detecta o dialeto pela espiada dos primeiros bytes (preâmbulo `VAL4` para o nativo) e entrega todos ao mesmo motor pela interface `Session`/`DomainEventSink`, que serializa cada evento no formato do dialeto. A conversão "SSZ ↔ buffer IEEE sob demanda" descrita no marco 7 não foi conferida e não está registrada aqui. | `pkg/crc/multiplexer.go:14`, `:39`; `pkg/common/handles.go:45-47`; `pkg/crc/models.go:24-38`; `cmd/valhalla-crc/main.go:58` |
| 14, 15, 16, 20, 31 (motor JOS) | Codificador e decodificador de Java Object Serialization em Go puro, sem JVM: `STREAM_MAGIC 0xACED`, `TC_ENUM`, `TC_ARRAY`, `TC_BLOCKDATA`/`TC_BLOCKDATALONG` (com limite de alocação), classes com `SC_WRITE_METHOD` (`CustomOnly`). | `pkg/crc/portico/wire/jos_decoder.go:48`, `:144-150`, `:203-206`, `:470-480`; `pkg/crc/portico/wire/jos_encoder.go:140`, `:375` |
| 17 (WelcomePack) | Leitura e síntese do `WelcomePack` do Portico (handles da federação e do federado, nomes e tipo). | `pkg/crc/portico/wire/jos_portico.go:86`; `pkg/crc/portico/wire/metamodel/portico_welcome_pack.go:101`; `pkg/crc/portico/wire/templates.go:48` |
| 22, 51 (VAL4) | Protocolo nativo VAL4 com cabeçalho de 56 bytes (24 alinhados + raiz Merkle de 32), payloads com serializador SSZ próprio e verificação de tamanho com estouro (`CheckedSSZSize`); mensagens de introspecção de handles 120 a 129. A afirmação antiga de "conformidade estrita com IEEE 1516-2025" não vale: o VAL4 é protocolo interno (R4). | `pkg/common/protocol.go:13`, `:20-100`; `pkg/common/ssz.go:153` |
| 23 (OMT e roteamento) | Registro OMT com codificação de intervalos por Euler Tour para teste polimórfico de herança, e roteador de interesse com bitsets de 64 bits (`bits.TrailingZeros64`). | `pkg/crc/core/omt_registry.go:65`, `:93`, `:102`; `pkg/crc/core/interest_matcher.go:21`, `:56`; `pkg/crc/core/bitset.go:12`, `:147` |
| 23 (raízes pré-carregadas) | O OMT nasce com `HLAobjectRoot`, o atributo `HLAprivilegeToDeleteObject` (handle 1) e `HLAinteractionRoot`. **Isto não é o MIM completo** (`HLAmanager`); a carga do MIM é verificada na T0.4.8. | `pkg/crc/core/omt_registry.go:150`, `:174`; `pkg/common/handles.go:32-37` |
| 24 (objetos) | Descoberta de recuperação ("catch-up") para assinaturas tardias; exclusão sem privilégio rejeitada com `ErrDeletePrivilegeNotHeld` (validade contestada pelo `audit3` 3.5, verificada na T0.3/T0.4.4). | `pkg/crc/domain_service.go:148`; `pkg/crc/models.go:460`; `pkg/common/errors.go:24` |
| 24 (Merkle) | Árvore de estado da federação com SHA-256, geração e verificação de prova. Interna ao CRC; o `audit3` 2.4 (raiz forjada pelo cliente) é verificado na T0.3. | `pkg/common/merkle.go:59`, `:233`, `:271` |
| 27 (tempo) | Gerenciador de tempo com estados de regulação e restrição, LBTS sobre os reguladores, filas TSO em min-heap e expulsão de federados parados do cálculo do LBTS (anti-stall, via watchdog). Tempo em `double` (risco da seção 8 do plano). | `pkg/crc/core/time_manager.go:4`, `:127`, `:188`, `:409-455`, `:675`; `pkg/crc/watchdog.go:57` |
| 31, 33, 51 (FOM) | Parser de FOM modular de 2010 (`ParseFOMFile`, `ParseFOMXML`) e criação de federação com lista de módulos, pelo mesmo caminho para todos os dialetos; os arquivos são procurados só em `./foms`. | `pkg/metamodel/xml_parser.go:74`, `:84`; `pkg/crc/federation_manager.go:29`; `pkg/crc/fom_service.go:17-19` |
| 33 (nomes qualificados no Portico) | O sintetizador do modelo de objetos para o Portico preenche `vsafeQualifiedName` e `qualifiedName`, porque o Portico compara nomes sem o prefixo `HLAobjectRoot.`. | `pkg/crc/portico/wire/fom_synthesizer.go:122`, `:200` |
| 34 (faixa de handles do MOM) | O Portico reserva os handles 1 a 500 para o MOM (`MAX_MOM_HANDLE = 500`); por isso os geradores de handles de classe, atributo, interação e parâmetro do OMT começam em 1001. Vale para todos os dialetos, porque o OMT é único. | `pkg/crc/core/omt_registry.go:143-146` |
| 37 (`MessageType` do Portico) | Os identificadores de mensagem do dialeto Portico seguem o `MessageType.java` do Portico (ex.: `RegisterObject = 60`, `UpdateAttributes = 254`). | `pkg/crc/portico/wire/header.go:43`, `:81`, `:91` |
| 39, 40 (logger) | Logger assíncrono próprio (`pkg/logger`): fila em canal de 10.000 entradas, escrita em goroutine dedicada, descarte contado quando a fila enche (não bloqueia o chamador), `Flush`/`FlushTimeout`. A palavra "lock-free" do texto antigo não vale: há mutex por escritor. | `pkg/logger/logger.go:131`, `:137`, `:218-241`, `:331-334` |
| 46 (Morton e ownership) | Codificação Morton 3D (21 bits por eixo) e mapeamento ECEF, hoje expostos pelo VAL4 (a remover na T5.4); gerenciador de ownership só com atribuição inicial, divestitura incondicional e aquisição (riscos da seção 8). | `pkg/crc/core/morton.go:15`, `:53`, `:91`; `pkg/crc/core/ownership.go:23`, `:83`, `:94`, `:116` |

**Marcos antigos não trazidos:** 1 a 6, 8 a 13, 19, 21, 25, 26, 28 a 30, 32, 35, 36, 38, 41 a 45, 47 a 50 e 52 a 56. Tratam de contexto, decisões de produto superadas pelo plano novo, LRC/SDK/C-ABI/Web removidos, testes ao vivo de uma época ou auditorias anteriores; continuam disponíveis no histórico.

- **Decisões tomadas:** D1 da Sprint 0 (memória nova, histórico por referência ao commit).
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** `git show 55bc12d:TECHNICAL-MEMORY.md`; `git diff --stat 55bc12d HEAD -- TECHNICAL-MEMORY.md` (sem diferença); buscas `grep` por símbolo nos pacotes `pkg/` e `cmd/` para cada linha da tabela.

---

## TM-002 · 29/11/2026 · T0.0 · Ambiente de referência do Portico

- **O que foi registrado:** o executivo Portico usado como referência de interoperabilidade (teste ao vivo da T0.1.3 e portões das Sprints 4 e 13) está em `C:\Magno\Projetos\portico\portico-2.2.0`. É o `RTI_HOME` fixado em `portico-3.0-homolog\ieee1516e\windows.bat` (linha 9).
- **Versão:** Portico **2.2.0**, conforme o manifesto de `lib\portico.jar` (`Product-Version: 2.2.0`, `Implementation-Version: 2.2.0 (build 0) November 24 2026`, compilado com Java 11). O `Changelog.md` da instalação termina na v2.1.0.
- **Divergência de nomes:** a pasta de homologação do repositório se chama `portico-3.0-homolog`, mas o executivo de referência é o 2.2.0. A informação inicial de que a instalação seria a 3.0 foi corrigida pelo desenvolvedor em 29/11/2026, que adotou a versão do manifesto.
- **Decisões tomadas:** Q4 da Sprint 0.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** `portico-3.0-homolog/ieee1516e/windows.bat:9`; `unzip -p lib/portico.jar META-INF/MANIFEST.MF`; `head Changelog.md`.

---

## TM-003 · 29/11/2026 · T0.0 · Registro documental das decisões da Sprint 0

- **O que foi feito:**
  - `PLANO-HLA-EVOLVED.md`: nova seção 6.6 (quarentena `conformance_pending`, com as exceções para regressões e achados de segurança); item novo no portão 6.4 (os itens seguintes foram renumerados de 2–4 para 3–5); linha de portão com o teste ao vivo do Portico nas Sprints 4 e 13; linha sobre o cabeçalho "HLA-4 RTI" dos scripts na Sprint 12.
  - Este arquivo, criado do zero (TM-001 a TM-003).
- **Decisões tomadas:** D1, D2, D5, D6 e Q3/Q4 da Sprint 0, conforme `sprints/SPRINT-00.md`.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** `git diff PLANO-HLA-EVOLVED.md`; `go build ./...` (nenhum código alterado).

---

## TM-004 · 29/11/2026 · T0.1.1 · Scripts de verificação sem `./pkg/cabi`

- **O que foi feito:** `scripts/test-all.sh` e `scripts/test-all.bat` reduzidos a três passos: `go vet ./...`, `go build ./...`, `go test -race -count=1 -cover ./...`. Removidos os passos de `./pkg/cabi`, pacote que não existe mais. O cabeçalho "HLA-4 RTI" foi mantido (D6, Sprint 12). Final de linha LF preservado (`.gitattributes`: `* text=auto eol=lf`).
- **Decisões tomadas:** nenhuma além do escopo aprovado.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Observação de medição:** `cmd /c "script.bat & echo %errorlevel%"` mostra o código errado, porque o `cmd` expande `%errorlevel%` antes de executar a linha. O código de saída do `.bat` deve ser medido pelo chamador (ex.: `$LASTEXITCODE` no PowerShell).
- **Evidência:** antes da mudança, os dois scripts falhavam no passo 2 (`pattern ./pkg/cabi/...: GetFileAttributesEx .\pkg\cabi\: The system cannot find the file specified.`), com código de saída 1. Depois da mudança, os três passos rodam: `vet` sem avisos, `build` sem erros, e a suíte falha em `test/integration` (`TestHLA4_WebProfile_11Stages`: `createFederationExecution failed with status ERROR: file does not exist`), com código de saída 1 nos dois scripts. Causa: o teste usa `crc.CanonicalFOMDir = "../../examples/java-federate/foms"` (`test/integration/web_gateway_test.go:147`), pasta removida no commit `93eb07f`. A falha foi encaminhada para a triagem da T0.2, conforme o escopo da T0.1.1.

---

## TM-005 · 29/11/2026 · T0.1.1 (pós-aprovação) · Correção do TM-001 (marcos 33 e 34)

- O TM-001 atribuía ao Portico dois comportamentos internos (reserva dos handles 1 a 500 para o MOM, `MAX_MOM_HANDLE = 500`; comparação de nomes sem o prefixo `HLAobjectRoot.`). O código atual não comprova nenhum dos dois: ficam **não verificados** e deixam de valer como registro.
- Verificado no código: os geradores de handles de classe de objeto, atributo, classe de interação, parâmetro **e dimensão** começam em 1001 (`pkg/crc/core/omt_registry.go:143-147`); o sintetizador do modelo Portico preenche `qualifiedName` e `vsafeQualifiedName` (`pkg/crc/portico/wire/fom_synthesizer.go:120-122`, `:231`).
- O motivo da faixa a partir de 1001 será verificado por teste contra o Portico 2.2.0 de referência na T0.1.3 ou no portão da Sprint 4. Só depois disso volta a ser registrado.
- A faixa de handles a partir de 1001 será reavaliada na Sprint 9, quando o MOM for implementado, porque as classes do MIM também recebem handles.
- **Decisões tomadas:** regra do desenvolvedor de 29/11/2026: conhecimento sobre o CRC só é registrado depois de verificado no código atual, com arquivo e linha.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** leitura de `pkg/crc/core/omt_registry.go:138-148` e `pkg/crc/portico/wire/fom_synthesizer.go:118-123`, `:231-243`; `grep -rnE 'MAX_MOM|500'` em `pkg/` sem ocorrência relacionada a handles.

---

## TM-006 · 29/11/2026 · T0.1.2 · Executor e verificador da suíte `conformance_pending`

- **O que foi feito:**
  - Ferramenta interna `scripts/tools/pendingsuite` (Go, `package main`): descobre os testes em quarentena, verifica as regras da 6.6, roda `go vet -tags conformance_pending ./...` e só os testes em quarentena (`go test -race -count=1 -json -tags conformance_pending -run '^(...)$'`, pacote por pacote) e imprime um relatório determinístico.
  - Invólucros `scripts/test-conformance-pending.sh` e `.bat` (com `go run`, sem gerar binário).
  - Guarda de distribuição `scripts/tools/distguard` (só testes): nenhum pacote de `cmd/` ou `pkg/`, nem seus testes, importa `scripts/`; os `build-crc.*` só compilam pacotes de `cmd/`; binários em `scripts/tools/*/` são ignorados pelo git e os fontes e fixtures não.
  - `.gitignore`: `/scripts/tools/*/*`, com reinclusão de `*.go` e `testdata/`.
- **Decisões tomadas (formato mecânico da regra 6.6.2):** o comentário que precede cada teste em quarentena precisa ter uma linha `Cláusula: IEEE 1516.1-2010 n.m` (ou `1516.2-2010`; uma ou mais) e uma linha `Destino: Sprint N` ou `Destino: TN.M`; o nome do teste precisa aparecer como palavra inteira na `CONFORMANCE-MATRIX.md`.
- **Decisões tomadas (isolamento):** um arquivo está em quarentena quando compila com a tag e não compila sem ela, na plataforma atual (`go/build.Context.MatchFile`, a mesma regra do `go`). São violações: a tag não isola o arquivo da suíte padrão (ex.: `conformance_pending || x`); arquivo com a tag que nunca compila nesta plataforma (a quarentena não pode depender de plataforma); `// +build` sem `//go:build`; `//go:build` e `// +build` divergentes. Arquivos com `!conformance_pending` pertencem à suíte padrão.
- **Decisões tomadas (códigos de saída):** 0 quando as regras valem e tudo compila (falha de teste em quarentena é esperada; teste que passa inesperadamente é destacado, sem falhar, conforme 6.6.4); 1 em violação, erro de compilação, falha do vet, teste pulado ou sem resultado (um pânico deixa os testes seguintes do pacote sem resultado); 2 em erro de operação. Pelo `go run`, todo código diferente de 0 chega como 1.
- **Lição registrada:** `cmd.exe` interpreta mal UTF-8 multibyte em arquivos `.bat` com final LF: a primeira versão do invólucro, com comentários acentuados, entrou em laço (`'uarentena' não é reconhecido...`). Os `.bat` do projeto devem ser só ASCII; o invólucro registra isso no próprio cabeçalho.
- **Cláusulas usadas:** nenhuma da IEEE (ferramenta de processo).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** ver o relatório da T0.1.2 (Red com o pacote sem compilar e `TestToolsAreNotBuiltIntoRepo` falhando; Red dos dois testes de erro de escrita; Green de 20 + 4 testes com `-race`; 100 execuções no repositório com saída idêntica; `scripts\test-all.bat`).

---

## TM-007 · 29/11/2026 · T0.1.2 (pós-aprovação) · Tamanho da T0.1.2, regra de estimativa e repetições de determinismo

- **Tamanho:** a T0.1.2 entregou 824 linhas de produção sem comentários e linhas em branco (963 no total: `discover.go` 384, `runner.go` 158, `main.go` 125, `report.go` 117, `rules.go` 40), acima do limite de cerca de 500 da seção 6.1. A tarefa deveria ter sido dividida; o desenvolvedor aceitou a entrega como está.
- **Regra nova do desenvolvedor:** cada tarefa da decomposição traz uma estimativa de linhas de produção; acima de cerca de 500, a tarefa é dividida antes de começar. Aplicada já na `sprints/SPRINT-00.md` (T0.5 dividida em T0.5.1 e T0.5.2).
- **Repetições de determinismo:** a regra das 100 execuções com saída idêntica (seção 6.3, item 5) vale só para serialização e protocolo. Nas ferramentas de apoio: `TestReport_Deterministic10` (10 montagens do relatório com as entradas embaralhadas) e `TestExecute_RepeatedRunsIdentical` (2 execuções completas). Retiradas as 100 execuções previstas para a T0.5.
- **Rastreabilidade:** os nomes reais dos testes da T0.1.2, com o nome previsto quando mudou, estão na `sprints/SPRINT-00.md`.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** contagem por arquivo com `grep -vE '^\s*(//|$)'`; `go test -race -count=1 ./scripts/tools/...` verde depois do ajuste das repetições.

---

## TM-008 · 29/11/2026 · T0.1.3 · Comando documentado para o teste ao vivo com Portico

- **O que foi feito:** `scripts/test-live-portico.sh` e `.bat` rodam `TestIntegration_LivePortico_*` (`test/integration/live_portico_test.go`) com `PORTICO_LIVE_TEST=true` e o endereço de `VALHALLA_LIVE_PORTICO_ADDR`. Saem com 2 sem a variável e com 1 se o teste falhar, for pulado ou nenhum teste ao vivo passar; nunca terminam em 0 sem o teste ter rodado. O cabeçalho dos dois documenta a preparação.
- **Ambiente verificado nesta tarefa:**
  - A JRE embutida em `C:\Magno\Projetos\portico\portico-2.2.0\jre` é uma JRE para Linux (`jre/bin/java`: ELF 64-bit, `IMPLEMENTOR="Ubuntu"`, `JAVA_VERSION="11.0.19"` no arquivo `jre/release`). Por isso o `bin\rtiexec.bat` da instalação falha no Windows (`'...\jre\bin\java' não é reconhecido`).
  - O executivo roda com o comando do próprio `rtiexec` e o JDK 22 da máquina, a partir da pasta da instalação: `"%JAVA_HOME%\bin\java" -jar lib\portico.jar rti`. Ele lê o `.\RTI.rid` da instalação e escuta em `SITE_LOCAL:52295`, que nesta máquina é `192.168.1.160:52295`.
  - A federação `ExampleFederation`, que o teste exige, é criada pelo federado de exemplo de `portico-3.0-homolog/ieee1516e` (`ieee1516e.ExampleFederate`, `java-ieee1516e.jar` + `lib\portico.jar`), que fica parado no ponto `ReadyToRun` esperando Enter.
- **Decisões tomadas:** usar o JDK 22 da máquina (`JAVA_HOME`) no lugar da JRE embutida, que não roda no Windows. O jar do Portico é o mesmo.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** cenário 1 (sem variável): `.sh` e `.bat` com código 2. Cenário 2 (`127.0.0.1:1`): conexão recusada, `--- FAIL`, código 1 nos dois. Cenário 3 (executivo real em `192.168.1.160:52295`): `--- PASS: TestIntegration_LivePortico_HandshakeAndProbe`, com `JoinFederation`, `SyncPointAchieved` e `ResignFederation` respondidos com `ControlResponseOK(3)` e `WelcomePack` de 33.512 bytes; código 0 nos dois. Depois do teste, os processos Java do executivo e do federado foram encerrados e a porta 52295 ficou livre. `scripts\test-all.bat`: só a falha anterior `TestHLA4_WebProfile_11Stages` (T0.2).

---

## TM-009 · 29/11/2026 · T0.1.3 (pós-aprovação) · Correção do TM-002 (versão do Portico)

- O executivo de referência é o **Portico 3.0.0 (build 0)**, segundo o próprio código em execução: banner do executivo (`Portico Version: 3.0.0 (build 0)`), log do LRC (`Portico version: 3.0.0 (build 0)`) e resposta de handshake (`Portico Router (3.0.0 (build 0))`), observados na T0.1.3.
- O manifesto de `lib\portico.jar` (`Product-Version: 2.2.0`) e o nome da pasta `portico-2.2.0` não correspondem à versão. O nome da pasta `portico-3.0-homolog` corresponde.
- Onde o TM-002 e o TM-005 dizem "2.2.0", vale 3.0.0.
- **Decisões tomadas:** aprovado pelo desenvolvedor em 29/11/2026; assunto encerrado.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** logs do executivo e do federado de exemplo e saída do `TestIntegration_LivePortico_HandshakeAndProbe` na T0.1.3 (TM-008).

---

## TM-010 · 29/11/2026 · T0.1.4 · Todos os `.bat` do repositório só em ASCII

- **O que foi feito:** pacote só de testes `scripts/tools/scriptguard`. `TestBatchFilesAreASCII` lista os `.bat`/`.cmd` com `git ls-files --cached --others --exclude-standard` (versionados e novos fora do `.gitignore`, em todo o repositório) e falha com `arquivo:linha:coluna` e o valor do primeiro byte ≥ 0x80. `TestBatchFilesAreASCII_FindsFiles` impede que uma listagem vazia passe em silêncio. `TestBatchFilesAreASCII_DetectsNonASCII` cobre ASCII com LF e CRLF, vazio, comentário acentuado, BOM UTF-8, byte 0xFF isolado e controles ASCII. `TestIsBatchFile` cobre a extensão sem diferenciar maiúsculas.
- **Decisões tomadas:** caracteres de controle ASCII (< 0x80) são aceitos; a regra é só "nenhum byte ≥ 0x80".
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** Red com o pacote sem compilar (funções inexistentes) e com o arquivo de prova não versionado `scripts/_red_probe.bat` (comentário acentuado): `scripts/_red_probe.bat:2:11: byte 0xC3 fora do ASCII`; arquivo apagado em seguida. Green com `-race`; `scripts\test-all.bat` com só a falha anterior da T0.2.

---

## TM-011 · 29/11/2026 · T0.1.5 · Scripts na raiz para iniciar o executivo Portico

- **O que foi feito:** `start-portico.bat` e `start-portico.sh` na raiz. `RTI_HOME` (padrão `C:\Magno\Projetos\portico\portico-2.2.0`) e `JAVA_HOME` (padrão `C:\jdk-22`) configuráveis por variável de ambiente; saída 2 com mensagem se `lib\portico.jar`, `RTI.rid` ou o `java` não existirem ou se a porta do `tcp-server` não estiver no `RTI.rid`; saída 1 se a porta já estiver em escuta. Executam `java -jar lib\portico.jar rti` a partir de `RTI_HOME` e, quando a porta entra em escuta, mostram `VALHALLA_LIVE_PORTICO_ADDR=<endereço>:<porta>`.
- **Lição registrada:** com final LF (imposto pelo `.gitattributes`), o `cmd.exe` não encontrou um rótulo chamado por `call "%~f0" :announce` ("O sistema não pode localizar o rótulo em lote especificado - announce"). O `start-portico.bat` não usa rótulos: só blocos `if`/`for`, e o auxiliar que espera a porta é um comando PowerShell disparado com `start /b`. Os outros `.bat` com `goto` (`test-all.bat`, `test-live-portico.bat`) funcionaram nos testes, mas o risco é o mesmo; ver a proposta no relatório da T0.1.5.
- **Observação:** quando a entrada padrão do executivo é fechada, o console do Portico (`rti />`) imprime `NullPointerException ... "commandline" is null`. Só acontece com a entrada redirecionada, não em uso interativo.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** (1) `RTI_HOME` inexistente: mensagem e código 2 nos dois. (2) `JAVA_HOME` inexistente: mensagem e código 2 nos dois. (3) Executivo iniciado pelo `.bat` e pelo `.sh`: `executive listening at 192.168.1.160:52295` e `VALHALLA_LIVE_PORTICO_ADDR=192.168.1.160:52295`. (4) Com o executivo do `.bat` e o federado de exemplo, `scripts/test-live-portico.sh` passou (código 0). (5) Segunda instância com a porta ocupada: mensagem e código 1 nos dois. (6) `TestBatchFilesAreASCII` cobre o `start-portico.bat`. Processos Java encerrados ao final; porta livre. `scripts\test-all.bat` com só a falha anterior da T0.2.

---

## TM-012 · 29/11/2026 · T0.1.6 · `.bat` e `.cmd` com final de linha CRLF

- **Causa:** o `cmd.exe` procura rótulos (`:nome`, usados por `goto` e `call :nome`) lendo o arquivo em blocos, e com final de linha só LF essa busca pode errar a posição e não achar o rótulo. Foi o que aconteceu na T0.1.5: `call "%~f0" :announce` falhou com "O sistema não pode localizar o rótulo em lote especificado - announce" (TM-011). O `.gitattributes` impunha LF a todos os arquivos (`* text=auto eol=lf`).
- **O que foi feito:** `.gitattributes` com `*.bat text eol=crlf` e `*.cmd text eol=crlf`. `git add --renormalize .` não mudou o conteúdo dos `.bat` no índice (o repositório continua guardando LF; o git converte para CRLF na árvore de trabalho); os 8 `.bat` foram recriados a partir do índice e estão com CRLF. `scriptguard` ganhou `TestBatchFilesUseCRLF` (nenhum LF sem CR na árvore de trabalho), `TestBatchFilesHaveCRLFAttribute` (`git check-attr eol` = `crlf`) e `TestFirstBareLF` (detector).
- **Decisões tomadas:** o `start-portico.bat` continua sem rótulos (dupla proteção).
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** Red: os 8 `.bat` reportados com LF na linha 1 e atributo `eol=lf`. Green com `-race`. Todos os `.bat` executados depois da mudança: `test-all.bat` (só a falha anterior da T0.2), `test-conformance-pending.bat` (OK, código 0), `test-live-portico.bat` (cenários 1, 2 e 3: códigos 2, 1 e 0), `start-portico.bat` (endereço `192.168.1.160:52295`; segunda instância recusada com código 1), `build-crc.bat` (dois binários gerados; `dist/` removida em seguida), `make-icons.bat` (`.syso` regerados idênticos aos versionados), `portico-3.0-homolog\ieee1516e\windows.bat` e `portico-3.0-homolog\aditional\windows.bat` (uso, código 0; `execute Federado1` usado como federado no teste ao vivo).

---

## TM-013 · 29/11/2026 · T0.2 · Linha de base da suíte do CRC

- **O que foi feito:** medição sem alteração de código, no commit `05317fc` (Go 1.25.4, windows/amd64). Resultado completo em `sprints/SPRINT-00-baseline.md`.
- **Resultado:** `go vet` e `go build` limpos; `go test -race -count=1 -cover ./...` idêntico em 3 execuções (13 pacotes passam, `test/integration` falha); `-count=20` em `pkg/crc`, `pkg/crc/portico/transport` e `test/integration` sem nenhuma instabilidade; 0 data races.
- **Triagem:** uma falha, `TestHLA4_WebProfile_11Stages`, causada por recurso de teste removido na reestruturação: o teste usa `CanonicalFOMDir = "../../examples/java-federate/foms"` (`test/integration/web_gateway_test.go:147`), pasta removida no commit `93eb07f`. Não é defeito do CRC (verificado em `pkg/crc/fom_service.go:41-50`). Proposta T0.2.1: apontar para `../foms`, onde o arquivo está desde o commit `37cf82b`.
- **Verificado no código (para T0.3):** `pkg/crc/fom_service.go:60` descarta o erro de `filepath.WalkDir` (`_ =`) e o callback descarta o erro de cada entrada (`:61-63`). `pkg/crc/portico/wire/testdata/*.bin` não são lidos por nenhum teste.
- **Cobertura mais baixa:** `pkg/crc` com 30,3%.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** `sprints/SPRINT-00-baseline.md` (saídas completas das 3 execuções e resumo das 60 repetições).

---

## TM-014 · 29/11/2026 · T0.2.1 · Caminho do FOM no `TestHLA4_WebProfile_11Stages`

- **O que foi feito:** `test/integration/web_gateway_test.go:147`: `crc.CanonicalFOMDir` de `"../../examples/java-federate/foms"` (pasta removida no commit `93eb07f`) para `"../foms"` (`test/foms/ValhallaAdvanced.xml`). Só o caminho do recurso; nenhuma asserção, estágio ou dado do teste mudou.
- **Decisões tomadas:** mudança de recurso aprovada pelo desenvolvedor.
- **Cláusulas usadas:** nenhuma (o teste exercita o gateway Web em JSON, fora da norma; decisão A3 em aberto).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** Red: falha no estágio 2 (`createFederationExecution failed with status ERROR: file does not exist`). Green: os 11 estágios passam. `scripts\test-all.bat` com código 0 (14 pacotes, 0 avisos do vet, 0 data races); `scripts\test-conformance-pending.bat` OK. Cobertura de `pkg/crc` inalterada (30,3%), sem mudança de código de produção.

---

## TM-015 · 29/11/2026 · Plano · Divisão da Sprint 2 em 2a e 2b

- **O que foi feito:** a Sprint 2 (LRC, ponte interna e transporte) foi dividida, por decisão do desenvolvedor, porque criar o LRC, a ponte e a integração numa única sprint era grande demais para o protocolo da seção 6.
  - **Sprint 2a, LRC em Go:** só o LRC (T2a.1, a antiga T2.1), como pacote Go comum, testado diretamente contra o CRC real por testes em Go, sem Java e sem DLL.
  - **Sprint 2b, ponte interna e integração:** T2b.1 (compilar o LRC como biblioteca nativa, DLL no Windows e .so no Linux, com a ponte C estritamente interna, R5); T2b.2 (a antiga T2.2, ponte interna e decisão A5 por benchmark); T2b.3 (backend do SDK pela ponte); T2b.4 (a antiga T2.3, `connect`, `disconnect` e `connectionLost` ponta a ponta).
- **Arquivos alterados:** `PLANO-HLA-EVOLVED.md` (seção 5, observação da A5: "Sprint 2b"; seção 7, Sprint 2 substituída pelas Sprints 2a e 2b; seção 8, risco da ponte na Sprint 2b); `sprints/SPRINT-00.md` (critério de aceite da T0.3: lição para a T2a.1). A `CONFORMANCE-MATRIX.md` não cita a Sprint 2.
- **Consequência:** o verificador da quarentena passou a aceitar destinos `Sprint Na` e `TNa.M` (commit `e4cd74c`, `TestDiscover_TargetAcceptsSprintSuffix`).
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** `git diff` das seções alteradas.

---

## TM-016 · 29/11/2026 · T0.3 · Triagem do `audit3` para o CRC

- **O que foi feito:** `docs/audit3.md` recuperado do commit `55bc12d` sem modificação, com aviso de documento histórico no topo. Triagem completa em `sprints/SPRINT-00-audit3-triage.md`, conferida contra o código atual com arquivo e linha.
- **Resultado:** nenhum achado de segurança pendente no CRC: os P0 (2.1, 2.3, 2.4, 2.9) e as corridas do 6.1 estão corrigidos e provados por teste. 35 testes citados como prova executados com `-race`: 35 passaram. Parciais: 3.6 (atributo sem dono e nunca divestido ainda pode ser atualizado), 3.7 (DDM com handles legados 0..3 e eixo pelo nome da dimensão), 3.9 (caminho legado de `ParseWelcomePack`, sintetizador do modelo Portico com valores fixos, nomes padrão inventados), 4.1 (erros ainda descartados, inclusive sucessos falsos em `mustSerializeControl`, `RegisterAndBroadcastObject` e `DeleteAndBroadcastObject`). Achados de LRC, SDKs, C-ABI e documentação removidos: não aplicáveis, com a lição apontada para as tarefas que reconstroem cada parte.
- **Decisões do desenvolvedor:** Q-T0.3-a (erros engolidos agendados na sprint que toca o código, sem quarentena; sucessos falsos como primeira tarefa da Sprint 4); Q-T0.3-b (reforço do `TestJOSDecoder_Adversarial_BlockDataLongBounds` na T0.3.1); Q-T0.3-c (cada sprint verifica seus itens "não verificado"); texto da seção 7 do plano aprovado e aplicado (Sprints 2a, 3, 4, 5, 6, 7 e 12).
- **Regra nova no plano (seção 6.3, item 10):** toda tarefa que alterar código de produção de `pkg/crc` (e de seus subpacotes) aumenta a cobertura de cada pacote alterado e nunca a reduz; se não puder aumentar, aplica-se a regra de parada.
- **Verificado no código (correções desta triagem):** o 3.8 no CRC está corrigido (`pkg/crc/portico_session.go:345-362`); o teste citado para 3.2 é parcialmente circular (decodifica com o próprio decodificador); `TestJOSDecoder_Adversarial_BlockDataLongBounds` aceita qualquer erro (nota N1).
- **Observação para a Sprint 4:** o item "Corrigir no motor os achados do `audit3` sobre publicação sem validação e privilégio de exclusão" (3.4 e 3.5) descreve problemas que a triagem encontrou corrigidos com teste; na Sprint 4 resta confirmá-los por VAL4 e pela integração.
- **Cláusulas usadas:** 1516.1-2010 cláusulas 5, 6, 7, 9 e 10.30 (classificação dos achados 3.4 a 3.7).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** "atributo sem dono" no 3.6 entendido como atributo que nenhum federado possui (6.10 exige posse para atualizar, `AttributeNotOwned`).
- **Evidência:** `sprints/SPRINT-00-audit3-triage.md`; saída dos 35 testes; `git diff PLANO-HLA-EVOLVED.md`.

---

## TM-017 · 29/11/2026 · T0.3.1 · Reforço de `TestJOSDecoder_Adversarial_BlockDataLongBounds`

- **O que foi feito:** `pkg/crc/portico/wire/jos_security_adversarial_test.go`: cada comprimento inválido de `TC_BLOCKDATALONG` (`-1`, `MinInt32`, `MaxInt32`, `maxJOSAllocation + 1`) passa a exigir o erro de limite (`TC_BLOCKDATALONG length … out of bounds`, `jos_decoder.go:229-230`), e não qualquer erro; dois casos de controle (0 e 3 bytes presentes) continuam aceitos e são decodificados com o conteúdo certo. Nenhum código de produção alterado.
- **Prova de que o reforço discrimina:** numa cópia do commit `a6661f7` fora do repositório (`git archive`), com a checagem de limite removida de `ReadObject` (comportamento do `audit3` 2.1): o teste original **passava** em `MaxInt32_2GiB` e `ExceedsMaxAllocation` (alocava e falhava depois por `EOF`); o reforçado **falha** nesses dois (`expected bounds rejection … got: EOF`). Nos casos negativos, os dois falham por `panic: makeslice`. No código atual, o reforçado passa nos quatro casos e nos controles. A cópia foi apagada.
- **Decisões tomadas:** Q-T0.3-b.
- **Cláusulas usadas:** nenhuma (dialeto Portico).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** saídas das execuções na cópia e no repositório; `scripts\test-all.bat` com código 0; cobertura de `pkg/crc/portico/wire` de 65,2% para 65,5%.

---

## TM-018 · 29/11/2026 · Plano · Decisão R7 (gateway Web em JSON) e texto da Sprint 4

- **Decisão R7 (antiga A3, opção c):** o gateway Web em JSON (`pkg/crc/web_*`) deixa de ser forma de acesso de federados, porque não faz parte da norma. O painel web (`web_dashboard.html`) fica só como ferramenta de operação e monitoramento, somente leitura, sem agir como federado; a partir da Sprint 9 obtém os dados pelo MOM. A remoção do acesso de federados e do `test/integration/web_gateway_test.go` é feita na Sprint 12, com testes novos que cubram o painel e provem que ele não age como federado.
- **Arquivos alterados:** `PLANO-HLA-EVOLVED.md` (R7 na seção 5, A3 retirada das decisões em aberto, linha nova na Sprint 9, Sprint 12 com R7 e a linha de remoção); `CONFORMANCE-MATRIX.md` ("Sobrando no CRC": ação da R7); `sprints/SPRINT-00-audit3-triage.md` (destino do 8.2.6).
- **Sprint 4:** o item sobre os achados 3.4 e 3.5 do `audit3` passa a pedir a confirmação, pelo VAL4 e na integração, das correções já existentes (TM-016).
- **Registros históricos:** o `sprints/SPRINT-00-baseline.md` e o TM-014 citam a "decisão A3 em aberto"; valem para o momento em que foram escritos. A A3 é a R7 a partir desta entrada.
- **Cláusulas usadas:** nenhuma.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** `git diff` das seções alteradas.

---

## TM-019 · 29/11/2026 · T0.4.1 (levantamento) · Correção da matriz: `connect`, `disconnect` e `connectionLost`

- **Erro encontrado:** a `CONFORMANCE-MATRIX.md` marcava `connect` (4.2) e `disconnect` (4.3) com ✅ nas três colunas do CRC. O código atual não trata as mensagens VAL4 `NativeMsgConnect` (1) e `NativeMsgDisconnect` (2), definidas em `pkg/common/protocol.go:20-21` e usadas em nenhum outro lugar: uma mensagem de tipo 1 recebe `unknown message type: 0x01` (`pkg/crc/native_handler.go`, fim do laço de despacho). No CRC, conectar é abrir a sessão TCP com o preâmbulo `VAL4`, e desconectar é fechá-la; ao detectar o fim da sessão, o CRC faz o resign do federado (`native_handler.go:120-126`).
- **Decisão do desenvolvedor (29/11/2026):** `connect` e `disconnect` são implícitos no VAL4. O LRC (Sprint 2a) controla localmente os estados conectado e em federação e lança `AlreadyConnected`, `NotConnected`, `FederateIsExecutionMember` e `ConnectionFailed`; `connectionLost` também é gerado pelo LRC. Os tipos 1 e 2 são removidos do VAL4 (T0.4.0.8).
- **Correção:** linhas 4.2, 4.3 e 4.4 da matriz com ➖ nas três colunas do CRC (local ao LRC), com o motivo; resumo do CRC ajustado nessas três linhas.
- **Decisão relacionada:** exceções da norma identificadas por código numérico próprio no VAL4, numa tabela fechada e gerada a partir das 110 exceções oficiais; os códigos de estilo HTTP deixam de existir (T0.4.0).
- **Cláusulas usadas:** IEEE 1516.1-2010 4.2, 4.3, 4.4.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** busca por `NativeMsgConnect`/`NativeMsgDisconnect` em `pkg/`, `cmd/` e `test/` (só a definição); leitura do laço de despacho em `native_handler.go`.

---

## TM-020 · 29/11/2026 · T0.4.0.1 · Tabela de códigos de exceção do VAL4

- **O que foi feito:** ferramenta `scripts/tools/exccodes` (lê as exceções oficiais e gera a tabela; modo `-check`) e tabela gerada `pkg/common/hla_exceptions_gen.go`, com `ExceptionCode`, as faixas e as 110 constantes `Exc*`; funções escritas à mão em `pkg/common/hla_exceptions.go` (`IsValid`, `Name`, `ExceptionCodeByName`, `Exceptions2010`) e a diretiva `go:generate go run ../../scripts/tools/exccodes -root ../..`.
- **Fonte:** `docs/1516.1-2010_downloads/IEEE1516-2010_Java_API/java/src/hla/rti1516e/exceptions/` (110 arquivos versionados): 109 classes estendem `RTIexception`, e `RTIexception` estende `Exception`. `RTIexception` não é abstrata e entra na tabela.
- **Faixas de códigos (decisão I-1):** `0` = sem exceção (nunca enviado como erro); `1` a `999` = IEEE 1516.1-2010, de 1 a 110 em ordem alfabética do nome da classe; a partir de `1001` = reservado para a IEEE 1516.1-2025. A ordem alfabética é a ordem de bytes (`sort.Strings`): maiúsculas antes de minúsculas, por exemplo `RTIexception` (90) e `RTIinternalError` (91) antes de `RegionDoesNotContainSpecifiedDimension` (92). Exemplos: `AlreadyConnected` = 1, `RTIinternalError` = 91, `UnsupportedCallbackModel` = 110.
- **Regras do gerador:** cada `.java` declara exatamente uma classe pública com o nome do arquivo, que estende `RTIexception` (a própria `RTIexception` estende `Exception`); comentários são ignorados; qualquer desvio é erro explícito, nunca lista parcial; mais de 999 nomes é erro; saída determinística e formatada por `go/format`.
- **Decisões tomadas:** I-1 (faixas), I-3 (gerador próprio; unificação avaliada na T0.5).
- **Cláusulas usadas:** IEEE 1516.1-2010, API Java oficial, pacote `hla.rti1516e.exceptions`.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Correção de teste durante o Green:** `TestGenerate_CodesSortedContiguous` procurava a constante com um único espaço, mas o `go/format` alinha as colunas; o teste passou a aceitar qualquer espaço entre nome e tipo, exigindo o mesmo nome e o mesmo número. Era teste novo desta tarefa, ainda não aprovado.
- **Evidência:** Red (pacotes sem compilar); Green: `exccodes` 9 testes, `pkg/common` 3 testes novos, com `-race`; `go run ./scripts/tools/exccodes -check` com código 0; `scripts\test-all.bat` com código 0; cobertura de `pkg/common` de 64,0% para 64,3%; `exccodes` com 85,3%.

## TM-021 · 29/11/2026 · T0.4.0.2 · Código de exceção no ErrorResponsePayload

- **O que foi feito:** `ErrorResponsePayload.ErrorCode` passou de `uint16` para `common.ExceptionCode`, sem mudar o layout (`[ErrorCode:2 LE, Offset0:4 LE]` + `Message`), em `pkg/common/payloads_object_time.go`. Em `pkg/crc/native_handler.go`, nova `sendNativeException(session, reqID, common.ExceptionCode, err)`, que monta e envia o `NativeMsgError`; a `sendNativeError` antiga virou transitória e só repassa para ela com `common.ExceptionCode(code)`.
- **Mudança de sequência (regra 6.5, aprovada pelo desenvolvedor em 29/11/2026):** a rejeição de 0 e de códigos fora da tabela no `MarshalBinary`/`UnmarshalBinary` passou da T0.4.0.2 para a T0.4.0.8. Motivo: 132 dos 136 envios do CRC ainda usam códigos de estilo HTTP até as T0.4.0.3 a T0.4.0.7, e o codificador estrito agora deixaria a suíte vermelha entre as subtarefas (6.1). Condições registradas no `SPRINT-00.md`: a `sendNativeError` de transição sai obrigatoriamente na T0.4.0.8 e o portão da Sprint 0 não é aprovado enquanto ela existir; a T0.4.0.8 acrescenta um teste que garante que não resta conversão de número solto para `ExceptionCode` (como `ExceptionCode(404)`) fora do arquivo gerado.
- **Brecha de tipo aberta pela transição:** enquanto a `sendNativeError` existir, um código HTTP (400, 404…) continua chegando ao fio como `ExceptionCode` fora da tabela. Fecha na T0.4.0.8.
- **Códigos fixados no protocolo:** `TestExceptionCodes_PinnedOnWire` fixa, pelo nome escrito como texto (não pela constante gerada), `AlreadyConnected` = 1 (primeiro), `FederateNotExecutionMember` = 36, `InvalidRegion` = 67, `NotConnected` = 81, `ObjectInstanceNotKnown` = 88, `RTIexception` = 90, `RTIinternalError` = 91, `RegionDoesNotContainSpecifiedDimension` = 92 e `UnsupportedCallbackModel` = 110 (último, com a tabela em 110 códigos), conferindo também os 2 primeiros bytes no fio. Mudar um desses números é mudar o protocolo.
- **Vetor de bytes fixo:** `{ErrorCode: RTIinternalError, Message: "boom"}` = `5B 00 06 00 00 00 62 6F 6F 6D`; sem mensagem, `AlreadyConnected` = `01 00 06 00 00 00`.
- **Decisões tomadas:** sequência acima.
- **Cláusulas usadas:** IEEE 1516.1-2010, API Java oficial, pacote `hla.rti1516e.exceptions` (via TM-020).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:** Red (os dois pacotes não compilavam: campo `uint16` e `sendNativeException` inexistente); Green: `pkg/common` 3 testes novos (`TestErrorResponsePayload_GoldenVector`, `TestExceptionCodes_PinnedOnWire`, `TestErrorResponsePayload_RejectsMalformed`) e `pkg/crc` 2 (`TestSendNativeException_WritesErrorWithExceptionCode`, `TestSendNativeException_ClosedSessionReturnsError`). Mutação: trocar os nomes 91 e 92 no arquivo gerado faz `TestExceptionCodes_PinnedOnWire` falhar (arquivo restaurado depois). `go run ./scripts/tools/exccodes -check` com código 0; `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races). Cobertura: `pkg/common` de 874/1359 (64,31%) para 876/1359 (64,46%); `pkg/crc` de 1064/3508 (30,33%) para 1067/3509 (30,41%).

## TM-022 · 29/11/2026 · T0.4.0.3 · Exceções da cláusula 4 e dos erros de protocolo no VAL4

- **O que foi feito:** novo `pkg/crc/native_exceptions.go`, com:
  - `engineExceptions`, que associa os erros sentinela do motor (`pkg/crc/errors.go` e `pkg/common/errors.go`) à exceção da norma;
  - as listas `throws*` dos serviços 4.5, 4.6, 4.9, 4.11 e 4.14 (união das sobrecargas do `RTIambassador.java` oficial);
  - `exceptionFor(err, declared...)`, que só devolve exceção declarada pelo serviço e, em qualquer outro caso, `RTIinternalError`.

  Os 17 envios de `native_handler.go` (2) e `native_dispatchers.go` (15) passaram para `sendNativeException`; a decomposição contava 3 em `native_handler.go` porque incluía a definição da `sendNativeError`, que continua só como transição (sai na T0.4.0.8).
- **Mapeamento por envio:**

  | Envio | Exceção |
  | :--- | :--- |
  | Bit de PQC; tipo desconhecido (I-2) | `RTIinternalError` |
  | 4.5 payload malformado ou nome vazio | `RTIinternalError` |
  | 4.5 federação já existe | `FederationExecutionAlreadyExists` |
  | 4.5 FDD que não abre | `CouldNotOpenFDD` |
  | 4.5 FDD que não é XML legível | `ErrorReadingFDD` |
  | 4.5 conflito ao fundir módulos | `InconsistentFDD` |
  | 4.6 payload malformado ou nome vazio | `RTIinternalError` |
  | 4.6 federação não existe | `FederationExecutionDoesNotExist` |
  | 4.6 federados presentes | `FederatesCurrentlyJoined` |
  | 4.9 payload malformado ou nome do federado vazio | `RTIinternalError` |
  | 4.9 federação não existe | `FederationExecutionDoesNotExist` |
  | 4.9 já membro | `FederateAlreadyExecutionMember` |
  | 4.9 nome em uso | `FederateNameAlreadyInUse` |
  | 4.9 falha ao montar a resposta | `RTIinternalError` |
  | 4.11 e 4.14 sem join | `FederateNotExecutionMember` |
  | 4.11 e 4.14 payload malformado ou rótulo vazio | `RTIinternalError` |
  | 4.11 rótulo repetido | `RTIinternalError` (ver divergências) |
  | 4.14 rótulo não anunciado | `SynchronizationPointLabelNotAnnounced` |

- **Interpretação (classificação dos erros de FDD; a norma dá os nomes, não a fronteira):**
  - `CouldNotOpenFDD`: arquivo não resolvido ou sem leitura (`fs.ErrNotExist`, `*fs.PathError`);
  - `ErrorReadingFDD`: conteúdo que não é XML legível (`*xml.SyntaxError`, `xml.UnmarshalError`);
  - `InconsistentFDD`: conflito ao fundir no OMT módulos já lidos (`ErrDuplicateClass`, `ErrDuplicateAttribute`, `ErrDuplicateInteraction`, `ErrDuplicateParameter`, `ErrInvalidParentClass`);
  - qualquer outro erro de ingestão: `RTIinternalError`.

  É a mesma separação que os nomes das exceções sugerem (abrir, ler, consistência entre módulos). `InconsistentFDD` só é coberta por teste unitário de `exceptionFor`: não encontrei FDD real que leve o motor a esse erro, porque o `Ensure*` do OMT reaproveita classes e atributos existentes.
- **Divergências encontradas (não corrigidas aqui; destino Sprint 3, cláusula 4):**
  - **4.11, rótulo repetido:** a norma não declara exceção, e o resultado vai só pelo callback 4.12 (`synchronizationPointRegistrationFailed`). O CRC envia o callback e também uma resposta de erro, hoje `RTIinternalError`.
  - **4.9, nome do federado vazio:** a 1516-2010 tem sobrecargas de join sem nome do federado (o RTI atribui). O CRC rejeita, hoje com `RTIinternalError`.
  - **4.9, nome de federação `""`, `"*"` ou `"auto"`:** o CRC entra na primeira federação existente (`native_dispatchers.go`, `GetFirstFederation`). É comportamento proprietário no caminho visto pelo federado.
  - **Nomes e rótulos vazios em 4.5, 4.6, 4.11 e 4.14:** a norma não declara exceção para eles; respondem `RTIinternalError`.
- **Troca de teste aprovada (regras comuns da T0.4.0):** `pkg/crc/server_test.go:460` passou a esperar `RTIinternalError` (91) em vez de 400 no bit de PQC, mantendo a verificação do texto "post-quantum cryptography".
- **Cláusulas usadas:** IEEE 1516.1-2010 4.5, 4.6, 4.9, 4.11, 4.12 e 4.14 (API Java oficial, `RTIambassador.java`, throws); decisão I-2.
- **Decisões pela regra 2:** nenhuma.
- **Tamanho:** cerca de 128 linhas de produção (107 em `native_exceptions.go`, com comentários, e 21 alteradas nos dois handlers), acima da estimativa de cerca de 90 e abaixo do limite de 500.
- **Evidência:**
  - **Red:** os testes não compilavam sem as funções; depois, com as funções e os envios ainda em HTTP, falharam com os códigos 400 e 403 nos 6 testes `TestVAL4Exceptions_*` e em `TestServer_NativeRejectPQCFlag`.
  - **Green:** `TestNativeThrows_MatchOfficialAPI` compara cada lista com o throws lido do arquivo oficial; `TestExceptionFor_MapsEngineErrors` (24 casos); `TestExceptionFor_OnlyDeclaredExceptions`; 6 testes de ponta a ponta contra o CRC real (`TestVAL4Exceptions_ProtocolErrors`, `_CreateFederationExecution`, `_DestroyFederationExecution`, `_JoinFederationExecution`, `_RegisterFederationSynchronizationPoint`, `_SynchronizationPointAchieved`).
  - **Mutações:** tirar `FederatesCurrentlyJoined` da lista da 4.6 e trocar a exceção de um envio fizeram os testes falharem; os arquivos foram restaurados.
  - **Suíte:** `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races).
  - **Cobertura:** `pkg/crc` de 1067/3509 (30,41%) para 1181/3527 (33,48%), com todos os blocos de `native_exceptions.go` cobertos.

## TM-023 · 29/11/2026 · T0.4.0.3 · Matriz: divergências das linhas 4.9 e 4.11

- **O que foi feito:** as divergências registradas na TM-022 entraram na `CONFORMANCE-MATRIX.md`, com o texto aprovado pelo desenvolvedor.
  - **4.9 `joinFederationExecution`:** mensagem, handler e motor do CRC de ✅ para 🟡. A mensagem não leva módulos FOM adicionais (4.9.1 d), então o caso de `InconsistentFDD` (4.9.5 e) não é alcançável. O handler rejeita nome do federado vazio (`pkg/crc/native_dispatchers.go:77`), contra a 4.9.1 a): "If not provided, the RTI shall assign a unique name."; o motor não atribui nome (`pkg/crc/models.go:203`). Nome de federação `""`, `"*"` ou `"auto"` entra na primeira federação existente (`pkg/crc/native_dispatchers.go:89`).
  - **4.11 `registerFederationSynchronizationPoint`:** handler de ✅ para 🟡. No rótulo repetido, além do callback 4.12, o handler responde erro (`pkg/crc/native_dispatchers.go:197`), e a 4.11 não declara exceção para esse caso. A 4.12 continua ✅, porque o callback é enviado.
  - **Resumo do CRC:** mensagem 47/4/121/26/3; handler 45/6/121/26/3; motor 47/23/102/26/3. Os números foram conferidos recontando as 201 linhas da tabela.
- **Destino:** Sprint 3. O teste de ponta a ponta do join com módulo FOM adicional conflitante (4.9.5 e) também fica para a Sprint 3, porque exige o campo novo na mensagem de join e a detecção de conflito da 4.1.4.1 no motor.
- **Cláusulas usadas:** IEEE 1516.1-2010 4.9, 4.9.1, 4.9.5, 4.11 e 4.12.
- **Evidência:** `git diff CONFORMANCE-MATRIX.md`; recontagem das colunas do CRC a partir da tabela (201 linhas).

## TM-024 · 29/11/2026 · T0.4.0.3.1 · Exceções de FDD pela norma (corrige a interpretação da TM-022)

- **Correção:** a TM-022 tratou a fronteira entre as três exceções de FDD como interpretação e dizia que a norma dá os nomes, mas não o critério. A norma dá o critério:
  - **`CouldNotOpenFDD`:** 4.5.5 c) e 4.9.5 f), "Could not locate FOM module indicated by supplied designator.": o módulo não pode ser localizado nem aberto.
  - **`ErrorReadingFDD`:** 4.5.5 b) e 4.9.5 d), "Invalid FOM module.". A 4.1.4 diz que a criação e o join "shall reject, issuing an exception, any entity that is not a compliant FOM module", o que inclui XML bem formado que não é módulo OMT, e não só XML ilegível.
  - **`InconsistentFDD`:** 4.9.5 e), "Inconsistent FOM module.". A 4.9 diz que os módulos adicionais "shall not conflict with the current FDD"; a 4.1.4.1 aplica as regras de combinação também na criação e exige rejeição com exceção quando os módulos não podem ser combinados.

  A TM-022 continua como está; esta entrada a substitui nesse ponto.
- **Interpretação (divergência entre o texto e a API, decisão do desenvolvedor):** na criação, um conflito entre módulos é `InconsistentFDD`. Fundamentos:
  - todas as variantes de `createFederationExecution` na API Java oficial, parte normativa da IEEE 1516.1-2010, declaram `InconsistentFDD`;
  - a 4.1.4.1 aplica as regras de combinação na criação e exige rejeição com exceção;
  - `ErrorReadingFDD` descreve um módulo inválido em si, não um conflito entre módulos válidos.

  A ausência de "Inconsistent FOM module" na lista da 4.5.5 é tratada como omissão editorial. Verificação pela regra 2 na Sprint 3: criar federação com módulos conflitantes contra o Portico 3.0 real e comparar a exceção lançada.
- **O que foi feito:**
  - `pkg/crc/errors.go`: sentinelas `ErrFDDNotFound`, `ErrFDDInvalid` e `ErrFDDInconsistent`.
  - `IngestFOMIntoFederation` (`pkg/crc/fom_service.go`) classifica na fronteira da ingestão:
    - designador não resolvido ou arquivo que não abre: `ErrFDDNotFound` (o não resolvido continua reconhecível também como `os.ErrNotExist`);
    - erro de um módulo já aberto: `fddParseError`, que dá `ErrFDDInconsistent` para os erros do OMT que indicam conflito (`ErrDuplicateClass`, `ErrDuplicateAttribute`, `ErrDuplicateInteraction`, `ErrDuplicateParameter`, `ErrInvalidParentClass`) e `ErrFDDInvalid` para qualquer outro.

    O arquivo agora é lido com `os.ReadFile` e analisado com `ParseFOMXML`, para separar a abertura da análise sem heurística.
  - `exceptionFor` passou a mapear os três sentinelas e deixou as heurísticas globais de `fs` e `xml` e o mapeamento direto dos erros do OMT. Fora da ingestão, esses erros não são erros de FDD. Os casos correspondentes de `TestExceptionFor_MapsEngineErrors` foram trocados: os erros crus de `fs`, `xml` e OMT passam a esperar `RTIinternalError`, e os sentinelas de FDD, as três exceções. Era a especificação aprovada na TM-022 corrigida por esta decisão, não um afrouxamento.
- **Divergência encontrada (já existente, em quarentena pela 6.6):** o motor não detecta conflito da 4.1.4.1. Dois módulos com a mesma classe `A`, um com o atributo `x` e outro com `y`, são fundidos em silêncio, porque os `Ensure*` do OMT reaproveitam o que existe. O caso que eu supunha detectável (nome qualificado `B.A` colidindo com `A`) também é aceito: o motor resolve `B.A` como a `A` existente. Teste em quarentena: `pkg/crc/fom_conflict_pending_test.go`, `TestVAL4Pending_CreateWithConflictingFOMModules` (Cláusula 4.1.4.1 e 4.5.5; Destino Sprint 3). Hoje `InconsistentFDD` só é alcançada pelo teste unitário de `fddParseError`. O teste de ponta a ponta do join com módulo conflitante continua na Sprint 3 (TM-023).
- **Cláusulas usadas:** IEEE 1516.1-2010 4.1.4, 4.1.4.1, 4.5, 4.5.5, 4.9, 4.9.5; API Java oficial (`RTIambassador.java`, throws de `createFederationExecution` e `joinFederationExecution`).
- **Decisões pela regra 2:** uma, a ser verificada na Sprint 3 contra o Portico 3.0 (acima).
- **Tamanho:** 36 linhas de produção adicionadas e 22 removidas (`errors.go`, `fom_service.go`, `native_exceptions.go`), dentro da estimativa de cerca de 60.
- **Evidência:**
  - **Red:** sem compilar e depois, com os sentinelas declarados, 9 testes falhando pelo motivo esperado (erro cru em vez do sentinela; `RTIinternalError` em vez da exceção de FDD).
  - **Green:** `TestIngestFOM_ClassifiesFDDErrors` (inexistente, pasta, XML malformado em arquivo e inline, XML bem formado que não é OMT; módulo válido e módulo que só repete o FDD aceitos), `TestFDDParseError_Classification`, `TestIngestFOM_NotFoundKeepsErrNotExist`, `TestExceptionFor_FDDSentinels` e, de ponta a ponta, `TestVAL4Exceptions_CreateFederationExecution_FDD` (`ErrorReadingFDD` para XML bem formado que não é módulo OMT).
  - **Quarentena:** o teste falha pelo motivo esperado (resposta de sucesso em vez de `InconsistentFDD`). `scripts\test-conformance-pending.bat`: 1 teste em quarentena, falhando como esperado, e 1 violação (6.6.2, ainda não citado na matriz), que some com a linha 4.5 proposta.
  - **Suíte:** `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races).
  - **Cobertura:** `pkg/crc` de 1181/3527 (33,48%) para 1186/3528 (33,62%). Sem cobertura no bloco novo só a falha de `os.ReadFile` depois de o caminho resolver, que não tem reprodução portátil.
- **Matriz e plano (textos aprovados pelo desenvolvedor):** a linha 4.5 da `CONFORMANCE-MATRIX.md` passou a citar `TestVAL4Pending_CreateWithConflictingFOMModules`, com o motor de ✅ para 🟡 (resumo do motor: 46/24/102/26/3). A Sprint 3 do `PLANO-HLA-EVOLVED.md` ganhou dois itens: a combinação de módulos da 4.1.4.1 no `create` e no `join`, com a verificação pela regra 2 contra o Portico 3.0; e as divergências da cláusula 4 das TM-022 e TM-023. Com a citação, `scripts	est-conformance-pending.bat` termina com 0 violações.

## TM-025 · 29/11/2026 · T0.4.0.4 · Exceções da cláusula 5 no VAL4

- **O que foi feito:** os 24 envios de `pkg/crc/native_dispatch_declaration.go` (8 serviços, 3 envios cada) passaram para `sendNativeException`. Em `pkg/crc/native_exceptions.go` entraram:
  - as listas `throws*` de 5.2 a 5.9, conferidas com o `RTIambassador.java` oficial por `TestNativeThrows_MatchOfficialAPI`;
  - os mapeamentos de objetos do FOM não definidos: `ErrClassNotFound` e `ErrObjectClassNotDefined` para `ObjectClassNotDefined`; `ErrAttributeNotFound` e `ErrAttributeNotDefined` para `AttributeNotDefined`; `ErrInteractionNotFound` e `ErrInteractionClassNotDefined` para `InteractionClassNotDefined`.
- **Mapeamento por envio:**

  | Situação (todos os 8 serviços) | Exceção |
  | :--- | :--- |
  | Sem join | `FederateNotExecutionMember` |
  | Payload malformado | `RTIinternalError` |
  | Erro do motor | `exceptionFor` com o throws do serviço |

  Mensagens e serviços:
  - Publish e Unpublish Object Class: `publishObjectClassAttributes` e `unpublishObjectClass` (a mensagem de unpublish leva atributos, mas o handler cancela a classe inteira);
  - Subscribe Object Class Attrs: `subscribeObjectClassAttributes`, com a união das sobrecargas, que inclui `InvalidUpdateRateDesignator`;
  - Unsubscribe Object Class: `unsubscribeObjectClass`;
  - Publish, Unpublish, Subscribe e Unsubscribe Interaction Class: 5.4, 5.5, 5.8 e 5.9.
- **Divergência encontrada (já existente, em quarentena pela 6.6, destino Sprint 4):** os cancelamentos 5.3, 5.5, 5.7 e 5.9 nunca rejeitam classe não definida, embora o throws declare `ObjectClassNotDefined` ou `InteractionClassNotDefined`. O `InterestMatcher` não valida a classe (`pkg/crc/core/interest_matcher.go:105`, `:168`, `:228` e `:361`) e responde sucesso. Testes em `pkg/crc/native_dm_pending_test.go`: `TestVAL4Pending_UnpublishObjectClass_Undefined`, `TestVAL4Pending_UnpublishInteractionClass_Undefined`, `TestVAL4Pending_UnsubscribeObjectClass_Undefined`, `TestVAL4Pending_UnsubscribeInteractionClass_Undefined`.
- **Cláusulas usadas:** IEEE 1516.1-2010 5.2 a 5.9 (API Java oficial, `RTIambassador.java`, throws).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Tamanho:** 52 linhas de produção em `native_exceptions.go` (listas e mapeamentos) e 24 linhas alteradas no handler, dentro da estimativa de cerca de 110.
- **Evidência:**
  - **Red:** sem compilar e depois, com as listas declaradas, os 8 testes `TestVAL4Exceptions_*` da cláusula 5 falhando com o código 403.
  - **Green:** 8 testes de ponta a ponta contra o CRC real (`TestVAL4Exceptions_PublishObjectClassAttributes`, `_UnpublishObjectClass`, `_PublishInteractionClass`, `_UnpublishInteractionClass`, `_SubscribeObjectClassAttributes`, `_UnsubscribeObjectClass`, `_SubscribeInteractionClass`, `_UnsubscribeInteractionClass`), que cobrem sem join, payload malformado, classe e atributo não definidos e o sucesso; 8 listas novas em `TestNativeThrows_MatchOfficialAPI`; 6 casos novos em `TestExceptionFor_MapsEngineErrors`.
  - **Mutação:** passar a lista da 5.8 no envio da 5.6 faz `TestVAL4Exceptions_SubscribeObjectClassAttributes` falhar; o arquivo foi restaurado.
  - **Quarentena:** os 4 testes novos falham pelo motivo esperado (resposta de sucesso).
  - **Suíte:** `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races).
  - **Cobertura:** `pkg/crc` de 1186/3528 (33,62%) para 1294/3528 (36,68%).
- **Matriz (texto aprovado pelo desenvolvedor):** as linhas 5.3, 5.5, 5.7 e 5.9 da `CONFORMANCE-MATRIX.md` passaram a citar os quatro testes em quarentena, com o motor de ✅ para 🟡 (resumo do motor: 42/28/102/26/3). Com a citação, `scripts	est-conformance-pending.bat` termina com 0 violações.
- **Plano (texto aprovado pelo desenvolvedor):** a Sprint 4 do `PLANO-HLA-EVOLVED.md` ganhou o item de validar a classe nos cancelamentos 5.3, 5.5, 5.7 e 5.9, rejeitando classe não definida com `ObjectClassNotDefined` ou `InteractionClassNotDefined` e tirando da quarentena os quatro testes de `pkg/crc/native_dm_pending_test.go`.

## TM-026 · 29/11/2026 · T0.4.0.5 · Exceções dos objetos (cláusula 6) e de parte do ownership (cláusula 7) no VAL4

- **O que foi feito:** os 27 envios de `pkg/crc/native_dispatch_object.go` passaram para `sendNativeException`. O arquivo trata 4 serviços da cláusula 6 (6.8, 6.10, 6.12 e 6.14) e 3 da cláusula 7 (7.2, 7.8 e 7.17); como a decomposição da T0.4.0 é por arquivo, os de ownership entraram aqui.
- **Em `pkg/crc/native_exceptions.go`:**
  - o tipo `errException`;
  - `exceptionForService(err, local, declared...)`, que consulta os mapeamentos próprios do serviço antes dos globais;
  - 7 listas `throws*`, conferidas com o oficial;
  - mapeamentos globais novos: `ErrObjectInstanceNotKnown` para `ObjectInstanceNotKnown`; `ErrDeletePrivilegeNotHeld` para `DeletePrivilegeNotHeld`; `ErrObjectInstanceNameNotUnique` e `common.ErrObjectInstanceNameInUse` para `ObjectInstanceNameInUse`; `core.ErrNotAttributeOwner` e `common.ErrAttributeNotOwned` para `AttributeNotOwned`.
- **Interpretação ("não publicado" depende do serviço):** `core.ErrNotPublished` é o mesmo erro do motor em três serviços.
  - 6.8: `ObjectClassNotPublished`.
  - 6.12: `InteractionClassNotPublished`.
  - 6.10: `AttributeNotOwned`. A 6.10 não declara "não publicado", e um federado só pode possuir atributo que publica, então atualizar atributo não publicado é atualizar atributo não possuído.

  Sem mapeamento local, `core.ErrNotPublished` vira `RTIinternalError`. `ErrMerkleRootMismatch`, detalhe interno do VAL4, também vira `RTIinternalError`.
- **Mudança de lógica no handler da 6.8:** a classe 0 deixou de ser tratada como payload malformado (`RTIinternalError`) e passou a ser `ObjectClassNotDefined`, como qualquer classe não definida.
- **Mapeamento por envio:**

  | Situação | Exceção |
  | :--- | :--- |
  | Sem join (os 7 serviços) | `FederateNotExecutionMember` |
  | Payload malformado (os 7 serviços) | `RTIinternalError` |
  | 6.8 classe 0 ou não definida | `ObjectClassNotDefined` |
  | 6.8 classe não publicada | `ObjectClassNotPublished` |
  | 6.14 objeto desconhecido | `ObjectInstanceNotKnown` |
  | 6.14 sem privilégio de exclusão | `DeletePrivilegeNotHeld` |
  | 6.10 objeto desconhecido | `ObjectInstanceNotKnown` |
  | 6.10 atributo de outro federado | `AttributeNotOwned` |
  | 6.12 classe não definida | `InteractionClassNotDefined` |
  | 6.12 classe não publicada | `InteractionClassNotPublished` |
  | 7.2 atributo de outro federado | `AttributeNotOwned` |
  | 7.8 atributo já possuído por outro | `RTIinternalError` (ver divergências) |
  | 7.17 falha ao montar a resposta | `RTIinternalError` |

- **Troca de teste aprovada (regras comuns da T0.4.0):** `pkg/crc/error_handling_test.go:117` passou a esperar `ObjectInstanceNotKnown` (88) em vez de 404 na atualização de objeto desconhecido, sem afrouxar a asserção.
- **Divergências encontradas (já existentes, em quarentena pela 6.6, em `pkg/crc/native_object_pending_test.go`), confirmadas uma a uma rodando o teste:**

  | Serviço | Norma (throws) | CRC hoje | Teste | Destino |
  | :--- | :--- | :--- | :--- | :--- |
  | 6.8 com nome não reservado | `ObjectInstanceNameNotReserved` | aceita o nome (`pkg/crc/models.go:352`) | `TestVAL4Pending_RegisterObjectInstance_NameNotReserved` | Sprint 4 |
  | 6.10 com atributo não definido | `AttributeNotDefined` | `AttributeNotOwned` (`pkg/crc/domain_service.go:228`) | `TestVAL4Pending_UpdateAttributeValues_AttributeNotDefined` | Sprint 4 |
  | 6.12 com parâmetro não definido | `InteractionParameterNotDefined` | aceita (`pkg/crc/domain_service.go:383`) | `TestVAL4Pending_SendInteraction_ParameterNotDefined` | Sprint 4 |
  | 7.2 com objeto desconhecido | `ObjectInstanceNotKnown` | `AttributeNotOwned` (`pkg/crc/core/ownership.go:94`) | `TestVAL4Pending_UnconditionalDivestiture_ObjectNotKnown` | Sprint 7 |
  | 7.8 com objeto desconhecido | `ObjectInstanceNotKnown` | aceita (`pkg/crc/core/ownership.go:116`) | `TestVAL4Pending_AttributeOwnershipAcquisition_ObjectNotKnown` | Sprint 7 |
  | 7.17 com objeto desconhecido | `ObjectInstanceNotKnown` | responde `AttributeOwnershipResponse` (`pkg/crc/core/ownership.go:144`) | `TestVAL4Pending_QueryAttributeOwnership_ObjectNotKnown` | Sprint 7 |

  Também divergente, sem teste de quarentena: na 7.8, atributo já possuído por outro federado devolve erro (`core.ErrAttributeAlreadyOwned`, hoje `RTIinternalError`). A norma não declara exceção para esse caso: a aquisição negocia com o dono por callbacks, a negociação completa da Sprint 7.
- **Cláusulas usadas:** IEEE 1516.1-2010 6.8, 6.10, 6.12, 6.14, 7.2, 7.8 e 7.17 (API Java oficial, `RTIambassador.java`, throws).
- **Decisões pela regra 2:** nenhuma.
- **Tamanho:** cerca de 108 linhas de produção (80 adicionadas e 3 removidas em `native_exceptions.go`; 31 adicionadas e 53 removidas no handler, que ficou menor), dentro da estimativa de cerca de 120.
- **Evidência:**
  - **Red:** sem compilar e depois, com as listas e os mapeamentos declarados, os 7 testes `TestVAL4Exceptions_*` novos falhando com o código 403.
  - **Correção de teste durante o Green:** o caso de "objeto desconhecido" de `TestExceptionForService_LocalMappings` foi limitado à 6.10, porque a 6.12 não declara `ObjectInstanceNotKnown`. Era teste novo desta tarefa, ainda não aprovado.
  - **Green:** 7 testes de ponta a ponta contra o CRC real, com FOM inline (classe `A` com `x` e `y`, interação `I` com `p`) e dois federados (`TestVAL4Exceptions_RegisterObjectInstance`, `_DeleteObjectInstance`, `_UpdateAttributeValues`, `_SendInteraction`, `_UnconditionalAttributeOwnershipDivestiture`, `_AttributeOwnershipAcquisition`, `_QueryAttributeOwnership`); 7 listas novas em `TestNativeThrows_MatchOfficialAPI`; 10 casos novos em `TestExceptionFor_MapsEngineErrors`; `TestExceptionForService_LocalMappings`.
  - **Mutação:** passar o mapeamento local da 6.8 no envio da 6.12 faz `TestVAL4Exceptions_SendInteraction` falhar; o arquivo foi restaurado.
  - **Quarentena:** os 6 testes novos falham pelo motivo esperado.
  - **Suíte:** `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races).
  - **Cobertura:** `pkg/crc` de 1294/3528 (36,68%) para 1411/3518 (40,11%).
- **Matriz e plano (textos aprovados pelo desenvolvedor):** as linhas 6.8, 6.10, 6.12, 7.2, 7.8 e 7.17 da `CONFORMANCE-MATRIX.md` passaram a citar os seis testes em quarentena, com o motor de ✅ para 🟡 (resumo do motor: 36/34/102/26/3). A Sprint 4 do `PLANO-HLA-EVOLVED.md` ganhou o item de validação de 6.8, 6.10 e 6.12, e a Sprint 7, o de objeto desconhecido em 7.2, 7.8 e 7.17 e da negociação na 7.8. Com a citação, `scripts	est-conformance-pending.bat` termina com 0 violações.

## TM-027 · 29/11/2026 · Migração para o repositório novo

- **O que mudou:** o projeto passou para um repositório novo, `github.com/icemagno/valhalla`, com histórico novo (commits `2a4b542` "Initial commit" e `37fab94` "Início do projeto Valhalla: CRC, plano HLA Evolved e Sprint 0 em andamento"). O repositório antigo virou `github.com/icemagno/valhalla-legacy` (privado) e guarda todo o histórico anterior.
- **Referências nas entradas anteriores:** os hashes de commit citados nas entradas TM-001 a TM-026 e nos documentos de `sprints/` (por exemplo `55bc12d`, `05317fc`, `7e9e588`, `077b559`, `a6d7085`, `15bb452`, `6bd59fb`, `f7438ae`, `33af294`), e os caminhos de `portico-3.0-homolog/`, referem-se ao repositório `valhalla-legacy`. As entradas aprovadas não foram reescritas.
- **Saíram do projeto:** `portico-3.0-homolog/`, `cert/`, `FedProClient/` e os PDFs de `docs/` (as normas IEEE 1516.1-2010 e 1516.2-2010, o RPR-FOM, o DIS e o TCC de Linköping). Os PDFs e o FedProClient ficam fora do projeto, em `../hla-rti-docs`, pasta irmã do repositório (caminho relativo, que continua válido se as duas pastas forem movidas juntas; conteúdo conferido):
  - `docs/`: `IEEE-Std-1516-1-2010.pdf`, `IEEE-Std-1516-2-2010.pdf`, `SISO-STD-001.1-2015 RPR FOM.pdf`, `IEEE Draft Standard for Distributed Interactive Simulation - Application Protocols.pdf`, `196708.pdf` e `siso-ref-066-2021_version_1.pdf`, além de cópias de `audit3.md` e das pastas `1516.1-2010_downloads` e `1516.2-2010_downloads`, idênticas às do repositório (`diff -rq`);
  - `FedProClient/`, com `java/client_evolved` e `cpp`, os caminhos citados pela R6;
  - cópias de `cert/` e `portico-3.0-homolog/`.

  O `pdftotext -f <página> -l <página>` lê a norma no caminho novo (conferido na página 53 da 1516.1, "4.5 Create Federation Execution service"). O `.gitignore` continua ignorando `FedProClient/` e `docs/*.pdf`, para que não voltem por engano.
- **Verificação de dependências:** nenhum código Go nem teste depende das pastas que saíram (`grep` por `portico-3.0-homolog`, `FedProClient`, `cert/` e `.pdf` fora deste arquivo). As referências que restavam estavam nos cabeçalhos de `scripts/test-live-portico.sh` e `.bat`, no `README.md`, no `PLANO-HLA-EVOLVED.md` e em entradas históricas de `sprints/SPRINT-00.md`, que ficam como estão.
- **Teste ao vivo:** a federação `ExampleFederation` passou a ser criada pelo federado de exemplo da instalação do Portico, `C:\Magno\Projetos\portico\portico-2.2.0\examples\java\ieee1516e`, com `.\windows.bat execute Federate1` (`java-ieee1516e.jar` já compilado; `JAVA_HOME` = `C:\jdk-22`). O federado cria a federação, registra `ReadyToRun` e espera Enter, como o de `portico-3.0-homolog`. Os cabeçalhos dos dois scripts foram atualizados; o `.bat` continua ASCII e com CRLF (`scripts/tools/scriptguard` passa).
- **Plano (textos aprovados pelo desenvolvedor):** as referências aos PDFs (linhas 8, 9, 308, 309, 311 e 314) passaram a apontar para `../hla-rti-docs/docs/…`; o título "Norma no repositório" virou "Norma"; a linha do `cert/` passou a dizer que ele está só no `valhalla-legacy`.
- **Material de terceiros:** novo `NOTICE` na raiz, com:
  - os arquivos oficiais da IEEE em `docs/` ("Reprinted with permission from IEEE 1516.1(TM)-2010" e "… 1516.2(TM)-2010", texto de licença conferido em `HLAstandardMIM.xml`, `RTIambassador.java` e `IEEE1516-OMT-2010.xsd`);
  - os módulos Restaurant de `test/foms/`, derivados do exemplo Restaurant da IEEE 1516.2-2010, na versão dividida em módulos distribuída com os exemplos do Portico RTI;
  - o RPR-FOM 2.0 da SISO em `test/resources/rpr-fom-v2.0/`. O aviso de copyright da SISO foi conferido nos 14 módulos.
- **Evidência:**
  - **Teste ao vivo:** `scripts\test-live-portico.bat` com `VALHALLA_LIVE_PORTICO_ADDR=192.168.1.160:52295`, código 0. `TestIntegration_LivePortico_HandshakeAndProbe` passou contra o Portico 3.0.0 (build 0) real: handshake ("Portico Router (3.0.0 (build 0)): Your ID2"), join na `ExampleFederation` (FedHandle 1, FederateHandle 2), `SyncPointAchieved` e resign com `ControlResponseOK`.
  - **Suítes:** `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races); `scripts\test-conformance-pending.bat` com 11 testes em quarentena falhando como esperado, 0 violações e código 0.

## TM-028 · 29/11/2026 · Conteúdo de ../hla-rti-docs (corrige a TM-027)

- **Correção:** o desenvolvedor apagou de `../hla-rti-docs/docs/` as cópias de `audit3.md` e das pastas `1516.1-2010_downloads` e `1516.2-2010_downloads`, que já estão no repositório. A TM-027 continua como está; esta entrada a substitui nesse ponto.
- **Conteúdo conferido:** `../hla-rti-docs` tem `FedProClient/` (com `java/client_evolved` e `cpp`), `cert/`, `docs/` e `portico-3.0-homolog/`. Em `docs/` ficaram só os PDFs: `196708.pdf`, `IEEE Draft Standard for Distributed Interactive Simulation - Application Protocols.pdf`, `IEEE-Std-1516-1-2010.pdf`, `IEEE-Std-1516-2-2010.pdf`, `SISO-STD-001.1-2015 RPR FOM.pdf` e `siso-ref-066-2021_version_1.pdf`. Os cinco PDFs citados pelo `PLANO-HLA-EVOLVED.md` existem no caminho relativo. `audit3.md` e as pastas `*_downloads` ficam só em `docs/` do repositório.
- **Evidência:** listagem de `../hla-rti-docs` e de `../hla-rti-docs/docs`; `test -f` dos cinco PDFs citados pelo plano.

## TM-029 · 29/11/2026 · T0.4.0.6 · Exceções do gerenciamento de tempo (cláusula 8) no VAL4

- **O que foi feito:** os 24 envios de `pkg/crc/native_dispatch_time.go` (7 serviços: 8.2, 8.4, 8.5, 8.7, 8.8, 8.10 e 8.12) passaram para `sendNativeException`. Ficaram 22 chamadas, porque os dois pares `if/else` (409/400) de 8.2 e 8.5 viraram uma chamada cada, com `exceptionFor`. Em `pkg/crc/native_exceptions.go` entraram:
  - 7 listas `throws*`, conferidas com o oficial; 8.8, 8.10 e 8.12 declaram o mesmo throws;
  - os mapeamentos dos erros de tempo do `TimeManager` (`pkg/crc/core/time_manager.go:201-345`): `ErrTimeRegulationAlreadyEnabled`, `ErrTimeRegulationNotEnabled` (`TimeRegulationIsNotEnabled`), `ErrTimeConstrainedAlreadyEnabled`, `ErrTimeConstrainedNotEnabled` (`TimeConstrainedIsNotEnabled`), `ErrInvalidLookahead`, `ErrInvalidLogicalTime`, `ErrLogicalTimeAlreadyPassed`, e `ErrTimeAdvanceAlreadyInProgress` e `ErrInTimeAdvancingState` (`InTimeAdvancingState`).
- **Interpretação:** `ErrFederateNotFound` (de `common` e de `pkg/crc`) vira `FederateNotExecutionMember`. Ele aparece quando a sessão julga ter feito join, mas o estado autoritativo da federação (ou do `TimeManager`) não conhece o federado; nesse estado, o federado não é membro da execução. O mesmo vale para a verificação prévia do handler, que antes respondia 404. `core.ErrTSOQueueFull` vira `RTIinternalError`.
- **Mudança de lógica no handler da 8.2:** o payload malformado e o lookahead negativo deixaram de responder juntos o 400 com `ErrInvalidLookahead`. Malformado agora é `RTIinternalError`; o lookahead inválido (negativo, NaN ou infinito) é verificado pelo motor (`pkg/crc/core/time_manager.go:212`) e responde `InvalidLookahead`.
- **Mapeamento por envio:**

  | Situação | Exceção |
  | :--- | :--- |
  | Sem join (os 7 serviços) | `FederateNotExecutionMember` |
  | Federado ausente da federação (8.2, 8.5) | `FederateNotExecutionMember` |
  | Payload malformado (8.2, 8.8, 8.10, 8.12) | `RTIinternalError` |
  | Falha ao montar a resposta (8.2, 8.5) | `RTIinternalError` |
  | Erro do motor | `exceptionFor` com o throws do serviço |

- **Divergência encontrada (já existente, em quarentena pela 6.6, destino Sprint 6):** a 8.2 declara `InTimeAdvancingState`, mas o motor habilita a regulação com um avanço de tempo em curso (`pkg/crc/core/time_manager.go:201`, sem verificar o estado) e responde `TimeRegulationEnabled`. Teste: `TestVAL4Pending_EnableTimeRegulation_InTimeAdvancingState`, em `pkg/crc/native_time_pending_test.go`. Na 8.5 o caso equivalente não foi testado: para ter avanço pendente o federado precisa já estar restrito, e então `TimeConstrainedAlreadyEnabled` se aplica antes.
- **Cláusulas usadas:** IEEE 1516.1-2010 8.2, 8.4, 8.5, 8.7, 8.8, 8.10 e 8.12 (API Java oficial, `RTIambassador.java`, throws).
- **Decisões pela regra 2:** nenhuma.
- **Tamanho:** 45 linhas de produção em `native_exceptions.go` e 26 adicionadas e 37 removidas no handler, dentro da estimativa de cerca de 110.
- **Evidência:**
  - **Red:** sem compilar e depois, com as listas e os mapeamentos declarados, os testes de ponta a ponta da cláusula 8 falhando com o código 403.
  - **Green:** 5 testes de ponta a ponta contra o CRC real com dois federados: `TestVAL4Exceptions_EnableTimeRegulation`, `_DisableTimeRegulation`, `_EnableTimeConstrained`, `_DisableTimeConstrained` e `_TimeAdvanceServices`, este com subtestes 8.8, 8.10 e 8.12 que cobrem sem join, payload malformado, tempo NaN, tempo já passado e avanço em curso (B regulador com lookahead 1, A restrito pedindo 10). Também 7 listas novas em `TestNativeThrows_MatchOfficialAPI` e 12 casos novos em `TestExceptionFor_MapsEngineErrors`.
  - **Mutação:** passar a lista da 8.7 no envio da 8.4 faz `TestVAL4Exceptions_DisableTimeRegulation` falhar; o arquivo foi restaurado.
  - **Quarentena:** o teste novo falha pelo motivo esperado (resposta `TimeRegulationEnabled`).
  - **Suíte:** `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races).
  - **Cobertura:** `pkg/crc` de 1411/3518 (40,11%) para 1518/3512 (43,22%).
- **Matriz e plano (textos aprovados pelo desenvolvedor):** a linha 8.2 da `CONFORMANCE-MATRIX.md` passou a citar `TestVAL4Pending_EnableTimeRegulation_InTimeAdvancingState`, com o motor de ✅ para 🟡 (resumo do motor: 35/35/102/26/3), e a Sprint 6 do `PLANO-HLA-EVOLVED.md` ganhou o item de rejeitar a 8.2 com avanço em curso. Com a citação, `scripts	est-conformance-pending.bat` termina com 0 violações.
- **Regra do inglês (decisão do desenvolvedor, nesta tarefa):** o código novo desta tarefa foi traduzido para o inglês antes do commit, só no texto (comentários, nomes de casos e mensagens dos testes), sem mudar lógica nem asserções: `native_exceptions_clause8_test.go`, `native_time_pending_test.go` e as partes novas de `native_exceptions.go`, `native_exceptions_test.go` e `native_dispatch_time.go`. As palavras-chave da quarentena (`Cláusula:` e `Destino:`) continuam em português, porque `scripts/tools/pendingsuite` ainda as exige; viram `Clause:` e `Target:` na tarefa de tradução.

## TM-030 · 29/11/2026 · T0.4.0.7 · Exceções de DDM (cláusula 9), consultas de handle (cláusula 10) e mensagens internas no VAL4

- **O que foi feito:** os 43 envios de `pkg/crc/native_dispatch_ddm_omt.go` passaram para `sendNativeException`. Ficaram 41 chamadas, porque a cadeia de três ramos da atualização espacial virou uma só. O arquivo trata:
  - DDM: 9.2 `createRegion`, 9.8 `subscribeObjectClassAttributesWithRegions` e 10.30 `setRangeBounds`;
  - as consultas de handle por nome: 10.6, 10.11, 10.15, 10.17 e 10.25;
  - quatro mensagens internas do VAL4 sem serviço próprio na norma: `NativeMsgSetMetricBounds`, `NativeMsgUpdateAttributesSpatial`, `NativeMsgHeartbeat` e `NativeMsgGetMerkleProof` (seção "Sobrando" da matriz).

  A cláusula 7, que constava no título da subtarefa, já tinha sido feita na T0.4.0.5 (TM-026), porque os seus envios estão em `native_dispatch_object.go`.
- **Mudança no motor (só sentinelas, sem mudar a lógica):** `pkg/crc/errors.go` ganhou `ErrRegionNotFound` e `ErrInvalidRangeBounds`. Em `pkg/crc/models.go` eles substituem os `errors.New("region not found")` de `DeleteRegion`, `SetRegionRangeBounds` e `SetRegionMetricBounds` e o `errors.New("invalid range bounds: lower > upper")` de `SetRegionRangeBounds`, para que o mapeamento não dependa do texto. Nenhum teste dependia do texto antigo.
- **Mapeamentos novos em `pkg/crc/native_exceptions.go`:**
  - `ErrRegionNotFound` para `InvalidRegion` e `ErrInvalidRangeBounds` para `InvalidRangeBound`;
  - mapeamentos locais de 10.11 e 10.17: `ErrAttributeNotFound` vira `NameNotFound`. O OMT reporta também o parâmetro desconhecido com `ErrAttributeNotFound` (`pkg/crc/core/omt_registry.go:829`);
  - 8 listas `throws*` conferidas com o oficial (10.6, 10.15 e 10.25 declaram o mesmo throws), e `throwsInternal`.
- **Interpretação (mensagens internas do VAL4):**
  - uma mensagem interna que executa um serviço da norma em forma própria usa o throws desse serviço: `SetMetricBounds` usa o de 10.30, e `UpdateAttributesSpatial` usa o de 6.10, com o mapeamento local da 6.10;
  - uma mensagem puramente interna, sem serviço (`Heartbeat`, `GetMerkleProof`), responde `RTIinternalError` para qualquer erro, inclusive sem join, como os erros de protocolo da decisão I-2 (`throwsInternal`).

  As duas primeiras serão removidas na Sprint 5 (T5.4).
- **Mapeamento por envio:**

  | Situação | Exceção |
  | :--- | :--- |
  | Sem join, serviços da norma e as duas mensagens que os executam | `FederateNotExecutionMember` |
  | Sem join, `Heartbeat` e `GetMerkleProof` | `RTIinternalError` |
  | Payload malformado, falha ao montar a resposta | `RTIinternalError` |
  | 9.8 região desconhecida | `InvalidRegion` |
  | 9.8 classe ou atributo não definidos | `ObjectClassNotDefined`, `AttributeNotDefined` |
  | 10.30 e `SetMetricBounds` região desconhecida | `InvalidRegion` |
  | 10.30 limite inferior acima do superior | `InvalidRangeBound` |
  | `UpdateAttributesSpatial` | como a 6.10 (TM-026) |
  | 10.6, 10.11, 10.15, 10.17 e 10.25 nome não encontrado | `NameNotFound` |
  | `GetMerkleProof` objeto desconhecido | `RTIinternalError` |

- **Divergências encontradas (já existentes, em quarentena pela 6.6, em `pkg/crc/native_ddm_pending_test.go`), confirmadas rodando o teste:**

  | Serviço | Norma (throws) | CRC hoje | Teste | Destino |
  | :--- | :--- | :--- | :--- | :--- |
  | 9.2 com dimensão desconhecida | `InvalidDimensionHandle` | cria a região (`pkg/crc/models.go:531`) | `TestVAL4Pending_CreateRegion_InvalidDimensionHandle` | Sprint 5 |
  | 10.30 em região de outro federado | `RegionNotCreatedByThisFederate` | aceita (`pkg/crc/models.go:565`) | `TestVAL4Pending_SetRangeBounds_RegionNotCreatedByThisFederate` | Sprint 5 |
  | 10.11 com classe desconhecida | `InvalidObjectClassHandle` | `NameNotFound` (`pkg/crc/core/omt_registry.go:793`) | `TestVAL4Pending_GetAttributeHandle_InvalidObjectClassHandle` | Sprint 8 |
  | 10.17 com interação desconhecida | `InvalidInteractionClassHandle` | `NameNotFound` (`pkg/crc/core/omt_registry.go:813`) | `TestVAL4Pending_GetParameterHandle_InvalidInteractionClassHandle` | Sprint 8 |

- **Regra do inglês:** o código novo desta tarefa está em inglês, exceto as palavras-chave da quarentena (`Cláusula:` e `Destino:`), que `scripts/tools/pendingsuite` ainda exige. As mensagens de falha dos testes ainda saem em português porque vêm do auxiliar `expectException`, da T0.4.0.3, que entra na T0.4.0.10.4.
- **Cláusulas usadas:** IEEE 1516.1-2010 9.2, 9.8, 10.6, 10.11, 10.15, 10.17, 10.25 e 10.30 (API Java oficial, `RTIambassador.java`, throws); decisão I-2.
- **Decisões pela regra 2:** nenhuma.
- **Tamanho:** cerca de 100 linhas de produção (49 em `native_exceptions.go`, 4 em `errors.go`, 4 trocadas em `models.go` e 43 adicionadas e 53 removidas no handler), dentro da estimativa de cerca de 190; a medição antes de começar não passou de 500, e a subtarefa não foi dividida.
- **Evidência:**
  - **Red:** sem compilar e depois, com as listas e os mapeamentos declarados, os 7 testes de ponta a ponta falhando com o código 403.
  - **Green:** `TestVAL4Exceptions_CreateRegion`, `_SetRangeBounds`, `_SetMetricBounds`, `_SubscribeObjectClassAttributesWithRegions`, `_UpdateAttributesSpatial`, `_InternalMessages` e `_HandleLookups` (subtestes 10.6, 10.11, 10.15, 10.17 e 10.25), contra o CRC real com FOM inline (classe, interação e dimensão) e dois federados; 8 listas novas em `TestNativeThrows_MatchOfficialAPI`; `TestExceptionForService_LookupMappings`; `TestThrowsInternal_OnlyRTIinternalError`.
  - **Mutação:** tirar o mapeamento local do envio da 10.17 faz `TestVAL4Exceptions_HandleLookups` falhar; o arquivo foi restaurado.
  - **Quarentena:** os 4 testes novos falham pelo motivo esperado.
  - **Suíte:** `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races).
  - **Cobertura:** `pkg/crc` de 1518/3512 (43,22%) para 1713/3506 (48,86%).
- **Matriz e plano (textos aprovados pelo desenvolvedor):** as linhas 9.2, 10.11, 10.17 e 10.30 da `CONFORMANCE-MATRIX.md` passaram a citar os quatro testes em quarentena; o motor de 10.11 e 10.17 passou de ✅ para 🟡 (9.2 e 10.30 já eram 🟡); resumo do motor: 33/37/102/26/3. A Sprint 5 do `PLANO-HLA-EVOLVED.md` ganhou o item de 9.2 e 10.30, e a Sprint 8, o de 10.11 e 10.17. Com a citação, `scripts\test-conformance-pending.bat` termina com 0 violações.
- **Seção 3 do plano (textos aprovados pelo desenvolvedor):** entraram a regra do inglês e a regra de commits ("o assistente faz os commits somente na main, somente depois da aprovação explícita do desenvolvedor para cada tarefa, e apenas com os arquivos da tarefa; nunca faz push"), que substitui a linha antiga "Não fazer commits".

## TM-031 · 29/11/2026 · Decisão sobre Merkle: o comprovador sai do VAL4

- **Decisão do desenvolvedor:**
  1. O comprovador sai: a mensagem `NativeMsgGetMerkleProof` e a raiz global no cabeçalho das respostas VAL4 são removidas. Motivos: nenhum serviço da norma usa provas de estado, e o serviço vaza informação fora do modelo de assinatura e de DDM (qualquer federado com join pode enumerar objetos e confirmar valores de baixa entropia pelo hash). Execução na Sprint 2a, junto com a definição do que o LRC novo usa do VAL4.
  2. Na mesma remoção saem a raiz nos pedidos, a verificação `ErrMerkleRootMismatch`, o campo `MerkleRoot` do cabeçalho VAL4 (o cabeçalho encolhe 32 bytes, de 56 para 24) e o flag `FlagNativeMerkle`, se ficar sem uso. Motivos: a recusa de atualização por raiz divergente não é prevista pela norma nem descrita por nenhuma exceção declarada do `updateAttributeValues`; campo sem uso no protocolo é código morto; e nenhum cliente depende do formato atual.
  3. A árvore de Merkle continua apenas como mecanismo interno do CRC, e só se tiver consumidor concreto. Candidatos: verificação de integridade no save/restore (Sprint 10) e retomada de sessão (fase HLA-4). Na Sprint 10, medir o custo da árvore no caminho de atualização de atributos (benchmark com e sem). Na Sprint 12, decidir: removê-la, se não houver consumidor, ou mantê-la com o uso documentado.
- **Estado atual no código (verificado):**
  - o cabeçalho tem 56 bytes, 24 alinhados mais a raiz de 32 (`pkg/common/protocol.go:13`, campo `MerkleRoot` em `pkg/common/protocol.go:122`), e o flag `FlagNativeMerkle` está em `pkg/common/protocol.go:106`;
  - a raiz vai nas respostas de exclusão e atualização (`pkg/crc/native_dispatch_object.go:97` e `:150`; `pkg/crc/native_dispatch_ddm_omt.go:209`) e na resposta da prova (`pkg/crc/native_dispatch_ddm_omt.go:502`);
  - a raiz enviada pelo cliente no cabeçalho do pedido é comparada com a do CRC na atualização (`pkg/crc/native_dispatch_object.go:128`, `pkg/crc/native_dispatch_ddm_omt.go:187`, `pkg/crc/domain_service.go:236`), com `ErrMerkleRootMismatch` (`pkg/crc/errors.go:14`).
- **Até a Sprint 2a:** `TestVAL4Exceptions_InternalMessages` (T0.4.0.7, TM-030) continua cobrindo `NativeMsgGetMerkleProof` e sai junto com a mensagem.
- **Onde ficou registrado (textos aprovados pelo desenvolvedor):** Sprints 2a, 10 e 12 e seção 9 do `PLANO-HLA-EVOLVED.md`; linha da seção "Sobrando no CRC" da `CONFORMANCE-MATRIX.md`.

## TM-032 · 29/11/2026 · T0.4.0.8 · Fim dos códigos HTTP e dos tipos 1 e 2; codificador estrito

- **O que foi feito:**
  - **Fim da transição:** a `sendNativeError` de transição saiu de `pkg/crc/native_handler.go`; não tinha mais nenhuma chamada desde a T0.4.0.7. A condição do portão registrada no `SPRINT-00.md` (T0.4.0.2) fica cumprida.
  - **Tipos 1 e 2:** as constantes `NativeMsgConnect` (1) e `NativeMsgDisconnect` (2) saíram de `pkg/common/protocol.go`, com um comentário no lugar. O handler nunca tratou esses tipos, então eles já respondiam como desconhecidos (`RTIinternalError`, decisão I-2); o teste novo fixa esse comportamento.
  - **Codificador estrito:** `ErrorResponsePayload.MarshalBinary` e `UnmarshalBinary` (`pkg/common/payloads_object_time.go`) rejeitam o código 0 ("sem exceção") e os códigos fora da tabela da IEEE 1516.1-2010 com o novo `ErrInvalidExceptionCode` (`pkg/common/hla_exceptions.go`). A decisão de adiar essa rejeição para cá foi registrada na TM-021.
  - **Troca de teste aprovada:** `pkg/common/payloads_test.go:337` passou de `ErrorCode: 404` para `ExcObjectInstanceNotKnown`, mantendo o teste de ida e volta.
  - **Nenhum código de estilo HTTP** (400, 403, 404, 409, 500) resta em `pkg/crc/native_*.go` nem nos payloads de `pkg/common`.
- **Teste contra número solto (condição 2 do desenvolvedor na T0.4.0.2):** `pkg/common/exception_code_guard_test.go` percorre a árvore sintática de todos os arquivos `.go` de produção do módulo, fora `_test.go`, `*_gen.go`, `docs/` e `testdata/`. Ele falha se encontrar:
  - fora de `pkg/common`, qualquer conversão para `ExceptionCode`, de literal ou de variável; os códigos vêm só das constantes `Exc*`;
  - dentro de `pkg/common`, conversão de literal numérico; as conversões de variável da tabela (`hla_exceptions.go`) e do decodificador continuam permitidas;
  - em qualquer lugar, literal numérico como `ErrorCode` num literal composto, como código da `sendNativeException` ou como valor de declaração tipada `ExceptionCode`.

  Os testes ficam de fora porque usam códigos inválidos de propósito. A detecção é sintática (sem `go/types`, porque o módulo não tem dependências), e por isso só pega literais escritos no próprio ponto do uso. Um teste com amostras fixas confere cada forma proibida e as permitidas.
- **Cláusulas usadas:** IEEE 1516.1-2010 (tabela de exceções, TM-020); decisões I-2 e da T0.4.0.2.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Tamanho:** 19 linhas de produção adicionadas e 11 removidas, dentro da estimativa de cerca de 50.
- **Evidência:**
  - **Red:** `TestExceptionCodeGuard_NoLooseNumbersInProduction` apontou exatamente `pkg/crc/native_handler.go:95` (`common.ExceptionCode(code)` da `sendNativeError`); `TestErrorResponsePayload_RejectsCodesOutsideTable` falhou com os códigos 0, 111, 999, 1001 e 65535 aceitos nos dois sentidos. `TestVAL4_RemovedTypesOneAndTwoAreUnknown` já passava antes, porque os tipos 1 e 2 nunca foram tratados; fica como teste de regressão.
  - **Green:** os três testes passam; `TestExceptionCodeGuard_DetectsLooseNumbers` confere as amostras.
  - **Mutação:** um arquivo temporário em `pkg/crc` com `common.ExceptionCode(404)` faz o teste de conversão falhar, apontando o arquivo; o arquivo foi apagado.
  - **Suítes:** `scripts\test-all.bat` com código 0 (0 avisos do vet, 0 data races); `scripts\test-conformance-pending.bat` com 16 testes falhando como esperado, 0 violações e código 0.
  - **Cobertura:** `pkg/common` de 876/1359 (64,46%) para 881/1363 (64,64%). `pkg/crc` de 1714/3506 (48,89%) para 1714/3505 (48,90%), com as mesmas instruções cobertas; sai a instrução nunca executada da `sendNativeError`. Uma primeira medição deu 1711/3505; três medições repetidas deram 1714/3505. A diferença vem de caminhos que dependem do tempo de execução (por exemplo `pkg/crc/domain_service.go:509` e `pkg/crc/multiplexer.go:92`), registrada aqui como variação da medição.
- **Regra do inglês:** o código novo desta tarefa está em inglês. O comentário de `IsValid` em `hla_exceptions.go`, de antes da regra, fica para a T0.4.0.10.3.

## TM-033 · 29/11/2026 · T0.4.0.9 · CRLF nos `.go`, formatação com gofmt e passo de formatação no `test-all`

- **Causa do CRLF (investigada antes de corrigir):**
  - **Configuração:** `core.autocrlf=true` vem só da configuração de sistema do Git for Windows (`C:/Program Files/Git/etc/gitconfig`); não há valor global nem local. Ele não é a causa: o `.gitattributes` tem `* text=auto eol=lf`, e o atributo `eol` prevalece sobre o `core.autocrlf`.
  - **Prova:** num clone novo deste repositório, feito com o `core.autocrlf=true` ativo, os 195 `.go` saíram em LF e os `.bat` em CRLF.
  - **Estado encontrado:** 16 `.go` estavam com CRLF só na cópia de trabalho (`git ls-files --eol`: `i/lf w/crlf`), e o índice estava todo em LF. As datas desses arquivos (24 a 27/11, antes do commit inicial do repositório novo em 29/11) mostram que eram cópias de trabalho de antes da migração (TM-027). O git normalizou o conteúdo para LF no índice e nunca reescreveu a cópia de trabalho, porque o conteúdo normalizado já batia com o índice. Daí o aviso "CRLF will be replaced by LF the next time Git touches it".
  - **Por que continuou:** as minhas edições nesses arquivos, nas T0.4.0.3 a T0.4.0.7, preservavam de propósito o fim de linha existente.
  - **Efeito:** o `gofmt -l` acusava esses arquivos (falso positivo de formatação).
- **Correção do CRLF:** os 16 arquivos foram convertidos para LF na cópia de trabalho. Diff de conteúdo: nenhum (`git diff --quiet` com código 0; hash do arquivo igual ao do blob do índice). O `git add` só atualizou o cache de `stat`.
- **Formatação (commit `5281333`, só formatação):** `gofmt -w` nos 24 arquivos com desvio real de formatação, deixando de fora as fixtures de `scripts/tools/pendingsuite/testdata/`, que são intencionalmente malformadas ou não formatadas.
  - **O diff (197 inserções, 198 remoções):** espaços e alinhamento; quatro linhas `//` vazias que o `gofmt` insere nos comentários de documentação (antes de blocos indentados e antes do `//go:embed` em `pkg/crc/web_gateway.go`); recuo de três linhas de comentário trocado de espaços para tabulação; e uma linha quebrada em três em `pkg/crc/models_test.go` (o corpo `{ return nil }` em linhas próprias).
  - **Sem mudança de lógica:** uma ferramenta temporária, fora do repositório, comparou os tokens de código (sem comentários e sem os pontos e vírgulas automáticos de quebra de linha) do HEAD com os 24 arquivos formatados: 0 diferenças. `scripts\test-all.bat` com código 0 só com a formatação.
- **`scripts/tools/gofmtcheck` (nova ferramenta interna):** compara byte a byte cada `.go` com a saída do `go/format`, o formatador do `gofmt`, e acusa arquivo não formatado, com CRLF ou com erro de sintaxe. Pula `testdata/`, `docs/`, `.git` e `node_modules`. Códigos de saída: 0, 1 (com achados) e 2 (erro de operação). Contra o clone com o HEAD anterior à formatação, acusou exatamente os 24 arquivos.
- **Passo novo no `test-all`:** `[1/4] Checking gofmt formatting and LF line endings`, com `go run ./scripts/tools/gofmtcheck`, em `scripts/test-all.sh` e `scripts/test-all.bat` (o `.bat` para com `if errorlevel 1 goto :fail`). Como o `go/format` reescreve CRLF para LF, o passo também impede que o CRLF volte aos `.go`.
- **Testes novos no `scriptguard`:** `TestTestAllRunsGofmtCheck` confere que os dois scripts rodam o passo antes do `go test`, e que o `.bat` para logo depois. `TestGoFilesHaveLFAttribute` confere que todo `.go` rastreado recebe `eol=lf` do `.gitattributes`; ele já passava, e fica como teste de regressão.
- **Correção de teste durante o Green:** `TestTestAllRunsGofmtCheck` procurava a primeira ocorrência do comando no texto e achava a linha `echo` que anuncia o passo, e não a linha do comando. Passou a procurar a linha que é exatamente o comando, com a mesma asserção. Era teste novo desta tarefa, ainda não aprovado. A falha ficou escondida numa primeira execução porque eu filtrei a saída com `tail`.
- **`distguard` (texto aprovado pelo desenvolvedor, decisão de parada da T0.4.0.9):**
  - **O problema:** a regra original de `TestToolsAreNotBuiltIntoRepo` proibia qualquer `go build` ou `go install` num script de `scripts/` que chamasse `scripts/tools/`. Ela era mais ampla do que a intenção da decisão D7 (ferramenta nunca vira binário): barrava o `go build ./...` do produto no `test-all`, que não grava binário.
  - **A regra refinada** (`toolBuildViolations`) divide cada linha em comandos nos separadores `&&`, `||`, `;`, `&` e `|`, fora de aspas, e avalia cada comando separadamente; só comentário e `echo` são ignorados. Compara `go`, `build` e `install` sem diferenciar maiúsculas de minúsculas e aceita `go.exe`. Acusa:
    - qualquer `go install`;
    - qualquer `go build` com `scripts/tools` em qualquer argumento, inclusive valor de flag, em qualquer forma de caminho e de maiúsculas, com barra normal ou invertida;
    - `go build -o` para qualquer destino;
    - `go build` sem padrão de pacote. Padrão de pacote é argumento que começa com `.` ou contém `/` e não é valor de flag; valor entre aspas conta como um único argumento.
  - **O que passou a ser permitido:** só `go build ./...` (ou outro padrão) sem `-o`.
  - **Outra brecha corrigida:** o `filepath.ToSlash` original não convertia barra invertida no Linux; agora a barra invertida é normalizada explicitamente.
  - **A proteção foi preservada e reforçada.** `TestToolBuildViolations` tem 26 casos que devem ser detectados e 14 que devem ser aceitos. Mutação: acrescentar `go build -o /tmp/x ./... && true` ao `test-all.sh` faz `TestToolsAreNotBuiltIntoRepo` falhar; o arquivo foi restaurado.
  - **Limite conhecido:** comandos montados por variável (`%GO% build`, `$GO build`) não são detectados pela análise de texto.
- **Cláusulas usadas:** nenhuma (ferramentas de desenvolvimento); decisão D7 da Sprint 0.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Tamanho:** cerca de 140 linhas de produção na ferramenta nova, mais as mudanças nos dois scripts. A estimativa era de cerca de 20, para um passo com `gofmt -l` direto nos scripts; a ferramenta própria foi escolhida porque listar os diretórios fora de `testdata/` no `.bat` seria frágil e sem teste. Abaixo do limite de 500.
- **Evidência:**
  - **Red:** `TestTestAllRunsGofmtCheck` falhou nos dois scripts antes do passo; os testes do `gofmtcheck` não compilavam antes da ferramenta; o `distguard` com a regra original falhou com o passo novo, o que motivou a parada.
  - **Green:** `gofmtcheck` com 5 testes (`TestCheck_ReportsUnformattedAndCRLF`, `TestCheck_CleanTree`, `TestCheck_MissingRoot`, `TestRun_ExitCodes`, `TestRepositoryIsFormatted`); `scriptguard` com os 2 testes novos; `distguard` com `TestToolBuildViolations` e `TestToolsAreNotBuiltIntoRepo`. Mutação no `.bat` (tirar o `if errorlevel 1 goto :fail` do passo) detectada; arquivo restaurado.
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` com código 0 (0 avisos do vet, 0 data races), os dois começando por `gofmtcheck: all Go files formatted`. `scripts\test-conformance-pending.bat` com 16 testes falhando como esperado, 0 violações e código 0.
  - **Cobertura (três medições):** `scripts/tools/gofmtcheck` com 49/56 (87,5%) nas três, sem variação; ficam fora só ramos de erro de operação e a `main`. Nenhum código de produção de `pkg/` mudou nesta tarefa (item 10 da 6.3).
- **Regra do inglês:** o código novo desta tarefa (ferramenta, testes do `scriptguard` e do `distguard`, saídas e cabeçalhos dos passos) está em inglês. As mensagens antigas de `TestToolsAreNotBuiltIntoRepo` ("chama scripts/tools sem go run") ficam para a T0.4.0.10.2.

## TM-034 · 29/11/2026 · T0.4.0.10.1 · Quarentena em inglês (`Clause:` e `Target:`)

- **Medição antes de começar:** cerca de 254 linhas com português no escopo: 178 na ferramenta, 34 nas fixtures, 35 nos testes em quarentena e 7 nos scripts. Abaixo de 500, sem divisão. As linhas `Cláusula:` dos testes da suíte padrão não são palavras-chave da ferramenta e ficam para a T0.4.0.10.4.
- **O que foi feito:**
  - **Palavras-chave:** `scripts/tools/pendingsuite` passou a exigir `Clause: IEEE 1516.1-2010 n.m` (ou 1516.2-2010) e `Target: Sprint N` (ou `Na`, `TN.M`, `TNa.M`) no comentário que precede cada teste em quarentena (`clauseRe` e `targetRe` em `discover.go`).
  - **Palavras antigas rejeitadas:** `PendingTest.OldKeywords` guarda as linhas do comentário que ainda usam as palavras antigas, e `CheckRules` (`rules.go`) gera uma violação própria ("uses the pre-English quarantine keywords…"), além das violações de cláusula e destino ausentes.
  - **Tradução:** comentários, mensagens de erro, mensagens das violações e o relatório (por exemplo `Quarantined tests`, `[EXPECTED FAILURE]`, `[UNEXPECTED PASS]`, `Result: OK`) estão em inglês em `discover.go`, `rules.go`, `report.go`, `runner.go` e `main.go`. Os testes da ferramenta (`pendingsuite_test.go`) também, com as asserções sobre textos mudadas junto com as mensagens e com a mesma força.
  - **Fixtures:** as de `testdata/` passaram a usar as palavras novas, com comentários e mensagens em inglês e o mesmo número de linhas, porque os testes verificam linhas (por exemplo `TestTagged` na linha 12). A fixture `violations/v/rules_test.go` ganhou `TestOldKeywords`, com as palavras antigas, citada na matriz da fixture.
  - **Testes em quarentena de `pkg/crc`:** os 16 testes dos 5 arquivos `*_pending_test.go` passaram a usar `Clause:` e `Target:`, e as notas de transição sobre as palavras-chave saíram. O restante do texto desses arquivos fica para a T0.4.0.10.4.
  - **Scripts:** o cabeçalho de `scripts/test-conformance-pending.sh` foi traduzido; o `.bat` já estava em inglês.
- **Português que resta, de propósito:** as palavras antigas aparecem só como casos que devem ser rejeitados: em `TestDiscover_ClauseKeyword` e `TestDiscover_TargetAcceptsSprintSuffix`, na fixture `TestOldKeywords` e em `oldKeywordRe`, onde estão escritas com escape (`Cl[\x{e1}a]usula|Destino`). A verificação de português da T0.4.0.10.6 precisa permitir esses pontos.
- **Cláusulas usadas:** nenhuma (ferramenta de desenvolvimento); seção 6.6 do plano.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência:**
  - **Red:** com os testes e as fixtures novos e a ferramenta antiga, 13 falhas, todas pelo motivo esperado (palavras-chave, mensagens e relatório em português).
  - **Green:** `go test ./scripts/tools/pendingsuite/` com código 0 e nenhuma falha na saída completa.
  - **Mutação:** devolver as palavras antigas a `pkg/crc/native_time_pending_test.go` fez a suíte de quarentena terminar com código 1 e 3 violações, entre elas a das palavras antigas; o arquivo foi restaurado.
  - **Suítes:** `scripts\test-all.bat` com código 0 (nenhuma linha FAIL, nenhum data race na saída completa); `scripts\test-conformance-pending.bat` e `bash scripts/test-conformance-pending.sh` com código 0, 16 testes falhando como esperado e 0 violações, já com o relatório em inglês.
  - **Cobertura (três medições antes e depois):** `scripts/tools/pendingsuite` de 396/464 (85,34%) para 401/467 (85,87%), sem variação entre as medições. A medição de antes foi feita num clone com a ferramenta sem mudança desde o commit `37fab94`.
- **Plano (textos aprovados pelo desenvolvedor):** a seção 6.6, item 2, passou a nomear as palavras-chave `Clause:` e `Target:` e a rejeição das anteriores. A seção 6.3 ganhou o item 11 (veredito pelo código de saída e pela saída completa, nunca por saída filtrada). O item 9 da seção 6.3 passou a terminar com "O commit segue a regra de commits da seção 3.", no lugar de "O desenvolvedor faz o commit.".

## TM-035 · 30/11/2026 · T0.4.0.10.2 · Demais ferramentas e scripts em inglês

- **Medição antes de começar:** cerca de 230 linhas com português no escopo (`exccodes`, `distguard`, `scriptguard`, os scripts `.sh` e `.bat` de `scripts/` e da raiz e o texto do arquivo gerado). Abaixo de 500, sem divisão.
- **O que foi feito (só tradução, sem mudança de lógica):**
  - **`scripts/tools/exccodes`:** comentários, mensagens de erro e saídas (`is out of date`, `is up to date`, `generated`) e o texto que o gerador escreve em `pkg/common/hla_exceptions_gen.go`, regerado com `go generate ./pkg/common`. O diff do arquivo gerado tem só comentários; constantes, números e nomes não mudaram. Os testes foram traduzidos com as asserções equivalentes ("1 to 999" no lugar de "1 a 999"). `TestRun_CheckMode` ganhou duas asserções sobre as mensagens do `-check`, que antes não eram verificadas.
  - **`scripts/tools/distguard` e `scripts/tools/scriptguard`:** comentários e mensagens dos testes. A amostra de `TestBatchFilesAreASCII_DetectsNonASCII` continua com um caractere fora do ASCII na mesma posição (linha 2, coluna 16, byte `0xC3`), escrito com escape (`é`) para o código-fonte ficar em inglês.
  - **Scripts:** cabeçalho e mensagens de `scripts/test-live-portico.sh` e `start-portico.sh`, e mensagens de `scripts/make-icons.bat` (ASCII e CRLF mantidos). Os outros `.sh` e `.bat` já estavam em inglês.
- **Português que resta no código:** nas ferramentas de `scripts/tools`, só as palavras antigas da quarentena (TM-034). Fora delas, o código de `pkg/` e de `test/` fica para as T0.4.0.10.3 a T0.4.0.10.5.
- **Cláusulas usadas:** nenhuma (ferramentas e scripts de desenvolvimento).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Red:** com os testes novos do `exccodes` e o `main.go` antigo, 6 falhas pelas mensagens ainda em português.
  - **Green:** `go test ./scripts/tools/exccodes/ ./pkg/common/` com código 0.
  - **Scripts nos caminhos sem efeito colateral:** `test-live-portico.sh` sem a variável saiu com código 2 e a mensagem em inglês; `start-portico.sh` com `RTI_HOME` inexistente, com código 2; `make-icons.bat`, rodado numa cópia do repositório num clone temporário (para não regravar os `.syso` do repositório), com código 0 e as mensagens em inglês.
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` com código 0, sem nenhuma linha FAIL e sem data race na saída completa; `scripts\test-conformance-pending.bat` com código 0, 16 testes falhando como esperado e 0 violações.
  - **Cobertura (três medições antes, num `git worktree` do HEAD, e três depois):** `scripts/tools/exccodes` 93/109 e `pkg/common` 881/1363 nas seis medições de cada um, sem variação. A tradução não muda instruções. Nenhum código de produção de `pkg/crc` mudou (item 10 da 6.3).
- **Tamanho:** 222 linhas inseridas e 214 removidas em 9 arquivos.

## TM-036 · 30/11/2026 · T0.4.0.10.3 · `pkg/common`, `pkg/metamodel` e `test/` em inglês

- **Medição antes de começar:** cerca de 140 linhas apontadas no escopo, parte delas falsos positivos (nomes de pacote como `os`, caminhos `github.com` e o nome próprio do autor no cabeçalho de alguns arquivos, que não se traduz). Abaixo de 500, sem divisão.
- **O que foi feito (só tradução, sem mudança de lógica nem de asserções):**
  - **`pkg/common/hla_exceptions.go`:** os comentários das funções escritas à mão da tabela de exceções.
  - **`pkg/common/hla_exceptions_test.go` e `pkg/common/payloads_error_test.go`:** comentários, mensagens de falha e nomes de subtestes (`empty`, `offset 5 inside the header`, `offset 7 past the end`).
  - **`pkg/metamodel/xml_parser_test.go`:** comentários e mensagens dos dois testes que ainda estavam em português (colisão de nomes em ramos distintos e fusão de FOM de extensão).
  - **`test/resources_test.go`:** comentários e mensagens.
  - **`test/integration/live_portico_test.go`:** comentários e mensagens de log e de falha do teste ao vivo, por exemplo `>>> HANDSHAKE SUCCEEDED` no lugar de `>>> HANDSHAKE BEM-SUCEDIDO!`. O teste ao vivo não foi rodado de novo, porque só mudou texto de log; ele compila no `go vet` e no `go build` da suíte, e roda nos portões das Sprints 4 e 13.
- **Fora do escopo, sem mudança:** o código de produção de `pkg/common` e de `pkg/metamodel` já estava em inglês, fora dos comentários de `hla_exceptions.go`. O `assets/logo.svg` fica com os comentários em português, por decisão do desenvolvedor, e entra como exceção explícita na T0.4.0.10.6.
- **Cláusulas usadas:** nenhuma (tradução).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` com código 0, sem nenhuma linha FAIL e sem data race na saída completa; `scripts\test-conformance-pending.bat` com código 0, 16 testes falhando como esperado e 0 violações.
  - **Cobertura (três medições antes, num `git worktree` do HEAD, e três depois):** `pkg/common` 881/1363 e `pkg/metamodel` 55/77 nas seis medições de cada um, sem variação; a tradução não muda instruções.
- **Tamanho:** 136 linhas inseridas e 135 removidas em 6 arquivos.

## TM-037 · 30/11/2026 · T0.4.0.10.4 · Testes do VAL4 em `pkg/crc` em inglês

- **Medição antes de começar:** cerca de 170 linhas com português nos testes do VAL4 de `pkg/crc` (os testes de exceções das T0.4.0.2 a T0.4.0.5, `fom_errors_test.go` e o texto dos testes em quarentena além das palavras-chave). Abaixo de 500, sem divisão.
- **O que foi feito (só tradução de testes, sem mudança de lógica nem de asserções):**
  - **Arquivos:** `native_exceptions_test.go`, `native_exceptions_clause4_test.go`, `native_exceptions_clause5_test.go`, `native_exceptions_clause6_test.go`, `native_exception_test.go`, `fom_errors_test.go` e os testes em quarentena `native_object_pending_test.go`, `native_dm_pending_test.go` e `fom_conflict_pending_test.go`.
  - **Texto traduzido:** comentários, mensagens de falha, nomes de casos e de subtestes e os rótulos dos casos de ponta a ponta (por exemplo `not joined`, `malformed payload`, `undefined class`).
  - **Auxiliares:** as mensagens de `expectException` e `expectType` (T0.4.0.3), que todos os testes do VAL4 usam, agora saem em inglês, por exemplo "4.1.4.1 conflicting modules on create: response type 90, want error (91) with InconsistentFDD".
  - **Linhas de cláusula:** as linhas `Cláusula:` dos testes da suíte padrão passaram a `Clause:`, como na quarentena.
  - **Valores de teste:** três valores de texto trocados por equivalentes em inglês, sem efeito na asserção: o nome de arquivo inexistente (`missing.xml`, `missing-fdd-t0403.xml`), a mensagem do erro enviado em `TestSendNativeException_WritesErrorWithExceptionCode` (`object 7 unknown`, conferida no mesmo teste) e o nome de objeto do teste em quarentena da 6.8 (`NotReserved`).
- **Cláusulas usadas:** nenhuma (tradução).
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Verificações:** `gofmtcheck` com código 0; `go vet ./pkg/crc/` com e sem a tag `conformance_pending`, com código 0; `go test ./pkg/crc/` com código 0 e nenhuma falha.
  - **Mensagens em inglês:** dois testes em quarentena rodados de propósito falham (código 1, como esperado) com mensagens em inglês.
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` com código 0, sem nenhuma linha FAIL e sem data race na saída completa; `scripts\test-conformance-pending.bat` com código 0, 16 testes falhando como esperado e 0 violações.
  - **Cobertura (três medições antes, num `git worktree` do HEAD, e três depois):** `pkg/crc` 1714/3505 nas seis medições, sem variação. Só testes mudaram.
- **Tamanho:** 228 linhas inseridas e 228 removidas em 9 arquivos.

## TM-038 · 30/11/2026 · T0.4.0.10.5a · Produção do caminho Portico em inglês

- **Divisão (aprovada pelo desenvolvedor):** a T0.4.0.10.5 foi dividida em 5a (produção do caminho Portico), 5b (resto da produção e testes de `core`) e 5c (testes do caminho Portico e `server_test.go`), para os diffs ficarem mais fáceis de revisar. O limite de cerca de 500 linhas vale para produção: na primeira medição, a produção de `pkg/crc` somava 299 linhas.
- **Medição antes de começar (filtro novo):** 302 linhas apontadas em 37 arquivos.
  - **O filtro:** caracteres acentuados do português ou uma destas palavras inteiras: `nao invalido erro falha conexao mensagem tamanho campo esperado recebido de da das dos que para com sem uma em na ao pelo pela lendo enviando cabecalho dados objeto classe bloco curto demais pular ler gravar nulo nula vazio vazia apos antes quando porque nunca sempre deve cada todos todas`.
  - **Fora de propósito:** `do`, `no` e `se`, que dariam falso positivo com palavras em inglês.
  - **Uso futuro:** a lista é a semente da T0.4.0.10.6 (registrada no `SPRINT-00.md`).
  - **Limite do filtro:** ele não basta para garantir. Uma revisão de todos os comentários e de todos os textos entre aspas dos 37 arquivos achou mais cerca de 45 linhas em português que o filtro não pegava (por exemplo "inicializa", "grava", "empacotando", "Consumir", "SUID oficial"). A T0.4.0.10.6 deve combinar palavras e caracteres, e esta subtarefa foi fechada pela revisão completa, não pelo filtro.
- **O que foi feito (só comentários e textos de erro; nenhum token de código mudou):**
  - **Arquivos:** `pkg/crc/portico/wire` (`jos_decoder.go`, `jos_encoder.go`, `jos_portico.go`, `jos_types.go`, `header.go`, `templates.go`), os 27 arquivos de `pkg/crc/portico/wire/metamodel`, `pkg/crc/portico/transport/tcp_client.go`, `pkg/crc/portico_handler.go` e `pkg/crc/portico_session.go`.
  - **Prova:** uma ferramenta temporária, fora do repositório, comparou os tokens de cada arquivo entre o HEAD e a versão atual (sem comentários e sem os pontos e vírgulas automáticos): 37 arquivos, 0 diferenças fora de textos entre aspas, e 73 textos alterados, todos mensagens de `errors.New` e `fmt.Errorf` do decodificador e do codificador JOS, do transporte, do cabeçalho, do `metamodel` e do handshake.
  - **Intocados:** o texto de saudação `PorticoWelcomeMsg` ("Portico Router (3.0.0 (build 0)): Valhalla CRC Sovereign Gateway") e as chaves JOS dos templates.
- **Prova de que nada muda para o federado Portico:**
  - **Diff filtrado:** `git diff -U0 -- '*.go'` filtrado por `SendControlResponseErr` não tem nenhuma linha, e o diff de `templates.go` fora de comentários também não. Os arquivos dos despachantes Portico (`portico_dispatchers.go`, `portico_dispatch_object.go`, `portico_dispatch_time.go`) e os dos sentinelas (`pkg/crc/errors.go`, `pkg/common/errors.go`, `core/ownership.go`, `core/time_manager.go`, `core/interest_matcher.go`, `core/omt_registry.go`) não estão no diff.
  - **Chamadas a `SendControlResponseErr` que repassam `err.Error()`, e os sentinelas de origem**, todos em inglês e inalterados:
    - `portico_dispatchers.go:50`, `CreateFederation`: `ErrFederationExecutionAlreadyExists` ("hla crc: federation execution already exists").
    - `portico_dispatchers.go:132`, `Join`: `ErrFederateNameAlreadyInUse` ("hla crc: federate name already in use").
    - `portico_dispatchers.go:189`, `DestroyFederation`: "RTIinternalError: " seguido de um erro que não seja `FederatesCurrentlyJoined` nem `FederationExecutionDoesNotExist`, que têm texto próprio. Na prática nenhum: `DestroyFederation` só devolve esses dois.
    - `portico_dispatch_object.go:40` e `:76`, `PublishObjectClass` e `SubscribeObjectClass`: `ErrClassNotFound` ("hla omt: class not found in FOM registry") e `ErrAttributeNotFound` ("hla omt: attribute not found in class hierarchy").
    - `portico_dispatch_object.go:111` e `:146`, `PublishInteractionClass` e `SubscribeInteractionClass`: `ErrInteractionNotFound` ("hla omt: interaction class not found in FOM registry").
    - `portico_dispatch_object.go:257`, `RegisterAndBroadcastObject`: `core.ErrNotPublished` ("hla router: attribute or interaction not published by federate") e `ErrObjectInstanceNameNotUnique` ("hla crc: object instance name not unique").
    - `portico_dispatch_object.go:354`, `UpdateAndRouteAttributes`: "RTIinternalError: " seguido de um erro fora de `ObjectInstanceNotKnown`, `AttributeNotOwned` e `InvalidLogicalTime`, que têm texto próprio: `core.ErrNotPublished` ou `ErrMerkleRootMismatch` ("hla crc: client-supplied merkle root does not match authoritative object state").
    - `portico_dispatch_object.go:405`, `RouteInteraction`: `core.ErrNotPublished`, `core.ErrTSOQueueFull` ("hla time: destination TSO queue capacity exceeded") e o erro de serialização "failed to marshal SendInteractionPayload".
    - `portico_dispatch_object.go:448`, `UnconditionalDivestiture`: `core.ErrNotAttributeOwner` ("ownership: federate is not the owner of this attribute").
    - `portico_dispatch_time.go:34`, `RegisterSyncPoint`: `ErrSyncPointLabelNotUnique` ("hla crc: synchronization point label not unique").
    - `portico_dispatch_time.go:73`, `AchieveSyncPoint`: `ErrSyncPointNotFound` ("hla crc: synchronization point not found").
    - `portico_dispatch_time.go:112`, `:133`, `:153`, `:175` e `:202` (regulação, restrição e `ModifyLookahead`): `common.ErrFederateNotFound`, `ErrTimeRegulationAlreadyEnabled`, `ErrTimeRegulationNotEnabled`, `ErrTimeConstrainedAlreadyEnabled`, `ErrTimeConstrainedNotEnabled` e `ErrInvalidLookahead` (textos "hla: …").
    - `portico_dispatch_time.go:261` (TAR, NMR e FQR): `common.ErrFederateNotFound`, `ErrTimeAdvanceAlreadyInProgress`, `ErrInvalidLogicalTime` e `ErrLogicalTimeAlreadyPassed` (textos "hla: …").

    Nenhum dos 73 textos traduzidos aparece nesses envios: os erros do decodificador, do transporte e do handshake só fecham a conexão, vão para o log ou viram retorno de função.
- **Fragilidade registrada (gateway Web, ligada à Sprint 12, R7):** `pkg/crc/web_dispatchers.go:71` decide entre `FederationExecutionAlreadyExists` e `RTIinternalError` com `strings.Contains(err.Error(), "already exists")`. Hoje funciona porque o sentinela está em inglês. Nenhum teste exercita o caminho: `test/integration/web_gateway_test.go` cria `WebTestFed` uma vez só, e não há teste de criação repetida pelo gateway. Por decisão do desenvolvedor, não foi trocado por `errors.Is` agora; o acesso de federados pelo gateway sai na Sprint 12 (R7).
- **Item para avaliar (regra de precedência 2, prática do Portico):** os sentinelas repassados ao federado Portico levam o prefixo interno do CRC. Por exemplo, um conflito de nome chega como "hla crc: federate name already in use", e uma raiz Merkle divergente chega como "RTIinternalError: hla crc: …". Isso expõe nomenclatura interna. Não foi mexido; avaliar contra o texto que o Portico real envia nesses casos.
- **Testes que conferem texto de erro:** nenhum mudou. Os textos conferidos ("TC_BLOCKDATALONG length", "out of bounds" e "depth" em `jos_security_adversarial_test.go`; "post-quantum cryptography" em `server_test.go`) já estavam em inglês e continuam iguais.
- **Logs:** nenhum teste, script de `scripts/` ou o painel lê o texto dos logs. O quadro de log do painel (`web_dashboard.html`) monta as próprias linhas a partir dos eventos do WebSocket; `logger_race_test.go` escreve num buffer sem conferir o conteúdo; os scripts só leem a saída do `go test` e o `RTI.rid`.
- **Matriz:** sem mudança; nenhum serviço mudou.
- **Cláusulas usadas:** nenhuma (tradução).
- **Decisões pela regra 2:** nenhuma; um item para avaliar (acima).
- **Interpretações:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Verificações:** `gofmtcheck` e `go vet ./pkg/crc/...` com código 0.
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` com código 0, sem nenhuma linha FAIL e sem data race na saída completa; `scripts\test-conformance-pending.bat` com código 0, 16 testes falhando como esperado e 0 violações.
  - **Cobertura:**
    - `pkg/crc/portico/wire` 618/943, `pkg/crc/portico/wire/metamodel` 622/733 e `pkg/crc/portico/transport` 98/137, nas três medições antes (num `git worktree` do HEAD) e nas três depois, sem variação.
    - `pkg/crc` com valor estável 1714/3505 nos dois lados, em oito medições de cada: antes 1713, 1714, 1714 e depois 1714 nas cinco extras; agora 1712, 1712, 1714 e depois 1714 nas cinco extras. As quedas isoladas acontecem dos dois lados e vêm de caminhos que dependem do tempo de execução (TM-032). Com a igualdade dos tokens, não há redução real.
- **Tamanho:** 357 linhas inseridas e 358 removidas em 37 arquivos `.go`.
- **Oscilação da cobertura de `pkg/crc` (sem mudança de código):** em 15 medições seguidas, `pkg/crc` deu 1714/3505 em 10 e 1713/3505 em 5. A comparação dos perfis aponta sempre o mesmo bloco: `pkg/crc/domain_service.go:509-511`, o `Warn` de `BroadcastFederationSynchronized` quando o envio de `SendFederationSynchronized` falha.
  - **O teste:** `TestVAL4Exceptions_SynchronizationPointAchieved` (`pkg/crc/native_exceptions_clause4_test.go:189`), que cobre o bloco em 4 de 20 execuções isoladas. Depois da última resposta (`SuccessOK` do `synchronizationPointAchieved`), o CRC envia o aviso `FederationSynchronized`, enquanto o teste termina e fecha a conexão. Quando o fechamento chega antes, o envio falha e o `Warn` roda.
  - **O valor 1712:** visto nas medições desta tarefa e na T0.4.0.8, junta a esse bloco um segundo caminho que também depende do tempo: a espera pelo restante do preâmbulo `VAL4` fragmentado no multiplexador (`pkg/crc/multiplexer.go:80-97`, registrado na TM-032). Não reapareceu nas 15 medições de agora.
- **Proposta de critério para o portão (para decisão do desenvolvedor; o plano não foi mudado):**
  1. Medir três vezes antes e três depois, como hoje. Se as seis medições derem o mesmo valor, comparar esse valor.
  2. Se divergirem, medir mais cinco de cada lado e comparar a moda das oito medições de cada lado.
  3. Além da moda, comparar os blocos: um bloco coberto em todas as medições de antes e em nenhuma de depois é perda real, mesmo que a moda não caia, e aplica a regra de parada (6.5).
  4. Os blocos que oscilam por tempo ficam numa lista registrada no `TECHNICAL-MEMORY.md` (hoje, `domain_service.go:509-511` e `multiplexer.go:80-97`). Uma mudança nessa lista só entra com um registro novo.

  Como alternativa ou complemento, o teste pode ficar determinístico: ler o aviso `FederationSynchronized` antes de terminar. Isso deixaria o bloco sempre sem cobertura e a medida estável em 1713. Seria uma mudança de teste, que fortalece em vez de enfraquecer, e só com aprovação.
- **Regra para as T0.4.0.10.5b e 5c (decisão do desenvolvedor):** a revisão completa de todos os comentários e de todos os textos entre aspas passa a fazer parte do fechamento de cada subtarefa, não só o filtro. O relatório informa as duas contagens: quantas linhas o filtro pegou e quantas só a revisão achou. Na 5a, o filtro pegou 302 linhas e só a revisão achou cerca de 45; esses números alimentam a T0.4.0.10.6.

## TM-039 · 30/11/2026 · T0.4.0.10.5a.1 · Cobertura determinística de dois trechos que oscilam

- **Origem:** a TM-038 registrou que a cobertura de `pkg/crc` variava sem mudança de código. Por decisão do desenvolvedor:
  - o critério proposto na TM-038 vale como provisório para a Sprint 0 e entra na seção 6 do plano no portão da Sprint 0;
  - até lá, cada trecho da lista de trechos que oscilam precisa ter causa e plano de correção; a lista não pode virar estoque;
  - esperar o envio no teste existente não bastava sozinho, porque deixaria o caminho de falha sempre descoberto.
- **`domain_service.go:509-511` (aviso de falha ao enviar `FederationSynchronized`):**
  - **Teste existente mais exigente:** `TestVAL4Exceptions_SynchronizationPointAchieved` agora lê a notificação `FederationSynchronized` (4.15), com o rótulo P1, antes de terminar. Para isso, ganhou o auxiliar `expectNotification`, que exige uma notificação (ReqID 0) do tipo pedido. Nenhuma verificação foi removida.
  - **Teste novo:** `TestDomainService_FederationSynchronizedSendFailure` junta à federação um federado cuja `NativeSession` usa uma conexão já fechada, de modo que o envio falha toda vez. Ele confere quatro coisas:
    - o aviso no log, só para esse federado (o log do `CRC-Domain` vai para um buffer durante o teste e volta para a saída padrão no fim);
    - a notificação ao outro federado, com o rótulo;
    - os dois federados ainda na federação;
    - o ponto ainda sincronizado.
  - **Red:** sem o aviso, o teste novo falhou com código 1 ("missing warning ..."). Sem o envio da notificação no despachante VAL4, o teste existente falhou com código 1, por timeout ao esperar a 4.15. Os dois arquivos de produção foram restaurados, sem diferença.
- **`multiplexer.go:92-95` (caminho de tolerância do preâmbulo `VAL4` fragmentado):** o trecho reapareceu na primeira série de medições desta tarefa (duas vezes 1713), e foi tratado pela regra do desenvolvedor.
  - **Causa confirmada:** `TestMultiplexer_SegmentedNativePreamble_Success` envia os quatro bytes com 5 ms de intervalo e uma espera de 15 ms. Pela granularidade do timer do Windows, às vezes os quatro bytes chegam na primeira espera, e o caminho de tolerância não roda. Sozinho, o teste cobriu o trecho em 19 de 20 execuções.
  - **Teste novo:** `pkg/crc/multiplexer_scripted_test.go` usa uma conexão roteirizada, em que cada leitura devolve dados ou um timeout predefinidos, sem depender do tempo. Cobre os dois resultados do caminho: preâmbulo completado ("VAL", timeout, "4") e preâmbulo incompleto ("VAL", timeout, timeout).
  - **O teste existente fica:** `TestMultiplexer_SegmentedNativePreamble_Success` continua como estava, sem nenhuma mudança (`git diff` de `multiplexer_test.go` vazio). O arquivo roteirizado o complementa e não o substitui.
  - **Red:** com a condição de sucesso forçada a falsa, o teste do preâmbulo completado falhou com código 1. Com o retorno de `ErrIncompletePreamble` trocado por `ProtocolPortico`, o teste do preâmbulo incompleto falhou com código 1. A produção foi restaurada, sem diferença.
- **Cobertura de `pkg/crc` (15 medições depois, todas com código 0):** 12 em 1715/3505 e 3 em 1714/3505, todas em 1714 ou acima. As 15 medições de antes, feitas na T0.4.0.10.5a com a mesma produção, deram 10 em 1714 e 5 em 1713.
  - **O bloco a mais:** `models.go:324-326`, o ponto já sincronizado. É coberto sempre pela verificação de consistência do teste novo.
  - **Referência:** a nova moda, 1715, passa a ser a referência.
  - **Item 2 do critério:** comparando os blocos, nenhum dos 1129 blocos cobertos em todas as 15 medições de antes ficou descoberto em todas as 15 de depois.
  - **Os dois trechos tratados:** não oscilaram mais.
- **Lista de trechos que oscilam (substitui a lista da TM-038):** os dois trechos tratados saíram. Entraram dois que apareceram nas medições de depois e não tinham aparecido nas 15 da T0.4.0.10.5a. Cada teste foi achado rodando sozinho, uma vez, cada um dos 88 testes de `pkg/crc`. A causa provável ainda não está confirmada pelo código.
  - **`domain_service.go:74-76`** (aviso de falha ao enviar `TimeAdvanceGrant`), por `TestVAL4Exceptions_TimeAdvanceServices`. O teste termina com um avanço de A pendente. Quando a conexão de B fecha, o CRC concede o avanço a A, cuja conexão pode já estar fechada.
  - **`server.go:446-448`** (log de término com erro na porta nativa dedicada), por `TestServer_DedicatedNativePort_ZeroLatency`. `HandleNativeConnection` termina com erro ou sem erro conforme quem fecha primeiro, o cliente ou o `Stop` do servidor.
  - **Plano:** a T0.4.0.10.5a.2, antes da 5b. Começa por um levantamento completo (a suíte 20 vezes e cada teste sozinho 20 vezes), com causa confirmada pelo código para cada trecho, e uma correção pela causa, não teste a teste.
- **Tamanho:** só testes; 199 linhas inseridas e nenhuma removida (`domain_service_test.go` 103, `multiplexer_scripted_test.go` 71, `native_exceptions_clause4_test.go` 25). Nenhum arquivo de produção mudou.
- **Revisão de textos:** todos os comentários e textos entre aspas novos estão em inglês.
- **Matriz:** sem mudança.
- **Cláusulas usadas:** IEEE 1516.1-2010 4.14 e 4.15, só para o teste existente esperar a notificação de federação sincronizada.
- **Decisões pela regra 2:** nenhuma.
- **Interpretações:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Verificações:** `gofmtcheck` e `go vet ./pkg/crc/...` com código 0.
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` com código 0, sem nenhuma linha FAIL e sem data race na saída completa; `scripts\test-conformance-pending.bat` com código 0, 16 testes falhando como esperado e "Result: OK".

## TM-040 · 30/11/2026 · T0.4.0.10.5a.2.1 · Perda de federado em qualquer término da leitura

- **Origem:** o levantamento da T0.4.0.10.5a.2 achou que `HandleNativeConnection` e `HandlePorticoConnection` só faziam o resign do federado quando a leitura terminava em EOF ou `net.ErrClosed`. Com reset ou aborto da conexão, erro de protocolo ou falha de escrita, o handler saía e o federado continuava na federação, segurando o avanço de tempo dos outros e impedindo a destruição da federação.
- **Norma consultada (IEEE 1516.1-2010):**
  - **4.1.1:** o federado perdido sai da federação "as if the federate had resigned with a resign action specified by the Automatic Resign Directive".
  - **4.1.5:** o RTI envia um `HLAreportFederateLost` por federado perdido (com o "last known good logical timestamp" se ele regulava) e depois "shall process a resign on behalf of the lost federate, using the federate's current Automatic Resign Directive". As operações sincronizadas reiniciam com os restantes "as if the lost federate itself had resigned". As TSO até o "last known good logical timestamp" são entregues; as posteriores "may or may not". Os métodos de detecção da falha são da implementação.
  - **4.4:** o `Connection Lost` é tentado "on a best-effort basis".
  - **4.10:** seis ações de resign. Com qualquer ação, o federado deixa de possuir atributos (4.10.4 b); se ele é o último federado, o RTI aplica a ação 2 (excluir objetos) "regardless of supplied arguments".
  - **10.2 e 10.3:** a diretiva vale para a federação inteira.
  - **IEEE 1516.2-2010 4.12:** o valor inicial vem da linha Automatic Resign Action da tabela de switches do FDD. Os esquemas oficiais (`IEEE1516-OMT-2010.xsd:2100`, `IEEE1516-DIF-2010.xsd:2052`) têm `default="NoAction"`. O exemplo da norma (Tabela 25), o Restaurant oficial, `test/foms/RestaurantProcesses.xml` e o RPR-FOM usam `CancelThenDeleteThenDivest`. O MIM não define o switch.
  - **4.13 e 4.15 (sincronização, pedido do desenvolvedor):** a 4.13 é clara: "Joined federates that resign from the federation execution after the announcement of a synchronization point but before the federation synchronizes at that point shall be removed from the synchronization set". O ponto fecha com os restantes, e o `FederationSynchronized` vai a todos os do conjunto (4.15). O conjunto de federados da 4.15.1 b lista só os membros do conjunto que atingiram o ponto com indicação de insucesso; quem saiu já não está no conjunto e não entra nele. Não há dúvida a registrar.
- **O que foi feito (decisões do desenvolvedor):**
  - **Saída única:** `endOfConnection` (`pkg/crc/federate_lost.go`) roda num `defer` dos dois handlers. Qualquer término do laço com o federado ainda na federação é perda de federado: log de aviso "Federate [N] lost (causa); resigning it on its behalf (IEEE 1516.1-2010 4.1.5)" e `FederationExecution.Resign`.
  - **Ação de resign:** a mesma de hoje. É decisão de cronograma, não de conformidade; as divergências estão registradas abaixo, com teste em quarentena.
  - **Idempotência:** nos dois despachantes, o resign explícito agora limpa o contexto e registra o log ("resigned gracefully") logo depois do `Resign`, antes de enviar a resposta. Antes, uma falha no envio da resposta deixava o contexto com o federado, e o `defer` faria um segundo resign. O fim da conexão depois de um resign explícito tem log próprio: "Federate [N] disconnected after resigning".
- **Testes na suíte padrão (`pkg/crc/federate_lost_test.go`):**
  - `TestFederateLost_VAL4` e `TestFederateLost_Portico` rodam três modos de fechamento: ordenado, reset (`SetLinger(0)`, que manda RST no Windows e no Linux) e erro de protocolo (cabeçalho VAL4 acima do máximo; magic de bundle Portico inválido). O federado perdido regulava. O teste confere que o outro recebe a concessão de tempo, que o perdido sai da federação e que a federação é destruída depois.
  - `TestFederateLost_ExplicitResignThenClose_NoSecondResign` (VAL4 e Portico) e `TestFederateLost_ResignAndResetTogether_ExactlyOneResign`. O segundo passou em 20 execuções seguidas (`-count=20`, código 0).
  - `TestFederateLost_StopWithManyFederates_NoHang`: 7 federados (VAL4 e Portico) e uma concessão pendente; o `Stop` volta, sem conexões e sem federados.
  - `TestEndOfConnection_FederateAlreadyGone_Logged` e `TestDispatchTimeGrants_FederateNoLongerJoined_Skipped` são determinísticos. O segundo cobre um caminho que já existia (`domain_service.go:17-18`), que o teste do `Stop` só alcançava pela ordem de fechamento das conexões (1 em 8 medições). Assim a tarefa não acrescenta trecho que oscila.
  - **Watchdog:** cada teste que sobe servidor desliga o watchdog explicitamente, com o motivo no comentário. Ligado, ele concede o avanço depois de 2 s sem o resign. Foi o que aconteceu na primeira execução do Red: a concessão chegou com o federado perdido ainda na federação.
- **Escolha do Valhalla, mais forte que a norma (não é conformidade):** `TestFederateLost_AcceptedTSODelivered` fixa que o CRC entrega toda TSO que confirmou antes da perda, em ordem de tempo e antes da concessão. A 4.1.5 só exige as TSO até o "last known good logical timestamp", que o RTI determina. O teste não conta como prova na matriz.
- **Divergências registradas, com teste em quarentena (`pkg/crc/federate_lost_pending_test.go`):**
  - `TestFederateLost_SynchronizationPointCompletes` (4.1.5, 4.13, 4.15; Sprint 3) e `TestVAL4Pending_Resign_SynchronizationPointCompletes` (4.10, 4.13, 4.15; Sprint 3): o `Resign` em geral não reavalia os pontos pendentes. `models.go:245-248` só tira o federado de `AchievedFederates`, e o ponto só é avaliado em `AchieveSyncPoint` (`models.go:331`). Os testes conferem antes que o federado saiu, então falham só pela sincronização, nos três modos de fechamento e no resign explícito.
  - `TestVAL4Pending_LostFederate_AutomaticResignDirectiveDeletesObjects` (4.1.5, 4.10, 1516.2-2010 4.12; Sprint 8): com `RestaurantProcesses.xml` (`CancelThenDeleteThenDivest`), o objeto do perdido não é excluído.
  - `TestVAL4Pending_LastFederate_ResignDeletesObjects` (4.10, 4.1.5; Sprint 3): resign explícito com `NO_ACTION` e perda do último federado.
  - `TestVAL4Pending_Resign_ResignActionDeleteObjectsHonored` (4.10; Sprint 3): o handler VAL4 ignora o byte da `ResignAction`.
  - `TestVAL4Pending_LostFederate_ReportFederateLost` (4.1.5; Sprint 9): o MIM não é carregado, e a interação nem existe na federação.
  - `TestVAL4Pending_SilentRegulator_HoldsTimeAdvance` (8.1.5, 4.1.5; Sprint 6): ver o watchdog abaixo.
- **Interpretação (testes da quarentena):** o VAL4 não define a codificação da `ResignAction`. Os testes usam a ordem do enum `ResignAction` da API Java (12.11.5.5: `DELETE_OBJECTS` = 1, `NO_ACTION` = 5). A definição é da Sprint 3. Hoje o CRC ignora o byte, então a falha não depende dessa escolha.
- **Watchdog anti-stall (`pkg/crc/watchdog.go`), registrado e não corrigido:**
  - **Ligado por padrão em produção:** `cmd/valhalla-crc/main.go:33` usa `crc.NewServer` sem opção, e o `NewServer` liga o watchdog com 2 s de prazo e 200 ms de intervalo (`server.go:98-100`).
  - **O que ele faz:** marca como em quarentena um regulador que ficou mais de 2 s no estado concedido sem atividade e o tira do cálculo do avanço dos outros (`core/time_manager.go:675`), sem resign e sem relatório ao MOM.
  - **Por que é divergência:** um regulador parado por 2 s é situação normal. Os outros avançam sem ele, e a próxima TSO dele pode chegar no passado deles, quebrando a causalidade (8.1.5). Pela 4.1.5, um federado ou é perdido (relatório e resign) ou continua segurando o avanço.
- **Erros de despachante que encerram o laço (levantamento, sem correção):** nos dois caminhos, todo retorno de erro dos despachantes vem de falha ao escrever na própria conexão do federado (resposta, exceção ou notificação), o que agora é tratado como perda. Nenhuma exceção de serviço derruba a conexão: elas voltam ao federado como resposta. A única exceção é `DispatchCatchUpDiscovery` (`domain_service.go:147-178`), chamada depois da resposta de sucesso da assinatura (`native_dispatch_declaration.go:116-119`). Um erro de serialização do `DiscoverObject` de recuperação encerra a conexão, e o federado é tratado como perdido. **Defeito, por decisão do desenvolvedor:** uma falha interna do CRC depois de uma resposta de sucesso não pode fazer o federado ser tratado como perdido, e a norma não prevê isso. Não foi corrigido. Está registrado na observação da linha 5.6 (`subscribeObjectClassAttributes`) da matriz, com destino na T0.4.3 (gerenciamento de declarações).
- **Fora da tarefa, lido no código e sem teste (hipóteses a confirmar na T0.4.2, registro aprovado pelo desenvolvedor):**
  - o resign VAL4 sem join responde sucesso, mas a 4.10.5 declara `FederateNotExecutionMember` (`native_dispatchers.go`, caso `NativeMsgResign`);
  - o `Disconnect` Portico de um federado ainda na federação responde sucesso (`portico_dispatchers.go`, caso `MsgDisconnect`), e a 4.3 declara `FederateIsExecutionMember`.
- **Hipótese da T0.4.0.10.5a.2 (reset por dados não lidos):** não foi testada nesta subtarefa. Fica para a 5a.2, que deve confirmá-la ou descartá-la e registrar o resultado.
- **Cláusulas usadas:** IEEE 1516.1-2010 4.1.1, 4.1.5, 4.4, 4.6, 4.10, 4.11 a 4.15, 8.1.5, 8.13, 10.2, 10.3, 12.11.5.5; IEEE 1516.2-2010 4.12.
- **Decisões pela regra 2:** nenhuma.
- **Tamanho:**
  - **Produção:** 64 linhas inseridas e 26 removidas. São o arquivo novo `federate_lost.go`, com 35, e as mudanças nos dois handlers e nos dois despachantes.
  - **Testes:** 502 linhas na suíte padrão e 284 na quarentena, acima da estimativa de cerca de 250. O excesso vem do cliente Portico mínimo, dos três modos de fechamento e dos sete testes em quarentena.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Red:**
    - antes da correção, os casos de reset e de erro de protocolo falharam nos dois caminhos (sem concessão em 5 s, com o watchdog desligado), e os testes de log falharam;
    - nos dois testes determinísticos de caminhos já existentes, o trecho coberto foi tirado temporariamente, o teste falhou, e os arquivos foram restaurados sem diferença.
  - **Green:** todos os testes novos da suíte padrão passam.
  - **Suítes:**
    - `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0, sem nenhuma linha FAIL e sem data race;
    - `scripts\test-conformance-pending.bat`: 23 testes, todos falhando como esperado, 0 passando inesperadamente. O código 1 vinha só das 7 violações "not cited in CONFORMANCE-MATRIX.md", que a atualização da matriz resolve.
  - **Cobertura de `pkg/crc`:** as três medições de antes, num `git worktree` do HEAD, divergiram (1715, 1714, 1715), então foram feitas oito de cada lado.
    - **Antes:** moda 1715/3505 (7 em 1715, 1 em 1714).
    - **Depois:** moda 1790/3516 (5 em 1790, 3 em 1789).
    - **Comparação dos blocos:** nenhum bloco coberto em todas as medições de antes ficou descoberto em todas as de depois. Nos quatro arquivos alterados, os blocos foram comparados pelo texto, e só mudaram os reescritos (o resign no ramo do EOF, que passou para `endOfConnection`).
    - **Oscilação:** o único bloco que oscila é o `domain_service.go:74-76`, que já existia e é o item 1 da T0.4.0.10.5a.2.
- **Matriz (aprovada pelo desenvolvedor):** linhas 4.3, 4.4, 4.10, 4.11 a 4.15, 5.6 (defeito do `DispatchCatchUpDiscovery`), 8.13, 10.2 e 10.3, a nota da 4.1.5, a linha do MOM e o resumo. As divergências que ficaram só na observação (4.11, conjunto opcional de federados; 4.14, indicador de sucesso; 4.15, conjunto dos que falharam) não têm teste em quarentena, por decisão do desenvolvedor; os testes ficam para a Sprint 3.

## TM-041 · 30/11/2026 · T0.4.0.10.5a.2.2 · Watchdog anti-stall desligado por padrão

- **Origem e justificativa (decisão do desenvolvedor):** com a T0.4.0.10.5a.2.1 (TM-040), todo federado cuja conexão cai recebe o resign em nome dele. O watchdog anti-stall deixa de ser necessário contra federados fantasmas e passa a ser só um risco à causalidade: um regulador parado é situação normal, e se os outros avançam sem ele, a próxima TSO dele chega no passado deles (IEEE 1516.1-2010 8.1.5).
- **O que foi feito:**
  - **Padrão desligado:** `NewServer` cria o servidor com `antiStallEnabled: false`, com comentário citando a 8.1.5 e a TM-040 (`pkg/crc/server.go`).
  - **Única forma de ligar:** a opção nova `WithAntiStall()`, passada ao `NewServer(addr, opts ...ServerOption)` (`pkg/crc/watchdog.go`).
  - **Método removido:** `Server.EnableAntiStall`, por decisão do desenvolvedor, porque permitia ligar o watchdog em tempo de execução. Uma busca no repositório inteiro (`git grep --untracked`, e `grep -rn` em `cmd/`, `pkg/`, `scripts/`, `docs/`, `test/` e nos arquivos da raiz, incluindo o painel `pkg/crc/web_dashboard.html`) não achou nenhum uso fora da própria declaração. O `docs/audit3.md`, histórico, só cita o watchdog em geral.
  - **Lógica intacta:** `SetAntiStall`, o laço de monitoramento e `EvictStalledFederates` não mudaram.
  - **Testes da 5a.2.1:** os 9 desligamentos explícitos saíram de `federate_lost_test.go` e `federate_lost_pending_test.go`, junto com os comentários; os servidores desses testes usam o padrão.
- **Testes:**
  - **`TestSilentRegulator_HoldsTimeAdvance`:** era `TestVAL4Pending_SilentRegulator_HoldsTimeAdvance` (TM-040). Saiu da quarentena para `pkg/crc/anti_stall_test.go` e foi renomeado, porque o prefixo "Pending" ficaria enganoso fora da quarentena. Com o padrão, um regulador parado por 3 s continua segurando o avanço dos outros (8.1.5, 4.1.5).
  - **`TestAntiStall_EnabledByOption_ReleasesSilentRegulator`:** é teste de caracterização de uma opção do operador, fora da norma, e não conta como prova. Com `WithAntiStall()`, o watchdog ainda concede o avanço retido por um regulador parado, sem resign.
  - **Red:** o teste do regulador parado falhou com o padrão antigo (concessão em 2,2 s, código 1); o teste da opção não compilava antes de `WithAntiStall` existir.
- **Matriz:**
  - **8.13:** motor de 🟡 para ✅, com a observação do watchdog desligado por padrão e da opção fora da norma. O ✅ continua suspeito até a T0.4.6, como todos (seção 6.7).
  - **5.6 (`subscribeObjectClassAttributes`):** handler de ✅ para 🟡, pela 6.7, por causa do defeito do `DispatchCatchUpDiscovery` (TM-040).
  - **Resumo:** handler com ✅ 41 e 🟡 10; motor com ✅ 28 e 🟡 42.
- **Cláusulas usadas:** IEEE 1516.1-2010 4.1.5 e 8.1.5.
- **Decisões pela regra 2:** nenhuma.
- **Tamanho:**
  - **Produção:** 21 linhas inseridas e 10 removidas (`server.go` e `watchdog.go`).
  - **Testes:** 75 linhas novas em `anti_stall_test.go`; 66 linhas removidas dos testes da 5a.2.1 (o teste que saiu da quarentena e os desligamentos explícitos).
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0, sem nenhuma linha FAIL e sem data race. `scripts\test-conformance-pending.bat` saiu com código 0: 22 testes, todos falhando como esperado, 0 violações, "Result: OK".
  - **Cobertura de `pkg/crc` (8 medições de cada lado; antes num `git worktree` do HEAD `a4c0b9b`):**
    - **Antes:** moda 1790/3516 (5 em 1790, 3 em 1789).
    - **Depois:** moda 1816/3518 (7 em 1816, 1 em 1812).
    - **Item 2 do critério:** nenhum bloco coberto em todas as medições de antes ficou descoberto em todas as de depois. Em `server.go` e `watchdog.go`, comparados pelo texto do bloco, só mudaram o literal do `NewServer` e o corpo do `EnableAntiStall` removido.
    - **Medição anterior, com o método ainda presente:** o corpo de `EnableAntiStall` estava coberto nas 8 de antes e descoberto nas 8 de depois. Por isso a tarefa parou (6.5), e o desenvolvedor decidiu remover o método.
- **Lista de trechos que oscilam (atualiza a da TM-039):**
  - **Novo na lista:** `native_dispatchers.go:176-178`, `native_handler.go:92-95` e `native_handler.go:154-156`, cobertos em 7 das 8 medições de depois (a 1812). É o caminho em que o envio da resposta do resign explícito falha.
    - **Causa:** `TestFederateLost_ResignAndResetTogether_ExactlyOneResign` (TM-040, já commitado) aceita, de propósito, dois desfechos: o servidor lê o resign e o envio da resposta falha (blocos cobertos), ou o RST descarta o pedido antes da leitura e o federado é tratado como perdido (blocos descobertos). Não vem desta tarefa: o teste já estava no lado de antes, onde não oscilou nas 8 medições.
    - **Plano:** teste determinístico do resign explícito cuja resposta falha, com a sessão sobre uma conexão já fechada (como na TM-039). Ele confere o resign feito uma vez, o contexto limpo e nenhum segundo resign no fim da conexão. Entra na T0.4.0.10.5a.2, que trata dos trechos que oscilam.
  - **`domain_service.go:74-76`:** continua na lista (item 1 da 5a.2). Oscilou nas medições de antes (5 de 8) e foi coberto nas 8 de depois; a causa já registrada não mudou.

## TM-042 · 30/11/2026 · Decisão R8: Merkle fora do CRC e do VAL4 (substitui a TM-031)

- **Decisão do desenvolvedor:** a árvore de estado e o comprovador saem do motor do CRC e do VAL4; o SSZ continua como codificação (R4). Esta entrada substitui a TM-031 inteira, que fica como está:
  - a remoção vai além do comprovador (item 1 da TM-031) e da raiz nos pedidos (item 2);
  - o item 3 da TM-031 (manter a árvore como mecanismo interno, avaliada nas Sprints 10 e 12) deixa de valer.
- **Motivos:** a norma não usa Merkle; nenhum federado pode usar a prova; não há consumidor nomeado; a integridade e a autenticidade do transporte são papel do TLS, que o CRC ainda não tem (pendência A6, TM-043). Um eventual caso de auditoria ou VV&A será uma ferramenta à parte, em `scripts/tools`, que calcula o `hash_tree_root` do SSZ fora do caminho das mensagens e sem mudar o protocolo.
- **Levantamento (só leitura, no commit `eaf478c`):**
  - **Árvore e prova:** `pkg/common/merkle.go` (297 linhas: `FederationStateTree`, `ComputeObjectMerkleRoot`, `GenerateProof`, `VerifyMerkleProof`, `ErrObjectNotFoundInMerkleTree` e `ErrInvalidMerkleProof`); `pkg/crc/core/merkle_tree.go` (23 linhas, só reexporta).
  - **Merkleização do SSZ:** `pkg/common/ssz.go:654-795` (`HashPair`, `Pack`, `NextPowerOfTwo`, `zeroHashes`, `Merkleize`, `MixInLength`, `HashTreeRootUint32`, `HashTreeRootByteList`). Só o `merkle.go` a usa no produto.
  - **Cabeçalho VAL4:** `pkg/common/protocol.go:13` (56 bytes = 24 + 32 da raiz), `:106` (`FlagNativeMerkle`), `:122` (campo `MerkleRoot`), `:147-161` e `:178` (decodificação e codificação).
  - **Comprovador:** `protocol.go:95-96` (tipos 140 e 141); `pkg/common/payloads_ownership_ddm_omt.go:618-710` (`GetMerkleProofPayload` e `MerkleProofResponsePayload`); `pkg/crc/native_dispatch_ddm_omt.go:459-510` (handler).
  - **Raiz enviada pelo cliente:** `native_dispatch_object.go:128` e `native_dispatch_ddm_omt.go:187` repassam `hdr.MerkleRoot` a `UpdateAndRouteAttributes` (`domain_service.go:236`, `:269`), que chega a `models.go:393-424` e ao `ErrMerkleRootMismatch` (`pkg/crc/errors.go:14`).
  - **Raiz nas respostas e notificações:** `native_dispatch_object.go:85-97` e `:139-150`; `native_dispatch_ddm_omt.go:198-209`; `domain_service.go:26`, `:42`, `:67`, `:273-276`, `:354`, `:373`; `native_session.go:85-99` e `:140-151`.
  - **Estado no motor:** `models.go:28`, `:37`, `:83`, `:109-189` (`stateTree`; `merkleAuditEnabled`, ligado por padrão em `:143`), `:378`, `:466`, `:497`; `core/time_manager.go:70` (`TSOMessage.MerkleRoot`).
  - **Outros caminhos:** `portico_session.go:257-258` ignora a raiz; `web_session.go:70-112` e `:274-289` põem `merkleRoot` no JSON mandado ao federado Web (gateway que sai pela R7).
  - **Só comentários:** `pkg/common/handles.go:45`, `pkg/crc/portico/wire/header.go:196`, `pkg/crc/native_exceptions.go:277`.
  - **Testes:**
    - `pkg/crc/core/merkle_tree_test.go` (214 linhas) e `pkg/crc/merkle_forgery_test.go` (75 linhas, prova do `audit3` 2.4);
    - `pkg/common/ssz_test.go:331` em diante e `ssz_adversarial_test.go:35-52`;
    - `payloads_test.go:542-575` e `protocol_test.go:10-33`;
    - `models_test.go:15` e `:89-120`; `concurrency_race_test.go:49` e `:95-108`;
    - `native_exceptions_clause9_10_test.go:167-170` e `native_exceptions_test.go:149`;
    - `domain_service_test.go:21-36` e `:190`.
- **Alcance do `ErrMerkleRootMismatch`:**
  - **Pela API da norma:** não chega ao federado, porque nenhum método tem parâmetro de raiz.
  - **Pelo VAL4 direto:** chega. Um `UpdateAttributes` (42) ou `UpdateAttributesSpatial` (105) com raiz não nula no cabeçalho, diferente da calculada pelo CRC, recebe `RTIinternalError` com o texto de diagnóstico "hla crc: client-supplied merkle root does not match authoritative object state". A auditoria vem ligada por padrão. Isso vem da leitura do código e do teste unitário do mapeamento (`native_exceptions_test.go:149`); não foi rodado de ponta a ponta.
  - **Pelo Portico e pelo Web:** não chega, porque os dois passam a raiz zerada (`portico_dispatch_object.go:344`, `web_dispatch_object_time.go:62` e `:99`).
  - **Registro:** divergência na observação da linha 6.10 da matriz, sem teste em quarentena, por decisão do desenvolvedor. O teste precisaria do campo do cabeçalho que a remoção apaga, e teria de ser reescrito na tarefa que corrige, o que fere a 6.6.3.
- **Execução e tamanho:** duas tarefas na Sprint 2a, antes da T2a.1, porque o total (cerca de 765 linhas de produção removidas) passa do limite da 6.1.
  - **T2a.0a, comprovador e protocolo:** cerca de 300 linhas de produção removidas e 30 alteradas; cerca de 150 linhas de teste removidas e 40 novas (vetor fixo do cabeçalho de 24 bytes; tipos 140 e 141 respondidos como desconhecidos).
  - **T2a.0b, árvore, auditoria e merkleização do SSZ:** cerca de 465 linhas de produção e 390 de teste removidas.
  - **Testes de coisa removida:** saem junto, com registro (seção 3 do plano).
- **Documentos alterados (textos aprovados pelo desenvolvedor):**
  - **Plano:** R8 na tabela "Resolvidas"; T2a.0a e T2a.0b no lugar do item do comprovador na Sprint 2a; o motor sem Merkle nas linhas do ponto de partida, da regra 2 e do diagrama da seção 4; saíram os itens da árvore nas Sprints 10 e 12 e na seção 9. A linha do ponto de partida (seção 1) descreve o estado de 29/11/2026, quando a árvore existia; por isso ela continua citando a árvore, com "(sai pela R8)".
  - **Matriz:** a linha "Sobrando no CRC" do Merkle e a observação da 6.10.
  - **`SPRINT-00.md`:** `core/merkle_tree.go` saiu da lista da T0.4.0.10.5b.
  - **`SPRINT-00-audit3-triage.md`:** uma nota apontando para a R8, sem reescrever o registro do achado 2.4.
- **Fora do repositório deste trabalho:** o `README.md` é do desenvolvedor e não foi alterado. Ficaram desatualizadas as linhas 66, 97 e 114, que citam a árvore Merkle.

## TM-043 · 30/11/2026 · Pendência A6: segurança do transporte

- **Registro (decisão do desenvolvedor):** pendência A6 na seção 5 do plano, com o texto do desenvolvedor:
  - **Situação:** hoje o VAL4 e o Portico são TCP sem criptografia nem autenticação.
  - **Proposta inicial do desenvolvedor:** KEM pós-quântico.
  - **Direção a avaliar:** TLS 1.3 no VAL4, que no Go (a partir da 1.24) já negocia ML-KEM híbrido (X25519MLKEM768) por padrão, com autenticação por certificado, possivelmente mTLS. Não fazer handshake criptográfico próprio. O TLS 1.3 com mTLS também é o transporte seguro previsto no Federate Protocol do HLA 4, então a mesma pilha serve depois.
  - **Caminho Portico:** não é afetado. O LRC do Portico não negocia TLS com o CRC, e a proteção ali é de implantação (túnel, VPN, rede isolada), com o gateway Portico restrito a redes confiáveis.
  - **Prazo:** decidir antes da T2a.1, porque a decisão afeta o handshake do VAL4 e o LRC deve nascer com ela.
- **Não vai para a matriz:** a IEEE 1516-2010 não exige criptografia.
- **Estado atual, verificado:**
  - **TLS:** não há `crypto/tls` nem menção a TLS em `cmd/` e `pkg/`.
  - **Versão do Go:** o projeto usa Go 1.25.4 (`go.mod`: `go 1.25.4`; `go version`: `go1.25.4 windows/amd64`), acima da 1.24 citada.
  - **Bit reservado de PQC:** o cabeçalho VAL4 tem o bit `FlagNativePQC` (0x04), descrito como "Reserved for future PQC (ML-KEM / Kyber) wire handshake [Roadmap]" (`pkg/common/protocol.go:107`). O CRC recusa qualquer mensagem com esse bit com `RTIinternalError` e o texto "post-quantum cryptography (PQC) framing is not supported in this version; see Roadmap" (`pkg/crc/native_handler.go`, decisão I-2). `TestServer_NativeRejectPQCFlag` (`pkg/crc/server_test.go:410`) fixa essa recusa.
  - **Origem do bit:** é resto do roteiro pós-quântico da arquitetura antiga (TM-001: "roteiro de criptografia pós-quântica, removido"). Nenhuma criptografia existe hoje. A decisão da A6 deve dizer o destino do bit e do teste; com TLS, o bit fica sem uso.
- **`cert/`:** não é pasta de certificados. É o conjunto de federados Java de aceitação da arquitetura antiga (cenário NavalAirDefense: `AircraftFederate.java`, `MissileFederate.java`, `ShipFederate.java`, `TacticalBaseFederate.java`, o FOM `NavalAirDefense.xml` e `NOTA.txt`), que saiu do projeto na migração (TM-027). Há cópia em `../hla-rti-docs/cert`, e o original está no `valhalla-legacy`. Os pontos que a `NOTA.txt` lista (herança profunda, atributos `NoTransfer`, DDM por atributo) são os mesmos dos federados de aceitação da Sprint 13.

## TM-044 · 30/11/2026 · T0.4.0.10.5a.2 · Correção dos trechos de cobertura que oscilam

- **Origem:** o levantamento da T0.4.0.10.5a.2 (TM-039 e TM-041) mostrou blocos de `pkg/crc` cobertos só por acaso: pela ordem em que as conexões dos testes fechavam e o `Stop` rodava, e pelo escalonamento das goroutines.
- **Condição do encerramento ordenado, confirmada pelo código antes de escrever o auxiliar:**
  - **Saída do conjunto:** a conexão sai do conjunto do servidor no `defer` da goroutine que a atende (`server.go:295`, `:387` e `:424`), que roda depois que o handler retorna (`server.go:300`, `:394` e `:450`).
  - **Fim do handler:** o handler roda `endOfConnection` no próprio `defer` (`native_handler.go:119`, `portico_handler.go:88`). Este faz o `Resign` (`federate_lost.go:19`), que despacha as concessões de tempo liberadas de forma síncrona (`models.go:287`).
  - **Envios:** as sessões escrevem de forma síncrona, com trava e `conn.Write` (`native_session.go:56-71`), sem goroutine nem canal.
  - **Conclusão:** "o servidor não atende mais a conexão" implica que tudo o que ela causou já terminou. O auxiliar usa só o que já existe no pacote (`srv.conns`, `srv.connsMu`). Nenhum acessor nem gancho de produção foi criado.
- **O que foi feito (só testes; nenhuma linha de produção):**
  - **`closeAndWaitServer`:** fecha o cliente e espera o servidor não atender mais a conexão daquele cliente. A condição é observável (nenhuma conexão do servidor tem como endereço remoto o endereço local do cliente), conferida a cada 1 ms, sem espera fixa. O prazo é de 5 s; se estourar, o teste falha (`t.Errorf`).
  - **`stopWhenIdle`:** espera o servidor ficar sem conexões e então o para, com o mesmo prazo e o mesmo tratamento de falha.
  - **Onde foram aplicados:** na limpeza de `dialVAL4Test`, `dialPorticoTest`, `newVAL4TestServer`, `newLostTestServer` e do teste da opção do watchdog, e nos 9 `defer conn.Close()` de `server_test.go` (7) e `error_handling_test.go` (2).
  - **Ordem resultante:** as limpezas rodam em ordem inversa, então B fecha antes de A, e A só fecha depois que o CRC terminou o que a saída de B causou.
  - **`TestVAL4Exceptions_TimeAdvanceServices` ficou mais exigente:** no fim de cada subteste, B faz o resign e A precisa receber a concessão para 10 (4.10, 8.13), em vez de terminar com o avanço pendente.
  - **Testes determinísticos novos** (`pkg/crc/oscillation_paths_test.go`, 249 linhas):
    - `TestDomainService_TimeAdvanceGrantSendFailure`;
    - `TestNativeResign_ResponseSendFailure_ResignsOnce` e `TestPorticoResign_ResponseSendFailure_ResignsOnce`, com uma conexão roteirizada cujas escritas falham depois que todo o roteiro de leitura foi lido;
    - `TestServer_DedicatedNativePort_ProtocolErrorLogged`;
    - `TestCloneObjectInstance_CopiesAttributes`.
  - **Red dos testes novos:** cada um falhou com o trecho coberto tirado temporariamente (`domain_service.go`, `native_dispatchers.go`, `portico_dispatchers.go`, `server.go` e `models.go`), e os arquivos foram restaurados com `git diff` vazio.
  - **Correção durante o Green:** `TestServer_DedicatedNativePort_ProtocolErrorLogged`, sozinho, falhou em 13 de 20 execuções. A espera conferia "o servidor não atende mais a conexão" antes de o servidor ter aceitado a conexão. O teste passou a esperar primeiro a aceitação e depois o fim. Com a correção, passou em 20 de 20, sem bloco variando. Era teste novo desta tarefa, ainda não aprovado.
- **Linha de base (antes da mudança; binário de teste do commit `f7b7dcb`; cada um dos 98 testes sozinho, 20 vezes; nenhuma falha):**
  - **`server.go:352-354` (o `Stop` fecha uma conexão ainda aberta):** variou em 41 testes. Frequência de cobertura em 20 execuções:
    - `TestAntiStall_EnabledByOption_ReleasesSilentRegulator` 6; `TestCRCServer_DualProtocolMultiplexing` 11; `TestFederateLost_AcceptedTSODelivered` 1; `TestNativeHandler_UpdateObjectAttributes_ErrorPropagation` 3; `TestPorticoHandler_DeleteObjectInstance_ErrorPropagation` 2;
    - `TestServer_ConfigurablePeekTimeout` 18; `TestServer_DedicatedNativePort_ZeroLatency` 13; `TestServer_DedicatedPorticoPort_ZeroLatency` 2; `TestServer_NativeRejectPQCFlag` 2; `TestSilentRegulator_HoldsTimeAdvance` 12;
    - `TestVAL4Exceptions_*`: `AttributeOwnershipAcquisition` 15, `CreateFederationExecution_FDD` 1, `CreateRegion` 8, `DeleteObjectInstance` 12, `DestroyFederationExecution` 6, `DisableTimeConstrained` 4, `DisableTimeRegulation` 8, `EnableTimeConstrained` 3, `EnableTimeRegulation` 7, `HandleLookups` 1, `InternalMessages` 13, `JoinFederationExecution` 3, `ProtocolErrors` 1, `PublishInteractionClass` 3, `PublishObjectClassAttributes` 2, `QueryAttributeOwnership` 7, `RegisterFederationSynchronizationPoint` 2, `RegisterObjectInstance` 6, `SendInteraction` 3, `SetMetricBounds` 7, `SetRangeBounds` 3, `SubscribeInteractionClass` 1, `SubscribeObjectClassAttributesWithRegions` 2, `SynchronizationPointAchieved` 1, `UnconditionalAttributeOwnershipDivestiture` 9, `UnpublishInteractionClass` 2, `UnpublishObjectClass` 2, `UnsubscribeInteractionClass` 5, `UnsubscribeObjectClass` 4, `UpdateAttributeValues` 14, `UpdateAttributesSpatial` 15.
  - O levantamento da sessão anterior achou 27 testes; os 41 de agora incluem os testes novos das T0.4.0.10.5a.2.1 e 5a.2.2, que usam os mesmos auxiliares.
  - **`domain_service.go:74-76` e `models.go:286-288`:** variaram em `TestVAL4Exceptions_TimeAdvanceServices` (17 de 20) e em `TestSilentRegulator_HoldsTimeAdvance` (11 e 17 de 20). Os blocos da concessão de tempo em `domain_service.go` e `native_session.go` também variaram nesses dois testes.
  - **Outros:** `domain_service.go:17-18` (6 e 2 de 20), e `federate_lost.go:34`, `native_handler.go:127`, `native_session.go:60-62` e `server.go:318-320`, com 1 de 20 em `TestVAL4Exceptions_TimeAdvanceServices`.
- **Depois (binário com a mudança; cada um dos 103 testes sozinho, 20 vezes; nenhuma falha depois da correção acima):**
  - **Sem variação nenhuma:** todos os testes, exceto os dois abaixo, incluindo os 41 da linha de base e todos os testes alterados e novos.
  - **`TestFederateLost_StopWithManyFederates_NoHang` (T0.4.0.10.5a.2.1) varia sozinho**, em 4 de 20, nos blocos do despacho da concessão de tempo (`domain_service.go:15-22` e `:73-77`, `models.go:286-288`, `native_session.go:81-101` e `:168-173`), e em 1 de 20 em `domain_service.go:74-76`.
    - **Causa:** o teste chama o `Stop` com 7 conexões abertas, e o `Stop` as fecha na ordem de iteração do mapa `s.conns` (`server.go:352`), que o Go torna aleatória. Se a conexão do regulador fecha antes da de A, o resign dele libera a concessão de A, e o envio pode ou não chegar antes de A sair.
    - **Plano:** nenhum, porque é o próprio objeto do teste (o `Stop` com federados conectados) e não afeta a cobertura da suíte. Todos esses blocos são cobertos de forma determinística por outros testes: `TestVAL4Exceptions_TimeAdvanceServices` e `TestDomainService_TimeAdvanceGrantSendFailure`.
  - **`TestMultiplexer_SegmentedNativePreamble_Success` varia sozinho** (1 e 19 de 20) nos blocos de `multiplexer.go:52-95`, pela granularidade do timer já registrada na TM-039. Ficou como está por decisão da T0.4.0.10.5a.1; o caminho é coberto de forma determinística pelo `multiplexer_scripted_test.go`.
- **Suíte de `pkg/crc` 20 vezes depois:** 20 de 20 com código 0 e 1820/3518, **nenhum bloco variando**.
- **Cobertura, 8 medições de cada lado (`go test -race -count=1 -coverprofile ./pkg/crc/`):**
  - **Antes (worktree do `f7b7dcb`):** 1812, 1816, 1815, 1816, 1816, 1816, 1816, 1816 (de 3518); moda 1816. Variaram `domain_service.go:74-76`, `native_dispatchers.go:176-178`, `native_handler.go:92-95` e `:154-156`, cada um coberto em 7 de 8.
  - **Depois:** 1820/3518 nas 8 (e nas 20).
  - **Item 2 do critério:** nenhum bloco coberto nas 8 medições de antes ficou descoberto nas 8 de depois. Os perfis têm o mesmo conjunto de blocos, porque nenhuma linha de produção mudou.
- **Trecho a trecho, cobertura determinística depois** (cada teste rodado sozinho, com o bloco coberto):
  - `server.go:352-354` ← `TestFederateLost_StopWithManyFederates_NoHang`;
  - `domain_service.go:74-76` ← `TestDomainService_TimeAdvanceGrantSendFailure`;
  - `domain_service.go:17-18` ← `TestDispatchTimeGrants_FederateNoLongerJoined_Skipped`;
  - `models.go:286-288`, `domain_service.go:15-22` e `:73-77`, `native_session.go:81-101` e `:168-173` ← `TestVAL4Exceptions_TimeAdvanceServices`;
  - `federate_lost.go:34`, `native_handler.go:127` e `server.go:318-320` (fechamento ordenado e erro de protocolo no caminho multiplexado, antes cobertos por acaso) ← `TestFederateLost_VAL4` (T0.4.0.10.5a.2.1);
  - `native_dispatchers.go:176-178`, `native_handler.go:92-95` e `:154-156` ← `TestNativeResign_ResponseSendFailure_ResignsOnce`;
  - `server.go:450-452` (término com erro na porta nativa dedicada) ← `TestServer_DedicatedNativePort_ProtocolErrorLogged`;
  - `models.go:482-487` ← `TestCloneObjectInstance_CopiesAttributes`;
  - `native_session.go:60-62` (envio numa sessão já fechada): coberto nas 8 medições de antes e nas 20 de depois por outro teste da suíte, que não foi identificado; só a variação de 1 em 20 dentro de `TestVAL4Exceptions_TimeAdvanceServices` deixou de existir.
- **Integração:** `go test -cover` mede a cobertura de um pacote só com os testes do próprio pacote.
  - `test/integration` não entra na medição de `pkg/crc`, porque é pacote separado e não usa `-coverpkg`.
  - `portico_handler_test.go` entra, porque é do pacote `crc`. Não variou em nenhuma das duas rodadas de 20 execuções sozinho, então não há bloco a registrar.
- **Hipótese do reset por dados não lidos (experimento curto, fora do repositório, Windows):**
  - **Confirmada:** um cliente que fecha normalmente, sem `SetLinger(0)`, com 4096 bytes ainda não lidos no buffer, fez o servidor ler "wsarecv: An existing connection was forcibly closed by the remote host" (reset) nas 5 tentativas.
  - **Controle:** com os dados lidos antes do fechamento, o servidor leu EOF nas 5.
  - **Consequência:** nos testes de ponta a ponta, um cliente que termina sem consumir as notificações pendentes provoca reset no CRC. Desde a T0.4.0.10.5a.2.1, esse caminho também faz o resign do federado.
- **Requisito para o LRC (Sprint 2a, decisão do desenvolvedor):** como a hipótese do reset se confirmou no Windows, o LRC não pode fechar a conexão com dados não lidos. Depois do resign, ele encerra em duas etapas: `CloseWrite`, leitura até o EOF com prazo, e então o fechamento. Registrado na Sprint 2a do plano.
- **Variação intrínseca (decisão do desenvolvedor):** `TestFederateLost_StopWithManyFederates_NoHang` varia quando roda sozinho, por causa da ordem aleatória de iteração do mapa `s.conns` no `Stop` (`server.go:352`), que o Go embaralha por desenho. Não afeta a suíte e não pede correção.
- **Cláusulas usadas:** IEEE 1516.1-2010 4.1.5, 4.10 e 8.13, nos testes que ficaram mais exigentes e nos novos.
- **Decisões pela regra 2:** nenhuma.
- **Tamanho:** só testes. 249 linhas novas em `oscillation_paths_test.go`; 69 inseridas e 14 removidas nos outros seis arquivos de teste.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0, sem nenhuma linha FAIL e sem data race.
  - `scripts\test-conformance-pending.bat` saiu com código 0: 22 testes falhando como esperado, 0 violações.
  - `go vet -tags conformance_pending ./pkg/crc/` saiu com código 0.
- **Lista de trechos que oscilam (substitui a da TM-041):** na suíte, nenhum. Sozinhos, só os dois testes descritos acima, com causa registrada e sem efeito na suíte.

## TM-045 · 30/11/2026 · Decisão R9: suíte de conformidade independente de RTI

- **Decisão do desenvolvedor:** um produto à parte, que testa qualquer RTI pela API oficial da IEEE, com os princípios registrados na R9 do plano. O repositório, com nome neutro e licença Apache 2.0, é criado pelo desenvolvedor; até lá, nada da suíte é escrito.
- **Arquivos da API da IEEE (verificado):**
  - **A licença:** os arquivos oficiais trazem "The IEEE hereby grants a general, royalty-free license to copy, distribute, display and make derivative works from this material, for all purposes, provided that any use of the material contains the following attribution: 'Reprinted with permission from IEEE 1516.1(TM)-2010'".
  - **Onde ela aparece:** em toda a API Java de `docs/1516.1-2010_downloads` (204 arquivos) e C++ (30), no `HLAstandardMIM.xml` e nos esquemas da 1516.2, estes com a atribuição da 1516.2.
  - **Como a suíte usa:** compila contra a API oficial, que entra com a atribuição, e na execução usa o `hla.rti1516e` que vem com o RTI testado. O Portico, por exemplo, embute a API no `portico.jar`; uma segunda cópia em tempo de execução daria conflito de classes, e o teste deixaria de medir a API que o RTI realmente entrega.
  - **Texto da norma:** não é reproduzido; os testes só citam números de cláusula.
- **Diferença em relação ao NATO IVCT** (a confirmar com fonte antes de publicação externa):
  - **O IVCT** (Integration, Verification and Certification Tool) certifica federados: verifica se um federado se comporta conforme o FOM e o SOM declarados e conforme os "badges" de interoperabilidade (por exemplo, o HLA básico, o RPR-FOM e o NETN). Ele usa um RTI como infraestrutura e presume que esse RTI é conforme.
  - **A suíte da R9** testa o RTI: os serviços, as exceções e os callbacks da 1516.1-2010, vistos pela API.
  - **Complementaridade:** as duas se complementam. O plano já prevê o IVCT na Sprint 13.
- **Cronograma (plano, Sprint 0b):**
  - **Sprint 0b:** esqueleto da suíte logo depois do portão da Sprint 0, validado contra o Portico 3.0.0 (TM-009).
  - **Sprints 1 e 2:** os testes continuam no repositório do Valhalla.
  - **Da Sprint 3 em diante:** os testes de aceitação ficam no nível da API, na suíte, e rodam contra o Portico e o Valhalla.
  - **Sprint 0:** os testes atuais, no nível do VAL4, continuam internos.
- **Regra 2:** os desvios do Portico encontrados pela suíte são registrados aqui como insumo da regra 2 da seção 2.

## TM-046 · 30/11/2026 · Pendência A7: Federate Protocol na fase Evolved

- **Registro (decisão do desenvolvedor):** estudar o FP da 1516.1-2025 como terceiro protocolo do multiplexador do CRC, sobre o TLS 1.3 da A6. Os serviços comuns a 2010 e 2025 funcionam; os exclusivos do HLA 4 respondem `RTIinternalError` com o texto "not implemented yet", documentado. Antes de decidir: o mapeamento, as diferenças de semântica, o tamanho e o lugar no cronograma.
- **O que já existe (verificado):** `../hla-rti-docs/FedProClient/java/protobuf/resources/` tem o `RTIambassador.proto` (358 mensagens), o `FederateAmbassador.proto` (65) e o `datatypes.proto`. Eles trazem a atribuição "Reprinted with permission from IEEE 1516.1(TM)-2025". O FedProClient tem versões da API Evolved (`client_evolved`) e da API HLA 4 sobre o FP; o README diz que ele "aims to implement the HLA 4 Federate Protocol from the IEEE 1516-2025 specification".
- **O que falta:** o texto da 1516.1-2025 e o pacote de downloads. O enquadramento, a sessão e o handshake do FP estão no texto da norma.
- **Cliente de teste:** o `client_evolved` do FedProClient serve como cliente de teste externo. A R6 continua valendo para o SDK: nada do backend, da sessão ou do protocolo da Pitch entra no SDK do Valhalla.

## TM-047 · 30/11/2026 · Pendência A8: métricas Prometheus e painel embutido

- **Registro (decisão do desenvolvedor):** endpoint `/metrics` no formato de texto do Prometheus, mostrado pelo painel embutido só de leitura (R7). As métricas: federações, federados por protocolo, mensagens por tipo, latência de despacho e avanço de tempo.
- **Sem dependências:** o módulo não tem nenhuma dependência hoje (`go.mod` sem `require`), e o formato de texto é escrito sem biblioteca externa.
- **Cronograma:** Sprint 12, junto com a revisão do painel. Os nomes e o método das métricas de tempo são definidos na Sprint 6, e as que dependem do MOM, na Sprint 9.
- **Segurança:** o `/metrics` fica na porta HTTP do gateway, hoje sem TLS nem autenticação; a exposição em rede segue a decisão da A6.

## TM-048 · 30/11/2026 · Euler Tour, bitsets e Morton como hipóteses de desempenho

- **Registro (decisão do desenvolvedor):** a indexação por Euler Tour das hierarquias de classes, os bitsets do casamento de interesse e os códigos Morton do DDM são hipóteses de desempenho, não requisitos. Ficam só se um benchmark mostrar ganho em relação a uma solução simples, com a mesma lógica da R8: sem ganho medido, o mecanismo sai.
- **Soluções simples de referência:** para o Euler Tour, a subida pela cadeia de pais da classe; para os bitsets, conjuntos em mapa; para o Morton, o teste direto de sobreposição de intervalos (o oráculo da T5.1).
- **Quando:** Euler Tour e bitsets na Sprint 4, a primeira a exercitar publicação, assinatura e roteamento com FOMs reais (Restaurant e RPR-FOM). Morton na T5.5, nas mesmas 1.000 e 10.000 regiões, contra o oráculo de força bruta da T5.1. Os números vão para esta memória, e a decisão de manter ou remover segue a regra 6.5.

## TM-049 · 30/11/2026 · R4: motivo do SSZ

- **Registro (decisão do desenvolvedor):** a R4 passa a dizer o motivo do SSZ: usar uma especificação pública de serialização, com implementações independentes, em vez de um formato próprio. O VAL4 continua interno e codificado em SSZ, com implementação do Valhalla. O texto anterior da R4 dizia "serializador SSZ próprio", o que podia ser lido como formato próprio.
- **Discrição sobre o motor (decisão do desenvolvedor):** o plano fica como está, porque é documento de gestão e descreve escopo. O README, o `gemini.md` e a landing page (`docs/index.html`) são do desenvolvedor e não foram alterados.

## TM-050 · 30/11/2026 · Reorganização da pasta de trabalho e `claude.md`

- **O que mudou (feito pelo desenvolvedor):**
  - **Pasta de trabalho:** a raiz passou a ser `C:\Magno\Projetos\Valhalla`. Ela não é repositório e reúne projetos independentes: `hla-rti/` (este repositório), `hla-rti-conformance/` (a suíte da R9, repositório próprio), `hla-rti-docs/` (material de referência, só leitura) e `portico-2.2.0/` (o Portico 3.0.0 de referência, TM-009, antes em `C:\Magno\Projetos\portico\portico-2.2.0`).
  - **Homologação:** o `portico-3.0-homolog/` fica agora em `hla-rti-docs/`.
  - **Orientação ao agente:** a diretiva de engenharia `gemini.md` foi substituída por `claude.md`, reescrito pelo desenvolvedor, e as regras da pasta de trabalho estão em `../CLAUDE.md`. O commit dessa troca é do desenvolvedor.
- **Caminho padrão do Portico nos scripts:**
  - **`start-portico.bat` e `start-portico.sh`:** o `RTI_HOME` padrão passou a ser `..\portico-2.2.0`, resolvido a partir da pasta do próprio script (`%~dp0`, `dirname "$0"`) e normalizado para caminho absoluto. A variável `RTI_HOME` continua tendo precedência.
  - **Por que relativo, e não absoluto:** a estrutura da pasta de trabalho é fixada pelo `../CLAUDE.md`. Um caminho relativo ao script continua válido se a pasta `Valhalla` for movida ou montada em outra máquina, e não depende do diretório de onde o script é chamado. Um caminho absoluto prenderia o script a esta máquina, como aconteceu com o caminho antigo. Um clone isolado, fora da pasta de trabalho, não acha o Portico e sai com código 2 e a mensagem que manda definir `RTI_HOME`, como antes.
  - **`scripts/test-live-portico.bat` e `.sh`:** não têm `RTI_HOME` padrão. Só os comentários do cabeçalho citavam o caminho antigo, e passaram a citar `..\portico-2.2.0`.
  - **Formato dos arquivos:** os `.bat` continuam em ASCII com CRLF, e os `.sh` em LF.
- **Referências ao `gemini.md`:** as do plano passaram a `claude.md`: o cabeçalho, o título da seção 3 e o item 3 da seção 6.4. Nenhum script citava o `gemini.md`.
- **Não reescritos (registros históricos):**
  - as entradas aprovadas do TM que citam o caminho antigo do Portico (TM-002, TM-008, TM-009, TM-011, TM-027 e TM-035) e a que cita o `gemini.md` (TM-049);
  - as linhas aprovadas do `sprints/SPRINT-00.md` (decisões D4 e Q4, e as T0.0, T0.1.3, T0.1.5 e T0.3.1).

  Esta entrada é a correspondência: onde elas dizem `C:\Magno\Projetos\portico\portico-2.2.0`, hoje é `..\portico-2.2.0` a partir da raiz deste repositório; onde dizem `gemini.md`, hoje é `claude.md`.
- **Cláusulas usadas:** nenhuma (ambiente e scripts).
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Guardas e suítes:** `go test ./scripts/tools/scriptguard/` saiu com código 0 (os 9 testes passaram, entre eles os de ASCII e CRLF dos `.bat`). `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0, sem nenhuma linha FAIL e sem data race.
  - **`start-portico.bat`:** chamado de `scripts\`, sem `RTI_HOME` definido, mostrou `RTI_HOME=C:\Magno\Projetos\Valhalla\portico-2.2.0` e `executive listening at 192.168.1.160:52295` (Portico 3.0.0 (build 0)).
  - **`start-portico.sh`:** chamado de `scripts/`, mostrou `RTI_HOME=/c/Magno/Projetos/Valhalla/portico-2.2.0` e a mesma porta em escuta.
  - **Encerramento:** nos dois casos, o executivo foi encerrado em seguida e a porta 52295 ficou livre. Em segundo plano, sem entrada padrão, o console interativo do Portico repete "NullPointerException … commandline is null"; isso é do Portico, não do script.

## TM-051 · 30/11/2026 · T0.4.0.10.5b · Restante da produção de `pkg/crc` e testes de `core` em inglês

- **Escopo (linha da 5b no `SPRINT-00.md`):**
  - **Produção:** `native_exceptions.go`, `native_handler.go`, `native_dispatch_object.go`, `native_dispatchers.go` e `fom_service.go`.
  - **Testes:** os de `core` (sem `merkle_tree_test.go`, que sai na T2a.0b pela R8), `multiplexer_test.go`, `models_test.go` e `error_handling_test.go`.
- **Medição antes de começar:** o filtro da TM-038 apontou 189 linhas no escopo, abaixo de 500, sem divisão. Dessas, 14 eram falso positivo: a palavra "com" em `github.com`, nos imports.
- **O que foi feito (só tradução, sem mudança de lógica nem de asserção):**
  - **Produção:** 29 linhas de comentário, nos 5 arquivos. Nenhum texto entre aspas mudou.
  - **Testes:** 180 linhas: comentários e mensagens de falha de `t.Fatalf` e `t.Errorf`.
    - **Arquivos alterados:** `core/bitset_test.go`, `core/interest_matcher_test.go`, `core/omt_registry_test.go`, `multiplexer_test.go`, `models_test.go` e `error_handling_test.go`.
    - **Já em inglês:** `core/morton_test.go`, `core/morton_race_test.go`, `core/ownership_test.go` e `core/time_manager*_test.go`.
- **Filtro e revisão completa (regra das 5b e 5c):**
  - **Método:** todos os comentários e textos entre aspas dos arquivos do escopo foram extraídos com o scanner do Go, numa ferramenta temporária fora do repositório, e revisados um a um.
  - **Resultado:** 209 linhas traduzidas. O filtro pegava 175; só a revisão achou mais 34.
  - **O que o filtro não pega:**
    - verbos e substantivos sem acento: "esperava", "obteve", "obtido", "deveria", "Verificar", "Testar", "Construir", "Ingressar", "Conquistar", "Conectar", "assina", "Hierarquia", "Atributos", "Ambiguidade";
    - português escrito sem acento: "preambulo", "VULNERABILIDADE".

    A T0.4.0.10.6 deve usar esses exemplos.
  - **Falso positivo fora do escopo:** o filtro aponta linhas em `core/*.go` (produção), `portico_handler.go`, `portico_dispatch_object.go` e `oscillation_paths_test.go`, mas são todas falso positivo: os imports `github.com`, o nome próprio do autor ("de Abreu") e "de-interleaves".
- **Prova de que só o texto mudou:**
  - **Ferramenta:** temporária, fora do repositório, que compara os tokens de cada arquivo entre o HEAD (`c38ee24`) e a versão atual, sem comentários e sem os pontos e vírgulas automáticos.
  - **Produção:** 5 arquivos com 0 textos entre aspas alterados e 0 outras diferenças.
  - **Testes:** 0 outras diferenças. Os textos alterados são 124 literais de mensagem de falha (`t.Fatalf`/`t.Errorf`); nenhum é valor usado pelo teste.
  - **Diff filtrado:** `git diff -U0 -- '*.go'` não tem nenhuma linha com `SendControlResponseErr`, e `templates.go` e `PorticoWelcomeMsg` não aparecem no diff. Nada enviado a federados Portico mudou.
- **Achados fora do escopo (registrados, não corrigidos; seção 6.7):**
  - **Comentários em inglês que afirmam o que não confere com a fase atual (IEEE 1516-2010):**
    - `native_handler.go:12` ("Message types for the native Valhalla HLA-4 protocol") e `:108` ("IEEE 1516-2025 service dispatchers");
    - `native_dispatch_object.go:10` e `:203` ("handles IEEE 1516-2025 Clause 6/7 services");
    - `native_dispatchers.go:17` ("handles IEEE 1516-2025 Clause 4 services").

    É conteúdo, não idioma. Fica para a tarefa que mexer nesses despachantes, ou para a revisão de documentação da Sprint 12.
  - **Possível divergência normativa em teste existente:**
    - **O teste:** `core/time_manager_test.go:103-106` (`TestTimeManager_CoordinatedAdvanceLockstep`) exige a concessão de um TAR para 1.0 quando o LBTS é 1.0 ("Target is 1.0 <= LBTS (1.0), so fed1 CAN be granted!").
    - **A norma:** pela IEEE 1516.1-2010 8.1.5, o TAR e o NMR só concedem tempos menores que o GALT; os pedidos `…Available` concedem até o GALT, inclusive.
    - **O que precisa ser verificado:** se o LBTS do motor corresponde ao GALT da norma. Se corresponder, o teste fixa um comportamento fora da norma e o motor concede um passo antes do permitido.
    - **Destino:** a confirmar pela regra de parada; destino provável T0.4.6 (cláusula 8) ou Sprint 6.
  - **Espera fixa em teste:** `core/time_manager_test.go:274` (`TestTimeManager_EvictStalledFederates`) usa uma espera fixa de 60 ms, contra a regra do `claude.md` (seção 4.4: sem espera fixa). O teste exercita o watchdog, que hoje vem desligado por padrão (TM-041); o destino segue o do watchdog (Sprint 6).
- **Matriz:** sem mudança.
- **Cláusulas usadas:** nenhuma (tradução); a 8.1.5 foi citada só no achado acima.
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0, sem nenhuma linha FAIL e sem data race. `scripts\test-conformance-pending.bat` saiu com código 0: 22 testes falhando como esperado, 0 violações.
  - **Cobertura (três medições antes e três depois, todas com código 0):** `pkg/crc` em 1820/3518 e `pkg/crc/core` em 743/1276 nas seis, sem variação. A tradução não muda instruções, e a igualdade dos tokens fora dos comentários prova que não há redução escondida (item 10 da 6.3, como na TM-038).
- **Tamanho:** 209 linhas alteradas (209 inseridas e 209 removidas) em 11 arquivos; 29 de produção, só comentários.
- **Decisões do desenvolvedor sobre os achados:**
  - **`TestTimeManager_CoordinatedAdvanceLockstep`:** possível divergência para a T0.4.6, com esta pergunta: o LBTS do motor corresponde ao GALT da IEEE 1516.1-2010? Se sim, um TAR(t) concedido com GALT igual a t contraria a regra de que o TAR só concede t menor que o GALT (só o TARA aceita igual). Na T0.4.6, ler e citar as cláusulas pertinentes (8.1, a do TAR e a do TARA) e, se a divergência se confirmar, parar e apresentar ao desenvolvedor antes de mexer no teste. Até lá, o teste fica como está.
  - **Espera fixa em `TestTimeManager_EvictStalledFederates`:** segue o destino do watchdog (TM-040 e TM-041). Nada muda agora.
  - **Comentários que citam 1516-2025 ou HLA-4:** a T0.4.0.10.6 inclui uma varredura de todas as referências a "1516-2025", "HLA-4" e "HLA 4" no código e nos testes, com a lista para o desenvolvedor decidir caso a caso. Um comentário é afirmação a conferir (6.7): nada é corrigido sem verificar o que o código realmente faz.

## TM-052 · 30/11/2026 · T0.4.0.10.5c · Testes do caminho Portico e `server_test.go` em inglês

- **Escopo (linha da 5c no `SPRINT-00.md`):** `portico_handler_test.go`, `portico/wire/*_test.go` (11 arquivos), `portico/transport/tcp_client_test.go` e `server_test.go`. Só testes; nenhum arquivo de produção.
- **Medição antes de começar:** o filtro da TM-038 apontou 203 linhas em 14 arquivos, abaixo de 500, sem divisão. Dessas, 14 eram falso positivo (a palavra "com" em `github.com`, nos imports).
- **O que foi feito (só tradução, sem mudança de lógica nem de asserção):**
  - **Linhas:** 232, entre comentários e mensagens de falha, em 9 arquivos: `portico_handler_test.go`, `server_test.go`, `portico/transport/tcp_client_test.go` e, em `portico/wire`, `deserialize_register_object_test.go`, `header_test.go`, `jos_decoder_test.go`, `jos_test.go`, `register_object_test.go` e `templates_test.go`.
  - **Já em inglês:** os outros 5 arquivos de `portico/wire`.
  - **Dois valores de teste trocados por equivalentes em inglês, sem efeito na asserção** (como na TM-037): os nomes de federado `"ThorLegado"` → `"ThorLegacy"` e `"ValhallaNativo"` → `"ValhallaNative"`, em `server_test.go`. O teste confere os handles, não os nomes.
- **Filtro e revisão completa (regra das 5b e 5c):**
  - **Resultado:** 232 linhas traduzidas. O filtro pegava 189; só a revisão achou mais 43. Exemplos: "simula", "Verificar", "Testar", "Validar", "Enviar", "Envia", "Recebe", "Responde", "obtido", "esperava", "incorretos", "divergente", "inesperada", "Maximo", "apenas variavel", "Legado", "Nativo".
  - **Falha minha na revisão, corrigida:**
    - **O que aconteceu:** a primeira passada da lista de revisão escondia, para reduzir ruído, as strings formadas só por letras e espaços. Com isso, 9 mensagens em português ficaram de fora (por exemplo "payload vazio" e "esperava payload nao vazio para …"), e só apareceram na conferência depois da tradução.
    - **A correção:** a revisão foi refeita sem esconder nada: a lista inteira de comentários e strings com espaço, mais a lista à parte das strings de uma palavra só.
    - **Conferência da 5b (TM-051):** os arquivos da 5b também foram rechecados sem esse filtro, e nada tinha escapado lá. Na 5b, a revisão dos testes só escondia strings sem espaço, e a da produção mostrou todas as que tinham espaço.
- **Prova de que só o texto mudou:**
  - **Ferramenta:** a comparação temporária de tokens, fora do repositório, entre o HEAD (`a9cf614`) e a versão atual, sem comentários.
  - **Resultado:** nos 9 arquivos, 0 diferenças fora dos textos entre aspas. São 173 literais alterados: 171 mensagens de `t.Fatalf`/`t.Errorf`/`t.Error`/`t.Fatal` e os 2 nomes de federado acima.
  - **Diff filtrado:** `git diff -U0 -- '*.go'` não tem nenhuma linha com `SendControlResponseErr`, e `templates.go` e `PorticoWelcomeMsg` não aparecem no diff. Nada enviado a federados Portico mudou.
- **Achados fora do escopo (registrados, não corrigidos; seção 6.7):**
  - **Limiares de tempo de relógio em `server_test.go`:**
    - **`TestServer_DedicatedPorticoPort_ZeroLatency`:** a conexão dedicada precisa responder em menos de 50 ms, mas a mensagem diz "expected < 20ms". A porta multiplexada precisa levar pelo menos 90 ms.
    - **`TestServer_DedicatedNativePort_ZeroLatency`:** o join precisa levar menos de 200 ms.
    - **`TestServer_ConfigurablePeekTimeout`:** precisa levar menos de 45 ms; o comentário fala em "between 10ms and 40ms".

    Esses limiares dependem da carga da máquina e não seguem a seção 4.4 do `claude.md` (testes determinísticos, com condição observável e prazo explícito). Medem desempenho do multiplexador, não conformidade.
  - **Espera fixa:** `TestCRCServer_DualProtocolMultiplexing` termina com `time.Sleep(50 * time.Millisecond)` (`server_test.go:143`), sem condição observável.
  - **Tipo de federado `"native-hla4"`** (`server_test.go:108`): entra na varredura de "HLA-4" da T0.4.0.10.6.
- **Matriz:** sem mudança.
- **Cláusulas usadas:** nenhuma (tradução).
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0, sem nenhuma linha FAIL e sem data race. `scripts\test-conformance-pending.bat` saiu com código 0: 22 testes falhando como esperado, 0 violações.
  - **Cobertura (três medições antes e três depois, todas com código 0):** `pkg/crc` em 1820/3518, `pkg/crc/portico/wire` em 618/943 e `pkg/crc/portico/transport` em 98/137 nas seis, sem variação. Nenhuma linha de produção mudou (item 10 da 6.3).
- **Tamanho:** 232 linhas alteradas (232 inseridas e 232 removidas) em 9 arquivos de teste; nenhuma de produção.

## TM-053 · 30/11/2026 · `start-portico` fora do repositório

- **O que mudou (feito pelo desenvolvedor, intencional):**
  - **Lugar:** `start-portico.bat` e `start-portico.sh` saíram da raiz do `hla-rti` e foram para `../portico-2.2.0/`, a pasta do Portico de referência na pasta de trabalho.
  - **Dono:** os dois scripts passaram a ser do desenvolvedor e ficam fora deste repositório.
  - **Novo `RTI_HOME` padrão:** a própria pasta do script (no `.bat`, `for %%I in ("%~dp0.") do set "RTI_HOME=%%~fI"`), em vez de `..\portico-2.2.0` relativo ao repositório (TM-050). A variável `RTI_HOME` continua tendo precedência.
  - **`../CLAUDE.md`:** atualizado pelo desenvolvedor. A pasta `portico-2.2.0/` continua "somente uso", e os dois scripts aparecem como dele.
- **O que foi feito neste repositório:**
  - **Remoção:** os dois arquivos, apagados na árvore pelo desenvolvedor, saem do repositório neste commit.
  - **Cabeçalhos:** `scripts/test-live-portico.bat` e `.sh` passaram a dizer que o executivo é iniciado por `..\portico-2.2.0\start-portico.bat` (ou `.sh`), fora do repositório. Só o comentário mudou; o `.bat` continua em ASCII com CRLF.
  - **Não alterado:** o `README.md` (linhas 162 e 193 citam o `start-portico`), que é do desenvolvedor.
- **Correspondência para os registros históricos (não reescritos):**
  - **No TM:** TM-011 e TM-012 (criação e CRLF dos scripts na raiz), TM-035 (tradução das mensagens) e TM-050 (o `RTI_HOME` padrão relativo ao repositório, `..\portico-2.2.0`).
  - **No `sprints/SPRINT-00.md`:** as linhas aprovadas da T0.1.5 e da T0.1.6.
  - **Leitura:** onde esses registros dizem que o `start-portico` fica na raiz do `hla-rti`, hoje ele fica em `../portico-2.2.0/`, fora do repositório e com dono no desenvolvedor; onde dizem que o `RTI_HOME` padrão é `C:\Magno\Projetos\portico\portico-2.2.0` ou `..\portico-2.2.0`, hoje é a própria pasta do script.
- **Cláusulas usadas:** nenhuma (ambiente e scripts).
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):** `go test ./scripts/tools/scriptguard/` saiu com código 0 (ASCII e CRLF dos `.bat` que sobraram); `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0, sem nenhuma linha FAIL e sem data race.

## TM-054 · 30/11/2026 · T0.4.0.10.6 · Verificação de português no `test-all` e varredura de "HLA-4"

- **O que foi feito:**
  - **Ferramenta nova `scripts/tools/langcheck`:**
    - **O que ela verifica:** em cada `.go`, todas as linhas de todo comentário e de todo texto entre aspas, com o scanner do Go; nos `.sh`, `.bat` e `.cmd`, todas as linhas. Outros arquivos não entram: os documentos de gestão (`.md`), o HTML e o `assets/logo.svg`, que por isso não precisa de exceção.
    - **O que conta como português:** uma letra acentuada do português, ou uma das palavras de `words.go`. A lista parte do filtro das T0.4.0.10.5a a 5c, mais as palavras que só as revisões completas acharam (TM-051 e TM-052), mais "projeto". As palavras curtas comuns a nomes e ao inglês ("de", "da", "com", "em", "para", "que") ficam de fora de propósito, porque davam falso positivo: o `github.com` dos imports, "de-interleaves" e o nome do autor.
    - **Pastas puladas:** `.git`, `node_modules` e `docs`. A pasta `testdata` é verificada.
    - **Exceções:** cada exceção nomeia um arquivo e, opcionalmente, um texto da linha. Uma exceção que não desculpa nada vira ela mesma um achado, para a lista não virar estoque.
    - **Códigos de saída:** 0, 1 (achados) e 2 (erro de operação).
  - **Exceções registradas (`repoExceptions`, em `words.go`):**
    - `scripts/tools/langcheck/words.go` (a própria lista) e `langcheck_test.go` (amostras que a verificação precisa acusar);
    - as palavras antigas da quarentena, rejeitadas de propósito (TM-034): em `scripts/tools/pendingsuite/discover.go` ("Destino"), em `pendingsuite_test.go` ("Destino:" e "…usula:") e na fixture `testdata/violations/v/rules_test.go`;
    - `pkg/crc/core/merkle_tree_test.go`, que sai na T2a.0b (R8, TM-042) e ficou fora da 5b (TM-051).
  - **Passo novo no `test-all`:** `[2/5] Checking that the code has no Portuguese (go run ./scripts/tools/langcheck)`, em `scripts/test-all.sh` e `scripts/test-all.bat` (o `.bat` para com `if errorlevel 1 goto :fail`); os passos foram renumerados de 1/4–4/4 para 1/5–5/5. O `.bat` continua em ASCII com CRLF.
  - **Teste novo no `scriptguard`:** `TestTestAllRunsLangCheck` confere que os dois scripts rodam o passo antes do `go test`, e que o `.bat` para logo depois.
- **Restos de português traduzidos nesta tarefa, para a verificação passar** (nenhuma tarefa de tradução anterior cobria estes arquivos):
  - **`pkg/logger/logger_test.go`:** 18 linhas, com as mensagens de log usadas pelo teste (mudadas juntas nas chamadas e nas verificações `strings.Contains`) e as mensagens de falha.
  - **`pkg/logger/logger.go:2`:** "Projeto Valhalla" passou a "Project Valhalla". É só o comentário de cabeçalho; nenhum token de código mudou.
  - **`scripts/tools/scriptguard`:** a mensagem "ler %s: %v" (`helpers_test.go`) e os nomes de caso "vazio", "CRLF puro" e "LF puro" (`scriptguard_test.go`).
- **Red e Green:**
  - **Testes da ferramenta:** escritos antes; não compilavam sem ela.
  - **`TestRepositoryHasNoPortuguese`:** falhou listando os restos acima e, numa segunda rodada, o próprio `main.go`. As exceções e a classe de acentos passaram para o `words.go`.
  - **A palavra "projeto":** o caso do detector falhou primeiro; com a palavra na lista, o teste do repositório acusou `pkg/logger/logger.go:2`; com o comentário traduzido, passou.
  - **`TestTestAllRunsLangCheck`:** falhou nos dois scripts antes do passo.
  - **Mutação:** um arquivo temporário com o comentário "// falha temporaria da mutacao" em `pkg/crc` fez o `scripts\test-all.bat` parar no passo 2, com código 1. O arquivo foi apagado.
- **Limite conhecido:** identificadores não são verificados. Uma busca manual por palavras portuguesas em identificadores dos `.go` só achou falso positivo (`ValidateOffsets`).
- **Varredura de "1516-2025", "HLA-4", "HLA 4" e "hla4" no código e nos testes (59 ocorrências; para o desenvolvedor decidir caso a caso, sem correção):**
  1. **Vistas de fora do CRC (afirmações sobre a norma que o CRC não implementa):**
     - `pkg/common/version.go:13` (`StandardVersion = "IEEE 1516-2025 (HLA-4)"`): impresso no banner do executável (`cmd/valhalla-crc/main.go:28`) e devolvido em `/api/v1/status` do gateway Web (`pkg/crc/web_gateway.go:135`);
     - `pkg/crc/web_dispatchers.go:45`: o "connect" do gateway Web responde `"version": "IEEE 1516-2025 (HLA-4 Web Profile)"`.
  2. **Gateway Web, que sai do acesso de federados na Sprint 12 (R7):** `pkg/common/handles.go:47` e `:57`; `cmd/valhalla-crc/main.go:59` (ajuda do flag); `pkg/crc/server.go:109`; `pkg/crc/web_gateway.go:1`, `:22`, `:76`, `:136` e `:207`; `pkg/crc/web_session.go:1` e `:59`; `test/integration/web_gateway_test.go:1`, `:17` e `:319`. Não confirmado: que exista um "HLA-4 Web Profile" na 1516-2025.
  3. **Cláusulas atribuídas à 1516-2025 em código da fase 2010:**
     - nos despachantes: `native_dispatchers.go:17`, `native_dispatch_declaration.go:9`, `native_dispatch_object.go:10` e `:203`, `native_dispatch_time.go:9`, `native_dispatch_ddm_omt.go:10` e `:219`, `native_handler.go:12` e `:108`;
     - no motor e nos tipos: `core/ownership.go:21`, `core/omt_registry.go:26`, `domain_service.go:243`, `models.go:445` (a verificação de privilégio de exclusão), `pkg/common/errors.go:5`, `pkg/common/handles.go:3` e `:29`.

     Os números de cláusula (4 a 10) são os da 1516.1-2010; cada item precisa ser conferido contra o que o código faz antes de mudar o texto.
  4. **Versão do VAL4 descrita como HLA-4:** `pkg/common/protocol.go:12`, `:17` e `:113`. O byte de versão 4 é a versão do próprio VAL4, e não da norma.
  5. **Cabeçalhos "Sovereign HLA-4 Run-Time Infrastructure":** `pkg/common/merkle.go:1`, `payloads.go:1`, `ssz.go:1`, `ssz_test.go:1`, `version.go:1`, `pkg/crc/core/merkle_tree.go:1` e `pkg/logger/logger.go:2`. Os de `merkle.go` e `merkle_tree.go` saem na T2a.0b (R8).
  6. **Nomes e dados de teste:**
     - `pkg/crc/normative_hla4_test.go`: `TestHLA4_DeletePrivilegeTransfer`, `TestHLA4_DivestedAttributeCannotBeUpdated` e `TestHLA4_DDM_RealOMTDimensionHandles1001`;
     - `pkg/crc/domain_service_test.go:78` e `:216` ("Normative HLA-4 check");
     - o tipo de federado `"native-hla4"` (`pkg/common/payloads_test.go:95`, `pkg/crc/server_test.go:108`);
     - os dados `"valhalla-hla4"` (`pkg/common/ssz_security_test.go:10`) e `"Project Valhalla Sovereign HLA-4"` (`pkg/common/ssz_test.go:353`), que só testam determinismo e não alimentam vetor fixo.
  7. **Corretos, a manter:** a reserva da faixa de códigos a partir de 1001 para a tabela da 1516-2025 (decisão I-1: `hla_exceptions_gen.go:11`, `hla_exceptions_test.go:56`, `scripts/tools/exccodes/main.go:22` e `:158`), e os casos que testam a rejeição de cláusula da norma errada (`pendingsuite_test.go:152` e a fixture `testdata/violations/v/rules_test.go:13`).
  8. **Já com destino:** o cabeçalho "Project Valhalla (HLA-4 RTI)" de `scripts/test-all.sh:8` e `.bat:5` (decisão D6, Sprint 12).
- **Cláusulas usadas:** nenhuma (ferramenta de desenvolvimento).
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **`test-all`:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0, com "langcheck: no Portuguese found" no passo 2/5, sem nenhuma linha FAIL e sem data race.
  - **Quarentena:** `scripts\test-conformance-pending.bat` saiu com código 0: 22 testes falhando como esperado, 0 violações.
  - **Guardas:** `scriptguard` (10 testes) e `distguard` (5 testes) com código 0. A ferramenta nova só roda por `go run` e não entra em nenhum binário.
  - **Cobertura (três medições antes e três depois):** `pkg/logger` em 88/125 nas seis; a produção do pacote mudou só no comentário de cabeçalho. `scripts/tools/langcheck` em 91/102 nas três medições depois; o pacote é novo.
- **Tamanho:**
  - **Ferramenta:** 269 linhas de produção (`main.go` com 225 e `words.go` com 44).
  - **Testes:** 214 linhas (173 da ferramenta e 41 do `scriptguard`).
  - **Tradução e scripts:** 39 linhas alteradas nos arquivos existentes.

## TM-055 · 30/11/2026 · T0.4.0.10.7 · Referências à versão da norma

- **Origem:** a varredura da TM-054 (59 ocorrências de "1516-2025", "HLA-4", "HLA 4" e "hla4"). Escopo definido pelo desenvolvedor nos itens (a) a (f).
- **(a) Textos vistos de fora do CRC (únicas mudanças de valor em produção):**
  - **`pkg/common/version.go`:** `StandardVersion` passou de "IEEE 1516-2025 (HLA-4)" a "IEEE 1516-2010 (HLA Evolved)". O valor aparece no banner do executável (`cmd/valhalla-crc/main.go:28`) e no campo `standard` de `/api/v1/status` (`pkg/crc/web_gateway.go:135`).
  - **`pkg/crc/web_dispatchers.go`:** a resposta do "connect" do gateway Web passou de "IEEE 1516-2025 (HLA-4 Web Profile)" a "Valhalla Web gateway (non-standard)".
  - **Testes:** nenhum teste conferia esses textos, então foram escritos testes novos com a asserção exata: `TestStandardVersion_IsHLAEvolved` (`pkg/common/version_test.go`); `TestWebGateway_StatusReportsHLAEvolved` e `TestWebGateway_ConnectAnswersNonStandardGateway` (`pkg/crc/web_version_text_test.go`; o segundo chama o "connect" sobre `net.Pipe` e decodifica o quadro WebSocket).
  - **Red:** os três falharam mostrando os textos antigos; passaram depois da mudança.
- **(b) Cabeçalhos "Sovereign HLA-4":** saíram de `pkg/common/payloads.go`, `ssz.go`, `ssz_test.go` e `version.go` ("Project Valhalla - HLA Run-Time Infrastructure"), e de `pkg/logger/logger.go`. Neste último, também saíram "High-Performance" e "(IEEE 1516-2025)", porque desempenho só se afirma quando medido (`claude.md`, seção 6). Os de `pkg/common/merkle.go` e `pkg/crc/core/merkle_tree.go` ficam: saem na T2a.0b (R8).
- **(c) Versão do VAL4:**
  - **`pkg/common/protocol.go`:** as três descrições ("HLA-4 (IEEE 1516-2025)") passaram a "version of the VAL4 protocol" e "Message types of the VAL4 protocol". O valor 4 não mudou.
  - **`pkg/crc/native_handler.go:12`:** pela mesma natureza, "Message types for the native Valhalla HLA-4 protocol" passou a "Message types of the VAL4 protocol". A TM-054 o listava no grupo 3, mas ele não cita cláusula; a linha 108 do mesmo arquivo fica no item (e).
- **(d) Nomes e dados de teste:**
  - **Funções renomeadas para dizer o que verificam:**
    - `TestHLA4_DeletePrivilegeTransfer` → `TestDeleteObjectInstance_DeletePrivilegeTransferred`;
    - `TestHLA4_DivestedAttributeCannotBeUpdated` → `TestUpdateObjectAttributes_DivestedAttributeRejected`;
    - `TestHLA4_DDM_RealOMTDimensionHandles1001` → `TestRegion_RangeBoundsUseOMTDimensionHandles`.

    O arquivo passou de `pkg/crc/normative_hla4_test.go` a `pkg/crc/federation_rules_test.go`. **Correspondência:** os nomes antigos continuam citados no `sprints/SPRINT-00-audit3-triage.md` (linhas 40 a 42, achados 3.5, 3.6 e 3.7) e na TM-054, que não são reescritos.
  - **Comentários de `pkg/crc/domain_service_test.go:78` e `:216`:** de "Normative HLA-4 check" para a descrição do que o teste verifica.
  - **Dados de teste, conferidos antes da troca:**
    - **`"native-hla4"`:** nenhum código de produção o usa; é só o tipo de federado mandado ao próprio CRC do teste. Passou a `"native-test"` em `pkg/common/payloads_test.go` e `pkg/crc/server_test.go`.
    - **`"valhalla-hla4"` e `"Project Valhalla Sovereign HLA-4"`:** só testam determinismo, sem vetor fixo. Passaram a `"valhalla-test"` e `"Project Valhalla test data"`.
    - **Valores de protocolo:** nenhum é valor trocado com um cliente.
- **(e) Cláusulas atribuídas à 1516-2025 em código da fase 2010:** não mudaram. A distribuição entre as T0.4.x está nas regras comuns das T0.4.x do `SPRINT-00.md`.
  - T0.4.1: `native_handler.go:108`.
  - T0.4.2: `native_dispatchers.go:17`.
  - T0.4.3: `native_dispatch_declaration.go:9`.
  - T0.4.4: `native_dispatch_object.go:10`, `domain_service.go:243` e `models.go:445`.
  - T0.4.5: `native_dispatch_object.go:203` e `core/ownership.go:21`.
  - T0.4.6: `native_dispatch_time.go:9`.
  - T0.4.7: `native_dispatch_ddm_omt.go:10` e `:219`.
  - T0.4.8: `pkg/common/handles.go:29` e `core/omt_registry.go:26` (constantes do MIM).
  - T0.5: `pkg/common/errors.go:5` e `pkg/common/handles.go:3`.
- **(f) Mantidos:**
  - a reserva de códigos a partir de 1001 (`hla_exceptions_gen.go`, `hla_exceptions_test.go`, `scripts/tools/exccodes/main.go`);
  - os testes que rejeitam cláusula da norma errada (`pendingsuite`);
  - as ocorrências internas do gateway Web (Sprint 12, R7): `pkg/common/handles.go:47` e `:57`, `cmd/valhalla-crc/main.go:59`, `pkg/crc/server.go:109`, `web_gateway.go`, `web_session.go` e `test/integration/web_gateway_test.go`;
  - o cabeçalho "(HLA-4 RTI)" do `test-all` (D6).
- **Prova de que nenhuma lógica mudou fora do item (a)** (comparação temporária de tokens com o HEAD `7ae52f5`, sem comentários):
  - **Produção:** em `payloads.go`, `protocol.go`, `ssz.go`, `native_handler.go` e `logger.go`, 0 diferenças. Em `version.go` e `web_dispatchers.go`, só 1 literal cada, os do item (a).
  - **Testes:** `payloads_test.go`, `ssz_security_test.go`, `ssz_test.go` e `server_test.go` têm 1 literal de dado cada; `domain_service_test.go` tem 0 diferenças; `federation_rules_test.go` tem só os três identificadores das funções renomeadas.
  - **Arquivos novos:** os dois de teste.
- **Varredura depois:** restam só as ocorrências dos itens (e) e (f) e os dois cabeçalhos do Merkle.
- **Cláusulas usadas:** nenhuma (textos); a fase vem do plano, seção 2, e do `claude.md`, seção 1.
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0 (gofmtcheck e langcheck limpos, nenhuma linha FAIL, nenhum data race). `scripts\test-conformance-pending.bat` saiu com código 0: 22 testes falhando como esperado, 0 violações.
  - **Cobertura (três medições antes e três depois):**
    - `pkg/crc` subiu de 1820/3518 para 1824/3518, porque o handler do "connect" Web passou a ser coberto;
    - `pkg/common` ficou em 881/1363, porque a produção mudou só no valor de uma constante e em comentários, sem criar nem remover instrução;
    - `cmd/valhalla-crc` ficou em 22/33.
- **Tamanho:**
  - **Produção:** 15 linhas alteradas em 8 arquivos, das quais 2 mudam valor (item a).
  - **Testes:** 2 arquivos novos (71 linhas) e 9 linhas alteradas, mais o arquivo renomeado.

## TM-056 · 30/11/2026 · T0.4.1 · Lado do CRC na sessão VAL4

- **Parada e nova redação (decisão do desenvolvedor):** a redação aprovada da T0.4.1 pedia testes de `connect` e `disconnect` com `AlreadyConnected`, `NotConnected` e `FederateIsExecutionMember`. Pela TM-019, essas exceções são do LRC, e o CRC não tem como produzi-las. A tarefa parou pela regra 6.5 e foi reescrita.
  - **Destino dos três testes, que não se perdem:** (a) requisito do LRC na Sprint 2a; (b) testes da cláusula 4 da suíte de conformidade na Sprint 0b, pela API oficial. Os dois foram registrados no plano. A observação das linhas 4.2 e 4.3 da matriz aponta para os dois destinos e para os testes do CRC.
  - **Regras comuns das T0.4.x:** o cliente de teste passa a ser o `val4TestConn` de `pkg/crc`. Os testes de confirmação falam com o CRC só pelo fio e conferem só o que um cliente observaria (respostas, exceções, notificações e o fechamento da conexão), sem chamar funções internas nem ler o estado do motor para decidir o resultado. As T0.4.2 a T0.4.8 passaram a citar arquivos `pkg/crc/val4_*_test.go`.
- **Testes novos (`pkg/crc/val4_session_test.go`, só pelo fio):**
  - **`TestVAL4Session_PreambleRequired` (decisão do protocolo VAL4, TM-019):** uma conexão aberta com bytes alheios ("GET /status HTTP/1.1…") é encerrada pelo CRC sem resposta, e o mesmo CRC responde a um pedido numa conexão aberta com o preâmbulo `VAL4`.
  - **`TestVAL4Session_EndResignsFederate` (4.1.5, 4.3, TM-040):** B regula e A, restrito, espera um avanço que só B segura. B encerra a sessão de cinco modos: fechamento ordenado, reset, cabeçalho truncado, payload truncado e payload acima do máximo. No último modo, B também observa o CRC encerrar a conexão. Em todos, A recebe a concessão para 10, faz o resign e destrói a federação, o que falharia com `FederatesCurrentlyJoined` (4.6) se B continuasse na federação.
  - **Constante:** o truncamento do cabeçalho usa `common.NativeHeaderLength / 2`, e não o número 56. O cabeçalho cai para 24 bytes na T2a.0a, e o teste continua válido.
  - **Red:** a recusa do preâmbulo foi tirada temporariamente (`multiplexer.go`: bytes alheios tratados como Portico), e o primeiro teste falhou recebendo a saudação Portico. O resign em `endOfConnection` foi tirado temporariamente, e os cinco modos do segundo teste falharam sem a concessão. A produção foi restaurada com `git diff` vazio.
- **Testes existentes conferidos como evidência:**
  - **Contam (falam pelo fio e citam a base):**
    - `TestVAL4Exceptions_ProtocolErrors` (bit de PQC e tipo desconhecido, decisão I-2). O comentário ganhou a referência "Decision I-2 of T0.4.0 (TM-032)"; nenhum token mudou.
    - `TestVAL4_RemovedTypesOneAndTwoAreUnknown`, que já citava a TM-019 e a TM-032.
  - **Não contam como evidência de confirmação**, porque não falam pelo fio. Continuam valendo como testes unitários, e nenhum deles é teste de caracterização:
    - `TestNativeHandler_RejectsOversizedPayloadBeforeAlloc`, que chama `HandleNativeConnection` diretamente;
    - os testes de `multiplexer_test.go` e `multiplexer_scripted_test.go`, que chamam `DetectProtocol` diretamente;
    - `TestFederateLost_VAL4`, que também lê os federados do estado do motor (`federateNames`).
- **Citação corrigida (item e da T0.4.0.10.7):**
  - **Verificação antes da correção:** o laço de `HandleNativeConnection` despacha para os grupos de serviços na ordem das cláusulas 4 a 10 da IEEE 1516.1-2010 (`handleFederationManagement`, `handleDeclarationManagement`, `handleObjectManagement`, `handleOwnershipManagement`, `handleTimeManagement`, `handleDDMManagement`, `handleMetadataManagement`), e o último também atende as mensagens internas do VAL4.
  - **Correção:** o comentário de `native_handler.go:108` passou a dizer isso, no lugar de "IEEE 1516-2025 service dispatchers". Nenhum token mudou.
- **Matriz:** observação das linhas 4.2 e 4.3 (texto aprovado pelo desenvolvedor). Os símbolos ➖ não mudam.
- **Cláusulas usadas:** IEEE 1516.1-2010 4.1.5, 4.2, 4.3, 4.6, 4.10 e 8.13 (nos testes).
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0 (gofmtcheck e langcheck limpos, nenhuma linha FAIL, nenhum data race). `scripts\test-conformance-pending.bat` saiu com código 0: 22 testes falhando como esperado, 0 violações.
  - **Cobertura de `pkg/crc`:** subiu de 1824/3518 (medições do fim da T0.4.0.10.7, mesma produção) para 1827/3518 nas três medições depois. Os testes novos passam pelo servidor.
- **Tamanho:** 111 linhas de teste novas; 3 linhas de comentário de produção (1 linha substituída por 3) e 1 de comentário de teste.

## TM-057 · 30/11/2026 · T0.4.2 · Cláusula 4 (4.5, 4.6, 4.9 a 4.15)

- **Parada pela regra 6.5 e decisões do desenvolvedor:**
  - **Federação sem módulo FOM (4.5):** a 4.5 exige ao menos um módulo e não nomeia a exceção para a falta dele (omissão da norma). O CRC aceita a criação. Verificação no Portico 3.0.0, com um programa Java mínimo fora dos repositórios, só com a API `hla.rti1516e` (RTI reportado: "portico 3.0.0 (build 0)"): nos três casos (`URL[]` vazio, `URL[]` nulo e uma única `URL` nula), `createFederationExecution` lança `RTIinternalError` com a mensagem "Unknown exception received from RTI (class java.lang.NullPointerException) for createFederationExecution(): …", ou seja, um defeito do Portico (uma `NullPointerException` interna que vira `RTIinternalError`), e não uma prática deliberada; por isso não conta para a regra 2. Não foi achada documentação da Pitch nem da MAK sobre o caso. Decisão: registrar como divergência por omissão da norma, decisão pendente do desenvolvedor, destino Sprint 3; nenhum teste muda por isso agora. O executivo foi encerrado depois da verificação, e `portico-2.2.0` não foi alterado.
  - **Duas asserções antigas viram caracterização (6.7):** em `native_exceptions_clause4_test.go`, "4.9 empty federate name" e "4.11 repeated label" registram o comportamento atual, contrário à 4.9.1 a e à 4.11/4.12. Ganharam comentário de caracterização que cita a quarentena correspondente; nenhum token mudou. **Aprovado desde já:** quando a Sprint 3 corrigir essas divergências, as duas asserções saem, com registro na TM.
  - **Testes novos aprovados como propostos**, com prazo explícito no teste do federado que entra depois do registro (falha em 5 s, não trava).
- **Mapa de cobertura (o que já estava coberto é citado, não repetido):**
  - **4.5:** testes de criação e de FDD já existentes; conflito entre módulos em quarentena desde a TM-024 (`TestVAL4Pending_CreateWithConflictingFOMModules`).
  - **4.6 e 4.9 (exceções):** `TestVAL4Exceptions_DestroyFederationExecution` e `TestVAL4Exceptions_JoinFederationExecution`.
  - **4.10 e o ponto de sincronização depois de resign ou perda:** quarentenas da 5a.2.1, `TestVAL4Pending_Resign_ResignActionDeleteObjectsHonored`, `TestVAL4Pending_LastFederate_ResignDeletesObjects`, `TestFederateLost_SynchronizationPointCompletes` e `TestVAL4Pending_Resign_SynchronizationPointCompletes` (TM-040).
  - **4.14 (exceções, inclusive rótulo não anunciado, com um federado):** `TestVAL4Exceptions_SynchronizationPointAchieved`.
  - **Campos ausentes da mensagem VAL4, sem teste em quarentena (6.6.3, nada a observar pelo fio):** conjunto de federados da 4.11, indicador de sucesso da 4.14 e conjunto dos que falharam da 4.15 (TM-040, Sprint 3); MIM próprio e implementação de tempo lógico da 4.5.1 c e d (Sprint 3); módulos adicionais do join (TM-022).
- **Testes novos de confirmação (`pkg/crc/val4_federation_test.go`, só pelo fio):**
  - `TestVAL4_SyncPoint_RegistrationSucceeded` (4.11, 4.12, 4.13): o registro responde sucesso, chega o callback de registro bem-sucedido com o rótulo e depois o anúncio com o rótulo e a tag do registro.
  - `TestVAL4_SyncPoint_RepeatedLabelRegistrationFailed` (4.12): o segundo registro do mesmo rótulo traz o callback de falha com o rótulo e um motivo. A resposta ao pedido não é conferida, porque é divergência em quarentena.
  - `TestVAL4_SyncPoint_TwoFederates_FederationSynchronized` (4.13 a 4.15): os dois federados recebem o anúncio, os dois atingem o ponto e os dois recebem `federationSynchronized`.
  - **Red:** cada callback foi tirado temporariamente de `native_dispatchers.go` (envio do sucesso, envio da falha e difusão do `federationSynchronized`), e o teste correspondente falhou; a produção foi restaurada com `git diff` vazio.
- **Quarentena nova (`pkg/crc/val4_federation_pending_test.go`, `conformance_pending`, destino Sprint 3), os três falhando pelo motivo certo:**
  - `TestVAL4Pending_SyncPoint_LateJoinerAnnouncedAndSynchronized` (4.13, 4.15): o federado que entra depois do registro não recebe o anúncio; o teste falha pelo prazo de 5 s.
  - `TestVAL4Pending_Join_EmptyNameAssignedByRTI` (4.9, 4.9.1 a): o join sem nome recebe exceção em vez de sucesso.
  - `TestVAL4Pending_SyncPoint_RepeatedLabelHasNoException` (4.11, 4.12): o rótulo repetido recebe exceção em vez de sucesso.
- **`_ =` em `native_dispatchers.go:199` (achado 4.1e do audit3):** o teste do rótulo repetido mostra que o callback de falha chega ao federado; o `_ =` descarta só o erro do próprio envio, então não há perda do callback e não há quarentena por isso. Continua sendo `_ =` sem justificativa escrita, e o achado 4.1e segue aberto.
- **Citação corrigida (item e da T0.4.0.10.7):** conferidos os cases do despachante (create, destroy, join, resign, registro e achieve do ponto de sincronização); o comentário de `native_dispatchers.go:17` passou a citar os serviços 4.5, 4.6, 4.9, 4.10, 4.11 e 4.14 e os callbacks 4.12, 4.13 e 4.15 da IEEE 1516.1-2010, no lugar de "IEEE 1516-2025 Clause 4". Nenhum token mudou. O comentário ganhou uma linha, e as referências da matriz a esse arquivo foram atualizadas (:77→:79, :89→:90, :197→:203; as duas primeiras já estavam uma linha atrasadas).
- **Matriz:** linhas 4.5, 4.6, 4.9, 4.11, as duas 4.12, 4.13 e 4.15 atualizadas com os testes e as quarentenas; os símbolos não mudaram.
- **Cláusulas usadas:** IEEE 1516.1-2010 4.5, 4.6, 4.9, 4.10, 4.11, 4.12, 4.13, 4.14 e 4.15.
- **Decisões pela regra 2:** nenhuma; o resultado do Portico na federação sem módulo FOM é defeito dele e não serve de prática registrada, e o caso aguarda decisão do desenvolvedor.
- **Citação literal da norma retirada:** a linha 4.9 da matriz reproduzia entre aspas uma frase da 4.9.1 a; passou a uma paráfrase com o número da cláusula (aprovado pelo desenvolvedor).
- **Varredura de citações literais (decisão do desenvolvedor):** entrou no escopo da T0.5 a varredura de frases da IEEE 1516.1-2010 e da 1516.2-2010 reproduzidas entre aspas na matriz, na TM, no plano, nos SPRINTs e nos comentários do código; cada uma vira paráfrase com o número da cláusula. Nas TMs já aprovadas, a troca é registrada por uma TM nova, sem apagar o histórico de decisões.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0 (gofmtcheck e langcheck limpos, nenhuma linha FAIL, nenhum data race). `scripts\test-conformance-pending.bat` saiu com código 0: 25 testes falhando como esperado, 0 passando inesperadamente, 0 violações.
  - **Cobertura de `pkg/crc`:** 1827/3518 antes (fim da T0.4.1, mesma produção) e 1827/3518 nas três medições depois. Os caminhos de sincronização já eram executados por testes anteriores; os testes novos acrescentam a confirmação pelo fio, não linhas cobertas.
- **Tamanho:** 204 linhas de teste novas (147 de confirmação e 57 de quarentena); 2 linhas de comentário de produção (1 substituída por 2) e 6 de comentário de teste.

## TM-058 · 30/11/2026 · T0.4.3 · Cláusula 5 (5.2 a 5.9)

- **Parada pela regra 6.5 e decisões do desenvolvedor:**
  - **Conjunto opcional de atributos (5.3 e 5.7):** a norma separa "conjunto não informado" (a classe inteira) de "conjunto vazio" (nada é removido), e mesmo o conjunto vazio exige validar as exceções do serviço (federado fora da federação, classe inexistente, save ou restore em andamento). Os tipos 21 e 25 do VAL4 levam uma lista que não distingue os dois casos, e o CRC a ignora. **Decisão:** o VAL4 espelha a API, com um tipo de mensagem por método do `RTIambassador` (e por callback do `FederateAmbassador`), sem sobrecarregar o significado de campos. A decisão foi registrada no plano como T2a.0c (Sprint 2a). As linhas ❓ da 5.3 e da 5.7 viraram 🟡. Os testes de subconjunto não entram na quarentena, porque só serão válidos com o tipo novo; fica a divergência registrada (6.6.3).
  - **`Active=false` (5.6 e 5.8):** é o indicador de assinatura passiva. Como o CRC não implementa os avisos da 5.10 a 5.13, a assinatura passiva deve se comportar como a ativa: descobrir, refletir e receber. Testes em quarentena, destino Sprint 4. Quando a T2a.0c criar os tipos próprios dos métodos passivos, esses testes passam para o tipo novo.
  - **Descoberta de recuperação (defeito da TM-040):** o destino passa de "T0.4.3" para a Sprint 4, sem tarefa nova; a Sprint 0 registra e não corrige. O defeito não é provocável pelo fio: uma instância válida não falha ao serializar, e a falha de escrita já é perda legítima. A observação da linha 5.6 da matriz foi atualizada. Esta entrada não reescreve a TM-040: só registra a mudança de destino.
  - **Perda de posse no unpublish:** a norma a exige (5.3, parágrafo da perda de posse, e 5.3.4 e). Teste em quarentena (abaixo).
- **Pares de métodos que hoje dividem um tipo de mensagem no VAL4 (para a T2a.0c):**
  - **Pedidos:**
    - tipo 3, `createFederationExecution`: cinco sobrecargas na API Java; o VAL4 só leva a lista de módulos, sem o MIM nem a implementação de tempo lógico (4.5.1 c e d);
    - tipo 5, `joinFederationExecution`: quatro sobrecargas; o nome vazio faz as vezes de "nome não informado" (4.9.1 a), e os módulos adicionais não existem (TM-022);
    - tipo 8, `registerFederationSynchronizationPoint`: com e sem o conjunto de federados (o conjunto não existe no VAL4);
    - tipo 10, `synchronizationPointAchieved`: com e sem o indicador de sucesso (não existe no VAL4);
    - tipo 21, `unpublishObjectClass` e `unpublishObjectClassAttributes`;
    - tipo 24, `subscribeObjectClassAttributes` e `subscribeObjectClassAttributesPassively`, pelo `Active`; as variantes com taxa de atualização não existem;
    - tipo 25, `unsubscribeObjectClass` e `unsubscribeObjectClassAttributes`;
    - tipo 26, `subscribeInteractionClass` e `subscribeInteractionClassPassively`, pelo `Active`;
    - tipo 40, `registerObjectInstance` com e sem nome, pelo nome vazio;
    - tipo 42, `updateAttributeValues` com e sem tempo, pelo `HasTime`;
    - tipo 44, `sendInteraction` com e sem tempo, pelo `HasTime`;
    - tipo 46, `deleteObjectInstance`: a variante com tempo não existe.
  - **Callbacks:**
    - tipo 41, `discoverObjectInstance` com e sem o federado produtor (o campo não existe);
    - tipo 43, `reflectAttributeValues`, e tipo 45, `receiveInteraction`: as variantes com e sem tempo, pelo `HasTime`;
    - tipo 47, `removeObjectInstance`: a variante com tempo não existe.
  - **Nomes genéricos, para a mesma revisão:** o tipo 82 ("divest") é só `unconditionalAttributeOwnershipDivestiture`, e o tipo 83 ("acquire") é só `attributeOwnershipAcquisition`. As outras variantes da cláusula 7 não existem.
- **Já coberto e só citado:** as exceções da 5.2 a 5.9 (sem join, payload malformado, classe ou atributo indefinido, sucesso) em `native_exceptions_clause5_test.go`, e a classe indefinida no unpublish e no unsubscribe nas quarentenas de `native_dm_pending_test.go` (TM-025).
- **Testes novos de confirmação (`pkg/crc/val4_declaration_test.go`, só pelo fio):** os handles são resolvidos pelas consultas da cláusula 10 (tipos 120 a 129), sem ler o estado do motor. Para provar que algo não chegou, B assina a interação sentinela J, A a envia depois da ação testada, e a próxima notificação de B tem de ser J.
  - `TestVAL4_Publish_AddsToPreviousPublications` (5.2): depois de publicar só `x`, o federado não atualiza `y` da instância registrada (`AttributeNotOwned`); depois de publicar `y`, a nova instância aceita atualizar `x` e `y`.
  - `TestVAL4_Publish_EmptySetAddsNothing` (5.2, 5.2.4 b): conjunto vazio, e o registro recebe `ObjectClassNotPublished`.
  - `TestVAL4_UnpublishObjectClass_NoRegistration` (5.3, 5.3.4 c e d) e `TestVAL4_UnpublishObjectClass_NoLongerUpdates` (5.3.4 e): depois do unpublish da classe, não há registro nem atualização.
  - `TestVAL4_Subscribe_DiscoverAndReflect`, `TestVAL4_Subscribe_AddsToPreviousSubscriptions` e `TestVAL4_Subscribe_EmptySetAddsNothing` (5.6).
  - `TestVAL4_UnsubscribeObjectClass_NoDiscoverNoReflect` (5.7, 5.7.4 c e d).
  - `TestVAL4_UnpublishInteractionClass_NoSend` (5.4 e 5.5), `TestVAL4_SubscribeInteractionClass_Received` (5.8, com o valor do parâmetro) e `TestVAL4_UnsubscribeInteractionClass_NotReceived` (5.9).
  - **Red:** dez mutações temporárias em `core/interest_matcher.go`, uma por comportamento: a publicação e a assinatura que substituem as anteriores, o conjunto vazio tratado como o atributo `HLAprivilegeToDeleteObject`, os quatro cancelamentos sem efeito, a assinatura de interação sem efeito e nenhum assinante de classe. Cada teste falhou na sua mutação, e a produção voltou com `git diff` vazio.
  - **Teste reforçado no Red:** a primeira versão de `TestVAL4_Subscribe_AddsToPreviousSubscriptions` atualizava `x` e `y` juntos e passava mesmo quando a assinatura nova substituía a anterior. Isso acontecia por causa da divergência da reflexão (abaixo): B recebia os dois atributos através da assinatura de `y`. O teste passou a atualizar um atributo por vez.
- **Quarentena nova (`pkg/crc/val4_declaration_pending_test.go`, destino Sprint 4), os quatro falhando pelo motivo certo:**
  - `TestVAL4Pending_Subscribe_ReflectsOnlySubscribedAttributes` (5.6): a reflexão leva também os atributos que o assinante não assinou. O motor escolhe os destinatários atributo por atributo, mas envia o mapa inteiro da atualização (`domain_service.go:290-318`). As linhas 5.6 e 6.11 descem para 🟡 no motor.
  - `TestVAL4Pending_SubscribeObjectClassPassively_DiscoversAndReflects` (5.6) e `TestVAL4Pending_SubscribeInteractionClassPassively_Receives` (5.8): com `Active=false`, o motor remove a assinatura (`core/interest_matcher.go:151` e `:266`), e nada chega; os testes falham pelo prazo de 5 s.
  - `TestVAL4Pending_UnpublishObjectClass_OwnershipReleased` (5.3, 5.3.4 e): depois do unpublish, outro federado ainda vê o federado como dono pela consulta da 7.17. A recusa da atualização vem da checagem de publicação (`domain_service.go:258`), não da liberação da posse.
- **Para a T0.4.4 (registrado, fora desta tarefa):** a descoberta de recuperação também manda ao assinante os objetos que ele mesmo registrou (6.9).
- **Citação corrigida (item e da T0.4.0.10.7):** conferidos os oito cases do despachante; o comentário de `native_dispatch_declaration.go:9` passou a citar os serviços 5.2 a 5.9 da IEEE 1516.1-2010 (5.3 e 5.7 só para a classe inteira). Nenhum token mudou.
- **Matriz:** linhas 5.2 a 5.9 e 6.11. Resumo recalculado pela contagem das 201 linhas: mensagem ✅ 43, 🟡 12, ❌ 119, ➖ 26, ❓ 1; handler ✅ 41, 🟡 12, ❌ 121, ➖ 26, ❓ 1; motor ✅ 26, 🟡 46, ❌ 102, ➖ 26, ❓ 1.
- **Plano:** T2a.0c na Sprint 2a. Na aprovação, o desenvolvedor ampliou a decisão: o VAL4 nasce completo, com um tipo por método e callback e também com todos os parâmetros de cada um, inclusive os que o CRC ainda não usa (MIM e tempo lógico no create, módulos adicionais no join, conjunto de federados no registro de sincronização, indicador de sucesso no achieve, federado produtor no discover, variantes com tempo do delete e do remove). O LRC repassa tudo desde o primeiro dia; o CRC ignora cada campo novo até a sprint do serviço, com divergência registrada na matriz.
- **Cláusulas usadas:** IEEE 1516.1-2010 5.2 a 5.13 (5.10 a 5.13 só para os avisos da assinatura passiva), 6.8, 6.10, 6.12 e 7.17.
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0 (gofmtcheck e langcheck limpos, nenhuma linha FAIL, nenhum data race). `scripts\test-conformance-pending.bat` saiu com código 0: 29 testes falhando como esperado, 0 passando inesperadamente, 0 violações.
  - **Cobertura de `pkg/crc`:** 1827/3518 antes (fim da T0.4.2, mesma produção) e 1839/3518 nas três medições depois. Item 2: nenhum bloco coberto nas três medições de antes ficou descoberto nas três de depois; 10 blocos passaram a ser cobertos (`domain_service.go` e `native_session.go`). No arquivo do comentário, as linhas foram comparadas com o deslocamento de uma linha.
- **Tamanho:** 393 linhas de teste novas (318 de confirmação e 75 de quarentena); 2 linhas de comentário de produção (1 substituída por 2).

## TM-059 · 30/11/2026 · R10 · Morton fora do Valhalla

- **Decisão do desenvolvedor (R10 do plano):** o Morton sai do Valhalla. Motivos: o DDM do HLA é sobreposição de retângulos em dimensões definidas no FOM (9.1.4), não um problema geoespacial; a literatura do DDM não usa curvas de Morton (as referências são força bruta, grade, ordenação e árvore de intervalos); e não existe problema de desempenho medido que justifique o mecanismo.
- **Princípio que motivou a decisão:** nenhum mecanismo entra ou permanece sem um problema medido que ele resolva. O Euler Tour e os bitsets continuam como hipóteses (TM-048), julgados por esse princípio.
- **Relação com a TM-048:** esta entrada substitui a parte da TM-048 sobre o Morton (a solução simples de referência e o benchmark da T5.5 como condição para manter o mecanismo). A TM-048 não é reescrita. O que ela diz do Euler Tour e dos bitsets continua valendo.
- **Consequências no plano:**
  - nova linha R10;
  - o Morton sai da regra da seção 2, do diagrama da seção 4 e do exemplo que o seguia; o ponto de partida (seção 1) fica como fato histórico, como foi feito com o Merkle;
  - Sprint 5 com o título "DDM canônico, implementado diretamente a partir da norma";
  - a primeira tarefa é dividida em T5.1a (remoção do caminho espacial fora da norma, a antiga T5.4) e T5.1b (DDM direto, com testes escritos a partir da 9.1.4, sem oráculo circular, e saída de `core/morton.go` e dos testes dele);
  - T5.2 sem o Morton;
  - T5.4 antecipada como T5.1a;
  - T5.5 com otimização só se um problema de desempenho for medido, e então com algoritmo validado na literatura do DDM.
- **Levantamento do que depende do Morton (só leitura):**
  - **Produção:**
    - `pkg/crc/core/morton.go` (262 linhas);
    - `pkg/crc/core/interest_matcher.go:50-53`, `:415-447`, `:449-490` e `:570-580`;
    - `pkg/crc/models.go:103`, `:135`, `:537`, `:565-623`, `:626-640` e `:645-651`;
    - `pkg/crc/domain_service.go:235` e `:281-288`;
    - `pkg/crc/native_dispatch_ddm_omt.go:87-120` (tipo 103) e `:163-219` (tipo 105);
    - `pkg/common/payloads_ownership_ddm_omt.go:242-279` e `:325-400`, `pkg/common/protocol.go:78` e `:80`, `pkg/crc/native_handler.go:57-59`;
    - gateway Web: `pkg/crc/web_dispatch_object_time.go:98` e `:125-140`, `pkg/crc/web_dispatchers.go:276`.
  - **Testes:**
    - `pkg/crc/core/morton_test.go` (262 linhas) e `morton_race_test.go` (34);
    - `pkg/crc/core/interest_matcher_test.go:200-261`;
    - `pkg/common/payloads_test.go:471-524` e `ssz_test.go:325-327`;
    - a parte métrica e espacial de `pkg/crc/native_exceptions_clause9_10_test.go:114-158`;
    - `scripts/tools/langcheck/langcheck_test.go:26`, onde o nome é só um exemplo de texto.
  - **Documentos:** o plano e a matriz, atualizados por esta entrada. Ficam como registro histórico a TM (marcos antigos e TM-048), `sprints/SPRINT-00.md:70`, a triagem do `audit3` e `docs/audit3.md`. Os scripts `.sh` e `.bat` não citam o Morton. As linhas do `README.md` ficam com o desenvolvedor.
- **O Morton muda resultados visíveis (verificação):**
  - **Método:** um programa à parte, fora dos repositórios, importou só o pacote `pkg/crc/core` e comparou `ContainsMorton` com a comparação direta dos mesmos limites (`ContainsPoint`), além da regra de intervalos da 9.1.4. Os limites foram montados como faz o `SetRegionRangeBounds` (campos da região e `RecomputeMortonBounds`) e como faz o `SetRegionMetricBounds`.
  - **Dentro da grade de 21 bits:** 0 diferenças em 200.000 pares de caixa e ponto sorteados (semente fixa).
  - **Limites acima de 2^21 − 1** (o `setRangeBounds` aceita qualquer `uint32`): a codificação mascara cada eixo em 21 bits (`core/morton.go:31`), e o casamento erra nos dois sentidos. X em [0, 2^21] e ponto x = 5: a comparação direta diz dentro, o Morton diz fora. X em [2^21, 2^21 + 10] e ponto x = 5: direta fora, Morton dentro.
  - **Caminho métrico** (tipos 103 e 105): a grade tem células de cerca de 9,5 m. Na região [0, 100] m, os pontos em 101 m e 104 m contam como dentro, e o de 105 m como fora. Pontos além de ±10.000 km são levados à borda da grade: na região [9,99e6, 1e7] m, os pontos em 2e7 m e 4e7 m contam como dentro.
- **Achados do mesmo levantamento que não dependem do Morton (DDM):**
  - (a) a região usa intervalos fechados (`core/morton.go:193-195` e `:229-240`), e a 9.1.4 define `[lower, upper)`;
  - (b) quem assina com região descobre qualquer instância da classe, sem considerar a região (`core/interest_matcher.go:309-315`);
  - (c) a atualização comum (tipo 42) não considera as assinaturas com região (`domain_service.go:290-297`);
  - (d) o casamento é de ponto em caixa, não de sobreposição de regiões (a 9.6 não existe).
  - **Na 10.30:** o limite superior não é conferido contra o limite da dimensão no FOM, e o limite inferior igual ao superior é aceito (`models.go:573`). A 10.30.3 h e i e a 10.30.5 a preveem `InvalidRangeBound`.
- **Registro:**
  - **Matriz:** as observações da 9.8, da 10.30 e das linhas `NativeMsgSetMetricBounds` e `NativeMsgUpdateAttributesSpatial` da tabela "Sobrando no CRC", todas com destino Sprint 5; os símbolos não mudaram.
  - **T0.4.7:** os testes pelo fio, em quarentena, entram na lista dela, usando só o caminho da norma (regiões por `setRangeBounds` e as associações de região), nunca os tipos 103 e 105. Assim continuam válidos depois da T5.1a (6.6.3). O que depender de uma mensagem que o VAL4 ainda não tem fica como divergência registrada até a T2a.0c.
- **Tamanho estimado da remoção:**
  - **T5.1a:** cerca de 350 linhas de produção removidas e cerca de 170 de teste removidas;
  - **T5.1b:** cerca de 150 linhas de produção novas, cerca de 200 de testes a partir da 9.1.4 e cerca de 300 removidas.
- **Cláusulas usadas:** IEEE 1516.1-2010 9.1.4, 9.6, 9.8 e 10.30.
- **Decisões pela regra 2:** nenhuma.

## TM-060 · 30/11/2026 · T0.4.4 · Cláusula 6 (6.8 a 6.15)

- **Já coberto e só citado:**
  - as exceções da 6.8, 6.10, 6.12 e 6.14 (sem join, payload malformado, objeto ou classe desconhecidos, classe não publicada) em `native_exceptions_clause6_test.go`;
  - as quarentenas da TM-026 em `native_object_pending_test.go` (nome não reservado, atributo e parâmetro não definidos);
  - a descoberta, a reflexão e o recebimento básicos e a reflexão com atributos não assinados, na T0.4.3 (TM-058).
- **Testes novos de confirmação (`pkg/crc/val4_object_test.go`, só pelo fio):** os handles são resolvidos pelas consultas da cláusula 10. O FOM inline tem as subclasses `A2` e `I2`. A sentinela J funciona nos dois sentidos.
  - `TestVAL4_Register_RTIAssignsUniqueNames` (6.8 e 6.9): sem nome, o RTI cria nomes distintos; o handle descoberto é o mesmo devolvido no registro.
  - `TestVAL4_Update_TagReachesReflect_UpdaterExcluded` (6.10, 6.11, 6.11.3 e) e `TestVAL4_Update_TimestampReachesReflect` (6.11): o tag chega à reflexão; quem atualizou não recebe a própria reflexão, mesmo assinando o atributo; o timestamp chega em ordem de recebimento, porque o emissor não regula e o receptor não é restrito.
  - `TestVAL4_Update_KnownObjectAttributeOwnedByAnother` (6.10.5 b, `audit3` 3.4): quem conhece o objeto e não possui o atributo recebe `AttributeNotOwned`.
  - `TestVAL4_Send_TagAndParameters_SenderExcluded` (6.12, 6.13, 6.13.3 d) e `TestVAL4_Send_TimestampReachesReceive` (6.13).
  - `TestVAL4_Delete_RemoveWithTag_DeleterExcluded` (6.14, 6.15, 6.15.3 d).
  - `TestVAL4_Delete_KnownObjectWithoutPrivilege` (6.14.5 b, `audit3` 3.5): quem conhece o objeto e não tem o privilégio recebe `DeletePrivilegeNotHeld`.
  - `TestVAL4_Delete_NoLongerKnown_HandleNotReused` (6.14.4 b): depois do delete em ordem de recebimento, o update e um novo delete recebem `ObjectInstanceNotKnown`, e o designador não é reutilizado.
  - **Federado que conhece o objeto:** nos testes de `AttributeNotOwned` e `DeletePrivilegeNotHeld`, o federado B primeiro descobre o objeto. Assim só uma exceção da lista se aplica, e o teste não depende da ordem entre elas.
  - **Red:** 13 mutações temporárias em `models.go`, `native_session.go` e `domain_service.go`, uma por comportamento: o nome constante, o handle reutilizado, o tag e o timestamp retirados da reflexão, do recebimento e do remove, a exclusão do emissor retirada nos três caminhos, a checagem do dono retirada, o privilégio ignorado e o objeto mantido depois do delete. Cada teste falhou na sua mutação, e a produção voltou com `git diff` vazio.
  - **Lição do Red:** na primeira versão, as três mutações que tiravam a exclusão do emissor não derrubaram os testes. O CRC trata o pedido de forma síncrona e manda ao próprio emissor a notificação indevida antes da resposta; o auxiliar `request` descarta as notificações que chegam antes da resposta, e a sentinela, posta depois dela, não as via. A ação do emissor passou a usar `requestKeepingNotifications`, exigindo que nenhuma notificação chegue antes da resposta. Os testes da T0.4.3 foram conferidos: as verificações de "não chegou" de lá olham o federado B enquanto A age, e não são afetadas. A regra vale para as próximas T0.4.x.
- **Quarentena nova (`pkg/crc/val4_object_pending_test.go`), os sete falhando pelo motivo certo:**
  - `TestVAL4Pending_Discover_RequiresSubscribedAttributeOwnedByAnother` (6.9.3 d, Sprint 4): B assina só `y`, que ninguém possui, e mesmo assim descobre o objeto.
  - `TestVAL4Pending_Discover_NotOwnObjects` (6.9.3 d e e, Sprint 4): a descoberta de recuperação manda ao federado os objetos que ele mesmo registrou (o caso combinado na T0.4.3).
  - `TestVAL4Pending_Discover_KnownObjectNotDiscoveredAgain` (6.9.3 e, Sprint 4): uma nova assinatura repete a descoberta de um objeto já conhecido.
  - `TestVAL4Pending_Discover_ClosestSubscribedSuperclass` (5.6 e 6.9, Sprint 4): a classe descoberta é a registrada (`A2`), e não a superclasse assinada `A`.
  - `TestVAL4Pending_Receive_ClosestSubscribedSuperclassAndItsParameters` (5.8 e 6.13, Sprint 4): o recebimento leva a classe enviada (`I2`) com todos os parâmetros, e não `I` só com os parâmetros dela.
  - `TestVAL4Pending_Remove_ReachesFederatesThatKnowTheObject` (6.14 e 6.15, Sprint 4): o remove vai só a quem assina a classe naquele momento (`DeleteAndBroadcastObject`), e não chega a quem conhece o objeto e cancelou a assinatura.
  - `TestVAL4Pending_Update_PublishedButUnownedAttribute` (6.10, 6.8.4 b; `audit3` 3.6; Sprint 7, como na triagem): um atributo publicado depois do registro, sem dono, é aceito na atualização.
- **Campos que o VAL4 não leva (sem teste em quarentena, 6.6.3; entram na T2a.0c):**
  - **Na 6.11, 6.13 e 6.15:** tipo de ordem enviado e recebido, tipo de transporte, designador de retração, regiões enviadas e federado produtor.
  - **Na 6.9:** federado produtor.
  - **Na 6.14:** a variante com timestamp do delete.
  - **Na 6.10 e 6.12:** o designador de retração devolvido só existe em TSO, assunto da T0.4.6.
- **Citações corrigidas (item e da T0.4.0.10.7), com 0 diferenças de token:**
  - `native_dispatch_object.go:9`: agora cita os serviços 6.8, 6.10, 6.12 e 6.14, os callbacks 6.9, 6.11, 6.13 e 6.15 e os serviços de posse 7.2, 7.8 e 7.17 da 1516.1-2010.
  - `domain_service.go:243`: o comentário afirmava que atributos sem dono eram recusados; passou a dizer o que o código faz e a citar a quarentena do `audit3` 3.6.
  - `models.go:445`: agora cita a 6.14.
  - **Deslocamento de linhas:** `domain_service.go` andou 2 linhas depois da 243, e as referências da matriz foram atualizadas (`:292-320`, `:385`, `:292-299`). A referência `native_dispatch_object.go:203`, da lista de citações do SPRINT-00 para a T0.4.5, agora está na linha 205. A TM-059 cita `domain_service.go:290-297`, que agora é `:292-299`; a entrada não é reescrita.
- **Questão aberta por omissão da norma (decisão do desenvolvedor):** a precedência entre `ObjectInstanceNotKnown` e `AttributeNotOwned` (6.10) ou `DeletePrivilegeNotHeld` (6.14), quando o federado não conhece o objeto e por isso também não o possui. A norma lista as exceções sem ordem. Dois testes existentes assumem a segunda exceção com um federado que não conhece o objeto: `TestVAL4Exceptions_UpdateAttributeValues` e `TestVAL4Exceptions_DeleteObjectInstance`. A resposta vem da suíte de conformidade (R9), comparando RTIs, e a decisão fica para a Sprint 4. Não foi verificado no Portico agora.
- **Ajuste de teste existente:** `newVAL4DeclEnv` (T0.4.3) passou a delegar para `newVAL4DeclEnvWithFOM`, que recebe o FOM. Nenhuma verificação mudou.
- **Matriz:** linhas 6.8 a 6.15. Resumo recalculado: mensagem ✅ 38, 🟡 17, ❌ 119, ➖ 26, ❓ 1; handler sem mudança; motor ✅ 22, 🟡 50, ❌ 102, ➖ 26, ❓ 1.
- **Cláusulas usadas:** IEEE 1516.1-2010 5.6, 5.8, 6.8 a 6.15 e 10.6, 10.11, 10.15 e 10.17 (consultas de handle).
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0 (gofmtcheck e langcheck limpos, nenhuma linha FAIL, nenhum data race). `scripts\test-conformance-pending.bat` saiu com código 0: 36 testes falhando como esperado, 0 passando inesperadamente, 0 violações.
  - **Cobertura de `pkg/crc`:** 1839/3518 antes (fim da T0.4.3, mesma produção) e 1847/3518 nas três medições depois. Item 2: nenhum bloco coberto nas três medições de antes ficou descoberto nas três de depois; 7 blocos passaram a ser cobertos (`domain_service.go` e `native_session.go`). As linhas deslocadas foram compensadas na comparação.
- **Tamanho:** 369 linhas de teste novas (258 de confirmação e 111 de quarentena); 5 linhas de teste ajustadas; 7 linhas de comentário de produção (4 substituídas).

## TM-061 · 30/11/2026 · R11 · Motor do CRC reescrito do zero

- **Decisão do desenvolvedor (R11 do plano):** o motor do CRC é reescrito do zero. Ficam a fronteira, os codecs, o transporte, as sessões e o tratamento de perda.
  - **Fronteira:** desenhada na Sprint 2a junto com a T2a.0c (T2a.0d). Tem um lado de serviços espelhando o `RTIambassador` e um lado de callbacks espelhando o `FederateAmbassador`, os mesmos do VAL4. O motor antigo fica atrás dela, por um adaptador, até sair.
  - **Construção:** a partir da Sprint 3, cada sprint constrói o motor novo atrás da fronteira para as suas cláusulas. O motor antigo sai, cláusula a cláusula, quando o novo passa nos testes pelo fio e nas quarentenas daquela cláusula. O que sobrar dele sai na Sprint 12.
- **Inventário da Sprint 0 (só leitura, depois da T0.4.4), em linhas de produção de `pkg/common`, `pkg/crc` e `cmd` (total 18.470):**
  - **Manter: codec e protocolo VAL4 (3.138).** `pkg/common`: `ssz.go`, `protocol.go`, `payloads*.go`, `hla_exceptions*.go`, `errors.go`, `handles.go`, `version.go`. Evidência: tabela de exceções gerada e testada um a um (TM-020, TM-021, TM-032); codificador estrito; testes golden e adversariais. Os payloads mudam na T2a.0a, na T2a.0c e na T5.1a por decisão de protocolo.
  - **Manter: transporte, sessões e perda (1.420).** `multiplexer.go`, `native_handler.go`, `native_session.go`, `native_exceptions.go`, `server.go`, `federate_lost.go`, `errors.go` e `cmd/valhalla-crc/main.go`. Evidência: TM-040, TM-044, TM-056.
  - **Manter se a A4 mantiver o Portico (5.075).** `portico_session.go`, `portico_handler.go`, `portico/wire/**` e `portico/transport`. Evidência: TM-017 e TM-040.
  - **Reescrever (4.113):**
    - motor (2.245): `domain_service.go`, `models.go`, `federation_manager.go`, `core/interest_matcher.go`, `core/bitset.go`, `core/ownership.go`;
    - despachantes VAL4 (1.115): `native_dispatchers.go`, `native_dispatch_declaration.go`, `native_dispatch_object.go` e a parte DDM de `native_dispatch_ddm_omt.go`;
    - despachantes Portico (753).
    - Evidência: as quarentenas e divergências da TM-040 e da TM-057 a TM-060.
  - **Sem evidência (2.771), do motor e incluídos na reescrita:**
    - tempo (1.352): `core/time_manager.go`, `native_dispatch_time.go`, `portico_dispatch_time.go`, `watchdog.go`;
    - OMT, FOM e consultas (1.419): `core/omt_registry.go`, `fom_service.go` e a parte de consultas de `native_dispatch_ddm_omt.go`.
  - **Já decidido a sair (1.953):** `common/merkle.go` e `core/merkle_tree.go` (R8), `core/morton.go` (R10) e `web_*` (R7).
  - **`pkg/metamodel` (parser de FOM, decisão do desenvolvedor):** fica provisoriamente, como os codecs, mas sem evidência. Na Sprint 3, é testado contra a 1516.2 com FOMs reais (Restaurant e RPR-FOM); o que divergir é corrigido ou reescrito ali. A fusão de módulos é semântica do motor e entra na reescrita.
- **Testes (11.625 linhas):**
  - **Só pelo fio, válidos contra o motor novo (1.701, 14 arquivos):** `val4_*`, `native_exceptions_clause4/5/8`, `native_removed_types`, `native_dm_pending`, `native_time_pending`, `fom_conflict_pending`.
  - **Pelo fio, mas leem o motor (1.316, 7 arquivos):** são convertidos para o fio na tarefa da sua cláusula (regras comuns das T0.4.x).
  - **Codec, transporte e sessão (4.515, 33 arquivos).**
  - **Unidade do motor antigo (4.093, 24 arquivos):** saem com ele. Alguns casos desse grupo não são do motor e passam para os testes da fronteira e da sessão quando o motor sair:
    - `TestPorticoSession_ConcurrentIDAndSend_RaceFree` e `TestServer_ConcurrentPeekTimeout_RaceFree`;
    - `TestNativeResign_ResponseSendFailure_ResignsOnce` e `TestPorticoResign_ResponseSendFailure_ResignsOnce`;
    - `TestServer_DedicatedNativePort_ProtocolErrorLogged`;
    - `TestPorticoHandler_FullLifecycle`, se a A4 mantiver o Portico;
    - `TestNativeThrows_MatchOfficialAPI`;
    - os princípios de `TestExceptionFor_OnlyDeclaredExceptions`, `TestExceptionForService_LocalMappings` (TM-026), `TestExceptionForService_LookupMappings` (TM-030) e `TestThrowsInternal_OnlyRTIinternalError`, que passam a ser regras da fronteira.
- **Catálogo de casos que o motor novo precisa cobrir (requisitos; origem entre parênteses):**
  - **Tempo:**
    - fila TSO com limite: a mensagem além do limite é recusada com erro ao emissor, e a fila não cresce (`core/time_manager_security_test.go`, `EnqueueTSOMessage_EnforcesQueueCap`);
    - NaN e ±Inf recusados como tempo e como lookahead (`core/time_manager_adversarial_test.go`);
    - lookahead negativo recebe `InvalidLookahead`, e a mudança de lookahead aparece no estado (`core/time_manager_test.go`, `LifecycleAndFlags`);
    - TSO com timestamp abaixo do tempo do regulador mais o lookahead recebe erro (`InvalidLogicalTime`, 6.10.5 a e 6.12.5 a) (`honest_errors_test.go`);
    - concessão imediata ao federado não restrito (`UnconstrainedImmediateGrant`);
    - avanço coordenado entre reguladores e restritos, com a regra conferida contra a 8.1.5 (TM-051), não contra o teste antigo (`CoordinatedAdvanceLockstep`);
    - fila TSO entregue em ordem de tempo, com desempate determinístico a definir (`TSOQueueAndOrdering`);
    - NMR (`NextMessageRequest`);
    - resign do regulador libera o restrito (`race_and_protocol_test.go`, `ResignRegulator_UnblocksConstrainedFederate`);
    - falha de envio do TAG a um federado: a falha é registrada, e os outros recebem o TAG deles (`oscillation_paths_test.go`, `TimeAdvanceGrantSendFailure`);
    - gerenciador de tempo sem data race sob concorrência (`ConcurrencyRaceFree`);
    - remoção de federado parado: só entra no motor novo com problema medido (R10) (`EvictStalledFederates`, TM-041).
  - **Sincronização:** falha de envio do `federationSynchronized` a um federado com conexão fechada: a falha é registrada, e os outros continuam sendo notificados (`domain_service_test.go`, TM-039).
  - **Roteamento:**
    - assinatura polimórfica em hierarquia de 5 níveis, com classe abstrata, atributo herdado, nenhum assinante para atributo fora da classe, e cancelamento (`core/interest_matcher_test.go`, `PolymorphicObjectSubscriptions`);
    - interações polimórficas: a raiz recebe tudo, e classes irmãs não recebem; o resign limpa as assinaturas (`PolymorphicInteractions`);
    - classe, atributo fora da hierarquia e interação inexistentes (`NegativeCases`).
  - **Objetos:**
    - privilégio de exclusão transferido pela posse vale para o novo dono (`federation_rules_test.go`, `DeletePrivilegeTransferred`);
    - atributo desinvestido não pode ser atualizado (`DivestedAttributeRejected`);
    - valores entregues ou lidos não mudam quando o estado muda depois (`oscillation_paths_test.go`, `CloneObjectInstance_CopiesAttributes`);
    - erro do motor no update (VAL4) e no delete (Portico) chega ao federado como exceção (`error_handling_test.go`).
  - **Posse:** atribuição inicial, divestitura incondicional, aquisição e consulta (`core/ownership_test.go`).
  - **OMT e FOM:**
    - MIM carregado na criação (`core/omt_registry_test.go`, `StandardMIM`);
    - mesmo nome em ramos diferentes não colide; nome qualificado completo; resolução por sufixo qualificado; nome simples ambíguo falha, a conferir contra a 1516.2 e a 10.6 (`NamingCollision_*`);
    - duplicata real sob o mesmo pai é recusada (`TrueDuplicate_SameParent`);
    - classificação dos erros de FDD (`InconsistentFDD`, `ErrorReadingFDD`, `CouldNotOpenFDD`, TM-024); FOM não encontrado continua reconhecível como tal (`fom_errors_test.go`);
    - caminho do FOM nos diretórios canônicos; FOM inline válido e malformado (`fom_service_test.go`).
  - **Concorrência:** leituras concorrentes do OMT e dos objetos sem data race (`concurrency_race_test.go`, `ConcurrentOMTAndObjectReads_RaceFree`).
  - **DDM:** assinante global e assinantes regionais no mesmo roteamento; dimensões do FOM nos limites, reinterpretados pela 9.1.4 (R10) (`core/interest_matcher_test.go`, `DDMSpatialFiltering`; `federation_rules_test.go`, `RangeBoundsUseOMTDimensionHandles`).
- **Linha de base de desempenho (aprovada):** antes de saírem, os benchmarks do motor antigo são rodados uma vez e os números registrados, como referência para a regra da R10: `BenchmarkInterestMatcher_*`, `BenchmarkOMTRegistry_*`, `BenchmarkTimeManager_CalculateLBTS` e `BenchmarkBitset_*`.
- **Saem sem catálogo, por decisão já tomada:** Merkle (`merkle_tree_test`, `merkle_forgery_test`, o teste de auditoria de `models_test`), Morton (`morton*_test`) e o pong do gateway Web (R7).
- **Gateway Web (decisão do desenvolvedor):**
  - **A antecipação:** a remoção do acesso de federados (R7) passa da Sprint 12 para a Sprint 2a, como T2a.0e, antes da T2a.0d. Assim o adaptador da fronteira não precisa atender o gateway, e ele não é religado ao motor novo.
  - **O painel:** continua somente leitura e lê pela fronteira ou pelas métricas da A8, nunca pelo motor antigo; a partir da Sprint 9, também pelo MOM.
  - **Documentos ajustados:** R7, Sprint 9, Sprint 12, T5.1a e a linha do gateway na tabela "Sobrando no CRC" da matriz. A TM-018 não é reescrita: esta entrada registra a mudança de prazo.
- **A4:** precisa ser decidida antes da Sprint 3, porque os despachantes do Portico teriam de ser religados ao motor novo.
- **Sprint 0 com escopo enxuto:**
  - **T0.4.5 a T0.4.8:** testes pelo fio, escritos a partir da norma, em "passa" ou "quarentena", sem investigar causas no motor antigo e sem atualizar as referências de linha dele na matriz.
  - **T0.4.8:** passa a tratar só do MIM pelo fio.
  - **T0.5:** confere as colunas da norma e a de mensagem.
  - **Matriz:** a legenda explica que as colunas de handler e de motor do CRC são retrato histórico do motor antigo.
- **Cláusulas usadas:** nenhuma nova; as do catálogo estão nas entradas de origem.
- **Decisões pela regra 2:** nenhuma.

## TM-062 · 30/11/2026 · T0.4.5 · Cláusula 7 (7.2, 7.7, 7.8, 7.17 a 7.19), com escopo enxuto (R11)

- **Escopo enxuto (R11, TM-061):** testes pelo fio, escritos a partir da norma, classificados em "passa" ou "quarentena", sem investigar causas no motor antigo e sem atualizar referências de linha dele na matriz.
- **Já coberto e só citado:**
  - as exceções da 7.2, 7.8 e 7.17 (sem join, payload malformado, atributo de outro dono) em `native_exceptions_clause6_test.go`;
  - as quarentenas de objeto desconhecido em `native_object_pending_test.go` (TM-026).
- **Conversão para o fio (regra comum das T0.4.x, R11):** `newClause6Env` deixou de ler o estado do motor (`srv.fedManager`, `OMT()`) e resolve os handles pelas consultas da cláusula 10. Isso converte `native_exceptions_clause6_test.go` e `native_object_pending_test.go`. Nenhuma verificação mudou: os 8 testes de exceção continuam passando, e as 6 quarentenas falham pelo mesmo motivo de antes.
- **Testes novos de confirmação (`pkg/crc/val4_ownership_test.go`):**
  - `TestVAL4_QueryOwnership_RegisteringFederateOwns` (7.17, 7.18, 7.19, 6.8.4 b): a consulta de B e a de A informam A como dono.
  - `TestVAL4_UnconditionalDivestiture_AttributeBecomesUnowned` (7.2, 7.2.4 a): depois da divestitura, B vê o atributo sem dono, e A recebe `AttributeNotOwned` ao atualizá-lo.
  - `TestVAL4_Acquisition_AfterDivestiture_NewOwner` (7.8): B, que publica `x`, adquire o atributo sem dono; A vê B como dono, e a atualização de B chega a A.
  - **Red:** três mutações temporárias em `core/ownership.go` (divestitura sem efeito, aquisição sem efeito, dono informado errado), que derrubaram os três testes em quatro execuções (a divestitura sem efeito derruba dois); produção restaurada com `git diff` vazio.
  - **Apoio:** o ambiente da T0.4.3 (`val4DeclEnv`) passou a guardar os handles de federado devolvidos pelos joins.
- **Quarentena nova (`pkg/crc/val4_ownership_pending_test.go`, destino Sprint 7), os quatro falhando pelo motivo certo:**
  - `TestVAL4Pending_Acquisition_OwnedByAnother_RequestPending` (7.8): pedir um atributo de outro dono que não está desinvestindo recebe exceção, em vez de ficar pendente.
  - `TestVAL4Pending_Acquisition_AlreadyOwned_FederateOwnsAttributes` (7.8.5 c): responde sucesso.
  - `TestVAL4Pending_Acquisition_ObjectClassNotPublished` (7.8.5 b): responde sucesso.
  - `TestVAL4Pending_Acquisition_AttributeNotPublished` (7.8.5 a): responde sucesso.
- **Divergências sem teste (6.6.3, T2a.0c):**
  - **7.7:** o VAL4 não tem mensagem para `attributeOwnershipAcquisitionNotification`; o ❓ foi resolvido como ❌ nas três colunas.
  - **7.11:** o pedido de liberação ao dono não tem mensagem.
  - **7.17 e 7.18:** o resultado da 7.17 vem como resposta síncrona (tipo 81), e não pelos callbacks 7.18.
  - **7.19:** não tem tipo próprio; é respondida pelo tipo 80 da 7.17. A linha 7.19 da matriz desceu para 🟡 na mensagem, e o par entra na lista da T2a.0c (TM-058).
- **Matriz:** linhas 7.2, 7.7, 7.8, 7.17, 7.18 e 7.19. Resumo recalculado: mensagem ✅ 37, 🟡 18, ❌ 120, ➖ 26, ❓ 0; handler ✅ 41, 🟡 12, ❌ 122, ➖ 26, ❓ 0; motor ✅ 22, 🟡 50, ❌ 103, ➖ 26, ❓ 0. Não resta nenhum ❓ nas linhas de serviço.
- **Cláusulas usadas:** IEEE 1516.1-2010 6.8, 6.11, 7.2, 7.7, 7.8, 7.11 e 7.17 a 7.19.
- **Decisões pela regra 2:** nenhuma.
- **Evidência (veredito pelo código de saída e pela saída completa):**
  - **Suítes:** `scripts\test-all.bat` e `bash scripts/test-all.sh` saíram com código 0 (gofmtcheck e langcheck limpos, nenhuma linha FAIL, nenhum data race). `scripts\test-conformance-pending.bat` saiu com código 0: 40 testes falhando como esperado, 0 passando inesperadamente, 0 violações.
  - **Cobertura de `pkg/crc`:** 1847/3518 antes (fim da T0.4.4, mesma produção) e 1850/3518 nas três medições depois. Item 2: nenhum bloco perdido; 3 blocos passaram a ser cobertos (`domain_service.go`).
- **Tamanho:** 161 linhas de teste novas (109 de confirmação e 52 de quarentena); `native_exceptions_clause6_test.go` com 13 linhas a menos (resolução pelo fio no lugar da leitura do motor); 4 linhas de apoio em `val4_declaration_test.go`. Nenhuma linha de produção.

## TM-063 · 30/11/2026 · Regras de documentação: referências locais e matriz em inglês

- **Regras do desenvolvedor (seções 9 e 10 do `claude.md`; o arquivo e o commit dele são do desenvolvedor):**
  - **Referências nos documentos:** documentos versionados não citam o sistema de arquivos do desenvolvedor. Isso exclui caminhos locais, como os de `hla-rti-docs` ou os que começam pela letra do disco, e nomes de PDFs locais. As normas são citadas pela identificação (por exemplo, "IEEE Std 1516.1-2010, Federate Interface Specification; texto não incluído no repositório"), os outros trabalhos por título e autor, e os arquivos do repositório pelo caminho no repositório.
  - **Matriz em inglês:** a `CONFORMANCE-MATRIX.md` é o documento público de evidência, apontado pela landing page, e passa a ser em inglês. A tradução entra no escopo da T0.5 (T0.5.2), que já reescreve a matriz; até lá, as T0.4.6 a T0.4.8 continuam escrevendo nela em português. Plano, TM e `sprints/` continuam em português.
- **Correções feitas:**
  - **Plano, cabeçalho:** as duas normas passaram a ser citadas como IEEE Std 1516.1-2010, Federate Interface Specification, e IEEE Std 1516.2-2010, Object Model Template (OMT) Specification, com "texto não incluído no repositório".
  - **Plano, seção 2:** a cópia de referência do `cert/` fora dos repositórios deixou de ser citada; fica o repositório `valhalla-legacy`.
  - **Plano, A7:** os protobufs do FedProClient passaram a ser citados pelo repositório público da Pitch.
  - **Plano, seção 10:** IEEE 1516.1-2010 e 1516.2-2010 pela identificação; SISO-STD-001.1-2015 (RPR-FOM) e IEEE Std 1278.1-2012 (DIS, Application Protocols) pela identificação; o trabalho de Linköping pelo título e autor: Elahi Concha, *API and Protocol Advancements for Large-Scale High-Level Architecture Simulations*, trabalho de conclusão de bacharelado, Linköping University, 2025 (LIU-IDA/LITH-EX-G--25/001--SE).
  - **Plano, seção 11:** saiu o caminho local do JDK.
  - **Plano, seção 3:** a matriz saiu da lista de documentos em português, com a regra da tradução na T0.5; entrou o resumo da regra das referências.
  - **SPRINT-00, Q4 e T0.1.3:** saíram os caminhos locais do Portico e do JDK; o `RTI_HOME` e o `JAVA_HOME` ficam como variáveis de ambiente.
  - **SPRINT-00, T0.1.4 e T0.1.6:** os dois `windows.bat` do material de homologação do Portico, que já não estão no repositório, passaram a ser descritos em vez de citados pelo caminho.
  - **SPRINT-00, T0.5:** a base normativa cita a norma pela identificação, e entrou o item da tradução da matriz.
- **Conferência:** depois das correções, uma busca nos arquivos versionados (fora a TM e o `claude.md`) não acha caminhos locais nem nomes de PDF. A única ocorrência é a própria regra no plano, que cita os padrões proibidos como exemplo. O código e os scripts não têm caminhos locais.
- **Histórico:** as TMs antigas que citam caminhos locais ou nomes de PDF (TM-002, TM-008, TM-009, TM-011, TM-027, TM-028, TM-043, TM-046, TM-050, TM-053 e TM-057) ficam como registro histórico e não são reescritas.
- **Decisões pela regra 2:** nenhuma.
