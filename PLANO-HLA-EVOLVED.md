# Plano de trabalho: Valhalla 100% aderente ao HLA Evolved (IEEE 1516-2010)

> Documento de passagem de contexto para o assistente que vai executar o trabalho.
> Leia antes, nesta ordem: `claude.md` (diretiva obrigatória), este plano (em especial a seção 6, protocolo de execução), `CONFORMANCE-MATRIX.md`.
>
> **Norma:**
> - Textos normativos (consultar por seção, nunca ler inteiros; extrair páginas com `pdftotext -f <página> -l <página>`; só as capas saem ilegíveis):
>   - IEEE Std 1516.1-2010, Federate Interface Specification (378 páginas; texto não incluído no repositório): semântica de todos os serviços, callbacks e do MOM
>   - IEEE Std 1516.2-2010, Object Model Template (OMT) Specification (112 páginas; texto não incluído no repositório): estrutura e fusão de FOMs, tipos de dados e regras de codificação
> - Arquivos oficiais em `docs/1516.2-2010_downloads/`: esquemas `IEEE1516-OMT-2010.xsd` e `IEEE1516-DIF-2010.xsd`, FOM e SOM de exemplo (Restaurant)
> - Arquivos oficiais em `docs/1516.1-2010_downloads/`:
>   - `IEEE1516-2010_Java_API/java/src/hla/rti1516e/`: API Java oficial (150 serviços, 51 callbacks; pacotes `encoding`, `time`, `exceptions`)
>   - `IEEE1516-2010_C++_API/cpp/src/RTI/`: headers C++ oficiais
>   - `HLAstandardMIM.xml`: modelo do MOM
>   - `IEEE1516-FDD-2010.xsd`: esquema do FDD
>   - `hla1516e.wsdl`: API de Web Services da norma
>
> Quando a semântica de um serviço não puder ser deduzida das interfaces nem do texto, perguntar ao desenvolvedor.

---

## 1. Ponto de partida (29/11/2026)

- **Existe:** o CRC (`cmd/valhalla-crc`, `pkg/crc`, `pkg/crc/core`, `pkg/crc/portico`), com motor próprio (Euler Tour, bitsets, Morton, SSZ, árvore Merkle (sai pela R8), gerenciador de tempo, ownership incondicional), protocolo nativo VAL4 com serializador SSZ, gateway Portico (JOS) e gateway Web em JSON. Pacotes de apoio: `pkg/common`, `pkg/logger`, `pkg/metamodel` (parser de FOM modular de 2010).
- **Não existe:** LRC e SDKs. Foram removidos e serão reconstruídos. A versão antiga, os documentos antigos e os testes de integração que usavam o LRC antigo estão no commit `55bc12d`.
- **Cobertura do CRC hoje:** cerca de 50 dos 201 serviços e callbacks da norma (ver `CONFORMANCE-MATRIX.md`). Nada do MOM.

## 2. Regra de precedência (decisão do desenvolvedor)

1. **A norma manda.** Nesta fase, IEEE 1516-2010, 1516.1-2010 e 1516.2-2010 (HLA Evolved). O Valhalla deve ser 100% aderente em toda interface vista pelo federado: pacotes, classes, métodos, assinaturas, tipos, exceções e semântica.
2. **Onde a norma for omissa**, seguir a prática dos principais fabricantes de RTI (por exemplo, Pitch e MAK). Cada decisão tomada por esta regra é registrada no `TECHNICAL-MEMORY.md`, com a lacuna da norma e a fonte da prática.
3. **Só depois disso** vale a preferência do Valhalla, e apenas dentro do motor do CRC.

Consequências:
- **Somente a API do HLA Evolved** (`hla.rti1516e` em Java, headers `RTI/` em C++) nesta fase. O HLA-4 é a fase seguinte (seção 9).
- **Nada proprietário visível ao federado:** nenhum método, sobrecarga, parâmetro, tipo, pacote auxiliar ou "extensão Valhalla". Nenhum SDK C, API Go ou SDK Web próprio como produto.
- O motor próprio (Euler Tour, bitsets, SSZ) existe apenas dentro do CRC e do LRC, atrás de chamadas agnósticas.
- Federados, exemplos e SDKs antigos do próprio projeto (inclusive `cert/`, que está no repositório `valhalla-legacy`) não são restrição.

## 3. Regras de trabalho (resumo do `claude.md`)

- TDD estrito: o teste nasce da norma (interfaces oficiais e texto da 1516.1-2010), falha primeiro (Red), depois vem o código (Green), depois a refatoração.
- Testes adversariais além do caminho feliz: buffers truncados, contagens infladas, handles estranhos, chamadas fora de ordem, concorrência. Proibido teste circular.
- **Nunca** enfraquecer um teste para ele passar. Todos os testes existentes do CRC continuam passando, exceto os que testam algo removido por este plano (removidos junto, com registro no `TECHNICAL-MEMORY.md`).
- Proibido stub silencioso. Método da norma ainda não implementado lança a exceção declarada pela norma para aquele método (em geral `RTIinternalError`) com a mensagem `NOT IMPLEMENTED`, e é marcado `// NOT IMPLEMENTED: Planned for future release`. Nunca retornar sucesso falso nem fabricar callback.
- Evidência obrigatória ao fim de cada tarefa: `go vet ./...`, `go test -race -count=1 ./...`, `scripts\test-all.bat` e, quando houver Java/C++, o build e os testes deles, com a saída mostrada.
- Cada teste cita a cláusula da IEEE 1516.1-2010 ou da IEEE 1516.2-2010 que verifica.
- Commits: o assistente faz os commits somente na main, somente depois da aprovação explícita do desenvolvedor para cada tarefa, e apenas com os arquivos da tarefa. Nunca faz push; o push é do desenvolvedor.
- **Todo o software em inglês:** nomes, comentários, mensagens de log e de erro, textos e nomes de testes, saídas e cabeçalhos de scripts e ferramentas, e as palavras-chave da quarentena (`Clause:` e `Target:`). Os documentos de gestão (`PLANO-HLA-EVOLVED.md`, `TECHNICAL-MEMORY.md` e `sprints/`) continuam em português. A `CONFORMANCE-MATRIX.md` é o documento público de evidência, apontado pela landing page, e passa a ser em inglês na T0.5; até lá, continua em português (TM-063). O código anterior à regra é traduzido na T0.4.0.10 da Sprint 0, e o `test-all` passa a impedir português no código.
- **Referências nos documentos:** documentos versionados não citam o sistema de arquivos do desenvolvedor (nem caminhos locais, como `../hla-rti-docs/...` ou `C:\...`, nem nomes de PDFs locais). As normas são citadas pela identificação (por exemplo, "IEEE Std 1516.1-2010, Federate Interface Specification; texto não incluído no repositório"), os outros trabalhos por título e autor, e os arquivos do repositório pelo caminho no repositório (TM-063).

## 4. Arquitetura alvo

