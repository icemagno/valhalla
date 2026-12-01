# Sprint 0: CRC verde e mapeado

> Decomposição conforme a seção 6.1 e o modelo da seção 6.2 do `PLANO-HLA-EVOLVED.md`.
> **Estado:** revisão 3, decomposição aprovada (D1 a D7, Q1 a Q4). T0.0 em execução.
> **Pronto quando (plano, seção 7):** suíte verde com zero data races e zero avisos do `go vet`, achados do `audit3` classificados e matriz do CRC confirmada.

## Decisões do desenvolvedor (29/11/2026)

| # | Decisão | Onde entra |
| :--- | :--- | :--- |
| D1 | `TECHNICAL-MEMORY.md` novo. Primeira entrada: aponta o commit `55bc12d` como histórico e resume só os marcos antigos que ainda descrevem o CRC atual. | T0.0 |
| D2 | Tag `conformance_pending` aprovada, com três regras: (1) só para divergências já existentes no CRC, achadas por levantamento; testes da tarefa em andamento nunca entram em quarentena; (2) cada teste em quarentena cita a cláusula e a sprint/tarefa que o corrigirá, e a linha da matriz aponta para ele; (3) o portão de cada sprint executa a suíte `conformance_pending` e informa quantos falham; teste que passa inesperadamente é reportado. Regra registrada na seção 6 do plano. | T0.0 (texto), T0.1.2 (execução e verificação mecânica), T0.3, T0.4.x |
| D3 | `docs/audit3.md`, com aviso de documento histórico no topo; os achados pendentes passam a viver nas tarefas das sprints. | T0.3 |
| D4 | Plano rege o escopo da fase; `gemini.md` rege o comportamento de engenharia. O desenvolvedor atualiza o `gemini.md`. | nenhuma ação minha |
| D5 | Teste ao vivo com Portico fora da suíte padrão, com comando documentado e execução obrigatória nos portões das Sprints 4 e 13. | T0.0 (plano), T0.1.3 (comando) |
| D6 | Cabeçalho "HLA-4 RTI" dos scripts corrigido na revisão de documentação da Sprint 12. | T0.0 (plano) |
| D7 | Script de extração aprovado: com testes, saída determinística, documentação de uso no topo, fora de qualquer binário distribuído. | T0.5 (e a mesma disciplina em T0.1.2) |
| Q1 | Ferramentas em Go em `scripts/tools/`, com invólucros `.sh`/`.bat` finos. Um teste garante que nenhum pacote do produto importa `scripts/tools/`, e os binários das ferramentas nunca entram na distribuição. | T0.1.2 (teste de guarda), T0.5 |
| Q2 | Alteração da seção 7 do plano com os achados pendentes do `audit3`: aprovada no critério da T0.0. Apresento o texto exato, espero a aprovação e só então aplico. | T0.3 |
| Q3 | Teste em quarentena que passa inesperadamente: o portão não falha, mas a sprint não pode ser aprovada enquanto ele não for explicado e resolvido pela regra de parada. | T0.0 (texto da 6.6), portão |
| Q4 | Portico de referência instalado fora do repositório, no ambiente do desenvolvedor; versão **3.0.0 (build 0)**, conforme o próprio código em execução (TM-009; o manifesto do `portico.jar` diz 2.2.0, e o nome da pasta de instalação não corresponde à versão). Usar na T0.1.3 e registrar no `TECHNICAL-MEMORY.md`. As duas exceções à quarentena (regressões da T0.2 e achados de segurança do `audit3`) aprovadas e registradas na 6.6. | T0.0, T0.1.3 |

## Levantamento prévio (só leitura)

| Fato | Evidência | Impacto |
| :--- | :--- | :--- |
| `scripts/test-all.sh` e `.bat` têm 5 passos; os passos 2 e 5 usam `./pkg/cabi`, que não existe | leitura; `find pkg` | os scripts falham hoje no passo 2 (T0.1.1) |
| Go 1.25.4 windows/amd64; módulo `github.com/icemagno/valhalla` | `go version`, `go.mod` | — |
| 54 arquivos `_test.go` em `cmd/`, `pkg/` e `test/` | `find` | base de regressão de T0.2 |
| `TestIntegration_LivePortico_HandshakeAndProbe` só roda com `PORTICO_LIVE_TEST=true` e `VALHALLA_LIVE_PORTICO_ADDR` (ou `PORTICO_ENDPOINT`) | `test/integration/live_portico_test.go:15-23` | T0.1.3 |
| `TECHNICAL-MEMORY.md` não existe; o de `55bc12d` tem 842 linhas e 56 marcos, em inglês | `git show 55bc12d:TECHNICAL-MEMORY.md` | T0.0 |
| `audit3.md` existe só em `55bc12d` (309 linhas, seções 1 a 9) | `git show` | T0.3 |
| Erro do VAL4 é `ErrorResponsePayload{ErrorCode uint16, Message string}` | `pkg/common/payloads_object_time.go:360` | risco R-T0.4-a |
| Headers C++ oficiais: `RTIambassador.h` (152 linhas com `virtual`), `FederateAmbassador.h` (61) | `grep -c virtual` | T0.5 |
| Matriz cita "Decisão A1", inexistente no plano; bloco de fábricas todo na cláusula 10.44 | `CONFORMANCE-MATRIX.md:250-268, 303` | T0.5 |

## Ordem e dependências

```
T0.0 ──► T0.1.1 ──► T0.1.2 ──► T0.2 ──► T0.2.N (uma por regressão, se houver)
           │                     ├──► T0.3
           │                     └──► T0.4.1 ──► T0.4.2 ──► T0.4.3 ──► T0.4.4 ──► T0.4.5
           │                                       │                     └──► T0.4.6
           │                                       ├──► T0.4.7
           │                                       └──► T0.4.8
           ├──► T0.1.3
           ├──► T0.1.4 (depois da T0.1.2) ──► T0.1.5 ──► T0.1.6
           └──► T0.5.1 ──► T0.5.2
Portão da sprint (6.4, já com a suíte conformance_pending)
```

---

### T0.0 Registro documental das decisões D1, D2, D5 e D6

- **Objetivo:** o plano e a memória técnica passam a conter as regras decididas, antes que qualquer tarefa dependa delas.
- **Base normativa:** nenhuma da IEEE; seções 6 e 7 do plano.
- **Camadas e arquivos:** `PLANO-HLA-EVOLVED.md` (nova seção 6.6; uma linha a mais nas Sprints 4, 12 e 13; item novo no portão 6.4) e `TECHNICAL-MEMORY.md` (criado). Nada além.
- **Depende de:** aprovação desta decomposição.
- **Texto proposto para o plano** (aplicado sem mudança se aprovado):
  - **6.6 Quarentena de divergências pré-existentes (`conformance_pending`)**
    1. A build tag `conformance_pending` é usada apenas para testes escritos conforme a norma que falham por divergência **já existente** no CRC, encontrada em tarefa de levantamento (como a T0.4). Testes da tarefa em andamento nunca entram em quarentena.
    2. Cada teste em quarentena tem, no comentário que o precede, a cláusula da IEEE 1516.1-2010 ou 1516.2-2010 que verifica e a sprint/tarefa que o corrigirá; a linha correspondente da `CONFORMANCE-MATRIX.md` cita o nome do teste.
    3. O teste em quarentena não é alterado para passar. A tarefa que corrige a divergência remove a tag do arquivo e atualiza a matriz.
    4. O portão de cada sprint (6.4) executa a suíte `conformance_pending` e informa quantos testes falham; um teste que passa inesperadamente é reportado ao desenvolvedor. O portão não falha por isso, mas a sprint não pode ser aprovada enquanto esse teste não for explicado e resolvido pela regra de parada (6.5).
    5. Não entram em quarentena: (a) regressões da suíte existente, que são corrigidas por tarefa própria com teste de reprodução; (b) achados de segurança (DoS, panic, data race, corrupção de stream, falsificação), que são defeitos e não divergências da norma: o assistente para e propõe a correção imediata.
  - **6.4**, item novo entre 1 e 2: "Execução da suíte `conformance_pending` (seção 6.6), com o número de testes falhando e os que passaram inesperadamente; a sprint não é aprovada com um teste passando inesperadamente sem resolução (6.6.4)."
  - **Sprint 4 e Sprint 13**, linha nova: "Portão: teste ao vivo com Portico (`scripts/test-live-portico.bat`), com a saída apresentada."
  - **Sprint 12**, linha nova: "Corrigir o cabeçalho 'HLA-4 RTI' de `scripts/test-all.*` junto com a revisão de documentação."
- **Conteúdo do `TECHNICAL-MEMORY.md`:** cabeçalho com o formato das entradas (data, tarefa, o que foi feito, decisões, cláusulas usadas, decisões pela regra 2 do plano, interpretações). Entrada 1: o commit `55bc12d` como histórico completo, e um resumo só dos marcos antigos que ainda descrevem o CRC atual. Candidatos, a confirmar contra o código atual antes de citar (cada um com arquivo do CRC que ainda o implementa): 7 (despacho de fluxos separados), 14 a 17 e 20 (JOS e WelcomePack), 22 (VAL4 com SSZ), 23 e 24 (OMT com Euler Tour, bitsets, estado com Merkle), 27 (gerenciador de tempo), 31 a 34 (parser de FOM modular, qualificação hierárquica, faixa de handles do MOM `MAX_MOM_HANDLE = 500`), 37 (alinhamento de `MessageType` com o Portico), 39 e 40 (logger), 46 (Morton e ownership), 51 (serviço de FOM e introspecção VAL4). Marcos sobre LRC, SDKs, C-ABI, Web SDK, PQC e afirmações contestadas pelo `audit3` 3.10 ficam de fora. Entrada 2: ambiente de referência do Portico (caminho, versão, divergência entre o nome da pasta e a versão, Q4). Entrada 3: esta tarefa.
- **Testes a escrever primeiro:** não aplicável (documentação). Verificação: cada marco citado na entrada 1 tem o `arquivo:linha` atual que o comprova; marco sem correspondência no código atual não entra.
- **Critérios de aceite:** texto do plano idêntico ao aprovado aqui; nenhuma outra linha do plano alterada; toda afirmação da entrada 1 rastreável a código atual.
- **Evidência exigida:** `git diff PLANO-HLA-EVOLVED.md`; `TECHNICAL-MEMORY.md` completo; `go build ./...` (prova de que nada de código mudou).
- **Fora de escopo:** `gemini.md` (D4, do desenvolvedor); `README.md`; `CONFORMANCE-MATRIX.md`.
- **Riscos e dúvidas normativas:** nenhum normativo.

