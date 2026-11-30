# Sprint 0 · T0.3 · Triagem do `audit3` para o CRC

> Fonte: `docs/audit3.md` (cópia sem modificação do commit `55bc12d`, auditoria de 27/11/2026 sobre a arquitetura anterior).
> Verificação feita no código atual (commit `7e9e588`), com arquivo e linha. Data: 29/11/2026.
> Os 35 testes citados como prova foram executados com `go test -race -count=1 -v` (saída no fim deste documento): 35 passaram, 0 falharam.
>
> **Nota (30/11/2026):** o achado 2.4 (raiz Merkle forjada pelo cliente) perde o objeto com a decisão R8 do `PLANO-HLA-EVOLVED.md` (TM-042): a raiz, a árvore e a recusa por raiz divergente saem do CRC e do VAL4 (T2a.0a e T2a.0b), e o `merkle_forgery_test.go` sai junto. O registro abaixo continua como estava.

## Classes

- **Corrigido (teste):** o código atual não tem mais o problema e há teste que o prova.
- **Corrigido (sem teste):** o código atual não tem mais o problema, mas nenhum teste o prova.
- **Parcial:** parte do achado foi corrigida; o restante está descrito.
- **Pendente:** o problema continua no código atual.
- **Não aplicável:** o achado é sobre código removido (LRC, SDKs, C-ABI, SDK Web, exemplos, documentos antigos). A lição, quando houver, vai para a tarefa que reconstrói aquela parte.
- **Não verificado:** não conferido item a item nesta tarefa; cada sprint de destino verifica os seus (decisão Q-T0.3-c).

## Seção 2 · P0 (segurança, DoS, panic, corrupção)

| Achado | Toca o CRC | Classe | Evidência no código atual | Teste que prova | Destino |
| :--- | :---: | :--- | :--- | :--- | :--- |
| 2.1 `TC_BLOCKDATALONG` sem limite em `ReadObject` | sim | Corrigido (teste) | `pkg/crc/portico/wire/jos_decoder.go:224-232` (`iLen < 0 \|\| int(iLen) > maxJOSAllocation` antes do `make`) | `TestJOSDecoder_Adversarial_BlockDataLongBounds`, `TestJOSDecoder_RejectsNegativeAndOversizedBlockDataLong`, `TestJOSDecoder_SkipCustomData_RejectsNegativeBlockDataLong` | — (ver nota N1: teste fraco) |
| 2.2 OOM no `lrc.Client.readLoop` e contagens do C-ABI | não | Não aplicável (`pkg/lrc`, `pkg/cabi` removidos) | — | — | Lição para a T2a.1: limite antes de alocar em todo o LRC novo |
| 2.3 Recursão sem limite em `readClassDesc` | sim | Corrigido (teste) | `jos_decoder.go:260-265` (`d.depth >= maxJOSDepth`, `maxJOSDepth = 64` em `:17`) e `:169-173` em `ReadObject` | `TestJOSDecoder_Adversarial_ClassDescRecursionDepth`, `TestJOSDecoder_RejectsDeepRecursion` | — |
| 2.4 Raiz Merkle forjada pelo cliente | sim | Corrigido (teste) | `pkg/crc/models.go:404-420`: o CRC sempre calcula a raiz (`authoritativeRoot`) e rejeita raiz não nula divergente com `ErrMerkleRootMismatch` | `TestFederationExecution_RejectsForgedClientMerkleRoot` | — |
| 2.5 C++ do SDK não compila | não | Não aplicável | — | — | Lição para a Sprint 11 (teste de compilação dos headers) |
| 2.6 `std::terminate()` por mapeamento de exceções no C-ABI | não | Não aplicável | — | — | Lição para a Sprint 11 (cada código de erro do LRC mapeia só para exceções declaradas pelo método) |
| 2.7 Use-after-free no C-ABI e ponteiro pendurado no Java | não | Não aplicável | — | — | Lição para a T2b.2 (ponte interna com tabela de handles e checagem de destruído) |
| 2.8 Estado Merkle e metadados sujos no LRC após `resign`/`disconnect` | não | Não aplicável | — | — | Lição para a T2a.1/T2b.4 |
| 2.9 Corrupção de stream no `TCPClient.SendPacket`; handshake sem prazo | sim | Corrigido (teste) | `pkg/crc/portico/transport/tcp_client.go:198-210` (valida tamanho e monta o cabeçalho inteiro antes de escrever); `:74` (`SetDeadline` no `Connect`) | `TestTCPClient_SendPacket_FailedMarshalDoesNotCorruptStream`, `TestTCPClient_Connect_HandshakeRespectsTimeout` | — |