```
Federado (código do usuário, Java ou C++)
        │  chama apenas a API oficial do HLA Evolved
        ▼
SDK                                          hla.rti1516e (Java) / RTI/ (C++)
 ├─ API oficial                              arquivos da IEEE, sem modificação
 ├─ Tipos de apoio (do FedProClient)         codificadores, tempo lógico, handles, conjuntos, mapas
 └─ RTIambassador + callbacks (do Valhalla)  fachada dos 150 serviços e entrega ao FederateAmbassador,
        │                                    escritos para a DLL
        │  ponte C estritamente interna (FFM ou JNA)
        ▼
LRC (DLL em Go)                               sessão, correlação pedido/resposta, fila de callbacks,
        │                                     HLA_EVOKED / HLA_IMMEDIATE, timeouts, limites
        │  VAL4 com SSZ (protocolo interno)
        ▼
CRC
 ├─ Mensagem   formato do pedido no VAL4
 ├─ Handler    valida, chama o domínio, responde ou envia callbacks
 └─ Motor      implementação concreta e soberana (Euler Tour, bitsets)
```

As chamadas acima do motor são agnósticas e iguais às de qualquer RTI conforme. Exemplo: `setRangeBounds` e `associateRegionsForUpdates` chegam ao motor só com dados da norma; ali o motor calcula a sobreposição das regiões pela regra da 9.1.4.

### Receita para cada serviço (de cima para baixo)

1. Teste no SDK, escrito a partir da interface oficial e da cláusula da norma (Red).
2. Descer camada por camada até onde o serviço para (ver `CONFORMANCE-MATRIX.md`): backend do SDK → ponte → LRC → mensagem → handler → motor. Cada camada com seus próprios testes, inclusive adversariais.
3. Teste de integração ponta a ponta SDK → LRC → CRC real (Green).
4. Atualizar a linha do serviço na matriz.

## 5. Decisões

### Resolvidas

| # | Decisão |
| :--- | :--- |
| R1 | **HLA Evolved primeiro.** Somente a API `hla.rti1516e` / `RTI/` de 2010 nesta fase. HLA-4 na fase seguinte, reaproveitando o mesmo CRC e o mesmo LRC. |
| R2 | **Licença das interfaces oficiais:** os arquivos concedem licença livre de royalties para copiar, distribuir e criar derivados, com a atribuição obrigatória "Reprinted with permission from IEEE 1516.1(TM)-2010". |
| R3 | Sem SDK C, sem API Go e sem extensões proprietárias como produto. |
| R4 | **Protocolo LRC ↔ CRC:** VAL4, interno, codificado em SSZ (Simple Serialize), com implementação do Valhalla. Motivo do SSZ: usar uma especificação pública de serialização, com implementações independentes, em vez de um formato próprio (TM-049). A norma não padroniza esse protocolo; ele nunca é visível ao federado. O CRC continua atendendo fluxos separados no mesmo mecanismo de dialetos (VAL4 e Portico/JOS). |
| R5 | **LRC único em Go**, compilado como biblioteca nativa, para não reimplementar o SSZ em cada linguagem. A ponte C entre o backend do SDK e o LRC é **estritamente interna**: não distribuída como header público, não documentada como API. |
| R6 | **SDK em meio-termo:** do FedProClient da Pitch (`github.com/Pitch-Technologies/FedProClient`, Apache 2.0, versão Evolved em `java/client_evolved` e `cpp` com a API `HLA_1516-2010`) aproveitam-se **somente** as implementações que dependem das regras da norma e não conversam com a rede: os codificadores (`encoders/`), o tempo lógico (`time/`) e os handles, conjuntos, mapas e infos suplementares (classes `*Impl` hoje dentro de `ClientConverter`, a extrair para pacote próprio, descartando a conversão para protobuf). **São do Valhalla**, escritos do zero para a DLL: a `RtiFactory`, a classe concreta do `RTIambassador` (os 150 serviços), a entrega de callbacks ao `FederateAmbassador` e o backend que chama o LRC. Nada do backend protobuf, da sessão ou do Federate Protocol da Pitch é usado. Obrigações da Apache 2.0 para os arquivos aproveitados: manter `LICENSE` e avisos de copyright, marcar de forma visível os arquivos modificados. A atribuição da IEEE é mantida em todos os arquivos da API. |
| R7 | **Gateway Web em JSON (antiga A3), opção (c):** o gateway Web em JSON (`pkg/crc/web_*`) deixa de ser forma de acesso de federados, porque não faz parte da norma. O painel web (`web_dashboard.html`) fica apenas como ferramenta de operação e monitoramento, somente leitura e sem agir como federado; lê pela fronteira do motor (R11) ou pelas métricas da A8, nunca pelo motor antigo, e, quando o MOM existir (Sprint 9), pode também ler pelo MOM. A execução foi antecipada para a Sprint 2a (T2a.0e, antes da T2a.0d), para o motor novo não ter de atender o gateway (R11, TM-061). |
| R8 | **Merkle fora do CRC e do VAL4** (TM-042, que substitui a TM-031). A árvore de estado (`FederationStateTree`), o comprovador (`NativeMsgGetMerkleProof`) e tudo o que depende deles saem do motor do CRC e do VAL4: a raiz no cabeçalho (que encolhe de 56 para 24 bytes), o `FlagNativeMerkle`, a recusa por raiz divergente (`ErrMerkleRootMismatch`) e a auditoria por objeto. O SSZ continua como codificação do VAL4 (R4). Motivos: a norma não usa Merkle; nenhum federado pode usar a prova; não há consumidor nomeado; a integridade e a autenticidade do transporte são papel do TLS, que o CRC ainda não tem (pendência A6), e não de uma raiz de estado. Se surgir um caso concreto (por exemplo, auditoria ou VV&A), ele será construído fora do caminho das mensagens, calculando o `hash_tree_root` do SSZ por uma ferramenta à parte em `scripts/tools`, sem mudar o protocolo. Execução: tarefas T2a.0a e T2a.0b da Sprint 2a. |
| R9 | **Suíte de conformidade independente de RTI** (TM-045). Produto à parte, com repositório próprio, nome neutro (sem citar o Valhalla) e licença Apache 2.0, oferecido à comunidade. Princípios: (1) testa qualquer RTI pela API oficial da IEEE, primeiro Java (`hla.rti1516e`) e depois C++, escolhendo o RTI pela `RtiFactoryFactory` e pelo classpath, sem nada específico do Valhalla; (2) cada teste cita a cláusula e verifica o que a norma manda (seção 6.7); (3) é simples de usar: um arquivo de configuração (RTI, classpath, endereço ou designador de configuração local, FOM) e um comando; (4) produz um relatório de conformidade por cláusula, legível e em formato de máquina (JUnit XML e JSON), e métricas de desempenho medidas com método declarado; (5) não reproduz texto da norma, só cita números de cláusula; os arquivos da API da IEEE entram com a atribuição exigida pela licença deles (a mesma da R2), apenas para compilação, e em execução vale a API que vem com o RTI testado; (6) o primeiro alvo de validação é o Portico 3.0.0 instalado (TM-009), antes de o Valhalla ter LRC; os desvios do Portico encontrados alimentam a regra 2 da seção 2. O repositório é criado pelo desenvolvedor; até lá, nada da suíte é escrito. |
| R10 | **Morton fora do Valhalla** (TM-059, que substitui a parte da TM-048 sobre o Morton). O DDM do HLA é sobreposição de retângulos em dimensões definidas no FOM (9.1.4), não um problema geoespacial; a literatura do DDM não usa curvas de Morton (as referências são força bruta, grade, ordenação e árvore de intervalos); e não há problema de desempenho medido que justifique o mecanismo. O DDM é implementado de forma direta, a partir da norma (Sprint 5). **Princípio:** nenhum mecanismo entra ou permanece sem um problema medido que ele resolva. O Euler Tour e os bitsets continuam como hipóteses (TM-048), julgados por esse princípio. |
| R11 | **Motor do CRC reescrito do zero** (TM-061). Ficam a fronteira, os codecs, o transporte, as sessões e o tratamento de perda; o motor (domínio, `core` e despachantes) é reescrito. Inventário da Sprint 0, em linhas de produção (TM-061): **manter** 4.558 (codec e protocolo VAL4, 3.138; transporte, sessões e perda, 1.420); **manter se a A4 mantiver o Portico** 5.075 (codec JOS e sessão); **reescrever** 4.113 (motor, 2.245; despachantes VAL4, 1.115; despachantes Portico, 753); **sem evidência** 2.771 (tempo, 1.352; OMT, FOM e consultas, 1.419), que também são do motor e entram na reescrita; **já decidido a sair** 1.953 (Merkle, R8; Morton, R10; acesso de federados pelo gateway Web, R7). **Fronteira:** desenhada na Sprint 2a junto com a T2a.0c (T2a.0d), com um lado de serviços espelhando o `RTIambassador` e um lado de callbacks espelhando o `FederateAmbassador`, os mesmos do VAL4. **Construção:** a partir da Sprint 3, cada sprint constrói o motor novo atrás da fronteira para as suas cláusulas; o motor antigo sai, cláusula a cláusula, quando o novo passa nos testes pelo fio e nas quarentenas daquela cláusula. Os testes de unidade do motor antigo saem com ele; os casos adversariais deles estão catalogados na TM-061 e são requisitos do motor novo. |

