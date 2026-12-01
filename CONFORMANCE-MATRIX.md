# Matriz de conformidade HLA Evolved (IEEE 1516.1-2010)

> **Norma:** interfaces Java oficiais da IEEE 1516.1-2010 em `docs/1516.1-2010_downloads/IEEE1516-2010_Java_API/java/src/hla/rti1516e/`: 150 serviços do `RTIambassador` e 51 callbacks do `FederateAmbassador`, um por linha, com a cláusula da norma. Lista extraída diretamente dos arquivos oficiais. Texto normativo: IEEE 1516.1-2010.
>
> **Ponto de partida (29/11/2026):** o LRC e os SDKs antigos foram removidos (preservados no commit `55bc12d`). As colunas **SDK Java**, **SDK C++** e **LRC** começam vazias (⬜ = a construir) e são preenchidas à medida que cada serviço é implementado de cima para baixo. As colunas do **CRC** registram o que já existe, por leitura estática do código; a Sprint 0 do `PLANO-HLA-EVOLVED.md` as confirma por teste.
>
> Plano associado: `PLANO-HLA-EVOLVED.md`.

## Legenda

| Símbolo | SDK / LRC | CRC |
| :---: | :--- | :--- |
| ⬜ | A construir | — |
| ✅ | Implementado, conforme à norma e testado ponta a ponta | Existe |
| 🟡 | Implementado parcialmente | Existe parcialmente ou com semântica divergente da norma |
| ❌ | — | Ausente |
| ➖ | — | Não se aplica (serviço local do LRC/SDK) |
| ❓ | — | Não determinado por leitura estática; verificar por teste |

† = callback (o RTI chama o federado).

**Colunas do CRC:** *mensagem* = formato do pedido no VAL4, protocolo interno entre o LRC do Valhalla e o CRC (`pkg/common`); *handler* = tratamento e resposta (`pkg/crc/native_dispatch_*.go`) ou envio do callback; *motor* = implementação concreta (`pkg/crc/core`, `domain_service.go`). **Retrato histórico (R11, TM-061):** as colunas de handler e de motor descrevem o motor antigo, que é reescrito do zero a partir da Sprint 3; ficam como registro de como ele se comportava. As T0.4.5 a T0.4.8 ainda registram nelas o resultado dos testes pelo fio ("passa" ou "quarentena"), sem investigar o motor antigo; depois disso, não são mais atualizadas, e a T0.5 não as confere. As colunas da norma (cláusula e serviço) e a de mensagem continuam vivas.

## Resumo do CRC

Serviços e callbacks da norma: 201 (150 + 51).

| Coluna | ✅ | 🟡 | ❌ | ➖ | ❓ |
| :--- | :---: | :---: | :---: | :---: | :---: |
| CRC: mensagem | 37 | 18 | 120 | 26 | 0 |
| CRC: handler | 41 | 12 | 122 | 26 | 0 |
| CRC: motor | 22 | 50 | 103 | 26 | 0 |

## 4. Gerenciamento de Federação