## Seção 3 · Stubs, mocks e comportamento falso

| Achado | Toca o CRC | Classe | Evidência no código atual | Teste que prova | Destino |
| :--- | :---: | :--- | :--- | :--- | :--- |
| 3.1 `isAttributeOwnedByFederate` mente nos SDKs | não | Não aplicável | — | — | Lição para a T1.5 e a Sprint 7 |
| 3.2 `BuildErrorResponsePayload` descarta a mensagem | sim | Corrigido (teste) | `pkg/crc/portico/wire/metamodel/portico_response_message.go:25` grava `exception`; `templates.go:92` | `TestBuildErrorResponsePayload_PreservesExceptionMessageOnWire` | Nota N2: o teste decodifica com o próprio decodificador do projeto (parcialmente circular); confirmar contra o Portico real no portão da Sprint 4 |
| 3.3 `"immediate"` vs `"isAsync"` | sim | Corrigido (teste) | Todos os construtores usam `isAsync` (`metamodel/portico_*.go`, ex.: `portico_join_federation.go:26`); `portico_message.go:48-52` | `TestPorticoMessages_IsAsyncFieldSerializedAndDecoded` | — |
| 3.4 Publicação sem validação | sim | Corrigido (teste) | `pkg/crc/domain_service.go:95` (registro), `:257-259` (atualização), `:394` (interação) retornam `ErrNotPublished` | `TestDomainService_RegisterAndBroadcastObject`, `TestDomainService_RouteInteraction` (e `UpdateAndRouteAttributes`) | Confirmação normativa por VAL4 na T0.4.3/T0.4.4 |
| 3.5 Privilégio de exclusão ignorado | sim | Corrigido (teste) | `pkg/crc/models.go:445-461` consulta `HLAprivilegeToDeleteObject` no `ownershipMgr` | `TestHLA4_DeletePrivilegeTransfer` | Confirmação por VAL4 na T0.4.4 |
| 3.6 Atualização de atributo sem dono | sim | **Parcial** | `domain_service.go:243-254`: rejeita atributo de outro dono e atributo divestido, mas **aceita** atributo sem dono que nunca foi divestido (ex.: atributo não publicado pelo registrador, sem dono pela norma) | `TestHLA4_DivestedAttributeCannotBeUpdated` (cobre só o divestido) | Já no plano: Sprint 7 corrige o `audit3` 3.6. Teste normativo na T0.4.4/T0.4.5 (6.10: `AttributeNotOwned`), em quarentena se falhar |
| 3.7 DDM: `CreateRegion` ignora dimensões; `SetRegionRangeBounds` com handles 0..3 | sim | **Parcial** | `models.go:531-548` guarda as dimensões da região; `:565-610` aceita handles do OMT, **mas** limita a 3 eixos, ainda aceita os handles legados 0..3 e adivinha o eixo pelo nome da dimensão (`"X"`, `"DimX"`); descoberta e remoção (`domain_service.go:92-145`, `:182-225`) filtram por assinatura de classe, não por região | `TestHLA4_DDM_RealOMTDimensionHandles1001` | Já no plano: T5.3 corrige o 3.7; T5.2 (dimensões arbitrárias) e T5.4 (remoção do Morton visível) cobrem o resto |
| 3.8 Parâmetros normativos ignorados nos SDKs/LRC | parcial | Não aplicável na parte de SDK/LRC. No CRC: Corrigido (sem teste específico) | `pkg/crc/portico_session.go:345-362` repassa `hasTime` e `timestamp` aos construtores do fio; descartar a raiz Merkle no dialeto Portico (`:345`, parâmetro `_`) é o correto, porque o Merkle é interno (R4); `web_session.go:274`, `:297` recebem os três | — | Lição para a T1.5 e a Sprint 2b (cada parâmetro da API chega ao CRC); tempo no fio Portico confirmado na Sprint 6 |
| 3.9 Gambiarras no fio Portico | sim | **Parcial** | Corrigido: `ParseWelcomePack` usa o `JOSDecoder` no caminho principal (`jos_portico.go:85-108`); `SendInteraction` usa `ClassDescSendInteraction` (`jos_decoder.go:657-659`). Pendente: caminho legado com deslocamento fixo `+ 8 + 1 + 2 + 1 + 1` (`jos_portico.go:110-125`); sintetizador fixa `version`, `order`, `transport`, `sharing` e deixa `datatypes`/`spaces` vazios (`fom_synthesizer.go:22-34`, `:63`, `:105-107`, `:147`); nomes padrão inventados `"ExampleFederation"`, `"Thor"` quando o nome vem vazio (`templates.go:28`, `:54-56`) | `TestParseWelcomePack_HandlesLongBlockDataViaJOSDecoder`, `TestDeserializePorticoControlMessage_SendInteraction_NonNilClassDesc` | Sprint 4 (linha nova proposta) |
| 3.10 Documentação falsa | não | Não aplicável (documentos removidos) | — | — | Sprint 12 (README, TECHNICAL-MEMORY, BENCHMARK novos) |