### T0.1.1 Scripts de verificação sem `./pkg/cabi`

- **Objetivo:** `scripts/test-all.sh` e `scripts/test-all.bat` executam exatamente `go vet ./...`, `go build ./...` e `go test -race -count=1 -cover ./...`, abortando no primeiro erro com o código de saída do passo.
- **Base normativa:** seção 6.3 item 3 do plano.
- **Camadas e arquivos:** `scripts/test-all.sh`, `scripts/test-all.bat`.
- **Depende de:** T0.0.
- **Testes a escrever primeiro:** não há teste Go aplicável. Red: rodar os dois scripts antes da mudança e mostrar a falha no passo 2. Código de saída mostrado (`echo %errorlevel%` / `echo $?`) na execução Red e na execução depois da mudança. Não crio código falso para forçar erro.
- **Critérios de aceite:** 3 passos numerados `[1/3]`…`[3/3]`; nenhuma referência a `cabi`; saída 0 com suíte verde e ≠ 0 em falha; `popd` também no caminho de falha.
- **Evidência exigida:** `git diff scripts/`; saída completa dos dois scripts com código de saída. Se a suíte não estiver verde, a saída é mostrada como está e as falhas vão para T0.2.
- **Fora de escopo:** corrigir código ou testes; o cabeçalho "HLA-4 RTI" (D6, Sprint 12); `build-crc.*`.
- **Riscos e dúvidas normativas:** nenhum.

### T0.1.2 Executor e verificador da suíte `conformance_pending`

- **Objetivo:** um único comando executa a suíte em quarentena, verifica mecanicamente as regras 6.6.2 e reporta, de forma determinística, quantos testes falham e quais passam inesperadamente.
- **Base normativa:** seção 6.6 do plano (T0.0).
- **Camadas e arquivos:** ferramenta Go em `scripts/tools/pendingsuite/` (`main.go`, `pendingsuite_test.go`, `testdata/`), e invólucros `scripts/test-conformance-pending.sh` e `.bat` com a documentação de uso no topo. A ferramenta não é importada por `cmd/valhalla-crc`; um teste confirma isso por `go list -deps ./cmd/valhalla-crc` (ver Q1 sobre a escolha de Go).
- **Depende de:** T0.1.1.
- **Funcionamento:**
  1. Localiza, com `go/parser` e `go/build/constraint`, todos os arquivos `_test.go` cuja restrição de build exige `conformance_pending`, e as funções `Test*` neles.
  2. Para cada teste, verifica no comentário que o precede: uma cláusula (`IEEE 1516.1-2010 x.y` ou `IEEE 1516.2-2010 x.y`) e um destino (`Sprint N` ou `TN.M`). Verifica que o nome do teste aparece em `CONFORMANCE-MATRIX.md`. Qualquer violação → saída ≠ 0, com a lista.
  3. `go vet -tags conformance_pending ./...` (o código em quarentena também precisa compilar e passar no `vet`).
  4. `go test -race -count=1 -json -tags conformance_pending -run '^(T1|T2|…)$'` só nos pacotes que têm testes em quarentena; conta `fail`, `pass` e `skip` por teste.
  5. Relatório ordenado por pacote e nome: total, falhando, **passando inesperadamente**, pulados. Sem tempos nem caminhos absolutos na saída, para ser determinística.
  - Código de saída: 0 quando as regras 6.6.2 valem e a suíte compila (falhas dos testes em quarentena são esperadas); ≠ 0 em violação de regra, erro de compilação, `vet` ou teste pulado (um teste em quarentena pulado esconderia o resultado). Teste passando inesperadamente: reportado em destaque, saída 0 (ver Q3).
- **Testes escritos** (nomes reais; fixtures em `scripts/tools/pendingsuite/testdata/` como módulos próprios, fora de `./...`). Entre parênteses, o nome previsto na decomposição aprovada quando mudou:
  - `scripts/tools/pendingsuite/pendingsuite_test.go`:
    - `TestDiscover_FindsOnlyTaggedFiles` (com `//go:build conformance_pending`, `!conformance_pending`, combinada com `!tag` e com `go1.21`, alias de `testing`, pacote externo `_test`, sem tag; funções que não são teste ignoradas).
    - `TestDiscover_SkipsDirectoriesIgnoredByGoTool` (`testdata`, `vendor`, `.x`, `_x`, módulo aninhado, arquivo `_x_test.go`).
    - `TestDiscover_ExtractsLocationClausesAndTarget`.
    - `TestDiscover_ConstraintViolations` (antes `TestDiscover_IgnoresLegacyPlusBuildMismatch`; cobre também tag restrita a plataforma, `// +build` sem `//go:build` e tag que não isola o arquivo).
    - `TestDiscover_MalformedPendingFile_Error`, `TestDiscover_MissingGoMod_Error`.
    - `TestRules_Violations` (antes `TestRules_MissingClause_Fails`, `TestRules_MissingTarget_Fails`, `TestRules_NotInMatrix_Fails`, `TestRules_ClauseInWrongStandard_Fails`; cobre também nome que só aparece como prefixo na matriz).
    - `TestRunPattern_QuotesNames` (adversarial de caracteres de regex).
    - `TestRun_ClassifiesOutcomes` (antes `TestRun_CountsFailPassSkip`; cobre também subteste, pânico que deixa o teste seguinte sem resultado e teste fora da quarentena no mesmo pacote que não pode rodar).
    - `TestRun_CompileError` (antes `TestRun_CompileError_NonZeroExit`).
    - `TestExecute_ExitCodes` (subtestes `clean`, `unexpectedpass`, `empty`, `run`, `compileerr`, `violations`; `empty` substitui `TestRun_NoPendingTests_ReportsZero`).
    - `TestExecute_VetFailureIsReported`, `TestExecute_MissingMatrix_Error`, `TestExecute_MalformedFile_Error`.
    - `TestExecute_DiagnosticWriteError_Reported`, `TestRun_StdoutWriteError_ExitCode2` (acrescentados na autoauditoria: erros de escrita não podem ser engolidos).
    - `TestReport_Deterministic10` (antes `TestReport_Deterministic100`): 10 montagens do relatório com as entradas embaralhadas, saída idêntica.
    - `TestExecute_RepeatedRunsIdentical`: 2 execuções completas, saída idêntica.
    - `TestReport_NoAbsolutePathsOrTimings`.
  - `scripts/tools/distguard/distguard_test.go` (guarda de distribuição, Q1, vale para todas as ferramentas):
    - `TestCRCBinaryDoesNotContainTools` (antes `TestNotInDistributedBinary`).
    - `TestProductPackagesDoNotImportTools` (`go list -deps -test ./cmd/... ./pkg/...`).
    - `TestBuildScriptsDoNotBuildTools`.
    - `TestToolsAreNotBuiltIntoRepo` (invólucros com `go run`; `git check-ignore` confirma binários ignorados e fontes/fixtures não).
- **Critérios de aceite:** todos os testes acima verdes; executado sobre o repositório real, reporta 0 testes em quarentena (ainda não há nenhum) com saída 0.
- **Evidência exigida:** Red dos testes; Green; `go vet`, `go build`, `go test -race -count=1 ./...`, `scripts\test-all.bat`; saída do `scripts\test-conformance-pending.bat` no repositório. (A regra das 100 execuções da seção 6.3 vale só para serialização e protocolo.)
- **Linhas de produção:** 824 sem comentários e linhas em branco (963 no total), acima do limite de cerca de 500; aceito pelo desenvolvedor, registrado no TM-007.
- **Fora de escopo:** colocar algum teste em quarentena.
- **Riscos e dúvidas normativas:** nenhum normativo.

### T0.1.3 Comando documentado para o teste ao vivo com Portico

- **Objetivo:** `scripts/test-live-portico.sh` e `.bat` rodam o teste ao vivo contra um executivo Portico e falham se o teste for pulado, para que nunca se passe por verde sem ter rodado.
- **Base normativa:** nenhuma da IEEE; D5.
- **Camadas e arquivos:** os dois scripts, com uso documentado no topo (pré-requisito: executivo Portico em `RTI_HOME`, conforme `TECHNICAL-MEMORY.md`; variável `VALHALLA_LIVE_PORTICO_ADDR=host:port`; como subir o executivo, confirmado no material de homologação do Portico, fora do repositório, durante a tarefa). Nenhum arquivo de teste alterado.
- **Depende de:** T0.1.1.
- **Funcionamento:** sem `VALHALLA_LIVE_PORTICO_ADDR` → erro com instrução de uso, saída ≠ 0. Com a variável: define `PORTICO_LIVE_TEST=true`, roda `go test -race -count=1 -v -run '^TestIntegration_LivePortico_' ./test/integration/`; saída ≠ 0 se o teste falhar ou se aparecer `--- SKIP`.
- **Testes a escrever primeiro:** não há teste Go aplicável ao script. Verificação: (1) sem variável → mensagem e saída ≠ 0; (2) com endereço sem Portico → falha de conexão, saída ≠ 0; (3) com o executivo Portico de `RTI_HOME` em execução → verde (Q4).
- **Critérios de aceite:** os três cenários com a saída mostrada; nenhum cenário termina em 0 sem o teste ter rodado.
- **Evidência exigida:** saída dos cenários; suíte completa.
- **Fora de escopo:** alterar `live_portico_test.go`; automatizar a subida do Portico.
- **Riscos e dúvidas normativas:** nenhum.
- **Estimativa de linhas de produção:** cerca de 60 (dois scripts; nenhum código Go).