### Em aberto

| # | Decisão | Opções | Observação |
| :--- | :--- | :--- | :--- |
| A4 | **Gateway Portico (JOS)** | (a) Manter como rota de interoperabilidade. (b) Remover. | Não expõe nada proprietário do Valhalla e permite federações mistas com o Portico, que é da mesma versão do HLA. Sugestão: manter. **Prazo (R11):** decidir antes da Sprint 3, porque os despachantes do Portico teriam de ser religados ao motor novo; se a decisão for remover, eles saem sem ser religados. |
| A4.1 | **Teste de regressão com federado Portico real** (depende da A4) | Não fazer agora; só registrar. Quando a A4 for decidida, a execução vira teste automático de regressão. | Na implementação antiga, o federado de exemplo do Portico (restaurant), rodando com a LRC do Portico, funcionou contra o CRC do Valhalla. Hoje não sabemos se ainda funciona. O teste deve cobrir o chaveamento de protocolo na conexão inicial (VAL4 ou Portico) e o serializador JOS. Vale como prova de interoperabilidade e como prova parcial de conformidade. Onde o Portico divergir da norma, a norma prevalece (regra 1) e a divergência é registrada. |
| A5 | **Tecnologia da ponte interna** | (a) FFM (Foreign Function & Memory, estável no JDK 22). (b) JNA. | Decidir por benchmark na Sprint 2b. O FFM tende a ter menor custo por chamada. |
| A6 | **Segurança do transporte** (TM-043) | Proposta inicial do desenvolvedor: KEM pós-quântico. Direção a avaliar: TLS 1.3 no VAL4, que no Go (a partir da 1.24) já negocia ML-KEM híbrido (X25519MLKEM768) por padrão, com autenticação por certificado, possivelmente mTLS. Não fazer handshake criptográfico próprio. | Hoje o VAL4 e o Portico são TCP sem criptografia nem autenticação. O TLS 1.3 com mTLS também é o transporte seguro previsto no Federate Protocol do HLA 4, então a mesma pilha serve depois. O caminho Portico não é afetado: o LRC do Portico não negocia TLS com o CRC, e a proteção ali é de implantação (túnel, VPN, rede isolada), com o gateway Portico restrito a redes confiáveis. Decidir antes da T2a.1, porque afeta o handshake do VAL4 e o LRC deve nascer com a decisão. |
| A7 | **Federate Protocol na fase Evolved** (TM-046) | Estudar o FP da 1516.1-2025 como terceiro protocolo do multiplexador do CRC (ao lado de VAL4 e Portico), sobre o TLS 1.3 da A6. Escopo: os serviços que existem em 2010 e em 2025 funcionam; os exclusivos do HLA 4 respondem `RTIinternalError` com o texto "not implemented yet", documentado. | Antes de decidir: (1) o mapeamento dos serviços de 2010 para as mensagens do FP; (2) o que muda na semântica entre as versões (por exemplo, `connect` com credenciais); (3) o tamanho estimado; (4) o lugar no cronograma. Falta a 1516.1-2025 (texto e pacote de downloads), que ainda não temos; os protobufs que vêm com o FedProClient da Pitch (`github.com/Pitch-Technologies/FedProClient`) permitem começar o mapeamento, mas o enquadramento, a sessão e o handshake do FP estão no texto da norma. O `client_evolved` do FedProClient serve como cliente de teste externo (a R6 continua valendo para o SDK). Depende da A6. |
| A8 | **Métricas Prometheus e painel embutido** (TM-047) | O CRC expõe métricas num endpoint `/metrics`, no formato de texto do Prometheus, escrito sem biblioteca externa (o módulo continua sem dependências): federações, federados por protocolo, mensagens por tipo, latência de despacho (histograma, com o método de medição declarado) e avanço de tempo (concessões e pedidos pendentes). O painel embutido, só de leitura (R7), mostra essas métricas. | Sugestão: Sprint 12, junto com a revisão do painel (R7). Os nomes e o método das métricas de tempo são definidos na Sprint 6, e as que dependem do MOM, na Sprint 9. A exposição em rede segue a decisão da A6 (o `/metrics` fica na porta HTTP do gateway, hoje sem TLS). |

---

## 6. Protocolo de execução e portões de qualidade

Este protocolo vale para todas as sprints e prevalece sobre qualquer pressa. Nenhuma tarefa começa antes de a anterior ser aprovada pelo desenvolvedor.

### 6.1 Decomposição antes de cada sprint

Antes de iniciar uma sprint, o assistente decompõe a sprint em tarefas no arquivo `sprints/SPRINT-NN.md`, usando o modelo da seção 6.2, e apresenta ao desenvolvedor. **Nenhum código é escrito antes da aprovação dessa decomposição.** As sprints posteriores são detalhadas só quando chegar a vez delas, porque os achados das anteriores mudam os detalhes.

Regras de tamanho e escopo:
- Uma tarefa entrega uma única capacidade verificável, cabe em uma revisão (em geral até cerca de 500 linhas de código de produção) e deixa o sistema compilando e com todos os testes verdes.
- Uma tarefa que não cabe nesse limite é dividida.
- Nada fora do escopo declarado da tarefa é alterado. Melhorias percebidas no caminho viram propostas de novas tarefas, não mudanças silenciosas.

### 6.2 Modelo de tarefa

```
### TNN.M <título>

- **Objetivo:** uma frase com a capacidade entregue.
- **Base normativa:** cláusulas da IEEE 1516.1-2010 / 1516.2-2010 e arquivos oficiais envolvidos.
- **Camadas e arquivos:** o que pode ser criado ou alterado (e nada além disso).
- **Depende de:** tarefas que precisam estar aprovadas.
- **Testes a escrever primeiro:** lista nominal dos testes, incluindo os adversariais, cada um com o comportamento esperado e a cláusula que verifica.
- **Critérios de aceite:** condições objetivas e verificáveis.
- **Evidência exigida:** comandos a executar e saídas a apresentar.
- **Fora de escopo:** o que explicitamente não será feito nesta tarefa.
- **Riscos e dúvidas normativas:** pontos em que a norma é ambígua (resolver antes de implementar).
```