## Seção 4 · Erros engolidos

| Achado | Toca o CRC | Classe | Evidência no código atual | Teste que prova | Destino |
| :--- | :---: | :--- | :--- | :--- | :--- |
| 4.1a `MarshalBinary` descartado em respostas nativas | sim | Corrigido (sem teste específico) | Nenhum `x, _ := ….MarshalBinary()` no código de produção (busca em `pkg/`, `cmd/`) | — | — |
| 4.1b Erros de enfileiramento TSO engolidos | sim | Corrigido (teste) | `domain_service.go` propaga o erro | `TestDomainService_TSOLookaheadViolation_ReturnsError` | — |
| 4.1c Portico respondendo OK em erro e traduzindo qualquer erro para uma exceção fixa | sim | **Parcial** | Agora distingue a maioria dos casos (`portico_dispatchers.go:172-186`; `web_dispatchers.go:118-123`). Restam: exclusão traduz todo erro que não seja `ObjectInstanceNotKnown` para `DeletePrivilegeNotHeld` (`portico_dispatch_object.go:290-295`); mensagem malformada vira `ObjectInstanceNotKnown` (`:278-288`, `:333`, `:438`) | `TestPorticoHandler_DeleteObjectInstance_ErrorPropagation`, `TestNativeHandler_UpdateObjectAttributes_ErrorPropagation` | Sprint 4 |
| 4.1d Builders de `templates.go` engolem erros | sim | **Pendente** | `mustSerializeControl` registra no log e devolve `nil` (`templates.go:11-18`); os callers enviam o resultado | — | Sprint 4 |
| 4.1e Demais `_ =` relevantes | sim | **Pendente** (lista atual) | `fom_service.go:60` (`WalkDir`) e `:61-63` (erro de cada entrada); `native_dispatch_time.go:44`, `:123` e `portico_dispatch_time.go:117` (`GetStatus`); `native_dispatchers.go:193` (envio de `SyncPointRegFailed`); `portico_dispatch_object.go:166`, `:183`, `:200`, `:217` (unpublish/unsubscribe); `domain_service.go` registro e remoção devolvem sucesso se a serialização do aviso falhar (`return obj, nil`); leituras ignoradas nos decodificadores JOS (`metamodel/portico_welcome_pack.go:87`, `:90`; `portico_response_message.go:58`; `portico_extended_success_response.go:29`) | — | Sprints 3, 4 e 6 (linhas novas propostas) |
| 4.1f Decodificadores SSZ primitivos devolvem 0 em slice curto | sim | **Parcial** | Os `Decode*` são estritos (`TestSSZPrimitiveDecoders_StrictErrorOnShortSlice`), mas os invólucros `Uint16FromBytes`/`Uint32FromBytes` ainda devolvem 0 (`pkg/common/ssz.go`), com 48 chamadas em `pkg/common`; não verificado se todas são precedidas de checagem de tamanho | `TestSSZPrimitiveDecoders_StrictErrorOnShortSlice` | Sprint 2a (VAL4) |
| 4.1g `_ =` em `Close()` e `SetDeadline` sem justificativa | sim | **Pendente** (baixo risco) | `server.go`, `web_gateway.go`, `multiplexer.go`, `*_session.go`, `tcp_client.go` (lista na evidência da T0.3) | — | Sprint 12 (justificar ou tratar); `SetDeadline` ignorado pode desativar o prazo: Sprint 2a |
| 4.1h Erros no LRC e nos SDKs | não | Não aplicável | — | — | Lição para a T2a.1 |