### T0.1.4 Todos os `.bat` do repositório só em ASCII

- **Objetivo:** um teste falha se qualquer arquivo `.bat` ou `.cmd` versionado tiver byte fora do ASCII, para impedir a repetição do laço do `cmd.exe` visto na T0.1.2 (TM-006).
- **Base normativa:** nenhuma da IEEE; lição da T0.1.2.
- **Camadas e arquivos:** `scripts/tools/scriptguard/scriptguard_test.go` (pacote só de teste, como o `distguard`). Nada além.
- **Depende de:** T0.1.2.
- **Levantamento:** hoje há 6 `.bat` (`scripts/build-crc.bat`, `make-icons.bat`, `test-all.bat`, `test-conformance-pending.bat` e os dois `windows.bat` do material de homologação do Portico, hoje fora do repositório), todos ASCII.
- **Testes a escrever primeiro:**
  - `TestBatchFilesAreASCII`: lista os `.bat`/`.cmd` com `git ls-files` (mais os ainda não versionados de `scripts/`, via `git ls-files --others --exclude-standard`) e falha citando arquivo, linha e coluna do primeiro byte ≥ 0x80.
  - `TestBatchFilesAreASCII_DetectsNonASCII`: a função de verificação aplicada a conteúdos em memória (comentário acentuado, BOM UTF-8, byte 0xFF isolado) reporta a posição exata; conteúdo ASCII com CRLF e LF passa.
  - `TestBatchFilesAreASCII_FindsFiles`: a listagem não pode vir vazia (um teste que não verifica nada passaria em silêncio).
  - `TestIsBatchFile` (acrescentado na execução): reconhece `.bat`/`.cmd` sem diferenciar maiúsculas e rejeita `.sh`, `bat` e `a.bat.txt`.
  - Red: os testes do detector rodam antes da função existir (não compila) e com um arquivo temporário não versionado com acento em `scripts/` (removido em seguida).
- **Critérios de aceite:** os três testes verdes no repositório; Red mostrado.
- **Evidência exigida:** Red; Green; `go vet`, `go build`, `go test -race -count=1 ./...`, `scripts\test-all.bat`.
- **Fora de escopo:** alterar qualquer `.bat` existente; regras para `.sh`.
- **Riscos e dúvidas normativas:** nenhum.
- **Estimativa de linhas de produção:** 0 (cerca de 90 linhas de teste).

### T0.1.5 Scripts na raiz para iniciar o executivo Portico

- **Objetivo:** `start-portico.bat` e `start-portico.sh`, na raiz do projeto, iniciam o executivo do Portico 3.0.0 de referência e mostram o valor a usar em `VALHALLA_LIVE_PORTICO_ADDR`.
- **Base normativa:** nenhuma da IEEE; pedido do desenvolvedor de 29/11/2026; ambiente verificado na T0.1.3 (TM-008, TM-009).
- **Camadas e arquivos:** `start-portico.bat`, `start-portico.sh`. Nada além.
- **Depende de:** T0.1.3, T0.1.4 (regra do `.bat` só em ASCII, verificada pelo `TestBatchFilesAreASCII`).
- **Funcionamento:**
  - `RTI_HOME` e `JAVA_HOME` (plano seção 11) configuráveis por variável de ambiente, com valores padrão do ambiente do desenvolvedor; mensagem clara e saída diferente de 0 se `RTI_HOME\lib\portico.jar`, `RTI_HOME\RTI.rid` ou o `java` de `JAVA_HOME` não existirem.
  - Lê a porta do `tcp-server` no `RTI.rid` de `RTI_HOME`; falha com mensagem se não achar.
  - Recusa iniciar se a porta já estiver em escuta (outro executivo ou o `valhalla-crc`, que usa a mesma porta 52295).
  - Executa, a partir de `RTI_HOME`, `"%JAVA_HOME%\bin\java" -jar lib\portico.jar rti` (contorna o `bin\rtiexec.bat`, que aponta para uma JRE de Linux).
  - Quando a porta entra em escuta, mostra o endereço real e a linha `VALHALLA_LIVE_PORTICO_ADDR=<endereço>:<porta>`; se não entrar em 60 s, avisa.
- **Verificação (scripts, sem teste Go):** (1) `RTI_HOME` inexistente → mensagem, saída ≠ 0; (2) `JAVA_HOME` inexistente → mensagem, saída ≠ 0; (3) executivo iniciado pelos dois scripts mostra `192.168.1.160:52295`; (4) com ele em execução, `scripts/test-live-portico` passa; (5) segunda instância com a porta ocupada → mensagem, saída ≠ 0; (6) `TestBatchFilesAreASCII` cobre o `.bat` novo.
- **Critérios de aceite:** os seis cenários com a saída mostrada; processos encerrados ao final.
- **Evidência exigida:** saída dos cenários; `scripts	est-all.bat`.
- **Fora de escopo:** subir o federado de exemplo; alterar a instalação do Portico.
- **Riscos e dúvidas normativas:** nenhum.
- **Estimativa de linhas de produção:** cerca de 180 (dois scripts; nenhum código Go).

### T0.1.6 `.bat` e `.cmd` com final de linha CRLF

- **Objetivo:** os arquivos `.bat`/`.cmd` ficam com CRLF na árvore de trabalho, e um teste falha se algum não estiver.
- **Base normativa:** nenhuma da IEEE; lição da T0.1.5 (TM-011): com LF, o `cmd.exe` pode não encontrar rótulos.
- **Camadas e arquivos:** `.gitattributes` (`*.bat text eol=crlf`, `*.cmd text eol=crlf`); os `.bat` existentes, renormalizados; `scripts/tools/scriptguard/scriptguard_test.go` e `helpers_test.go`.
- **Depende de:** T0.1.4.
- **Testes a escrever primeiro:**
  - `TestBatchFilesUseCRLF`: todo `.bat`/`.cmd` listado tem CRLF em todas as quebras de linha da árvore de trabalho (nenhum LF sem CR antes); falha citando arquivo e linha.
  - `TestBatchFilesHaveCRLFAttribute`: `git check-attr eol` devolve `crlf` para cada `.bat`/`.cmd` listado.
  - `TestFirstBareLF`: o detector acha a linha do primeiro LF sem CR (LF puro, misto, CRLF puro, vazio, sem quebra final).
  - Red: os dois primeiros falham antes da mudança do `.gitattributes` (os `.bat` hoje são LF).
- **Critérios de aceite:** testes verdes; todos os `.bat` executados de novo e funcionando: `test-all.bat`, `test-conformance-pending.bat`, `test-live-portico.bat` (cenários 1, 2 e 3), `start-portico.bat`, `build-crc.bat`, `make-icons.bat` e os dois `windows.bat` do material de homologação do Portico (hoje fora do repositório).
- **Evidência exigida:** Red; Green; `git diff` do `.gitattributes`; saída de cada `.bat`; `scripts\test-all.bat`.
- **Fora de escopo:** mudar o conteúdo dos `.bat` além do final de linha.
- **Riscos e dúvidas normativas:** `make-icons.bat` regrava `cmd/valhalla-crc/rsrc_windows_*.syso`, que são versionados; se mudarem, restauro a versão versionada e reporto. `build-crc.bat` cria `dist/bin` (ignorado pelo git), removido ao final.
- **Estimativa de linhas de produção:** cerca de 2 (`.gitattributes`); cerca de 60 linhas de teste.

### T0.2 Linha de base da suíte do CRC e triagem

- **Objetivo:** estado real da suíte com evidência: pacotes que passam e falham, data races, avisos do `vet` e cobertura por pacote.
- **Base normativa:** seções 3 e 6.3 do plano.
- **Camadas e arquivos:** nenhum código alterado. Cria `sprints/SPRINT-00-baseline.md`.
- **Depende de:** T0.1.2.
- **Procedimento:** `go vet ./...`; `go build ./...`; `go test -race -count=1 -cover ./...` três vezes seguidas; `go test -race -count=20` em `pkg/crc`, `pkg/crc/portico/transport` e `test/integration` (instabilidade, `audit3` 8.3).
- **Critérios de aceite:** cada falha, race ou aviso listado com pacote, teste, mensagem e classe: (a) regressão no código; (b) teste instável; (c) testa algo removido pelo plano; (d) teste que parece normativamente errado (regra de parada 6.5).
- **Evidência exigida:** saídas completas no arquivo de linha de base; resumo no relatório.
- **Fora de escopo:** qualquer correção. (a) e (b) viram tarefas T0.2.N propostas; (c) e (d) param para sua decisão. Regressão **não** vai para quarentena: a quarentena é só para divergência da norma (6.6.1), e a suíte padrão precisa ficar verde por correção.
- **Riscos e dúvidas normativas:** nenhum.
- **Estimativa de linhas de produção:** 0 (só medição e documento).