### 6.3 Portão de cada tarefa (Definition of Done)

A tarefa só é apresentada como concluída quando todos os itens forem verdadeiros, com evidência:

1. Os testes foram escritos antes do código e **mostrados falhando** (Red).
2. A implementação faz os testes passarem sem alterar nenhum teste existente (Green), e foi refatorada sem perder nenhum.
3. `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...` e `scripts\test-all.bat` passam; nas camadas Java e C++, o build e os testes delas também. Saída real apresentada.
4. Testes adversariais cobrem entradas inválidas, limites, truncamento, contagens infladas, ordem errada de chamadas e concorrência, conforme aplicável.
5. Para serialização e protocolo: determinismo verificado em pelo menos 100 execuções com saída byte a byte idêntica.
6. Revisão de autoauditoria: nenhum stub silencioso, nenhum erro engolido (`_ =` sem justificativa), nenhum `TODO` sem tarefa associada, nenhum tipo ou método público fora da norma, nenhum lock mantido durante I/O.
7. `CONFORMANCE-MATRIX.md` atualizada nas linhas afetadas.
8. `TECHNICAL-MEMORY.md` com uma entrada: o que foi feito, decisões tomadas, cláusulas usadas e qualquer decisão pela regra 2 (prática de fabricante) ou baseada em interpretação.
9. Relatório curto ao desenvolvedor: o que mudou, evidências, dúvidas. **O assistente para e espera a aprovação.** O commit segue a regra de commits da seção 3.
10. **Cobertura de `pkg/crc`:** toda tarefa que alterar código de produção de `pkg/crc` (e de seus subpacotes) aumenta a cobertura de testes de cada pacote alterado, medida por `go test -cover`, e nunca a reduz. A evidência traz a cobertura antes e depois. Se a mudança não puder aumentá-la (por exemplo, remoção de código já coberto), o assistente aplica a regra de parada (6.5).
11. **Veredito pela saída completa:** a conclusão de que testes passaram ou falharam se baseia sempre no código de saída do comando e na saída completa, nunca em saída filtrada (`tail`, `grep`, `head` ou similares). Filtros só podem ser usados para apresentar trechos ao desenvolvedor, depois da verificação completa.

### 6.4 Portão de cada sprint

Ao fim de cada sprint, antes de decompor a seguinte:
1. Regressão completa de todas as camadas.
2. Execução da suíte `conformance_pending` (seção 6.6), com o número de testes falhando e os que passaram inesperadamente; a sprint não é aprovada com um teste passando inesperadamente sem resolução (6.6.4).
3. **Revisão independente:** uma sessão nova, sem o contexto da implementação, revisa a sprint contra este plano, o `claude.md` e a norma (prompt de revisão fornecido ao desenvolvedor). Achados corrigidos antes de prosseguir.
4. Relatório de sprint: tarefas entregues, cobertura de testes por pacote, linhas da matriz que mudaram, riscos novos (seção 8) e débitos.
5. Aprovação explícita do desenvolvedor.

### 6.5 Regra de parada

O assistente interrompe o trabalho e consulta o desenvolvedor quando:
- a norma for ambígua ou silenciosa sobre um comportamento necessário à tarefa;
- a tarefa exigir alterar algo já aprovado em tarefa anterior;
- um teste existente parecer errado (só a norma justifica mudá-lo);
- uma decisão de arquitetura não prevista neste plano se tornar necessária.

### 6.6 Quarentena de divergências pré-existentes (`conformance_pending`)

1. A build tag `conformance_pending` é usada apenas para testes escritos conforme a norma que falham por divergência **já existente** no CRC, encontrada em tarefa de levantamento (como a T0.4). Testes da tarefa em andamento nunca entram em quarentena.
2. Cada teste em quarentena tem, no comentário que o precede, a cláusula da IEEE 1516.1-2010 ou 1516.2-2010 que verifica, numa linha `Clause: IEEE 1516.1-2010 n.m` (ou 1516.2-2010), e a sprint ou tarefa que o corrigirá, numa linha `Target: Sprint N` (ou `Sprint Na`, `TN.M`, `TNa.M`); a linha correspondente da `CONFORMANCE-MATRIX.md` cita o nome do teste. As palavras-chave anteriores à regra do inglês (`Cláusula:` e `Destino:`) são rejeitadas pela ferramenta da quarentena (`scripts/tools/pendingsuite`) desde a T0.4.0.10.1.
3. O teste em quarentena não é alterado para passar. A tarefa que corrige a divergência remove a tag do arquivo e atualiza a matriz.
4. O portão de cada sprint (6.4) executa a suíte `conformance_pending` e informa quantos testes falham; um teste que passa inesperadamente é reportado ao desenvolvedor. O portão não falha por isso, mas a sprint não pode ser aprovada enquanto esse teste não for explicado e resolvido pela regra de parada (6.5).
5. Não entram em quarentena: (a) regressões da suíte existente, que são corrigidas por tarefa própria com teste de reprodução; (b) achados de segurança (DoS, panic, data race, corrupção de stream, falsificação), que são defeitos e não divergências da norma: o assistente para e propõe a correção imediata.

### 6.7 Fonte da verdade

O CRC atual não é fonte da verdade. É uma peça antiga, mantida só porque estava um pouco melhor que o LRC e os SDKs removidos; tem incoerências e implementações erradas, e nada do que ele faz hoje está validado. A Sprint 0 existe para medir isso. A fonte da verdade é a norma (IEEE 1516.1-2010 e 1516.2-2010); onde ela for omissa, vale a prática registrada dos grandes fabricantes (regra 2 da seção 2). Na prática:

1. Comportamento atual é hipótese, não referência. "O CRC faz X" nunca justifica que X esteja certo. Comentários, nomes e documentos dentro do código do CRC também são afirmações a conferir, não evidência.
2. Os valores esperados dos testes vêm da norma, com a cláusula citada. Um teste que só registra o que o CRC faz hoje é teste de caracterização: é marcado assim no comentário e não conta como prova na `CONFORMANCE-MATRIX.md`.
3. Quando o teste e o CRC divergirem, o teste nunca é ajustado ao CRC. A divergência vai para a quarentena (6.6) ou para a correção, conforme a decisão do desenvolvedor.
4. "Manter o comportamento atual" é decisão de cronograma, não de conformidade. Quando o assistente a propõe, registra o comportamento atual como divergência, com `Clause:` e `Target:`.
5. Toda marcação ✅ já existente na matriz é suspeita até ser confirmada por um teste que cite a cláusula (T0.4.1 a T0.4.8) e conferida contra a norma (T0.5).
6. Escolhas do Valhalla mais fortes que a norma são permitidas dentro do motor, mas são declaradas como escolha, e não como conformidade.
7. Algo no CRC que pareça errado e esteja fora da tarefa é registrado no `TECHNICAL-MEMORY.md`, e o trabalho segue: o assistente não corrige por conta própria e não presume que está certo.

## 7. Sprints

> **A partir da Sprint 3 (R11):** cada sprint constrói o motor novo atrás da fronteira para as suas cláusulas. As divergências listadas em cada sprint são requisitos do motor novo, não correções do antigo. Os casos da TM-061 da cláusula da sprint entram na lista de testes dela.