| Cláusula | Serviço | SDK Java | SDK C++ | LRC | CRC: mensagem | CRC: handler | CRC: motor | Observação sobre o CRC |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| 4.2 | `connect` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC: a conexão é a sessão TCP aberta com o preâmbulo `VAL4`; `AlreadyConnected` e `ConnectionFailed` são lançadas pelo LRC (TM-019); testes do CRC, pelo fio: `TestVAL4Session_PreambleRequired` (T0.4.1); destinos dos testes do `connect`: requisito do LRC na Sprint 2a e testes da cláusula 4 da suíte de conformidade na Sprint 0b (R9) |
| 4.3 | `disconnect` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC: fecha a sessão; `NotConnected` e `FederateIsExecutionMember` são lançadas pelo LRC; ao detectar o fim da sessão de um federado ainda na federação, por qualquer motivo (fechamento ordenado, reset ou aborto da conexão, erro de protocolo, falha de escrita), o CRC o trata como federado perdido e faz o resign em nome dele (`pkg/crc/federate_lost.go`; nota da 4.1.5 abaixo da tabela) (TM-019, TM-040); testes do CRC, pelo fio: `TestVAL4Session_EndResignsFederate` (T0.4.1); destinos dos testes do `disconnect` (`NotConnected`, `FederateIsExecutionMember`): requisito do LRC na Sprint 2a e testes da cláusula 4 da suíte de conformidade na Sprint 0b (R9) |
| 4.4 | `connectionLost` † | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | requisito do LRC, não do CRC: quando o federado é perdido, o canal entre ele e o CRC já caiu, e quem o avisa é o LRC do lado dele (o do Portico já faz; o do Valhalla será reconstruído); sem teste no CRC (TM-019, TM-040) |
| 4.5 | `createFederationExecution` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | verificar variantes com MIM próprio e escolha do tempo lógico; o motor não detecta conflito entre módulos (4.1.4.1): funde em silêncio a mesma classe com outro conjunto de atributos, em vez de rejeitar com `InconsistentFDD`; teste em quarentena `TestVAL4Pending_CreateWithConflictingFOMModules` (TM-024, destino Sprint 3); criação sem nenhum módulo FOM (TM-057): a 4.5 exige ao menos um módulo e não nomeia a exceção (omissão da norma); o CRC aceita; o Portico 3.0.0 lança `RTIinternalError` causado por uma `NullPointerException` interna, defeito do Portico e não prática deliberada, por isso não conta para a regra 2; divergência por omissão da norma, decisão pendente do desenvolvedor, destino Sprint 3; o MIM próprio e a implementação de tempo lógico (4.5.1 c e d) não existem na mensagem VAL4 (TM-057, destino Sprint 3) |
| 4.6 | `destroyFederationExecution` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ | confirmado pelo fio: `TestVAL4Exceptions_DestroyFederationExecution` (federação inexistente, federados na federação) (TM-057) |
| 4.7 | `listFederationExecutions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 4.8 | `reportFederationExecutions` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 4.9 | `joinFederationExecution` | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | 🟡 | divergências (TM-022, destino Sprint 3): a mensagem não leva o conjunto opcional de módulos FOM adicionais (4.9.1 d), então o caso de `InconsistentFDD` (4.9.5 e) não é alcançável; o handler rejeita nome do federado vazio (`pkg/crc/native_dispatchers.go:79`), mas pela 4.9.1 a o RTI atribui um nome único quando ele falta, e o motor não atribui nome (`pkg/crc/models.go:203`); nome de federação `""`, `"*"` ou `"auto"` entra na primeira federação existente (`pkg/crc/native_dispatchers.go:90`), comportamento proprietário visto pelo federado; nome vazio: teste em quarentena `TestVAL4Pending_Join_EmptyNameAssignedByRTI` (TM-057, destino Sprint 3) |
| 4.10 | `resignFederationExecution` | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | 🟡 | divergências (TM-040, destino Sprint 3): o byte da `ResignAction` no VAL4 não tem codificação definida e o handler o ignora: nenhuma das seis ações da 4.10.1 é aplicada (`TestVAL4Pending_Resign_ResignActionDeleteObjectsHonored`); o motor só deixa os atributos sem dono, não exclui os objetos do último federado, exigido "regardless of supplied arguments" (`TestVAL4Pending_LastFederate_ResignDeletesObjects`), e não reavalia os pontos de sincronização pendentes (`TestVAL4Pending_Resign_SynchronizationPointCompletes`); lido no código, sem teste: o resign sem join responde sucesso, mas a 4.10.5 declara `FederateNotExecutionMember` (`pkg/crc/native_dispatchers.go`, a confirmar na T0.4.2) |
| 4.11 | `registerFederationSynchronizationPoint` | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | 🟡 | a mensagem não leva o conjunto opcional de federados (4.11.1); rótulo repetido: além do callback 4.12 `synchronizationPointRegistrationFailed`, o handler responde erro (`RTIinternalError`, `pkg/crc/native_dispatchers.go:203`), mas a 4.11 não declara exceção para esse caso (TM-022, destino Sprint 3); o motor não fecha o ponto quando um federado do conjunto sai (4.13; TM-040, destino Sprint 3, `TestFederateLost_SynchronizationPointCompletes`, `TestVAL4Pending_Resign_SynchronizationPointCompletes`); rótulo repetido sem exceção: teste em quarentena `TestVAL4Pending_SyncPoint_RepeatedLabelHasNoException` (TM-057, destino Sprint 3) |
| 4.12 | `synchronizationPointRegistrationSucceeded` † | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ | confirmado pelo fio: `TestVAL4_SyncPoint_RegistrationSucceeded` (T0.4.2, TM-057) |
| 4.12 | `synchronizationPointRegistrationFailed` † | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ | confirmado pelo fio: `TestVAL4_SyncPoint_RepeatedLabelRegistrationFailed` (T0.4.2, TM-057) |
| 4.13 | `announceSynchronizationPoint` † | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | o motor não remove do conjunto de sincronização, de forma efetiva, o federado que sai depois do anúncio (4.13): o ponto não fecha com os restantes (TM-040, destino Sprint 3; testes citados na 4.11); anúncio a quem entra depois do registro: não acontece, teste em quarentena `TestVAL4Pending_SyncPoint_LateJoinerAnnouncedAndSynchronized` (TM-057, destino Sprint 3); anúncio com a tag do registro confirmado pelo fio (`TestVAL4_SyncPoint_RegistrationSucceeded`, `TestVAL4_SyncPoint_TwoFederates_FederationSynchronized`) |
| 4.14 | `synchronizationPointAchieved` | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | 🟡 | sem o indicador opcional de sucesso (4.14.1 b) (TM-040, destino Sprint 3) |
| 4.15 | `federationSynchronized` † | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | 🟡 | sem o conjunto de federados que sincronizaram sem sucesso (4.15.1 b); não é enviado quando o último federado pendente sai por resign ou perda (testes citados na 4.11) (TM-040, destino Sprint 3); dois federados que atingem o ponto recebem o callback: `TestVAL4_SyncPoint_TwoFederates_FederationSynchronized` (T0.4.2, TM-057) |
| 4.16 | `requestFederationSave` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ | no caminho Portico o CRC responde `NOT IMPLEMENTED` explícito |
| 4.17 | `initiateFederateSave` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.18 | `federateSaveBegun` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.19 | `federateSaveComplete` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.19 | `federateSaveNotComplete` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.20 | `federationSaved` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.20 | `federationNotSaved` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.21 | `abortFederationSave` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.22 | `queryFederationSaveStatus` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.23 | `federationSaveStatusResponse` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.24 | `requestFederationRestore` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ | idem |
| 4.25 | `requestFederationRestoreSucceeded` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.25 | `requestFederationRestoreFailed` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.26 | `federationRestoreBegun` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.27 | `initiateFederateRestore` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.28 | `federateRestoreComplete` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.28 | `federateRestoreNotComplete` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.29 | `federationRestored` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.29 | `federationNotRestored` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.30 | `abortFederationRestore` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.31 | `queryFederationRestoreStatus` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 4.32 | `federationRestoreStatusResponse` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |

**4.1.5 (tolerância a falhas; não é serviço, sem linha própria):** 🟡 no CRC (TM-040). Todo término da sessão de um federado ainda na federação segue o mesmo caminho de perda: o CRC faz o resign em nome dele, com a mesma ação do resign explícito (`TestFederateLost_VAL4`, `TestFederateLost_Portico`). Manter essa ação é decisão de cronograma, não de conformidade. Divergências: a diretiva de resign automático não é aplicada (ver 10.2, destino Sprint 8); o `HLAreportFederateLost` do MOM não é enviado (`TestVAL4Pending_LostFederate_ReportFederateLost`, destino Sprint 9); a sincronização não reinicia com os restantes (ver 4.11, destino Sprint 3); os objetos do último federado não são excluídos (ver 4.10, destino Sprint 3). Entrega das TSO até o "last known good logical timestamp": o CRC entrega toda TSO que confirmou antes da perda (`TestFederateLost_AcceptedTSODelivered`); é escolha do Valhalla, mais forte que a norma, e não conta como prova de conformidade.

## 5. Gerenciamento de Declarações

| Cláusula | Serviço | SDK Java | SDK C++ | LRC | CRC: mensagem | CRC: handler | CRC: motor | Observação sobre o CRC |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| 5.2 | `publishObjectClassAttributes` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ | `audit3`: publicação sem validação real nas atualizações; confirmado pelo fio: cada uso soma às publicações anteriores e o conjunto vazio não acrescenta nada (`TestVAL4_Publish_AddsToPreviousPublications`, `TestVAL4_Publish_EmptySetAddsNothing`) (T0.4.3, TM-058) |
| 5.3 | `unpublishObjectClass` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | classe não definida não é rejeitada com `ObjectClassNotDefined`: o motor responde sucesso (`pkg/crc/core/interest_matcher.go:105`); teste em quarentena `TestVAL4Pending_UnpublishObjectClass_Undefined` (TM-025, destino Sprint 4); confirmado pelo fio: sem registro e sem atualização depois do unpublish (`TestVAL4_UnpublishObjectClass_NoRegistration`, `TestVAL4_UnpublishObjectClass_NoLongerUpdates`); a posse dos atributos despublicados não é liberada (5.3.4 e): outro federado ainda vê o federado como dono pela 7.17, teste em quarentena `TestVAL4Pending_UnpublishObjectClass_OwnershipReleased` (T0.4.3, TM-058, destino Sprint 4) |
| 5.3 | `unpublishObjectClassAttributes` | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | 🟡 | o tipo 21 do VAL4 leva uma lista de atributos, mas o handler e o motor a ignoram e despublicam a classe inteira (`pkg/crc/core/interest_matcher.go:105`); a lista não distingue conjunto não informado de conjunto vazio (5.3); decisão do desenvolvedor: o VAL4 terá um tipo de mensagem por método do `RTIambassador` (Sprint 2a, TM-058); sem teste em quarentena, porque o teste só será válido com o tipo novo (6.6.3); destino Sprint 2a (mensagem) e Sprint 4 (handler e motor) |
| 5.4 | `publishInteractionClass` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ | confirmado pelo fio: `TestVAL4_UnpublishInteractionClass_NoSend` (T0.4.3, TM-058) |
| 5.5 | `unpublishInteractionClass` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | classe não definida não é rejeitada com `InteractionClassNotDefined`: o motor responde sucesso (`pkg/crc/core/interest_matcher.go:228`); teste em quarentena `TestVAL4Pending_UnpublishInteractionClass_Undefined` (TM-025, destino Sprint 4); confirmado pelo fio: sem envio depois do unpublish (`TestVAL4_UnpublishInteractionClass_NoSend`) (T0.4.3, TM-058) |
| 5.6 | `subscribeObjectClassAttributes` | ⬜ | ⬜ | ⬜ | ✅ | 🟡 | 🟡 | sem taxa de atualização; defeito (TM-040; destino Sprint 4, TM-058): depois da resposta de sucesso, uma falha interna de serialização na descoberta de recuperação (`DispatchCatchUpDiscovery`, `pkg/crc/domain_service.go`, chamada em `pkg/crc/native_dispatch_declaration.go`) encerra a conexão, e o federado é tratado como perdido, o que a norma não prevê; confirmado pelo fio: descoberta e reflexão, soma às assinaturas anteriores, conjunto vazio sem efeito (`TestVAL4_Subscribe_DiscoverAndReflect`, `TestVAL4_Subscribe_AddsToPreviousSubscriptions`, `TestVAL4_Subscribe_EmptySetAddsNothing`); a reflexão leva também os atributos que o assinante não assinou (`pkg/crc/domain_service.go:292-320`), teste em quarentena `TestVAL4Pending_Subscribe_ReflectsOnlySubscribedAttributes` (T0.4.3, TM-058, destino Sprint 4) |
| 5.6 | `subscribeObjectClassAttributesPassively` | ⬜ | ⬜ | ⬜ | 🟡 | ❌ | ❌ | `Active=false` do tipo 24 é o indicador de assinatura passiva (decisão do desenvolvedor, TM-058); o motor remove a assinatura em vez de mantê-la (`pkg/crc/core/interest_matcher.go:151`); sem os avisos da 5.10 e da 5.11, a passiva deve se comportar como a ativa; teste em quarentena `TestVAL4Pending_SubscribeObjectClassPassively_DiscoversAndReflects` (destino Sprint 4); o tipo próprio do método vem na Sprint 2a (TM-058) |
| 5.7 | `unsubscribeObjectClass` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | classe não definida não é rejeitada com `ObjectClassNotDefined`: o motor responde sucesso (`pkg/crc/core/interest_matcher.go:168`); teste em quarentena `TestVAL4Pending_UnsubscribeObjectClass_Undefined` (TM-025, destino Sprint 4); confirmado pelo fio: sem descoberta e sem reflexão depois do unsubscribe (`TestVAL4_UnsubscribeObjectClass_NoDiscoverNoReflect`) (T0.4.3, TM-058) |
| 5.7 | `unsubscribeObjectClassAttributes` | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | 🟡 | o tipo 25 do VAL4 leva uma lista de atributos, mas o handler e o motor a ignoram e cancelam a assinatura da classe inteira (`pkg/crc/core/interest_matcher.go:168`); a lista não distingue conjunto não informado de conjunto vazio (5.7); decisão do desenvolvedor: o VAL4 terá um tipo de mensagem por método do `RTIambassador` (Sprint 2a, TM-058); sem teste em quarentena, porque o teste só será válido com o tipo novo (6.6.3); destino Sprint 2a (mensagem) e Sprint 4 (handler e motor) |
| 5.8 | `subscribeInteractionClass` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ | confirmado pelo fio: `TestVAL4_SubscribeInteractionClass_Received` (T0.4.3, TM-058) |
| 5.8 | `subscribeInteractionClassPassively` | ⬜ | ⬜ | ⬜ | 🟡 | ❌ | ❌ | `Active=false` do tipo 26 é o indicador de assinatura passiva (decisão do desenvolvedor, TM-058); o motor remove a assinatura em vez de mantê-la (`pkg/crc/core/interest_matcher.go:266`); sem os avisos da 5.12 e da 5.13, a passiva deve se comportar como a ativa; teste em quarentena `TestVAL4Pending_SubscribeInteractionClassPassively_Receives` (destino Sprint 4); o tipo próprio do método vem na Sprint 2a (TM-058) |
| 5.9 | `unsubscribeInteractionClass` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | classe não definida não é rejeitada com `InteractionClassNotDefined`: o motor responde sucesso (`pkg/crc/core/interest_matcher.go:361`); teste em quarentena `TestVAL4Pending_UnsubscribeInteractionClass_Undefined` (TM-025, destino Sprint 4); confirmado pelo fio: sem recebimento depois do unsubscribe (`TestVAL4_UnsubscribeInteractionClass_NotReceived`) (T0.4.3, TM-058) |
| 5.10 | `startRegistrationForObjectClass` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 5.11 | `stopRegistrationForObjectClass` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 5.12 | `turnInteractionsOn` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 5.13 | `turnInteractionsOff` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |

## 6. Gerenciamento de Objetos

| Cláusula | Serviço | SDK Java | SDK C++ | LRC | CRC: mensagem | CRC: handler | CRC: motor | Observação sobre o CRC |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| 6.2 | `reserveObjectInstanceName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.3 | `objectInstanceNameReservationSucceeded` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.3 | `objectInstanceNameReservationFailed` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.4 | `releaseObjectInstanceName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.5 | `reserveMultipleObjectInstanceName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.6 | `multipleObjectInstanceNameReservationSucceeded` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.6 | `multipleObjectInstanceNameReservationFailed` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.7 | `releaseMultipleObjectInstanceName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.8 | `registerObjectInstance` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | registro com nome não reservado é aceito, em vez de `ObjectInstanceNameNotReserved` (`pkg/crc/models.go:352`); teste em quarentena `TestVAL4Pending_RegisterObjectInstance_NameNotReserved` (TM-026, destino Sprint 4); confirmado pelo fio: nome único criado pelo RTI e handle uniforme (`TestVAL4_Register_RTIAssignsUniqueNames`) (T0.4.4, TM-060) |
| 6.9 | `discoverObjectInstance` † | ⬜ | ⬜ | ⬜ | 🟡 | ✅ | 🟡 | sem o federado produtor opcional (6.9.1 d; T2a.0c); confirmado pelo fio: handle, classe e nome (`TestVAL4_Register_RTIAssignsUniqueNames`); divergências em quarentena (T0.4.4, TM-060, destino Sprint 4): descoberta por atributo assinado que ninguém possui (6.9.3 d, `TestVAL4Pending_Discover_RequiresSubscribedAttributeOwnedByAnother`); a descoberta de recuperação manda ao federado os objetos que ele mesmo registrou e repete a descoberta de objetos já conhecidos (6.9.3 e; `TestVAL4Pending_Discover_NotOwnObjects`, `TestVAL4Pending_Discover_KnownObjectNotDiscoveredAgain`); a classe descoberta é a registrada, e não a superclasse assinada mais próxima (5.6, `TestVAL4Pending_Discover_ClosestSubscribedSuperclass`) |
| 6.10 | `updateAttributeValues` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | variante com tempo (TSO) existe no motor; atributo não definido responde `AttributeNotOwned`, em vez de `AttributeNotDefined` (`pkg/crc/domain_service.go:228`); teste em quarentena `TestVAL4Pending_UpdateAttributeValues_AttributeNotDefined` (TM-026, destino Sprint 4); pelo VAL4 direto (não pela API da norma), uma raiz Merkle não nula no cabeçalho que difere da calculada pelo CRC faz a atualização ser recusada com `RTIinternalError` ("hla crc: client-supplied merkle root does not match authoritative object state"); a 6.10 não prevê essa recusa; sai com a remoção do Merkle (R8, T2a.0a); sem teste em quarentena, porque o teste precisaria do campo do cabeçalho que a remoção apaga (6.6.3) (TM-042); confirmado pelo fio: `AttributeNotOwned` para quem conhece o objeto sem possuir o atributo (`TestVAL4_Update_KnownObjectAttributeOwnedByAnother`, `audit3` 3.4); um atributo publicado depois do registro, sem dono, é aceito na atualização (`audit3` 3.6); teste em quarentena `TestVAL4Pending_Update_PublishedButUnownedAttribute` (T0.4.4, TM-060, destino Sprint 7) |
| 6.11 | `reflectAttributeValues` † | ⬜ | ⬜ | ⬜ | 🟡 | ✅ | 🟡 | o VAL4 não leva o tipo de ordem enviado e recebido, o tipo de transporte, o designador de retração, as regiões enviadas nem o federado produtor (argumentos opcionais incluídos, 6.11.1; T2a.0c); confirmado pelo fio: tag e timestamp entregues, sem reflexão em quem atualizou (`TestVAL4_Update_TagReachesReflect_UpdaterExcluded`, `TestVAL4_Update_TimestampReachesReflect`) (T0.4.4, TM-060); a reflexão leva também os atributos que o assinante não assinou (5.6; `TestVAL4Pending_Subscribe_ReflectsOnlySubscribedAttributes`, T0.4.3, TM-058, destino Sprint 4) |
| 6.12 | `sendInteraction` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | parâmetro não definido é aceito, em vez de `InteractionParameterNotDefined` (`pkg/crc/domain_service.go:385`); teste em quarentena `TestVAL4Pending_SendInteraction_ParameterNotDefined` (TM-026, destino Sprint 4); confirmado pelo fio: parâmetros e tag entregues, sem recebimento em quem enviou, e o timestamp em ordem de recebimento (`TestVAL4_Send_TagAndParameters_SenderExcluded`, `TestVAL4_Send_TimestampReachesReceive`) (T0.4.4, TM-060); a entrega em ordem de tempo (TSO) é da T0.4.6 |
| 6.13 | `receiveInteraction` † | ⬜ | ⬜ | ⬜ | 🟡 | ✅ | 🟡 | o VAL4 não leva o tipo de ordem enviado e recebido, o tipo de transporte, o designador de retração, as regiões enviadas nem o federado produtor (argumentos opcionais incluídos, 6.13.1; T2a.0c); confirmado pelo fio: classe, parâmetros, tag e timestamp (`TestVAL4_Send_TagAndParameters_SenderExcluded`, `TestVAL4_Send_TimestampReachesReceive`); a classe recebida é a enviada, com todos os parâmetros, e não a superclasse assinada mais próxima só com os parâmetros dela (5.8); teste em quarentena `TestVAL4Pending_Receive_ClosestSubscribedSuperclassAndItsParameters` (T0.4.4, TM-060, destino Sprint 4) |
| 6.14 | `deleteObjectInstance` | ⬜ | ⬜ | ⬜ | 🟡 | ✅ | 🟡 | a variante com timestamp não existe na mensagem (6.14.1 c; T2a.0c); confirmado pelo fio: `DeletePrivilegeNotHeld` para quem conhece o objeto sem o privilégio (`audit3` 3.5), objeto desconhecido para quem o excluiu e handle não reutilizado (`TestVAL4_Delete_KnownObjectWithoutPrivilege`, `TestVAL4_Delete_NoLongerKnown_HandleNotReused`); o remove só chega a quem assina a classe naquele momento, e não a todos os que conhecem o objeto; teste em quarentena `TestVAL4Pending_Remove_ReachesFederatesThatKnowTheObject` (T0.4.4, TM-060, destino Sprint 4) |
| 6.15 | `removeObjectInstance` † | ⬜ | ⬜ | ⬜ | 🟡 | ✅ | 🟡 | o VAL4 não leva o tipo de ordem enviado e recebido, o timestamp, o designador de retração nem o federado produtor (6.15.1; T2a.0c); confirmado pelo fio: tag entregue, sem remove em quem excluiu (`TestVAL4_Delete_RemoveWithTag_DeleterExcluded`) (T0.4.4, TM-060); o remove não chega a quem conhece o objeto sem assinar a classe (quarentena citada na 6.14) |
| 6.16 | `localDeleteObjectInstance` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.17 | `attributesInScope` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.18 | `attributesOutOfScope` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.19 | `requestAttributeValueUpdate` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.20 | `provideAttributeValueUpdate` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.21 | `turnUpdatesOnForObjectInstance` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.22 | `turnUpdatesOffForObjectInstance` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.23 | `requestAttributeTransportationTypeChange` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.24 | `confirmAttributeTransportationTypeChange` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.25 | `queryAttributeTransportationType` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.26 | `reportAttributeTransportationType` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.27 | `requestInteractionTransportationTypeChange` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.28 | `confirmInteractionTransportationTypeChange` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.29 | `queryInteractionTransportationType` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 6.30 | `reportInteractionTransportationType` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |

## 7. Gerenciamento de Propriedade (Ownership)

| Cláusula | Serviço | SDK Java | SDK C++ | LRC | CRC: mensagem | CRC: handler | CRC: motor | Observação sobre o CRC |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| 7.2 | `unconditionalAttributeOwnershipDivestiture` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | objeto desconhecido responde `AttributeNotOwned`, em vez de `ObjectInstanceNotKnown` (`pkg/crc/core/ownership.go:94`); teste em quarentena `TestVAL4Pending_UnconditionalDivestiture_ObjectNotKnown` (TM-026, destino Sprint 7); confirmado pelo fio: o atributo fica sem dono e o federado não o atualiza mais (`TestVAL4_UnconditionalDivestiture_AttributeBecomesUnowned`) (T0.4.5, TM-062) |
| 7.3 | `negotiatedAttributeOwnershipDivestiture` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.4 | `requestAttributeOwnershipAssumption` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.5 | `requestDivestitureConfirmation` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.6 | `confirmDivestiture` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.7 | `attributeOwnershipAcquisitionNotification` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ | o VAL4 não tem mensagem para o callback (T2a.0c); a aquisição só se observa pelo fio pela 7.17 e pelo update do novo dono (`TestVAL4_Acquisition_AfterDivestiture_NewOwner`); sem teste em quarentena (6.6.3) (T0.4.5, TM-062) |
| 7.8 | `attributeOwnershipAcquisition` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | `audit3`: bypass em atributos não possuídos; objeto desconhecido é aceito, em vez de `ObjectInstanceNotKnown` (`pkg/crc/core/ownership.go:116`), e atributo já possuído por outro devolve erro, em vez de negociar com o dono (TM-026); teste em quarentena `TestVAL4Pending_AttributeOwnershipAcquisition_ObjectNotKnown` (TM-026, destino Sprint 7); confirmado pelo fio: aquisição de atributo sem dono por quem o publica, observada pela 7.17 e pelo update do novo dono (`TestVAL4_Acquisition_AfterDivestiture_NewOwner`); em quarentena (T0.4.5, TM-062, destino Sprint 7): atributo de outro dono que não está desinvestindo recebe exceção, em vez de ficar pendente (`TestVAL4Pending_Acquisition_OwnedByAnother_RequestPending`; o pedido de liberação 7.11 não tem mensagem no VAL4); sem `FederateOwnsAttributes` (7.8.5 c, `TestVAL4Pending_Acquisition_AlreadyOwned_FederateOwnsAttributes`); sem `ObjectClassNotPublished` e `AttributeNotPublished` (7.8.5 b e a, `TestVAL4Pending_Acquisition_ObjectClassNotPublished`, `TestVAL4Pending_Acquisition_AttributeNotPublished`) |
| 7.9 | `attributeOwnershipAcquisitionIfAvailable` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.10 | `attributeOwnershipUnavailable` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.11 | `requestAttributeOwnershipRelease` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.12 | `attributeOwnershipReleaseDenied` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.13 | `attributeOwnershipDivestitureIfWanted` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.14 | `cancelNegotiatedAttributeOwnershipDivestiture` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.15 | `cancelAttributeOwnershipAcquisition` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.16 | `confirmAttributeOwnershipAcquisitionCancellation` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 7.17 | `queryAttributeOwnership` | ⬜ | ⬜ | ⬜ | ✅ | 🟡 | 🟡 | resposta **síncrona**; a norma entrega o resultado por callback; objeto desconhecido responde como atributo sem dono, em vez de `ObjectInstanceNotKnown` (`pkg/crc/core/ownership.go:144`); teste em quarentena `TestVAL4Pending_QueryAttributeOwnership_ObjectNotKnown` (TM-026, destino Sprint 7); confirmado pelo fio: o dono informado é o federado que registrou (`TestVAL4_QueryOwnership_RegisteringFederateOwns`) (T0.4.5, TM-062) |
| 7.18 | `informAttributeOwnership` † | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | ✅ | hoje é resposta síncrona (`AttributeOwnershipResponse`); o dono informado pela resposta está certo (`TestVAL4_QueryOwnership_RegisteringFederateOwns`, `TestVAL4_UnconditionalDivestiture_AttributeBecomesUnowned`) (T0.4.5, TM-062) |
| 7.18 | `attributeIsNotOwned` † | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | ✅ | idem; o dono informado pela resposta está certo (`TestVAL4_QueryOwnership_RegisteringFederateOwns`, `TestVAL4_UnconditionalDivestiture_AttributeBecomesUnowned`) (T0.4.5, TM-062) |
| 7.18 | `attributeIsOwnedByRTI` † | ⬜ | ⬜ | ⬜ | 🟡 | 🟡 | ✅ | idem |
| 7.19 | `isAttributeOwnedByFederate` | ⬜ | ⬜ | ⬜ | 🟡 | ✅ | ✅ | sem tipo próprio no VAL4: respondido pelo tipo 80 da 7.17, comparando o dono com o próprio federado; par a separar na T2a.0c; confirmado pelo fio (`TestVAL4_QueryOwnership_RegisteringFederateOwns`) (T0.4.5, TM-062) |

## 8. Gerenciamento de Tempo

| Cláusula | Serviço | SDK Java | SDK C++ | LRC | CRC: mensagem | CRC: handler | CRC: motor | Observação sobre o CRC |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| 8.2 | `enableTimeRegulation` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | tempo em `double`; com um avanço de tempo em curso, o motor habilita a regulação em vez de lançar `InTimeAdvancingState` (`pkg/crc/core/time_manager.go:201`); teste em quarentena `TestVAL4Pending_EnableTimeRegulation_InTimeAdvancingState` (TM-029, destino Sprint 6) |
| 8.3 | `timeRegulationEnabled` † | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 8.4 | `disableTimeRegulation` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 8.5 | `enableTimeConstrained` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 8.6 | `timeConstrainedEnabled` † | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 8.7 | `disableTimeConstrained` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 8.8 | `timeAdvanceRequest` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ | tempo em `double`; `HLAinteger64Time` não suportado |
| 8.9 | `timeAdvanceRequestAvailable` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.10 | `nextMessageRequest` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 8.11 | `nextMessageRequestAvailable` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.12 | `flushQueueRequest` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 8.13 | `timeAdvanceGrant` † | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ | o watchdog anti-stall (`pkg/crc/watchdog.go`) vem desligado por padrão desde a T0.4.0.10.5a.2.2: com o padrão, um regulador parado continua segurando o avanço dos outros (`TestSilentRegulator_HoldsTimeAdvance`, 8.1.5); ativado pela opção `WithAntiStall` do `NewServer`, que é do operador e fora da norma, ele concede além do GALT sem resign (TM-040, TM-041); ✅ por leitura do código, a confirmar por teste na T0.4.6 |
| 8.14 | `enableAsynchronousDelivery` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.15 | `disableAsynchronousDelivery` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.16 | `queryGALT` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.17 | `queryLogicalTime` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.18 | `queryLITS` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.19 | `modifyLookahead` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.20 | `queryLookahead` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.21 | `retract` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.22 | `requestRetraction` † | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.23 | `changeAttributeOrderType` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 8.24 | `changeInteractionOrderType` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |

## 9. Gerenciamento de Distribuição de Dados (DDM)

| Cláusula | Serviço | SDK Java | SDK C++ | LRC | CRC: mensagem | CRC: handler | CRC: motor | Observação sobre o CRC |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| 9.2 | `createRegion` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | `audit3` 3.7: ignora as dimensões; dimensão desconhecida não é rejeitada com `InvalidDimensionHandle` (`pkg/crc/models.go:531`); teste em quarentena `TestVAL4Pending_CreateRegion_InvalidDimensionHandle` (TM-030, destino Sprint 5) |
| 9.3 | `commitRegionModifications` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.4 | `deleteRegion` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.5 | `registerObjectInstanceWithRegions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.6 | `associateRegionsForUpdates` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ | peça central do DDM da norma |
| 9.7 | `unassociateRegionsForUpdates` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.8 | `subscribeObjectClassAttributesWithRegions` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | uma região só, sem pares atributos/regiões; achados da TM-059 (destino Sprint 5; testes pelo fio na T0.4.7, só pelo caminho da norma): (a) a região usa intervalos fechados (`pkg/crc/core/morton.go:193-195` e `:229-240`), e a 9.1.4 define `[lower, upper)`; (b) quem assina com região descobre qualquer instância da classe, sem considerar a região (`pkg/crc/core/interest_matcher.go:309-315`); (c) a atualização comum (tipo 42) não considera as assinaturas com região (`pkg/crc/domain_service.go:292-299`); (d) o casamento é de ponto em caixa, não de sobreposição de regiões (a 9.6 não existe) |
| 9.8 | `subscribeObjectClassAttributesPassivelyWithRegions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.9 | `unsubscribeObjectClassAttributesWithRegions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.10 | `subscribeInteractionClassWithRegions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.10 | `subscribeInteractionClassPassivelyWithRegions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.11 | `unsubscribeInteractionClassWithRegions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.12 | `sendInteractionWithRegions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 9.13 | `requestAttributeValueUpdateWithRegions` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |

## 10. Serviços de Suporte

| Cláusula | Serviço | SDK Java | SDK C++ | LRC | CRC: mensagem | CRC: handler | CRC: motor | Observação sobre o CRC |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :--- |
| 10.2 | `getAutomaticResignDirective` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ | a diretiva não existe no CRC: o switch Automatic Resign Action do FDD (1516.2-2010 4.12) é ignorado, e o resign em nome do federado perdido não a aplica (4.1.5); teste em quarentena `TestVAL4Pending_LostFederate_AutomaticResignDirectiveDeletesObjects` (TM-040, destino Sprint 8) |
| 10.3 | `setAutomaticResignDirective` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ | idem 10.2 |
| 10.4 | `getFederateHandle` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.5 | `getFederateName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.6 | `getObjectClassHandle` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 10.7 | `getObjectClassName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.8 | `getKnownObjectClassHandle` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.9 | `getObjectInstanceHandle` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.10 | `getObjectInstanceName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.11 | `getAttributeHandle` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | classe desconhecida responde `NameNotFound`, em vez de `InvalidObjectClassHandle` (`pkg/crc/core/omt_registry.go:793`); teste em quarentena `TestVAL4Pending_GetAttributeHandle_InvalidObjectClassHandle` (TM-030, destino Sprint 8) |
| 10.12 | `getAttributeName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.13 | `getUpdateRateValue` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.14 | `getUpdateRateValueForAttribute` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.15 | `getInteractionClassHandle` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 10.16 | `getInteractionClassName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.17 | `getParameterHandle` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | interação desconhecida responde `NameNotFound`, em vez de `InvalidInteractionClassHandle` (`pkg/crc/core/omt_registry.go:813`); teste em quarentena `TestVAL4Pending_GetParameterHandle_InvalidInteractionClassHandle` (TM-030, destino Sprint 8) |
| 10.18 | `getParameterName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.19 | `getOrderType` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.20 | `getOrderName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.21 | `getTransportationTypeHandle` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.22 | `getTransportationTypeName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.23 | `getAvailableDimensionsForClassAttribute` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.24 | `getAvailableDimensionsForInteractionClass` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.25 | `getDimensionHandle` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | ✅ |  |
| 10.26 | `getDimensionName` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.27 | `getDimensionUpperBound` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | 🟡 | os dados existem no motor (OMT, federados ou instâncias); faltam mensagem e handler (verificar) |
| 10.28 | `getDimensionHandleSet` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.29 | `getRangeBounds` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.30 | `setRangeBounds` | ⬜ | ⬜ | ⬜ | ✅ | ✅ | 🟡 | `audit3` 3.7: handles 0..3; sem commit; região de outro federado é aceita, em vez de `RegionNotCreatedByThisFederate` (`pkg/crc/models.go:565`); teste em quarentena `TestVAL4Pending_SetRangeBounds_RegionNotCreatedByThisFederate` (TM-030, destino Sprint 5); limites acima de 2^21 − 1 são truncados em silêncio pela codificação Morton (`pkg/crc/core/morton.go:31`), e o casamento com a atualização espacial erra nos dois sentidos (TM-059); o limite superior não é conferido contra o limite da dimensão no FOM, e o limite inferior igual ao superior é aceito, em vez de `InvalidRangeBound` (10.30.3 h e i; `pkg/crc/models.go:573`); testes pelo fio na T0.4.7 (TM-059, destino Sprint 5) |
| 10.31 | `normalizeFederateHandle` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.32 | `normalizeServiceGroup` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.33 | `enableObjectClassRelevanceAdvisorySwitch` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.34 | `disableObjectClassRelevanceAdvisorySwitch` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.35 | `enableAttributeRelevanceAdvisorySwitch` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.36 | `disableAttributeRelevanceAdvisorySwitch` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.37 | `enableAttributeScopeAdvisorySwitch` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.38 | `disableAttributeScopeAdvisorySwitch` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.39 | `enableInteractionRelevanceAdvisorySwitch` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.40 | `disableInteractionRelevanceAdvisorySwitch` | ⬜ | ⬜ | ⬜ | ❌ | ❌ | ❌ |  |
| 10.41 | `evokeCallback` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.42 | `evokeMultipleCallbacks` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.43 | `enableCallbacks` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `disableCallbacks` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getAttributeHandleFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getAttributeHandleSetFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getAttributeHandleValueMapFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getAttributeSetRegionSetPairListFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getDimensionHandleFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getDimensionHandleSetFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getFederateHandleFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getFederateHandleSetFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getInteractionClassHandleFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getObjectClassHandleFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getObjectInstanceHandleFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getParameterHandleFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getParameterHandleValueMapFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getRegionHandleSetFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getTransportationTypeHandleFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getHLAversion` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |
| 10.44 | `getTimeFactory` | ⬜ | ⬜ | ⬜ | ➖ | ➖ | ➖ | local ao LRC/SDK, não envolve o CRC |

## MOM: Management Object Model (exigido do RTI)

A norma exige que o RTI publique e atenda os objetos e interações de gerenciamento definidos em `docs/1516.1-2010_downloads/HLAstandardMIM.xml` (árvore `HLAmanager`: objetos da federação e dos federados, interações de relatório, requisição, ajuste e serviço). Não há API própria: os federados usam os serviços normais de publicação, assinatura e interação sobre essas classes.

| Item | CRC |
| :--- | :---: |
| Classes de objeto MOM (`HLAmanager.HLAfederation`, `HLAmanager.HLAfederate` e atributos) mantidas pelo RTI | ❌ |
| Interações MOM (`HLAreport`, `HLArequest`, `HLAadjust`, `HLAservice` e subclasses) | ❌ |
| Carga automática do MIM na criação da federação | ❓ |
| Interação `HLAreportFederateLost` enviada a cada federado perdido, antes do resign em nome dele (4.1.5); teste em quarentena `TestVAL4Pending_LostFederate_ReportFederateLost` (TM-040, destino Sprint 9) | ❌ |

Nenhuma referência a `HLAmanager` foi encontrada no código do CRC.

## Pacotes de apoio da API oficial (todos a construir no SDK)

| Pacote / tipo oficial | Observação |
| :--- | :--- |
| `RtiFactory`: `getRtiAmbassador`, `getEncoderFactory`, `rtiName`, `rtiVersion` | |
| Handles, conjuntos, mapas e fábricas | opacos ao federado; valor interno só no adaptador |
| `encoding` (30 tipos) | layout de bytes da IEEE 1516.2-2010; codificadores disponíveis no FedProClient (`client_evolved`) |
| `time` (6 tipos: `HLAfloat64Time`, `HLAinteger64Time`, intervalos e fábricas; `LogicalTime` na raiz) | o motor do CRC hoje usa só `double`; implementações disponíveis no FedProClient |
| `exceptions` (110 exceções) | |

## Sobrando no CRC: fora da norma

Nada disto pode ser visível ao federado. Remover ou manter estritamente interno:

| Item | Onde | Ação proposta |
| :--- | :--- | :--- |
| `NativeMsgSetMetricBounds` (coordenadas ECEF) | `pkg/common`, `pkg/crc` | Remover (T5.1a, R10); o DDM passa a receber só regiões e extensões da norma |
| `NativeMsgUpdateAttributesSpatial` (x, y, z por atualização) | `pkg/common`, `pkg/crc` | Remover; o motor calcula a sobreposição das regiões pela 9.1.4 (R10, T5.1a). Até lá (TM-059): a conversão métrica para a grade de cerca de 9,5 m faz um ponto até cerca de 4,8 m fora da região contar como dentro, e pontos além de ±10.000 km são levados à borda da grade e contam como dentro das regiões que a tocam |
| Árvore Merkle: `NativeMsgGetMerkleProof`, raiz no cabeçalho VAL4, recusa por raiz divergente, `FederationStateTree` e auditoria por objeto | `pkg/common`, `pkg/crc` | Remover inteira (R8, TM-042): tarefas T2a.0a e T2a.0b |
| `NativeMsgHeartbeat` | `pkg/common`, `pkg/crc` | Só como mecanismo interno do protocolo |
| Gateway Web em JSON e `web_dashboard.html` | `pkg/crc/web_*` | Decisão R7 do plano: remover o acesso de federados na T2a.0e (Sprint 2a, antecipada pela R11); o painel fica só para operação, somente leitura, e lê pela fronteira do motor, pelas métricas da A8 e, a partir da Sprint 9, pelo MOM |
| Protocolo VAL4 | `pkg/common`, `pkg/crc/native_*` | Decisão A1 do plano |

## Caminho Portico

O CRC também atende federados Portico pelo protocolo JOS, usando o mesmo motor (decisão A4 do plano). Essa rota não faz parte desta matriz. Save/Restore e mensagens de controle não tratadas respondem `NOT IMPLEMENTED` explicitamente.