### T0.2.N Correção de regressão N (criadas após T0.2)

- **Objetivo:** corrigir uma regressão identificada em T0.2.
- **Base normativa:** a cláusula envolvida, quando houver.
- **Camadas e arquivos:** o arquivo de produção causador e um teste novo de reprodução.
- **Depende de:** T0.2 e aprovação específica.
- **Testes a escrever primeiro:** teste que reproduz a falha isoladamente, mostrado vermelho, com a cláusula citada.
- **Critérios de aceite:** teste novo verde; nenhum teste existente alterado; suíte completa verde.
- **Evidência exigida:** Red; Green; `go vet`, `go build`, `go test -race -count=1 ./...`, `scripts\test-all.bat`.
- **Fora de escopo:** qualquer outra melhoria.
- **Riscos e dúvidas normativas:** levantados por falha.
- **Estimativa de linhas de produção:** informada na proposta de cada T0.2.N; acima de cerca de 500, a correção é dividida antes de começar.

### T0.3 Triagem do `audit3` para o CRC

- **Objetivo:** cada achado do `audit3` que toca o CRC classificado como corrigido (com o teste que prova), pendente (com a sprint e a tarefa de destino) ou não aplicável (código removido).
- **Base normativa:** cláusulas por achado (3.4 e 3.5 → 1516.1-2010 cláusulas 5 e 6; 3.6 → cláusula 7; 3.7 → cláusulas 9 e 10.30).
- **Camadas e arquivos:**
  - `docs/audit3.md`: conteúdo de `git show 55bc12d:audit3.md` sem modificação, precedido de um aviso: documento histórico; o estado de cada achado está em `sprints/SPRINT-00-audit3-triage.md` e nas tarefas das sprints.
  - `sprints/SPRINT-00-audit3-triage.md`: a tabela de triagem (evidência desta tarefa).
  - `PLANO-HLA-EVOLVED.md`, seção 7: uma linha "`audit3` X.Y: <título>" na sprint de destino de cada achado pendente, para que ele esteja na decomposição quando a sprint chegar. Os achados já citados no plano (3.4, 3.5, 3.6, 3.7) não são duplicados. **Procedimento (Q2):** ao fim da triagem, apresento o texto exato da alteração, paro, e só aplico depois da sua aprovação; a T0.3 só é entregue com a alteração aplicada.
  - Testes novos de reprodução, onde não houver (abaixo).
- **Depende de:** T0.2.
- **Testes a escrever primeiro:** para 2.1, 2.3, 2.4, 2.9, 3.2, 3.3, 3.9, 4.1, 6.1 e 6.2, localizar o teste existente que reproduz o achado. Sem teste, escrever o de reprodução (adversarial: `TC_BLOCKDATALONG` com tamanho inflado, recursão de `readClassDesc` sem limite, raiz Merkle forjada pelo cliente, escrita concorrente no `TCPClient`, erro de dispatch engolido). Se o teste novo passa, o achado está corrigido com prova. Se falha:
  - achado de divergência normativa (ex.: 3.2, 3.3, 3.9) → quarentena (6.6), com cláusula e destino;
  - achado de segurança (DoS, panic, race, corrupção de stream) **não vai para quarentena**: paro e proponho uma tarefa T0.2.N imediata, porque não é divergência da norma, é defeito.
- **Critérios de aceite:** tabela com todas as subseções 2.x a 8.x: toca o CRC (sim/não), classificação, `arquivo:linha`, teste que prova, sprint/tarefa de destino. Achados de LRC/SDK/C-ABI removidos (2.2, 2.5, 2.6, 2.7, 2.8, 3.1, 3.8) marcados "não aplicável: código removido", com a lição apontada para a T2a.1.
- **Evidência exigida:** `go test -race -count=1 -v -run '<testes citados>'` dos pacotes envolvidos; suíte completa verde; `scripts\test-conformance-pending.bat`; `git diff PLANO-HLA-EVOLVED.md`.
- **Fora de escopo:** corrigir achados pendentes; refatorações das seções 5 e 7 do `audit3`.
- **Riscos e dúvidas normativas:** fronteira entre "divergência normativa" e "defeito" em algum achado: decido com você caso a caso.
- **Estimativa de linhas de produção:** 0 (testes de reprodução e documentos; correções viram T0.2.N).

### T0.3.1 Reforço de `TestJOSDecoder_Adversarial_BlockDataLongBounds`

- **Objetivo:** o teste passa a exigir o erro de limite específico do `TC_BLOCKDATALONG`, provando que a rejeição acontece antes da alocação (nota N1 da triagem do `audit3`; decisão Q-T0.3-b).
- **Base normativa:** nenhuma da IEEE (decodificador do dialeto Portico); regra de rejeição antes de alocar do `gemini.md` e do plano.
- **Camadas e arquivos:** `pkg/crc/portico/wire/jos_security_adversarial_test.go`. Nenhum código de produção.
- **Depende de:** T0.3.
- **Teste:** cada caso (`-1`, `MinInt32`, `MaxInt32`, `maxJOSAllocation + 1`) exige erro que contenha `TC_BLOCKDATALONG length` e `out of bounds` (mensagem de `pkg/crc/portico/wire/jos_decoder.go:229-230`). Caso de controle: comprimento válido (`0` e um valor pequeno com os bytes presentes) continua aceito.
- **Prova de que o reforço discrimina:** aplicar temporariamente, numa cópia da árvore fora do repositório, o comportamento antigo (sem a checagem de limite antes do `make`, como no código do commit `55bc12d`, `jos_decoder.go:224-233`) e mostrar que a versão reforçada falha nele, enquanto a versão original do teste passa nos casos `MaxInt32` e `maxJOSAllocation + 1` (aloca e falha por fim de dados). Em seguida, mostrar a versão reforçada passando no código atual. Nenhuma alteração do código de produção do repositório.
- **Critérios de aceite:** teste reforçado verde no código atual; vermelho no comportamento antigo; nenhum outro teste alterado.
- **Evidência exigida:** saída das duas execuções; `git diff`; `scripts\test-all.bat`.
- **Fora de escopo:** outros testes fracos da seção 8 do `audit3`.
- **Riscos e dúvidas normativas:** nenhum.
- **Estimativa de linhas de produção:** 0 (cerca de 30 linhas de teste).

### T0.4.0 Exceções da norma com código numérico no VAL4 (antes da T0.4.1)

> Criada em 29/11/2026, quando a T0.4.1 parou pela regra 6.5: o VAL4 identificava a exceção só pelo texto (`AsCanonicalError`) e usava códigos de estilo HTTP (TM-019). Decisões do desenvolvedor: código numérico próprio por exceção, em tabela fechada em `pkg/common` gerada a partir das 110 exceções oficiais; correspondência um para um testada; texto só como diagnóstico; fim dos códigos HTTP no VAL4; caminho Portico/JOS inalterado.

- **I-1 (numeração):** faixa da 1516-2010 de 1 a 999 (1 a 110 em ordem alfabética do nome da classe; 0 reservado para "sem exceção"); faixa a partir de 1001 reservada para a futura tabela da 1516-2025. Faixas documentadas no arquivo gerado e no `TECHNICAL-MEMORY.md`; teste garante que todo código de 2010 está na sua faixa.
- **I-2 (erros de protocolo):** tipo desconhecido, payload malformado e bit de PQC viram `RTIinternalError`, com o detalhe só no texto de diagnóstico.
- **I-3 (ferramenta):** gerador próprio; unificação com a ferramenta da T0.5 avaliada na T0.5.
- **Regras comuns:** em cada envio convertido, a exceção é escolhida entre as declaradas pelo serviço no `throws` do `RTIambassador.java` oficial, com a cláusula citada no teste; sem exceção declarada adequada, `RTIinternalError`, registrado. Os testes `pkg/crc/error_handling_test.go:117` e `pkg/crc/server_test.go:460` trocam o código HTTP esperado pela exceção correspondente, sem enfraquecer a asserção, com registro no `TECHNICAL-MEMORY.md`. Item 10 da 6.3 (cobertura de `pkg/crc`) em cada subtarefa que altera `pkg/crc`.