> O DDM era a primeira prioridade, mas depende de conexão, federação, publicação e atualização de objetos; por isso vem logo depois desse caminho mínimo (Sprint 5).

### Sprint 0: CRC verde e mapeado

- **T0.1** Ajustar `scripts/test-all.sh` e `scripts/test-all.bat`: remover as etapas de `./pkg/cabi`. Passos restantes: `go vet ./...`, `go build ./...`, `go test -race -count=1 -cover ./...`.
- **T0.2** Rodar a suíte completa do CRC. Corrigir regressões com teste que reproduza cada falha antes da correção.
- **T0.3** Recuperar `audit3.md` do commit `55bc12d` (`git show 55bc12d:audit3.md`), listar os achados que tocam o CRC (por exemplo 2.1 e 2.3 DoS no decoder JOS, 2.4 falsificação de raiz Merkle, 3.2 a 3.7, 3.9, 4.1, 6.1 e 6.2) e verificar quais já foram corrigidos. Os pendentes entram nas sprints em que o serviço correspondente for tocado.
- **T0.4** Confirmar por teste as colunas do CRC na `CONFORMANCE-MATRIX.md`, inclusive os itens ❓, com um cliente de teste mínimo dentro dos testes Go (sem virar produto) que fala VAL4 com o CRC real.
- **T0.5** Conferir a lista de serviços da matriz contra os headers C++ oficiais.
- **Pronto quando:** suíte verde com zero data races e zero avisos do `go vet`, achados do `audit3` classificados e matriz do CRC confirmada.

### Sprint 0b: esqueleto da suíte de conformidade (R9)

- Logo depois do portão da Sprint 0, antes da Sprint 1, e só depois de o desenvolvedor criar o repositório da suíte: repositório, configuração, executor, relatório JUnit XML/JSON e os primeiros testes da cláusula 4 (`connect`, `create`, `join`, `resign`, `destroy`, pontos de sincronização), validados contra o Portico 3.0.0; entre eles, pela API oficial, `connect` duas vezes (`AlreadyConnected`, 4.2), `disconnect` sem `connect` (`NotConnected`, 4.3) e `disconnect` em federação (`FederateIsExecutionMember`, 4.3) (T0.4.1). Os desvios do Portico vão para o `TECHNICAL-MEMORY.md` como insumo da regra 2.
- **Da Sprint 3 em diante:** os testes de aceitação de cada sprint são escritos no nível da API oficial, diretamente na suíte, e rodam contra o Portico e contra o Valhalla (que tem LRC a partir da Sprint 2b). A sprint só fecha com o relatório da suíte das cláusulas dela.
- **Sprints 1 e 2:** os testes de superfície da Sprint 1 (T1.1) e os do LRC (Sprint 2a) continuam no repositório do Valhalla, porque testam a nossa implementação e não o comportamento do RTI. O teste de superfície pode ganhar uma versão genérica na suíte (comparar a API do RTI testado com a oficial), útil também contra o Portico.
- **Sprint 0:** os testes atuais, no nível do VAL4, continuam internos.

### Sprint 1: SDK Java sem rede (API oficial, tipos de apoio e fachada)

- **T1.1 Teste de superfície (primeiro teste do projeto novo):** por reflexão, comparar todas as classes, interfaces, métodos, tipos de parâmetro, retornos e exceções declaradas do pacote `hla.rti1516e` no jar com os arquivos oficiais em `docs/1516.1-2010_downloads/`. Falha com qualquer diferença. Segundo teste: nenhum tipo público fora dos pacotes da norma (as implementações ficam em pacote interno, não exportado).
- **T1.2 API oficial:** copiar `docs/1516.1-2010_downloads/IEEE1516-2010_Java_API/` sem modificação, com a atribuição da IEEE (R2).
- **T1.3 Tipos de apoio do FedProClient (R6):** trazer de `java/client_evolved` os codificadores, o tempo lógico e as classes `*Impl` de handles, conjuntos, mapas e infos suplementares, extraídas do `ClientConverter` para um pacote interno do Valhalla, sem nenhuma dependência de protobuf. Cumprir as obrigações da Apache 2.0.
- **T1.4 Verificar o que veio da Pitch, sem confiança cega:** testes próprios para codificadores, com vetores derivados das regras de representação de dados da IEEE 1516.2-2010 (layout de bytes, alinhamento, padding e casos adversariais: buffer truncado, contagem inflada, bytes sobrando), tempo lógico (aritmética, comparação, limites, overflow) e handles (igualdade, hash, `encode`/`decode`, `decode` adversarial, handle estranho ou `null` → exceção `Invalid…Handle`). Definir e testar a codificação dos handles compatível com os inteiros do VAL4.
- **T1.5 Fachada própria:** `RtiFactory` (descoberta via `RtiFactoryFactory` padrão e `META-INF/services`), classe concreta do `RTIambassador` e despachante de callbacks para o `FederateAmbassador`, escritos pelo Valhalla. Nesta sprint, todos os 150 serviços lançam `NOT IMPLEMENTED` pela exceção declarada; um teste confirma isso para cada método. Usar o `RTIambassadorClientAdapter` da Pitch apenas como referência de leitura, sem copiar.

### Sprint 2a: LRC em Go