## Seção 5 · Arquitetura

| Achado | Toca o CRC | Classe | Evidência | Destino |
| :--- | :---: | :--- | :--- | :--- |
| 5.1 `FederationExecution` concentrado; `domain_service.go` faz I/O | sim | Pendente | `pkg/crc/models.go`, `domain_service.go` (envio direto por `Session`) | Refatorar quando o serviço for tocado (Sprints 3 a 9); sem tarefa própria |
| 5.2 `core.TSOMessage` acoplado ao opcode e ao SSZ nativo | sim | Não verificado | `pkg/crc/core/time_manager.go` | Sprint 6 (o tempo lógico será reescrito) |
| 5.3 `Server` concentra listeners, multiplexador, gateway e watchdog | sim | Pendente | `pkg/crc/server.go`, `watchdog.go` (o watchdog já saiu para arquivo próprio) | Sprint 12 |
| 5.4 Dispatchers monolíticos; SDKs | parcial | Pendente no CRC (`portico_dispatchers.go`, `web_dispatchers.go`); não aplicável nos SDKs | — | Sprint 12 |
| 5.5 Encapsulamento e estado global | sim | **Parcial** | Objetos agora são clonados (`models.go:503-522`, `cloneObjectInstance`); `GetFederate` ainda devolve o ponteiro interno (`models.go:294-298`), sem escrita depois do `Join` (busca por escritas em `pkg/crc`), logo sem corrida hoje; `common.Endian` e o logger global não verificados | Sprint 3 (federados); Sprint 12 (globais) |

## Seção 6 · Concorrência, desempenho e determinismo