| Subtarefa | Entrega | Estimativa (produção) |
| :--- | :--- | :--- |
| T0.4.0.1 Gerador e tabela | `scripts/tools/exccodes` lê as 110 exceções oficiais e gera `pkg/common/hla_exceptions_gen.go` (`ExceptionCode`, constantes, `Name()`, `ExceptionCodeByName()`), com `go:generate` e modo `-check`; teste de correspondência um para um e de faixa | ~190 à mão + ~250 geradas |
| T0.4.0.2 Tipo do código no codificador | `ErrorResponsePayload.ErrorCode` como `ExceptionCode` (mesmo layout de 2 bytes); vetor de bytes fixo do codificador; teste que fixa no protocolo códigos de exceção (primeiro, último e intermediários); `sendNativeException` no CRC; `sendNativeError` mantida só como transição, marcada no código para remoção na T0.4.0.8 | ~40 |
| T0.4.0.3 Cláusula 4 e protocolo | `native_handler.go` (3 envios) e `native_dispatchers.go` (15) | ~90 |
| T0.4.0.3.1 Erros de FDD pela norma | `IngestFOMIntoFederation` devolve erros sentinela de FDD (`CouldNotOpenFDD`, 4.5.5 c e 4.9.5 f; `ErrorReadingFDD`, 4.5.5 b e 4.9.5 d, inclusive XML bem formado que não é módulo OMT; `InconsistentFDD`, 4.9.5 e e 4.1.4.1, também na criação); `exceptionFor` deixa as heurísticas de `fs`/`xml`; teste de ponta a ponta com XML bem formado que não é módulo OMT; join com módulo conflitante fica para a Sprint 3 (TM-023) | ~60 |
| T0.4.0.4 Cláusula 5 | `native_dispatch_declaration.go` (24) | ~110 |
| T0.4.0.5 Cláusula 6 | `native_dispatch_object.go` (27) | ~120 |
| T0.4.0.6 Cláusula 8 | `native_dispatch_time.go` (24) | ~110 |
| T0.4.0.7 Cláusulas 7, 9 e 10 | `native_dispatch_ddm_omt.go` (43); dividida se a medição antes de começar passar de 500 | ~190 |
| T0.4.0.8 Fim dos códigos HTTP e dos tipos 1 e 2; codificador estrito | remove a `sendNativeError` de transição e `NativeMsgConnect`/`NativeMsgDisconnect`; tipos 1 e 2 tratados como desconhecidos; `MarshalBinary` e `UnmarshalBinary` do `ErrorResponsePayload` rejeitam 0 e códigos fora da tabela (testes com 0, 111 e 0xFFFF); `pkg/common/payloads_test.go:337` troca 404 por `ExcObjectInstanceNotKnown`, com registro no `TECHNICAL-MEMORY.md`; teste que garante que não resta conversão de número solto para `ExceptionCode` (como `ExceptionCode(404)`) fora do arquivo gerado | ~50 |
| T0.4.0.9 Formatação gofmt (logo depois da T0.4.0.8) | `gofmt -w` em todos os arquivos Go fora do padrão, num commit só de formatação, sem nenhuma mudança de lógica (o diff contém apenas espaços e alinhamento; evidência: `gofmt -l` vazio e `git diff -w --ignore-blank-lines` vazio); antes de corrigir, investigar e registrar no `TECHNICAL-MEMORY.md` por que cópias de trabalho de `.go` estão em CRLF (por exemplo, `core.autocrlf` da máquina versus o `.gitattributes`), para que os `.go` fiquem sempre com LF no repositório e na cópia de trabalho e o `gofmt -l` não dê falso positivo; passo novo em `scripts/test-all.sh` e `scripts/test-all.bat` que falha se `gofmt -l` apontar algum arquivo, com teste em `scripts/tools/scriptguard` de que os dois scripts têm o passo | ~20 (scripts e teste; a formatação não conta) |
| T0.4.0.10 Tradução do código para o inglês (regra do inglês; logo depois da T0.4.0.9) | só tradução, sem mudança de lógica; mensagens verificadas por testes mudam junto com os testes, mantendo a asserção; os documentos de gestão (`PLANO-HLA-EVOLVED.md`, `CONFORMANCE-MATRIX.md`, `TECHNICAL-MEMORY.md`, `sprints/`) continuam em português. Medição antes de começar: cerca de 90 arquivos `.go` e `.sh` com português; cada subtarefa abaixo é medida antes de começar e dividida se passar de 500 linhas alteradas | — |
| T0.4.0.10.1 Quarentena em inglês | testes primeiro: `scripts/tools/pendingsuite` passa a exigir `Clause:` e `Target:` no lugar de `Cláusula:` e `Destino:`, rejeitando as palavras antigas; os testes em quarentena (`pkg/crc/*_pending_test.go`) atualizados na mesma subtarefa; saídas, mensagens e testes da ferramenta, e cabeçalhos e saídas de `scripts/test-conformance-pending.*`, em inglês | ~250 |
| T0.4.0.10.2 Demais ferramentas e scripts | `scripts/tools/exccodes` (inclusive o texto do arquivo gerado, regerado com `go generate`), `distguard`, `scriptguard`; cabeçalhos e saídas dos `.sh` e `.bat` de `scripts/` e da raiz | ~350 |
| T0.4.0.10.3 `pkg/common`, `pkg/metamodel` e `test/` | comentários, mensagens e testes | ~150 |
| T0.4.0.10.4 Testes do VAL4 em `pkg/crc` | `native_exceptions*_test.go`, `native_*_pending_test.go` (exceto as palavras-chave, já feitas na .1), `fom_errors_test.go`, `native_exception_test.go` | ~400 |
| T0.4.0.10.5a Produção do caminho Portico | `pkg/crc/portico/wire` (decodificador e codificador JOS, templates, cabeçalho, `jos_portico.go`), `pkg/crc/portico/wire/metamodel`, `pkg/crc/portico/transport`, `portico_handler.go`, `portico_session.go`; nenhum texto enviado a federados Portico muda (nomes e formato de exceção, literais de rede de `templates.go`); relatório com as chamadas a `SendControlResponseErr` que repassam `err.Error()` e o sentinela de origem, e o diff filtrado por `SendControlResponseErr` e pelos literais de rede, vazio | ~260 |
| T0.4.0.10.5a.1 Cobertura determinística de dois trechos que oscilam | `TestVAL4Exceptions_SynchronizationPointAchieved` passa a esperar o `FederationSynchronized`; teste novo e determinístico da falha desse envio (`domain_service.go:509-511`); teste roteirizado do caminho de tolerância do preâmbulo `VAL4` fragmentado (`multiplexer.go:92-95`), que complementa `TestMultiplexer_SegmentedNativePreamble_Success` sem substituí-lo; Red tirando o código coberto; 15 medições de `pkg/crc` em 1714 ou acima | ~200 (só testes) |
| T0.4.0.10.5a.2 Levantamento dos trechos que oscilam | antes da 5b; primeiro o levantamento, sem correção: a suíte de `pkg/crc` pelo menos 20 vezes e cada um dos 88 testes sozinho 20 vezes; lista de todos os trechos cuja cobertura varia, com o teste responsável e a causa confirmada pelo código; verificar o padrão (teste que termina sem consumir as notificações pendentes) e propor uma correção pela causa (por exemplo, um auxiliar comum que espera as notificações ou o fechamento ordenado), com um teste determinístico próprio para cada caminho de falha que ficar descoberto; parada com a lista, a proposta e o tamanho; acima de ~500 linhas, dividir; os testes existentes só podem ficar mais exigentes | a medir |
| T0.4.0.10.5a.2.1 Perda de federado em qualquer término da leitura | antes da proposta da 5a.2; defeito achado no levantamento da 5a.2: `HandleNativeConnection` e `HandlePorticoConnection` só fazem o resign quando a leitura termina em EOF ou `net.ErrClosed`; norma primeiro (1516.1-2010 4.1.1, 4.1.5, 4.4, 4.10, 10.2, 10.3; 1516.2-2010 4.12), com parada; testes primeiro, com reset determinístico (`SetLinger(0)` no cliente) nos caminhos VAL4 e Portico: o federado sai da federação, deixa de segurar o avanço de tempo dos outros e a federação pode ser destruída depois; correção mínima: todo término da leitura segue o mesmo caminho de perda de federado, com a ação de resign que a norma manda até onde o CRC já a implementa; o que o CRC ainda não implementa (diretiva de resign automático do FDD, 10.2 e 10.3, `HLAreportFederateLost`) fica registrado na matriz como divergência, com teste em quarentena onde couber | ~40 de produção, ~250 de testes |
| T0.4.0.10.5a.2.2 Watchdog anti-stall desligado por padrão | antes da 5a.2; com a 5a.2.1, todo federado cuja conexão cai recebe o resign, e o watchdog deixa de ser necessário contra federados fantasmas, ficando só como risco à causalidade (8.1.5, TM-040); o watchdog passa a vir desligado por padrão e só é ativado por opção explícita no `NewServer`, com comentário citando a 8.1.5 e a TM-040, sem mudar a lógica dele; os desligamentos explícitos dos testes existentes saem; um teste liga o watchdog e confirma que ele ainda funciona quando ativado; `TestVAL4Pending_SilentRegulator_HoldsTimeAdvance` passa com o padrão e sai da quarentena; linha 8.13 da matriz atualizada | ~15 de produção, ~80 de testes |
| T0.4.0.10.5b Restante da produção e testes de `core` | `native_exceptions.go`, `native_handler.go`, `native_dispatch_object.go`, `native_dispatchers.go`, `fom_service.go` (`core/merkle_tree.go` saiu da lista: sai na T2a.0b, R8); testes de `core` (`core/merkle_tree_test.go` saiu da lista: sai na T2a.0b, R8), `multiplexer_test.go`, `models_test.go`, `error_handling_test.go`; mesmo diff filtrado, vazio | ~195 |
| T0.4.0.10.5c Testes do caminho Portico e `server_test.go` | `portico_handler_test.go`, `portico/wire/*_test.go`, `portico/transport/tcp_client_test.go`, `server_test.go` | ~190 |
| T0.4.0.10.6 Verificação no `test-all` | testes primeiro: ferramenta em `scripts/tools` que falha se encontrar português no código (`.go`, `.sh`, `.bat`; fora os documentos de gestão, `docs/` e os arquivos de terceiros); passo novo em `scripts/test-all.sh` e `.bat`; teste no `scriptguard` de que os dois scripts têm o passo; a lista de palavras do filtro de medição das T0.4.0.10.5a a 5c (português sem acento: nao, invalido, erro, falha, conexao, mensagem, tamanho, campo, esperado, recebido, além das palavras acentuadas) serve de semente; se a verificação cobrir `assets/`, o `assets/logo.svg` entra na lista explícita de exceções, com a justificativa "decisão do desenvolvedor: comentários internos do logo mantidos" (o logo não é traduzido); inclui uma varredura de todas as referências a "1516-2025", "HLA-4" e "HLA 4" no código e nos testes, com a lista para o desenvolvedor decidir caso a caso (comentário é afirmação a conferir, seção 6.7; nada é corrigido sem verificar o que o código faz) (TM-051) | ~200 |
| T0.4.0.10.7 Referências à versão da norma (antes da T0.4.1) | só textos, com prova por comparação de tokens de que nenhuma lógica mudou, exceto em (a): (a) `StandardVersion` passa a "IEEE 1516-2010 (HLA Evolved)" (banner e `/api/v1/status`) e o "connect" do gateway Web responde "Valhalla Web gateway (non-standard)", com Red; (b) saem os cabeçalhos "Sovereign HLA-4" dos 5 arquivos que ficam (os 2 do Merkle saem na T2a.0b); (c) a versão 4 do VAL4 em `protocol.go` passa a ser descrita como versão do protocolo VAL4; (d) os nomes de teste (`TestHLA4_*`, "Normative HLA-4 check") passam a descrever o que o teste verifica, e "native-hla4" e os dados de SSZ mudam se forem só dados de teste; (e) as cláusulas atribuídas à 1516-2025 em código da fase 2010 não mudam aqui: vão para a T0.4.x da cláusula (regras comuns às T0.4.x); (f) ficam a reserva de códigos a partir de 1001, os testes que rejeitam cláusula errada, as ocorrências internas do gateway Web (Sprint 12, R7) e o cabeçalho do `test-all` (D6) (TM-054, TM-055) | ~60 |