- **T2a.0a Remoção do comprovador Merkle do VAL4 (R8, TM-042):** saem `NativeMsgGetMerkleProof` e `NativeMsgGetMerkleProofResp` (os tipos 140 e 141 passam a ser desconhecidos, `RTIinternalError` pela decisão I-2), os payloads da prova, o campo `MerkleRoot` do cabeçalho (de 56 para 24 bytes), o `FlagNativeMerkle`, a raiz nos pedidos e nas respostas, o `ErrMerkleRootMismatch` e o `SendNotificationWithMerkle` das sessões. Antes da T2a.1, para o LRC já nascer com o cabeçalho de 24 bytes.
- **T2a.0b Remoção da árvore de estado Merkle do motor (R8, TM-042):** saem `FederationStateTree`, `pkg/crc/core/merkle_tree.go`, a auditoria por objeto (`merkleAuditEnabled`, `ObjectInstance.MerkleRoot`, `TSOMessage.MerkleRoot`) e a merkleização do SSZ (`ssz.go`, seção 6), que fica sem uso. Os testes de coisa removida saem junto, com registro no `TECHNICAL-MEMORY.md` (seção 3), entre eles `merkle_forgery_test.go` (`audit3` 2.4, que perde o objeto).
- **T2a.0c VAL4 completo desde o início (decisão do desenvolvedor, 30/11/2026, TM-058):** o VAL4 nasce completo, com (1) um tipo de mensagem por método do `RTIambassador` e por callback do `FederateAmbassador` (por exemplo, `unpublishObjectClass` e `unpublishObjectClassAttributes` separados), sem sobrecarregar o significado de campos (lista vazia, nome vazio, booleano, `HasTime`), e (2) todos os parâmetros de cada método e callback presentes no protocolo, inclusive os que o CRC ainda não usa (o MIM e o tempo lógico no create, os módulos adicionais no join, o conjunto de federados no registro de sincronização, o indicador de sucesso no achieve, o federado produtor no discover, as variantes com tempo do delete e do remove). O LRC repassa tudo desde o primeiro dia e não precisa mudar a cada sprint. O que o CRC faz com cada campo novo continua sendo trabalho da sprint do serviço; até lá, o CRC o ignora, e isso fica registrado na matriz como divergência. Uma chamada com conjunto vazio também chega ao CRC, porque a norma exige validar as exceções do serviço mesmo nesse caso (federado fora da federação, classe inexistente, save ou restore em andamento). Os pares que hoje dividem um tipo estão listados na TM-058 e são revistos nesta tarefa; os testes que usam o tipo compartilhado, inclusive as quarentenas de assinatura passiva da T0.4.3, passam para o tipo novo aqui. Antes da T2a.1, pelo mesmo motivo da T2a.0a. Se passar de cerca de 500 linhas, é dividida.
- **T2a.0d Fronteira do motor (R11, TM-061):** desenhada junto com a T2a.0c, porque espelha os mesmos métodos e callbacks. Uma interface de serviços, com um método por serviço do `RTIambassador` que chega ao CRC, e uma interface de callbacks, com um método por callback do `FederateAmbassador`, ambas com os tipos da norma: sem `int32` soltos, sem `merkleRoot` e sem os eixos do DDM antigo. Os erros do motor chegam à fronteira já como as exceções declaradas pela norma. Os despachantes VAL4, e os do Portico se a A4 mantiver o gateway, passam a falar só com essa fronteira. O motor antigo fica atrás dela, por um adaptador, até sair. Nenhum comportamento visível muda: a suíte completa e as quarentenas continuam iguais. Se passar de cerca de 500 linhas, é dividida.
- **T2a.0e Fim do acesso de federados pelo gateway Web (R7 antecipada, R11, TM-061):** antes da T2a.0d, para o adaptador da fronteira não ter de atender o gateway. Saem `pkg/crc/web_dispatchers.go`, `web_dispatch_object_time.go` e as partes de `web_session.go` e `web_gateway.go` que atendem federados, junto com os testes que dependem delas (`test/integration/web_gateway_test.go` e os da sessão Web), com registro no `TECHNICAL-MEMORY.md` (seção 3 do plano). O painel continua só para operação: somente leitura, sem aceitar nenhum comando que altere a federação, lendo pela fronteira (depois da T2a.0d) ou pelas métricas da A8, nunca pelo motor antigo; até a T2a.0d existir, mostra só o que a sessão e o servidor já sabem (conexões, protocolos). Testes novos cobrem o painel e provam que ele não age como federado, substituindo a cobertura removida.
- **T2a.1** LRC em Go, como pacote Go comum, sem DLL e sem Java: conexão, sessão com o CRC por VAL4, correlação pedido/resposta, fila de callbacks, modos `HLA_EVOKED` e `HLA_IMMEDIATE`, `evokeCallback`, `evokeMultipleCallbacks`, `enableCallbacks`, `disableCallbacks`. Incorporar as lições das auditorias: limite de tamanho antes de alocar, prazos de leitura e escrita, nenhum lock durante I/O, nenhum erro engolido.
- Testes em Go diretamente contra o CRC real (`crc.NewServer` em porta efêmera), sem Java e sem DLL.
- `connect` e `disconnect` no LRC (TM-019, T0.4.1): o LRC lança `AlreadyConnected` ao conectar duas vezes (4.2), `NotConnected` ao desconectar sem conexão (4.3) e `FederateIsExecutionMember` ao desconectar estando em federação (4.3), com testes do próprio LRC.
- Encerramento da conexão pelo LRC (TM-044): o LRC não fecha a conexão com dados não lidos, porque no Windows isso faz o CRC receber reset em vez de EOF. Depois do resign, encerra em duas etapas: `CloseWrite`, leitura até o EOF com prazo, e então o fechamento.
- `audit3` (pendentes do VAL4): 4.1f, invólucros `Uint16FromBytes`/`Uint32FromBytes` de `pkg/common/ssz.go` devolvem 0 em slice curto (usar só os decodificadores estritos); 4.1g, erros de `SetDeadline` ignorados (o prazo pode não ser aplicado); 6.3e, cabeçalho e payload em duas chamadas `Write` (`native_session.go`, `web_session.go`); 8.1.3 e 8.1.4, testes circulares de `pkg/common/payloads_test.go` e asserções vazias de `ssz_adversarial_test.go`.

### Sprint 2b: ponte interna e integração

- **T2b.1** Compilar o LRC como biblioteca nativa (DLL no Windows, .so no Linux), com a ponte C estritamente interna (R5).
- **T2b.2** Ponte interna (decisão A5 por benchmark) entre a fachada do `RTIambassador` e o LRC. Teste de empacotamento: o jar não expõe nenhum símbolo da ponte. Gerar o esqueleto da ponte dos 150 serviços por script, a partir da API oficial, em vez de escrever à mão.
- **T2b.3** Backend do SDK: a fachada do `RTIambassador` (T1.5) passa a chamar o LRC pela ponte.
- **T2b.4** `connect`, `disconnect` e `connectionLost` ponta a ponta. Testes adversariais no fio: mensagens truncadas, tipos desconhecidos, tamanhos inflados, desconexão abrupta.

### Sprint 3: gerenciamento de federação (cláusula 4, exceto save/restore)

- Fusão de módulos FOM no `create` e no `join` conforme as regras da IEEE 1516.2-2010, validando contra `IEEE1516-OMT-2010.xsd` e `IEEE1516-DIF-2010.xsd`; testes com o FOM Restaurant oficial e o RPR-FOM v2.0.
- Combinação de módulos (4.1.4.1): rejeitar módulos conflitantes no `create` com `InconsistentFDD` (tira da quarentena `TestVAL4Pending_CreateWithConflictingFOMModules`) e no `join` com módulos adicionais (4.9.5 e), com teste de ponta a ponta do join com módulo conflitante; exige o conjunto de módulos FOM adicionais na mensagem de join (TM-023, TM-024). Verificação pela regra 2: criar federação com módulos conflitantes contra o Portico 3.0 real e comparar a exceção lançada com `InconsistentFDD` (TM-024).
- Divergências da cláusula 4 registradas na matriz (TM-022, TM-023): nome do federado vazio deve ser aceito com nome único atribuído pelo RTI (4.9.1 a); fim da entrada na primeira federação com nome `""`, `"*"` ou `"auto"`; rótulo de sincronização repetido responde sucesso e informa só pelo callback 4.12.
- `createFederationExecution` (todas as variantes), `destroyFederationExecution`, `listFederationExecutions`/`reportFederationExecutions`, `joinFederationExecution` (todas as variantes), `resignFederationExecution` (com todas as `ResignAction`), pontos de sincronização completos.
- Integração: dois federados Java pelo SDK novo na mesma federação.
- `audit3` (pendentes da federação): 4.1e, `pkg/crc/fom_service.go:60-63` descarta os erros do `WalkDir` e `native_dispatchers.go:193` ignora falha no envio de `SyncPointRegFailed`; 5.5, `GetFederate` devolve o ponteiro interno do `Federate`; 6.3c (carga do OMT em O(N²)) e 6.3f (pontos de sincronização nunca removidos), a verificar; 8.1.2, `test/resources_test.go`.

### Sprint 4: declarações e objetos (cláusulas 5 e 6)