| Achado | Toca o CRC | Classe | Evidência | Teste que prova | Destino |
| :--- | :---: | :--- | :--- | :--- | :--- |
| 6.1.1 `PorticoSession.id`/`fedHandle` sem atomic | sim | Corrigido (teste) | `pkg/crc/portico_session.go` | `TestPorticoSession_ConcurrentIDAndSend_RaceFree` | — |
| 6.1.2 Iteração do OMT vs escrita concorrente | sim | Corrigido (teste) | — | `TestFederationExecution_ConcurrentOMTAndObjectReads_RaceFree` | — |
| 6.1.3 `Server.peekTimeout` sem mutex | sim | Corrigido (teste) | `server.go:137-150` | `TestServer_ConcurrentPeekTimeout_RaceFree` | — |
| 6.1.4 Ponteiro de `ObjectInstance` escapando | sim | Corrigido (teste) | `models.go:503-522` (clones) | `TestFederationExecution_ConcurrentOMTAndObjectReads_RaceFree` | — |
| 6.1.5 Logger com `outMu` por instância | sim | Corrigido (teste) | `pkg/logger/logger.go:137` (`writerMutexFor` por destino), `:191` | `TestLogger_SharedWriterConcurrentLoggers_RaceFree` | — |
| 6.1.6 `ContainsMorton` muta durante leitura | sim | Corrigido (teste) | `pkg/crc/core/morton.go:205-213` (cópia na pilha) | `TestSpatialRegion_ContainsMorton_ConcurrentRaceFree` | — |
| 6.1.7 C++ sem mutex | não | Não aplicável | — | — | Lição para a Sprint 11 |
| 6.2a Lock do LRC durante I/O | não | Não aplicável | — | — | Lição para a T2a.1 |
| 6.2b `FederationManager.mu` durante leitura de disco e parsing | sim | Corrigido (sem teste específico) | `pkg/crc/federation_manager.go:25-53` (lê sob `RLock`, faz a ingestão sem lock, trava só para inserir) | — | — |
| 6.2c `WebSession` sem prazo de escrita | sim | Corrigido (teste) | `web_session.go:208`, `:226` | `TestWebSession_SlowPeerWriteDeadline_DoesNotHang` | — |
| 6.2d Handshakes sem prazo de leitura (Slowloris) | sim | Corrigido (teste) | `server.go:433-437`; `portico_handler.go:187` | `TestServer_DedicatedNative_SlowlorisTimeout` | — |
| 6.3a Fila TSO sem limite (OOM) | sim | Corrigido (teste) | `pkg/crc/core/time_manager.go:117-150`, `:395` (`DefaultMaxTSOQueueSize = 100000`) | `TestTimeManager_EnqueueTSOMessage_EnforcesQueueCap` | — |
| 6.3b Duplo `join` na mesma conexão | sim | Corrigido (sem teste específico) | `native_dispatchers.go:102`, `portico_dispatchers.go:123`, `web_dispatchers.go:112` (`FederateAlreadyExecutionMember`) | — | Teste por VAL4 na T0.4.2 |
| 6.3c Complexidade O(N³) no `TimeManager`, O(N²) na carga do OMT, varreduras no `OwnershipManager` | sim | Não verificado | `time_manager.go`, `omt_registry.go`, `ownership.go` | — | Sprints 6, 3 e 7 (com benchmark) |
| 6.3d Alocações e iteração não determinística no caminho quente de `UpdateAndRouteAttributes` | sim | Não verificado | `domain_service.go` | — | Sprint 4 |
| 6.3e Duas chamadas `Write` (cabeçalho e payload) por mensagem | sim | Não verificado | `native_session.go`, `web_session.go` | — | Sprint 2a |
| 6.3f Crescimento sem limite (`InterestMatcher` sem deduplicação, regiões e pontos de sincronização nunca removidos) | sim | **Parcial** | `DeleteRegion` existe (`models.go:551-563`); o restante não verificado | — | Sprints 3, 4 e 5 |
| 6.4a `ClassDescHashMap` não determinístico | sim | Corrigido (teste) | — | `TestClassDescHashMap_Determinism100Iterations` | — |
| 6.4b Estouros de `uint32` e truncamento `uint16` | sim | Corrigido (teste) | `pkg/common/ssz.go:153` (`CheckedSSZSize`) | `TestSSZSafeUint32Checks_RejectOverflow`, `TestHashTreeRootByteList_NoOverflowAtMaxUint64`, `TestJOSEncoder_Adversarial_StringOverflowUint16` | — |
| 6.4c `RangeBounds` truncado no Java | não | Não aplicável | — | — | Lição para a Sprint 5 / SDK |

## Seção 7 · Código morto e duplicação

| Achado | Toca o CRC | Classe | Destino |
| :--- | :---: | :--- | :--- |
| 7.1 Símbolos mortos (`ErrInvalidCallType`, `ExtractErrorMessage`, `ErrObjectInstanceNotFound`, `EnsureClassAndAttrInOMT`, `DomainEventSink.SendTimeAdvanceGrant`, etc.) e os da parte removida | parcial | Não verificado no CRC; Não aplicável no LRC, C-ABI e `cmd/valhalla-federate` | Sprint 12 (com `deadcode`/`staticcheck`); `ErrNotPublished` já é usado (3.4) |
| 7.2 Duplicação (carga tripla de FOMs, SSZ de atributos/parâmetros, sessões) | sim | Não verificado | Sprint 12 |