- **Condição do portão (decisão de 29/11/2026, na T0.4.0.2):** a validação estrita do codificador passou da T0.4.0.2 para a T0.4.0.8, para a suíte não ficar vermelha enquanto os envios com códigos HTTP não são convertidos (6.1). A `sendNativeError` de transição sai obrigatoriamente na T0.4.0.8; o portão da Sprint 0 (6.4) não pode ser aprovado enquanto ela existir.

### Regras comuns às tarefas T0.4.x

- **Citações da 1516-2025 em código da fase 2010 (TM-054, T0.4.0.10.7 item e):** cada T0.4.x confere o serviço contra a norma e só então corrige a citação da sua cláusula: T0.4.1, `native_handler.go:108`; T0.4.2, `native_dispatchers.go:17`; T0.4.3, `native_dispatch_declaration.go:9`; T0.4.4, `native_dispatch_object.go:10`, `domain_service.go:243` e `models.go:445`; T0.4.5, `native_dispatch_object.go:203` e `core/ownership.go:21`; T0.4.6, `native_dispatch_time.go:9`; T0.4.7, `native_dispatch_ddm_omt.go:10` e `:219`; T0.4.8, `pkg/common/handles.go:29` e `core/omt_registry.go:26` (constantes do MIM); T0.5, `pkg/common/errors.go:5` e `pkg/common/handles.go:3` (tipos e erros vistos pela API).
- Cliente VAL4 de teste: o `val4TestConn` de `pkg/crc` (arquivos `_test.go`, não importáveis, não são produto), contra o CRC real (`NewServer("127.0.0.1:0")`). Os testes de confirmação falam com o CRC só pelo fio e conferem só o que um cliente observaria: respostas, exceções, notificações e o fechamento da conexão. Nada de chamar funções internas nem ler o estado do motor para decidir se o teste passou (decisão do desenvolvedor, 30/11/2026).
- Cada teste cita a cláusula. Teste conforme a norma que falha por divergência já existente no CRC vai para a quarentena (6.6), em arquivo `val4_<grupo>_pending_test.go` com `//go:build conformance_pending`, citando cláusula e destino, e a linha da matriz passa a citá-lo e é rebaixada para 🟡/❌. Testes que passam ficam na suíte padrão e confirmam ✅.
- Os testes do próprio cliente de teste (framing, prazos) nunca vão para quarentena (6.6.1).
- **Evidência de cada T0.4.x:** Red dos testes; `go test -race -count=1 -v ./pkg/crc/ -run VAL4`; suíte completa; `scripts\test-all.bat`; `scripts\test-conformance-pending.bat` com a contagem; `git diff CONFORMANCE-MATRIX.md`.
- **Fora de escopo de toda T0.4.x:** corrigir divergências do CRC; criar API pública de cliente.
- **Escopo enxuto das T0.4.5 a T0.4.8 (decisão do desenvolvedor, R11):** testes pelo fio, escritos a partir da norma, classificados em "passa" (suíte padrão, confirma a linha) ou "quarentena" (`Clause:` e `Target:`). Sem investigar causas no código do motor antigo, sem atualizar referências de linha do motor antigo na matriz e sem corrigir citações da 1516-2025 em arquivos que saem com ele. Das citações da lista acima, ficam só as de arquivos que permanecem: `pkg/common/handles.go:29` (T0.4.8) e as da T0.5. Os 7 arquivos de teste que leem o motor são convertidos para o fio na tarefa da sua cláusula: `native_exceptions_clause6_test.go` e `native_object_pending_test.go` na T0.4.5 (o ambiente deles também serve à cláusula 7); `federate_lost_test.go`, `federate_lost_pending_test.go` e `anti_stall_test.go` na T0.4.6; `native_exceptions_clause9_10_test.go` e `native_ddm_pending_test.go` na T0.4.7.
- **R-T0.4-a:** se não houver mapeamento definido entre `ErrorCode` do VAL4 e as exceções da norma, o teste só afirma "erro", e a linha não pode ser ✅. Confirmo em T0.4.1 e, se faltar, paro (6.5): definir esse mapeamento é decisão de protocolo.
- **Estimativa de linhas de produção das T0.4.x:** 0 em todas (só testes; o cliente VAL4 de teste da T0.4.1, cerca de 250 linhas, existe apenas em `_test.go`). Uma divergência que exija mudança de produção vira tarefa própria, com estimativa.

### T0.4.1 Lado do CRC na sessão VAL4 (4.2, 4.3; nova redação aprovada em 30/11/2026)

- **Objetivo:** confirmar, só pelo fio, o lado do CRC na sessão VAL4 de que o LRC vai depender: a sessão só abre com o preâmbulo `VAL4`; o fim da sessão de um federado na federação faz o resign em nome dele (4.1.5, TM-040); o enquadramento VAL4 resiste a entradas hostis.
- **Base normativa:** 1516.1-2010 4.1.5, 4.2, 4.3; decisões do protocolo VAL4 (TM-019, I-2 da TM-020, TM-040).
- **Camadas e arquivos:** `pkg/crc/val4_session_test.go` (novo), com o cliente de teste `val4TestConn`; comentários de citação nos testes já existentes que servem de evidência; `pkg/crc/native_handler.go:108` (citação, item e da T0.4.0.10.7); `CONFORMANCE-MATRIX.md` (observação das linhas 4.2 e 4.3).
- **Depende de:** T0.4.0 e T0.4.0.10.
- **Testes a escrever primeiro:** sessão sem o preâmbulo `VAL4` fechada pelo CRC; fim da sessão de um federado na federação, em cada modo (fechamento ordenado, reset, cabeçalho truncado, payload truncado, payload acima do máximo), com o resign observado pelo outro federado; o truncamento usa a constante do tamanho do cabeçalho (`common.NativeHeaderLength`), que cai para 24 bytes na T2a.0a. Testes existentes citados como evidência quando cobrem o caso pelo fio (por exemplo `TestVAL4Exceptions_ProtocolErrors`, `TestVAL4_RemovedTypesOneAndTwoAreUnknown`), com a cláusula ou a TM no comentário; testes que não falam pelo fio ou que só registram o comportamento atual não contam como evidência.
- **Destino dos testes de `connect` e `disconnect` da redação anterior** (TM-019: as exceções são do LRC): (a) requisito do LRC na Sprint 2a, que lança `AlreadyConnected` (4.2), `NotConnected` e `FederateIsExecutionMember` (4.3); (b) testes da cláusula 4 da suíte de conformidade na Sprint 0b, pela API oficial.
- **Critérios de aceite:** observação das linhas 4.2 e 4.3 com os testes do CRC e os dois destinos; citação de `native_handler.go:108` corrigida depois de conferir os despachantes contra as cláusulas 4 a 10.
- **Estimativa:** cerca de 120 linhas de teste; 1 linha de comentário de produção.

### T0.4.2 Cláusula 4 (4.5, 4.6, 4.9 a 4.15)

- **Objetivo:** confirmar `create`, `destroy`, `join`, `resign` e pontos de sincronização, e as observações da matriz (variantes com MIM próprio, nome do federado e módulos FOM adicionais, conjunto de federados, indicador de sucesso, lista de federados que falharam).
- **Base normativa:** 1516.1-2010 4.5, 4.6, 4.9 a 4.15; 1516.2-2010 (fusão de módulos), só para registrar divergência.
- **Camadas e arquivos:** `pkg/crc/val4_federation_test.go` e `…_pending_test.go`; FOMs de `test/foms/` e Restaurant oficial, sem modificação.
- **Depende de:** T0.4.1.
- **Testes a escrever primeiro:** `TestVAL4_CreateFederation_Duplicate_FederationExecutionAlreadyExists` (4.5); `TestVAL4_Destroy_WithJoinedFederates_FederatesCurrentlyJoined` (4.6); `TestVAL4_Join_UnknownFederation_FederationExecutionDoesNotExist` (4.9); `TestVAL4_Join_DuplicateFederateName_FederateNameAlreadyInUse` (4.9); `TestVAL4_Join_AdditionalFOMModules_Merged` (4.9); `TestVAL4_Resign_EachResignAction` (4.10); `TestVAL4_SyncPoint_Duplicate_LabelNotUnique` (4.12); `TestVAL4_SyncPoint_WithFederateSet_OnlyMembersAnnounced` (4.11, 4.13); `TestVAL4_SyncPoint_AchievedUnsuccessfully_ReportedInFailedSet` (4.14, 4.15); `TestVAL4_SyncPoint_TwoFederates_FederationSynchronized` (4.13 a 4.15); adversariais: nome vazio, label vazio, achieve sem announce.
- **Critérios de aceite:** cada linha confirmada ou rebaixada, com os testes citados.