- **Primeira tarefa da sprint:** eliminar os sucessos falsos (`audit3` 4.1d e 4.1e): `mustSerializeControl` (`pkg/crc/portico/wire/templates.go:11-18`) devolve `nil` quando a serialização falha, e `RegisterAndBroadcastObject` e `DeleteAndBroadcastObject` (`pkg/crc/domain_service.go`) devolvem sucesso quando a serialização do aviso falha.
- Publicação e assinatura completas (inclusive passiva, por subconjunto de atributos e com taxa de atualização), `start/stopRegistrationForObjectClass`, `turnInteractionsOn/Off`.
- Reserva e liberação de nomes, `registerObjectInstance`, `updateAttributeValues`/`reflectAttributeValues` com `SupplementalReflectInfo`, `sendInteraction`/`receiveInteraction` com `ParameterHandleValueMap` e `SupplementalReceiveInfo`, `deleteObjectInstance`/`removeObjectInstance`, `localDeleteObjectInstance`, `requestAttributeValueUpdate`/`provideAttributeValueUpdate`, `turnUpdatesOn/OffForObjectInstance`, escopo de atributos, tipos de transporte.
- Confirmar pelo VAL4 e na integração as correções já existentes do `audit3` 3.4 (publicação sem validação) e 3.5 (privilégio de exclusão), conforme a triagem (TM-016).
- Validar a classe nos cancelamentos 5.3 (`unpublishObjectClass`), 5.5 (`unpublishInteractionClass`), 5.7 (`unsubscribeObjectClass`) e 5.9 (`unsubscribeInteractionClass`): rejeitar classe não definida com `ObjectClassNotDefined` ou `InteractionClassNotDefined`, tirando da quarentena os quatro testes de `pkg/crc/native_dm_pending_test.go` (TM-025).
- Validar nos serviços de objetos o que o throws declara: nome não reservado no `registerObjectInstance` (6.8, `ObjectInstanceNameNotReserved`, junto com a reserva de nomes), atributo não definido no `updateAttributeValues` (6.10, `AttributeNotDefined`) e parâmetro não definido no `sendInteraction` (6.12, `InteractionParameterNotDefined`), tirando da quarentena os três testes correspondentes de `pkg/crc/native_object_pending_test.go` (TM-026).
- Integração mista: federado do SDK novo + federado Portico na mesma federação (se A4 = manter).
- Benchmark do Euler Tour e dos bitsets contra soluções simples (TM-048); sem ganho medido, o mecanismo sai.
- `audit3` (demais pendentes de objetos e do fio Portico): 3.9, caminho legado de `ParseWelcomePack` com deslocamento fixo, sintetizador do modelo Portico com `order`, `transport`, `sharing`, `datatypes` e `spaces` fixos, e nomes padrão inventados em `templates.go`; 4.1c e 4.1e, exclusão no Portico traduz erros para `DeletePrivilegeNotHeld`, mensagem malformada vira `ObjectInstanceNotKnown`, unpublish/unsubscribe ignoram erro, decodificadores JOS ignoram erros de leitura; 6.3d e 6.3f, caminho quente de `UpdateAndRouteAttributes` e crescimento do `InterestMatcher`, a verificar; 8.1.5, 8.1.6 e 8.3, testes fracos do fio Portico.
- Portão: teste ao vivo com Portico (`scripts/test-live-portico.bat`), com a saída apresentada.

### Sprint 5: DDM canônico, implementado diretamente a partir da norma

- **T5.1a Remoção do caminho espacial fora da norma (antiga T5.4, R10):** saem `NativeMsgSetMetricBounds`, `NativeMsgUpdateAttributesSpatial` e os payloads deles (as operações espaciais do gateway Web já saíram na T2a.0e).
- **T5.1b DDM direto (R10):** a implementação do motor é a própria verificação de força bruta da cláusula 9 da 1516.1-2010 (intervalos `[lower, upper)` dimensão a dimensão, igualdade dos limites inferiores e a regra das dimensões ausentes, 9.1.4), com testes escritos a partir da norma. Saem `core/morton.go` e os testes dele.
- **T5.2 Dimensões arbitrárias do FOM:** qualquer número de dimensões definidas no FOM, espaciais ou não, com verificação exata por intervalos, sem o limite atual de 3 eixos e sem os handles legados 0..3 (`audit3` 3.7).
- **T5.3** Todos os serviços da cláusula 9 e os de apoio (`getDimensionHandleSet`, `getDimensionUpperBound`, `getAvailableDimensionsFor…`, `getRangeBounds`, `setRangeBounds`, `commitRegionModifications`, `deleteRegion`), com todas as exceções normativas. Corrige o `audit3` 3.7.
- Exceções da cláusula 9 e da 10.30 já identificadas: `createRegion` com dimensão desconhecida (`InvalidDimensionHandle`) e `setRangeBounds` em região de outro federado (`RegionNotCreatedByThisFederate`), tirando da quarentena os dois testes correspondentes de `pkg/crc/native_ddm_pending_test.go` (TM-030).
- **T5.4** (antecipada como T5.1a, R10).
- **T5.5** Benchmarks com 1.000 e 10.000 regiões, com método declarado e números reais publicados (TM-048, R10). Otimização só se um problema de desempenho for medido, e então com um algoritmo validado na literatura do DDM; a implementação direta da T5.1b passa a ser o oráculo do algoritmo otimizado.
- `audit3` 6.3f: remoção das regiões no `resign`, a verificar.

### Sprint 6: gerenciamento de tempo (cláusula 8)

- `HLAfloat64Time` e `HLAinteger64Time` de ponta a ponta (o motor hoje só usa `double`: provável mudança estrutural).
- Regulação e restrição com callbacks, `timeAdvanceRequest(Available)`, `nextMessageRequest(Available)`, `flushQueueRequest`, entrega assíncrona, `queryGALT`, `queryLogicalTime`, `queryLITS`, `modifyLookahead`, `queryLookahead`, `retract` + `requestRetraction`, mudança de tipo de ordem, variantes com tempo de atualização, interação e exclusão (TSO).
- Rejeitar `enableTimeRegulation` com `InTimeAdvancingState` quando houver avanço de tempo em curso (8.2), tirando da quarentena `TestVAL4Pending_EnableTimeRegulation_InTimeAdvancingState` (TM-029).
- `audit3` (pendentes do tempo): 4.1e, `GetStatus` com erro ignorado (`native_dispatch_time.go:44`, `:123`; `portico_dispatch_time.go:117`); 5.2, `core.TSOMessage` acoplado ao opcode e ao SSZ nativo; 6.3c, complexidade do `TimeManager`; 8.2.7, `time_manager_test.go` ignora erros no teste de corrida.

### Sprint 7: ownership completo (cláusula 7)

- Divestitura negociada, confirmação, aquisição condicional, liberação, cancelamentos, `queryAttributeOwnership` com resposta por callback (`informAttributeOwnership`, `attributeIsNotOwned`, `attributeIsOwnedByRTI`). Máquina de estados no motor. Corrige o `audit3` 3.6.
- Rejeitar objeto desconhecido com `ObjectInstanceNotKnown` em 7.2, 7.8 e 7.17, tirando da quarentena os três testes correspondentes de `pkg/crc/native_object_pending_test.go`; na 7.8, atributo já possuído por outro federado deixa de ser erro e passa à negociação com o dono (TM-026).
- `audit3` 6.3c: varreduras completas no `OwnershipManager` sob lock, a verificar.

### Sprint 8: serviços de suporte e chaves (cláusula 10)