Achado novo desta triagem, mesma família: `pkg/crc/portico/wire/testdata/response_message_base.bin` e `welcome_pack_base.bin` não são lidos por nenhum teste (o teste de `WelcomePack` lê `test/resources/welcome_pack_base.bin`). Destino: Sprint 12 (remover ou usar).

## Seção 8 · Suíte de testes

| Achado | Toca o CRC | Classe | Destino |
| :--- | :---: | :--- | :--- |
| 8.1.1, 8.2.1 a 8.2.5, 8.2.8 (`test/c_test`, testes do LRC e do C-ABI, `time_management_test`, `mixed_federation_test`, `cross_protocol_dispatch_test`) | não | Não aplicável (arquivos removidos) | — |
| 8.1.2 `test/resources_test.go` só testa a biblioteca padrão | sim | Não verificado (o arquivo também ingere pelo `FederationManager`, `:174-178`) | Sprint 3 |
| 8.1.3 `pkg/common/payloads_test.go` circular | sim | Não verificado (existe `payloads_golden_test.go`) | Sprint 2a |
| 8.1.4 `ssz_adversarial_test.go` com asserções vazias | sim | Não verificado | Sprint 2a |
| 8.1.5, 8.1.6 `jos_test.go` e `templates_test.go` fracos | sim | Não verificado | Sprint 4 |
| 8.2.6 `web_gateway_test.go` fraco (asserção relaxada) | sim | Não verificado | Sprint 12 (R7: o teste sai junto com o gateway) |
| 8.2.7 `time_manager_test.go` ignora erros no teste de corrida | sim | Não verificado | Sprint 6 |
| 8.3 `time.Sleep`, leituras TCP parciais, benchmark Merkle viciado, `live_portico_test` com IP fixo | sim | Parcial: `live_portico_test` usa a variável de ambiente (`test/integration/live_portico_test.go:16-22`); o restante não verificado | Sprints 2a e 4 |

## Notas

- **N1 (teste fraco):** `TestJOSDecoder_Adversarial_BlockDataLongBounds` (`pkg/crc/portico/wire/jos_security_adversarial_test.go:12-37`) aceita qualquer erro. Com `iLen = 0x7FFFFFFF`, o código antigo alocaria 2 GiB e falharia depois por fim de dados, e o teste passaria do mesmo jeito; ele não prova que a rejeição acontece antes da alocação. Proposta: reforçar a asserção para exigir o erro de limite (`out of bounds`). É mudança de teste existente, no sentido de torná-lo mais forte. **Decisão (Q-T0.3-b):** feito agora, na tarefa T0.3.1.
- **N2 (teste parcialmente circular):** ver 3.2.

## Testes executados (evidência)

Ver a saída completa no relatório da T0.3; resumo: `pkg/crc/portico/wire` 11 PASS, `pkg/crc/portico/transport` 2 PASS, `pkg/crc` 16 PASS, `pkg/crc/core` 2 PASS, `pkg/logger` 1 PASS, `pkg/common` 3 PASS; total 35 PASS, 0 FAIL.

## Decisões do desenvolvedor (29/11/2026)

- **Q-T0.3-a:** os erros engolidos pendentes (4.1 e afins) não são divergência normativa nem segurança, logo não entram em quarentena (6.6.1); ficam agendados na sprint que vai tocar o código, sem teste de reprodução agora. **Salvaguarda:** os casos de sucesso falso (`mustSerializeControl` devolvendo `nil`; `RegisterAndBroadcastObject` e `DeleteAndBroadcastObject` devolvendo sucesso quando a serialização do aviso falha) são a primeira tarefa da Sprint 4.
- **Q-T0.3-b:** o reforço de `TestJOSDecoder_Adversarial_BlockDataLongBounds` (nota N1) é feito agora, na T0.3.1.
- **Q-T0.3-c:** cada sprint verifica os itens "não verificado" que têm destino nela.
- **Seção 7 do plano:** os pendentes foram acrescentados às Sprints 2a, 3, 4 (com os sucessos falsos como primeira tarefa), 5, 6, 7 e 12 do `PLANO-HLA-EVOLVED.md`; o reforço da nota N1 saiu da Sprint 4 e foi para a T0.3.1.