### T0.4.3 Cláusula 5, incluindo os ❓ de 5.3 e 5.7

- **Objetivo:** confirmar publicação e assinatura; decidir por teste se existem `unpublishObjectClassAttributes` e `unsubscribeObjectClassAttributes` por subconjunto.
- **Base normativa:** 1516.1-2010 5.2 a 5.9.
- **Camadas e arquivos:** `pkg/crc/val4_declaration_test.go` e `…_pending_test.go`.
- **Depende de:** T0.4.2.
- **Testes a escrever primeiro:** por serviço; `TestVAL4_UnpublishAttributeSubset_KeepsOthersPublished` (5.3); `TestVAL4_UnsubscribeAttributeSubset_KeepsOthersSubscribed` (5.7); handles inválidos (`ObjectClassNotDefined`, `AttributeNotDefined`, `InteractionClassNotDefined`); chamada sem `join` (`FederateNotExecutionMember`).
- **Critérios de aceite:** linhas 5.2 a 5.9 confirmadas ou rebaixadas; os dois ❓ resolvidos.

### T0.4.4 Cláusula 6 (6.8 a 6.15)

- **Objetivo:** confirmar registro, descoberta, atualização/reflexão, interações e exclusão, com as observações da matriz.
- **Base normativa:** 1516.1-2010 6.8 a 6.15.
- **Camadas e arquivos:** `pkg/crc/val4_object_test.go` e `…_pending_test.go`.
- **Depende de:** T0.4.3.
- **Testes a escrever primeiro:** dois federados; `register` → `discover` para quem assina; `update` → `reflect` só para assinantes do atributo; `update` de atributo não publicado/não possuído (`AttributeNotOwned`, `audit3` 3.4); `delete` sem privilégio (`DeletePrivilegeNotHeld`, `audit3` 3.5); interação com parâmetros, só para assinantes; campos de `SupplementalReflectInfo` e `SupplementalReceiveInfo` (federado produtor) presentes; variantes com tempo de `update`, `send` e `delete`.
- **Critérios de aceite:** linhas confirmadas ou rebaixadas. Divergências do `audit3` triadas em T0.3 apontam para o mesmo teste, sem duplicar.

### T0.4.5 Cláusula 7, incluindo o ❓ de 7.7

- **Objetivo:** confirmar pelo fio a divestitura incondicional, a aquisição, `queryAttributeOwnership` e `isAttributeOwnedByFederate`, e decidir por teste se o CRC envia `attributeOwnershipAcquisitionNotification` (❓ da 7.7).
- **Base normativa:** 1516.1-2010 7.2, 7.7, 7.8, 7.17 a 7.19.
- **Camadas e arquivos:** `pkg/crc/val4_ownership_test.go` e `…_pending_test.go`; conversão para o fio de `native_exceptions_clause6_test.go` e `native_object_pending_test.go`.
- **Depende de:** T0.4.4.
- **Testes a escrever primeiro:** aquisição depois da divestitura, com a 7.7 no adquirente; aquisição de atributo que outro federado possui; `queryAttributeOwnership` com o callback 7.18; `isAttributeOwnedByFederate` com atributo de outro federado.
- **Critérios de aceite:** cada teste em "passa" ou "quarentena"; ❓ resolvido; os dois arquivos convertidos, sem perder nenhuma verificação.

### T0.4.6 Cláusula 8 (8.2 a 8.8, 8.10, 8.12, 8.13)

- **Objetivo:** confirmar pelo fio a regulação, a restrição, o TAR, o NMR, o `flushQueueRequest` e o TAG.
- **Base normativa:** 1516.1-2010 8.1 (em especial 8.1.5), 8.2 a 8.8, 8.9 (só para a comparação com o TAR), 8.10, 8.12 e 8.13.
- **Camadas e arquivos:** `pkg/crc/val4_time_test.go` e `…_pending_test.go`; conversão para o fio de `federate_lost_test.go`, `federate_lost_pending_test.go` e `anti_stall_test.go`.
- **Depende de:** T0.4.4.
- **Testes a escrever primeiro:** regulador e restrito; TAR do restrito concedido só quando o GALT permite, com a regra tirada da 8.1.5, da 8.8 e da 8.9, e parada (6.5) se a norma for ambígua; `TimeRegulationAlreadyEnabled`; `InvalidLookahead`; `LogicalTimeAlreadyPassed`; `flushQueueRequest` entregando TSO em ordem de tempo; TSO entregue antes do TAG correspondente. A pergunta da TM-051 vira o desenho do teste a partir da norma; `TestTimeManager_CoordinatedAdvanceLockstep` não é investigado (TM-061).
- **Critérios de aceite:** cada teste em "passa" ou "quarentena"; os três arquivos convertidos. O uso de `double` fica registrado como requisito do motor novo (Sprint 6).

### T0.4.7 Cláusulas 9 e 10 com mensagem no CRC

- **Objetivo:** confirmar pelo fio, em "passa" ou "quarentena", `createRegion`, `setRangeBounds`, `subscribeObjectClassAttributesWithRegions` e as consultas de handle existentes (10.6, 10.11, 10.15, 10.17, 10.25).
- **Base normativa:** 1516.1-2010 9.2, 9.8, 10.6, 10.11, 10.15, 10.17, 10.25, 10.30.
- **Camadas e arquivos:** `pkg/crc/val4_ddm_support_test.go` e `…_pending_test.go`; conversão para o fio de `native_exceptions_clause9_10_test.go` e `native_ddm_pending_test.go`.
- **Depende de:** T0.4.2.
- **Testes a escrever primeiro:** nome inexistente (`NameNotFound`); atributo de outra classe; região com dimensões do FOM e handles reais (não `0..3`, `audit3` 3.7); `subscribeWithRegions` com mais de um par atributos/regiões.
- **Divergências do DDM da TM-059 (R10), em quarentena com destino Sprint 5:** intervalos `[lower, upper)` da 9.1.4; descoberta só de instâncias cuja região se sobrepõe à assinatura; atualização comum entregue conforme as regiões; limites conferidos contra o limite superior da dimensão definido no FOM e limite inferior igual ao superior recusado, com `InvalidRangeBound` (10.30.3 h e i), porque hoje o `setRangeBounds` aceita qualquer `uint32`. Condição (decisão do desenvolvedor): os testes usam só o caminho da norma (regiões por `setRangeBounds` e as associações de região), nunca os tipos 103 e 105, que saem na T5.1a; assim continuam válidos depois da remoção (6.6.3). O que depender de uma mensagem que o VAL4 ainda não tem (por exemplo, a associação de regiões da 9.6) fica como divergência registrada até a T2a.0c.
- **Critérios de aceite:** cada teste em "passa" ou "quarentena"; os dois arquivos convertidos; divergências do DDM com destino na Sprint 5.

### T0.4.8 MIM e linhas sem mensagem

- **Objetivo:** determinar pelo fio se a federação nasce com o MIM; registrar que as linhas com dados só no motor (4.7, 4.8, 10.4, 10.5, 10.7 a 10.10, 10.12, 10.16, 10.18 a 10.24, 10.26 e 10.27) não têm mensagem, e por isso não têm teste pelo fio (6.6.3); a coluna do motor fica como retrato histórico (R11).
- **Base normativa:** 1516.1-2010 10.6 e cláusula 11; `HLAstandardMIM.xml`.
- **Camadas e arquivos:** `pkg/crc/val4_mim_test.go` (e `…_pending_test.go`). Nenhum teste do motor.
- **Depende de:** T0.4.2.
- **Testes a escrever primeiro:** federação criada com um FOM sem `HLAmanager`; a consulta 10.6 de `HLAobjectRoot.HLAmanager.HLAfederate` pelo fio resolve (em quarentena, destino Sprint 9, se falhar). Citação de `pkg/common/handles.go:29` conferida contra o MIM.
- **Critérios de aceite:** ❓ do MIM resolvido; nenhuma mudança nas linhas sem mensagem.

### T0.5 Conferência da matriz contra as interfaces oficiais e o texto normativo

> **Divisão (regra de tamanho de 29/11/2026):** estimativa total de cerca de 530 linhas de produção (extrator Java ~150, extrator C++ ~200, conferência com a matriz ~100, `main` ~80). Dividida antes de começar em **T0.5.1** (ferramenta de extração Java e C++, ~380 linhas, com os testes de fixtures, contagens oficiais e adversariais abaixo) e **T0.5.2** (modo `-check-matrix`, `TestCheckMatrix_DetectsMissingAndExtraRows`, conferência das cláusulas contra o PDF e atualização da matriz, ~150 linhas). O restante desta seção vale para as duas.