- Consultas de nome e handle, normalizações, as 8 chaves de advisory (relevância e escopo), diretiva de resign automático.
- `getAttributeHandle` (10.11) e `getParameterHandle` (10.17) com handle de classe desconhecido lançam `InvalidObjectClassHandle` e `InvalidInteractionClassHandle`, em vez de `NameNotFound`; o OMT passa a reportar parâmetro desconhecido com erro próprio, e não com `ErrAttributeNotFound`; tirando da quarentena os dois testes correspondentes de `pkg/crc/native_ddm_pending_test.go` (TM-030).

### Sprint 9: MOM

- **T9.0 Codificação no CRC:** o CRC, em Go, codifica e decodifica os valores do MOM (`HLAunicodeString`, inteiros, handles, arrays e records) conforme a IEEE 1516.2-2010. Teste cruzado: o mesmo valor codificado pelos codificadores Java do SDK e pelo codificador Go do CRC gera bytes idênticos.
- Carga do `HLAstandardMIM.xml` em toda federação; objetos `HLAmanager` da federação e dos federados mantidos pelo CRC; interações de relatório, requisição, ajuste e serviço, conforme a cláusula do MOM da IEEE 1516.1-2010.
- Painel web de operação (R7): além da fronteira e das métricas da A8, pode obter os dados da federação pelo MOM, sem agir como federado.

### Sprint 10: save e restore (cláusulas 4.16 a 4.32)

### Sprint 11: SDK C++

- Mesmo meio-termo do Java: headers oficiais sem modificação, tipos de apoio do lado C++ do FedProClient (API `HLA_1516-2010`), fachada e callbacks do Valhalla. Teste de superfície contra os headers oficiais, incluindo teste negativo de compilação (criar handle a partir de inteiro não compila).

### Sprint 12: limpeza do CRC e documentação

- **Fim do motor antigo (R11):** confirmar que nada dele resta atrás da fronteira (o `pkg/crc/core` antigo, `domain_service.go`, `models.go`, `federation_manager.go`, o adaptador da T2a.0d e os despachantes antigos) e remover o que sobrar, junto com os testes de unidade dele, com registro no `TECHNICAL-MEMORY.md`. Na matriz, as colunas de handler e motor do CRC antigo saem, e ficam as do motor novo.
- Remover ou internalizar o que restar da seção "Sobrando no CRC" da matriz, conforme R4, R7 e A4.
- Painel web de operação (R7): confirmar que, depois da T2a.0e, ele continua somente leitura e lê só pela fronteira, pelas métricas da A8 ou pelo MOM.
- Reescrever `README.md` (pelo desenvolvedor), `TECHNICAL-MEMORY.md` e um novo `BENCHMARK.md` com números medidos na arquitetura nova.
- Corrigir o cabeçalho 'HLA-4 RTI' de `scripts/test-all.*` junto com a revisão de documentação.
- `audit3` (limpeza): 4.1g, `_ =` sem justificativa em `Close()`; 5.3 e 5.4, concentração de responsabilidades no `Server` e nos despachantes; 5.5, estado global (`common.Endian`, logger); 7.1 e 7.2, código morto e duplicação; `.bin` sem uso em `pkg/crc/portico/wire/testdata/`. O 5.1 (concentração em `FederationExecution`) sai com o motor antigo (R11).

### Sprint 13: aceitação

- Federados de aceitação novos, escritos só com `hla.rti1516e`, cobrindo herança profunda de classes, recusa de transferência de atributos `NoTransfer` e DDM por atributo.
- NATO IVCT com as suítes de teste do HLA Evolved.
- Federação mista com Portico (se A4 = manter).
- Onde a norma for ambígua, comparar o comportamento com outro RTI 1516e (Portico, OpenRTI e, se houver versão de avaliação, Pitch ou MAK), aplicando a regra 2.
- Portão: teste ao vivo com Portico (`scripts/test-live-portico.bat`), com a saída apresentada.

---

## 8. Riscos estruturais no motor (verificar cedo)

| Risco | Por quê | Sprint |
| :--- | :--- | :--- |
| Tempo lógico só em `double` | A norma exige também `HLAinteger64Time`; `double` perde precisão acima de 2^53 | 6 |
| DDM pensado para coordenadas espaciais | A norma usa regiões com dimensões arbitrárias do FOM e intervalos inteiros | 5 |
| Ownership só incondicional | A negociação exige estados intermediários por atributo | 7 |
| Sem MOM | O CRC precisa manter objetos e responder interações de gerenciamento | 9 |
| Custo da ponte Java → DLL | Cada chamada de serviço atravessa a fronteira nativa | 2b |

Se uma sprint revelar que um pedaço do motor não comporta a norma, a reescrita daquele pedaço é decidida com evidência e registrada no `TECHNICAL-MEMORY.md`.

## 9. Fase seguinte: HLA-4 (IEEE 1516-2025)

Depois da aceitação do HLA Evolved:
- Nova API `hla.rti1516_2025`, com os tipos de apoio do `java/client` do FedProClient e fachada própria, sobre o mesmo LRC e CRC.
- Serviços novos do HLA-4: interações dirigidas, listagem de membros da federação, `federateResigned`, chaves novas, autenticação (`Credentials`, `auth`), MIM de 2025.
- Federate Protocol como dialeto adicional do CRC.
- Requer os arquivos oficiais da 1516.1-2025 (gratuitos, na página da norma na IEEE) e, idealmente, o texto normativo da 1516.1-2025.

## 10. Fontes de referência

| Fonte | Uso | Peso |
| :--- | :--- | :--- |
| IEEE Std 1516.1-2010, Federate Interface Specification (texto não incluído no repositório) e arquivos oficiais em `docs/1516.1-2010_downloads/` | Fonte de verdade dos serviços, callbacks e MOM | Normativa |
| IEEE Std 1516.2-2010, Object Model Template (OMT) Specification (texto não incluído no repositório) e esquemas em `docs/1516.2-2010_downloads/` | Fonte de verdade do FOM, da fusão de módulos e da codificação | Normativa |
| OpenRTI e CERTI | Referência de como um processo servidor central (análogo ao CRC) implementa os serviços | Referência secundária, só para desempate |
| SISO-STD-001.1-2015, Real-time Platform Reference Federation Object Model (RPR-FOM; texto não incluído no repositório; módulos em `test/resources/rpr-fom-v2.0/`) e IEEE Std 1278.1-2012, Distributed Interactive Simulation (DIS), Application Protocols (texto não incluído no repositório) | Contexto do RPR-FOM, usado nos testes de FOM e nos federados de aceitação; não regem o RTI | Contexto |
| FedProClient da Pitch (`client_evolved`) | Codificadores, tempo lógico e handles (R6); a fachada serve só como referência de leitura | Prática de fabricante |
| Portico | Comparar interpretações de serviços do HLA Evolved e testar federações mistas; ler código não impõe obrigação de licença, copiar trechos impõe | Referência secundária |
| Elahi Concha, *API and Protocol Advancements for Large-Scale High-Level Architecture Simulations*, trabalho de conclusão de bacharelado, Linköping University, 2025 (LIU-IDA/LITH-EX-G--25/001--SE; texto não incluído no repositório) | Contexto sobre HLA-4 e bibliografia; propõe extensões fora da norma, que não podem ser adotadas como API | Não normativa |

## 11. Ambiente do desenvolvedor

Windows 11 Pro, Go 1.25+, MinGW-W64 GCC, OpenJDK 22 (com `JAVA_TOOL_OPTIONS=--enable-native-access=ALL-UNNAMED`), Maven 3.9.9. Build do CRC: `scripts\build-crc.bat`. Testes: `scripts\test-all.bat`.