- **Objetivo:** a matriz lista exatamente os serviços e callbacks da norma, com a cláusula correta, e registra as diferenças entre Java e C++. A conferência vale para as colunas da norma (cláusula e serviço) e para a coluna de mensagem do CRC; as colunas de handler e de motor ficam como retrato histórico do motor antigo (R11).
- **Base normativa:** `RTIambassador.java`, `FederateAmbassador.java`, `RTIambassador.h`, `FederateAmbassador.h` em `docs/1516.1-2010_downloads/`; cláusulas 4 a 10 da IEEE Std 1516.1-2010, Federate Interface Specification (texto não incluído no repositório), por página.
- **Camadas e arquivos:** ferramenta Go `scripts/tools/apisurface/` (`main.go`, `apisurface_test.go`, `testdata/`), com documentação de uso no topo do `main.go`, e invólucros `scripts/api-surface.sh` e `.bat`; `CONFORMANCE-MATRIX.md`.
- **Depende de:** T0.1.1.
- **Funcionamento:** lê os arquivos oficiais (somente leitura), extrai os métodos de cada interface/classe (nome, parâmetros, retorno, exceções declaradas no Java; nome, parâmetros, `throw` no C++), remove comentários antes de extrair, e emite listas ordenadas e sem duplicatas. Modo `-check-matrix`: diff entre a coluna "Serviço" da matriz e o Java oficial. Será reutilizada nas Sprints 1 e 11.
- **Testes a escrever primeiro:**
  - Fixtures Java e C++ com: assinatura em várias linhas; nome de método dentro de comentário `//` e `/* */`; sobrecargas; parâmetros com genéricos (`Set<…>`) e com valor padrão no C++; `throws` com várias exceções; `= 0` e `throw (…)` no C++; arquivo com BOM e CRLF.
  - `TestExtractJava_OfficialCounts`: no `RTIambassador.java` e no `FederateAmbassador.java` oficiais, compara a contagem de nomes distintos com 150 e 51; divergência é um achado a reportar, não motivo para ajustar o teste.
  - `TestCheckMatrix_DetectsMissingAndExtraRows`.
  - `TestOutput_Deterministic`: duas execuções sobre os arquivos oficiais com saída byte a byte idêntica (a regra das 100 execuções da seção 6.3 vale só para serialização e protocolo).
  - Fora do binário distribuído: já coberto pelos testes genéricos de `scripts/tools/distguard` (T0.1.2).
  - Adversariais: arquivo truncado no meio de uma assinatura, parênteses desbalanceados → erro explícito com linha, nunca lista parcial silenciosa.
- **Critérios de aceite:** contagens 150/51 confirmadas ou corrigidas na matriz; cláusula de cada linha conferida contra o PDF (em particular o bloco 10.44); referência "Decisão A1" corrigida para R4; nova seção "Diferenças da API C++" na matriz (sobrecargas de callbacks, `decode…Handle`, `getHLAversion`, `getTimeFactory`).
- **Evidência exigida:** Red; Green; saída da ferramenta; `pdftotext -f N -l N` das páginas consultadas; `git diff CONFORMANCE-MATRIX.md`; suíte completa.
- **Matriz em inglês (decisão do desenvolvedor, 30/11/2026, TM-063):** a `CONFORMANCE-MATRIX.md` é o documento público de evidência, apontado pela landing page, e é traduzida para o inglês nesta tarefa, na mesma reescrita que confere as colunas da norma e de mensagem (na T0.5.2). Até lá, as T0.4.6 a T0.4.8 continuam escrevendo nela em português. A tradução não muda nenhum símbolo nem nenhum nome de teste, e a verificação da quarentena (`scripts\test-conformance-pending.bat`) continua achando os nomes dos testes na matriz.
- **Varredura de citações literais da norma (decisão do desenvolvedor, 30/11/2026, TM-057):** procurar frases da IEEE 1516.1-2010 e da 1516.2-2010 reproduzidas entre aspas na matriz, na TM, no plano, nos SPRINTs e nos comentários do código. Cada uma vira paráfrase com o número da cláusula. Nas TMs já aprovadas, a correção é feita por uma TM nova que registra a troca, sem apagar o histórico de decisões.
- **Fora de escopo:** alterar as colunas de handler e de motor do CRC.
- **Riscos e dúvidas normativas:** se o texto normativo e as interfaces oficiais divergirem em nome ou cláusula, paro e consulto (6.5).

### T0.4.9 Testes frágeis por tempo de relógio (TM-052)

- **Objetivo:** os testes de `server_test.go` deixam de depender do tempo de relógio da máquina para passar ou falhar; a latência vira benchmark.
- **Base normativa:** nenhuma da IEEE (os limiares de tempo não têm base na norma); seção 4.4 do `claude.md` (testes determinísticos).
- **Camadas e arquivos:** `pkg/crc/server_test.go` e um arquivo novo de benchmark em `pkg/crc`. Nenhum código de produção.
- **Depende de:** T0.4.8 (logo antes do portão da Sprint 0).
- **Escopo (decisão do desenvolvedor, 30/11/2026):**
  - os três limiares de tempo de relógio (`TestServer_DedicatedPorticoPort_ZeroLatency`, `TestServer_DedicatedNativePort_ZeroLatency`, `TestServer_ConfigurablePeekTimeout`), a mensagem "expected < 20ms" de um limiar de 50 ms e o `time.Sleep(50 * time.Millisecond)` de `TestCRCServer_DualProtocolMultiplexing` passam a esperar uma condição observável, com prazo explícito;
  - a parte funcional de cada teste (conexão aceita, protocolo reconhecido, resposta correta) continua verificada, e nenhum teste fica mais fraco nisso;
  - a medição de latência sai da aprovação da suíte e vira benchmark com método declarado. Como isso retira verificações, o relatório e o `TECHNICAL-MEMORY.md` listam cada asserção retirada, com o motivo (não tem base na norma e depende da máquina). Aprovado de antemão pelo desenvolvedor, desde que seja só isso.
- **Testes a escrever primeiro:** Red mostrando que cada teste reescrito ainda falha quando a parte funcional quebra (tirar temporariamente o trecho de produção correspondente e restaurar, com `git diff` vazio).
- **Critérios de aceite:** nenhum limiar de tempo de relógio decide a aprovação desses testes; a parte funcional de cada um continua verificada; benchmarks com método declarado; lista das asserções retiradas, com motivo.
- **Evidência exigida:** Red; Green; `go test -race -count=1 ./...`; `scripts\test-all.bat`; saída dos benchmarks; cobertura de `pkg/crc` (item 10 da 6.3).
- **Fora de escopo:** código de produção; outros testes com espera fixa (por exemplo `TestTimeManager_EvictStalledFederates`, que segue o watchdog, TM-041).
- **Riscos e dúvidas normativas:** nenhum normativo.
- **Estimativa:** cerca de 80 linhas de teste e benchmark; nenhuma de produção.

### Portão da Sprint 0 (seção 6.4, já com a 6.6)

1. Regressão completa: `go vet ./...`, `go build ./...`, `go test -race -count=1 -cover ./...`, `scripts\test-all.bat`, cobertura por pacote.
2. `scripts\test-conformance-pending.bat`: total em quarentena, quantos falham, quais passam inesperadamente. O portão não falha por um teste passando inesperadamente, mas a sprint não é aprovada até ele ser explicado e resolvido pela regra de parada (Q3).
3. Prompt de revisão independente entregue a você.
4. Relatório da sprint: tarefas, cobertura, linhas da matriz alteradas, testes em quarentena com destino, riscos novos para a seção 8 do plano, débitos.
5. Sua aprovação explícita.

---

## Questões em aberto

Nenhuma. Q1 a Q4 respondidas (tabela de decisões no topo).

## Registro de execução

| Tarefa | Estado |
| :--- | :--- |
| T0.0 | aprovada (TM-001 a TM-003) |
| T0.1.1 | aprovada (TM-004, TM-005); suíte com 1 falha encaminhada à T0.2 |
| T0.1.2 | aprovada (TM-006, TM-007) |
| T0.1.3 | aprovada (TM-008, TM-009) |
| T0.1.4 | aprovada (TM-010) |
| T0.1.5 | aprovada (TM-011) |
| T0.1.6 | concluída (TM-012), commit 05317fc |
| T0.2 | aprovada (TM-013) |
| T0.2.1 | concluída (TM-014), commit 7e9e588; suíte completa verde |
| T0.3 | concluída (TM-016) |
| T0.3.1 | concluída (TM-017) |
| T0.4.1 | aprovada (TM-019, TM-056) |
| T0.4.2 | aprovada (TM-057) |
| T0.4.3 | aprovada (TM-058) |
| T0.4.4 | aprovada (TM-060) |
| T0.4.5 | aprovada (TM-062) |
| T0.4.0.1 | aprovada (TM-020) |
| T0.4.0.2 | aprovada (TM-021) |
| T0.4.0.3 | aprovada (TM-022, TM-023) |
| T0.4.0.3.1 | aprovada (TM-024) |
| T0.4.0.4 | aprovada (TM-025) |
| T0.4.0.5 | aprovada (TM-026) |
| T0.4.0.6 | aprovada (TM-029) |
| T0.4.0.7 | aprovada (TM-030) |
| T0.4.0.8 | aprovada (TM-032); `sendNativeError` removida (condição do portão cumprida) |
| T0.4.0.9 | aprovada (TM-033); commits `5281333` e `f4783b1` |
| T0.4.0.10.1 | aprovada (TM-034) |
| T0.4.0.10.2 | aprovada (TM-035) |
| T0.4.0.10.3 | aprovada (TM-036) |
| T0.4.0.10.4 | aprovada (TM-037) |
| T0.4.0.10.5a | aprovada (TM-038); commit `1236f67` |
| T0.4.0.10.5a.1 | aprovada (TM-039); commit `a0f5fd7` |
| T0.4.0.10.5a.2.1 | aprovada (TM-040) |
| T0.4.0.10.5a.2.2 | aprovada (TM-041) |
| T0.4.0.10.5a.2 | aprovada (TM-044) |
| T0.4.0.10.5b | aprovada (TM-051) |
| T0.4.0.10.5c | aprovada (TM-052) |
| T0.4.0.10.6 | aprovada (TM-054) |
| T0.4.0.10.7 | aprovada (TM-055) |
