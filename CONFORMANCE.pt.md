> Tradução comunitária (rascunho) — Política NTARI P2-002, Transmissão Multilíngue Global (Global Multilingual Broadcast). Fonte: CONFORMANCE.md (original em inglês, snapshot de 2026-12-31). Rascunho comunitário assistido por máquina, pendente de revisão por mantenedor regional conforme P2-002 §3.1. As especificações técnicas centrais permanecem em inglês conforme §2.2.
>
> Notou algum erro nesta tradução? Correções de tradução são contribuições
> valiosas e muito bem-vindas: faça um fork do repositório e abra um pull
> request em <https://github.com/NTARI-RAND/SoHoLINK>.

> O original em inglês é normativo. Esta tradução é oferecida para leitura, não para interpretação: onde ela divergir de `CONFORMANCE.md`, prevalece o inglês. As palavras-chave normativas (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), os nomes de campos, os rótulos e os identificadores são mantidos em inglês porque constituem o contrato de conformidade.

# Conformidade — Arquitetura de Dupla Face (Janus-Facing Architecture)

A autodescrição do repositório nos próprios termos da arquitetura, declarada **antes** de qualquer coisa específica de produto ou de implantação, conforme a regra de ordenação da arquitetura. Toda alegação de conformidade está vinculada ao mecanismo e à verificação que a fazem cumprir, ou é rotulada como solução provisória. Prosa sem vínculo é marketing.

A arquitetura é a **Arquitetura de Dupla Face (JFA)** — o documento unificado de arquitetura da NTARI, documentação livre sob o comum AGPL-3.0 do projeto. Ela nomeia papéis, nunca produtos; este repositório declara qual papel ele preenche.

## Declaração de papel

O SoHoLINK é o **coordenador** de um **substrato** da JFA: orquestração do lado dos nós — reconhecimento de nós por meio de listagens de capacidades, pareamento e agendamento, o ciclo de vida da contratação, declarações de taxas, liquidação em moeda fiduciária, tratamento de disputas — e federação de frontends. O coordenador é um **papel plugável**: qualquer implementação conforme pode substituí-lo, e um frontend pode executar o seu próprio ou fazer o pareamento diretamente com os nós. A garantia do substrato a que ele serve: **coordenação em infraestrutura que os participantes podem possuir — nenhum ponto de estrangulamento de hospedagem impossível de remover.**

| Termo deste repositório | Papel na arquitetura |
|---|---|
| Coordenador (este repositório) | o coordenador: orquestração do lado dos nós, plugável, substituível |
| Frontend (Cloudy e outros) | um frontend: o aplicativo voltado aos membros; onde vivem os membros e a economia dos membros |
| Nó | infraestrutura de propriedade dos participantes |
| Tabela `participants`, portal, agente | **superfícies de membros transitórias** — capacidades de propriedade do frontend hospedadas aqui enquanto aguardam migração, rotuladas como tal no CLAUDE.md |

## Invariantes e seus vínculos

| Invariante (arquitetura) | Mecanismo aqui | Verificação |
|---|---|---|
| **Pessoas nunca aparecem no canal** | A longo prazo, o coordenador não modela pessoas: as contrapartes são frontends e nós; a identidade no canal é a identidade da carga de trabalho (SPIFFE NodeID) via `sohocloud-protocol`. Um nó que um operador registra (`POST /operators/nodes`, migração 030) não carrega pessoa alguma: nenhum participante, nome de host, país, região ou coordenadas — a restrição `nodes_exactly_one_owner` do banco de dados recusa qualquer um deles em uma linha de propriedade de operador, e o corpo da requisição recusa qualquer campo que não seja ID do nó, chave e algoritmo | Protocolo consumido na tag publicada; superfícies de pessoas transitórias rotuladas, não negadas; `TestMigration030_ExactlyOneOwner`, `TestRegisterOperatorNode_PersonFreeAndKeyed`, `TestRegisterOperatorNode_BadInput_400` |
| **Identidade única de participante** | Uma única tabela `participants` (migração 011) — não existe divisão provedor/consumidor no esquema nem no código | Esquema; um grep por `providers`/`consumers` retorna apenas o histórico de migrações |
| **Legibilidade das taxas** | As taxas existem apenas como mensagens `FeeDeclaration` assinadas pelo coordenador — com autoria, legíveis, contestáveis | Pacote `fees/` do protocolo + SPEC |
| **A moeda fiduciária continua fiduciária; o crédito fica em casa** | A liquidação é puramente em moeda fiduciária (Stripe Connect); sem tokens, sem carteiras; estritamente separada do crédito emitido pelos membros de qualquer frontend | Invariante do CLAUDE.md; o pacote de pagamento toca apenas o Stripe |
| **Nenhuma assimetria de informação** | Preços, medição e ganhos visíveis a todos os participantes | Superfícies do portal; tabelas de medição |
| **Legibilidade da alocação** | A pré-verificação de computação compartilha a validação de imagem e os predicados do cadastro com a submissão; o portal verifica o cadastro ativo pela API privada; devolve os motivos agregados da primeira falha, sem identificadores de nó/proprietário; os nós próprios continuam excluídos | `TestMatchExplanationUsesPlacementFilters`, `TestMatchExplanationHidesOwnAndExcludedNodes`, `TestJobCheckRendersRealEligibilityWithoutIdentities`, `TestPreflightThroughInternalClient` |
| **Superfície de governança separada** | Portal de administração em uma porta separada, somente local, nunca exposta publicamente, e não flags de papel no portal público | Configuração de implantação |
| **Proveniência: entrada = saída** | AGPL-3.0; DCO (`Signed-off-by` em cada commit), sem CLA | Licença; workflow de DCO (ver soluções provisórias: aplicação suspensa como medida interina nomeada) |

## Soluções provisórias e resíduos em aberto

- **Superfícies de membros transitórias.** O agente de nó, o portal de membros, a tabela `participants` e o instalador são capacidades de propriedade do frontend hospedadas aqui desde a era de papel duplo, enquanto aguardam migração. Elas são rotuladas, mantidas em funcionamento e nunca descritas como o papel de longo prazo do coordenador.
- **A federação de coordenadores é uma meta de projeto, não está construída.** Checkpoints testemunhados (o modelo de transparência de certificados reservado na camada de registro e o stub `anchor/` do protocolo) são a meta nomeada para a não equivocação entre coordenadores. Até lá, esta é uma implantação de coordenador único: o problema em aberto 7 da arquitetura — a computação soberana compra uma saída mecânica, não econômica — aplica-se por inteiro e é nomeado, não resolvido.
- **Autenticação do frontend como operador — BUILT (construída) no canal de coordenação.** A superfície `/v0` do lado dos nós e a inscrição de chave pública de nó agora aceitam uma transmissão de operador 2-de-7 (conjunto rotativo de sete chaves, cabeçalho `X-SohoCloud-Operator`, janela de replay por `(operator,coordinator)`) por meio de um seletor operador-ou-SPIFFE: o cabeçalho seleciona o caminho do operador; sua ausência mantém o caminho SPIFFE existente para nós diretos/satélites. A autenticidade do nó em ambos os caminhos vem da própria assinatura ed25519 de cada mensagem (verificada em relação a `node_protocol_keys`), de modo que o caminho de retransmissão pelo operador não acrescenta nenhum SVID por nó. No caminho do operador, o adaptador vincula cada mensagem ao operador que registrou o nó (`nodes.operator_id`, migração 030): um operador pode falar apenas por seus próprios nós, nunca pelos de outro operador e nunca pelos de um participante. Verificação: testes unitários de `OperatorAuth`/`OperatorOrSPIFFE`; Suite B do harness de conformidade; `TestAdapter_Bind_OperatorPath`; `TestV0_OperatorPath_EndToEnd` (listagem, heartbeat e sondagem de jobs retransmitidos pelo canal; credencial de outro operador recusada). Resíduo: nenhum operador concluiu ainda a inscrição de ponta a ponta (bloqueada no transporte de e-mail do 2FA), portanto o caminho está verificado em teste, ainda não em produção.
- **Contraparte da liquidação em moeda fiduciária.** Para nós registrados por operador, isso é respondido pela decisão 0002 do Cloudy: o coordenador liquida apenas com o frontend, apenas por uma taxa de transporte, e não paga nenhum membro — um nó de propriedade de operador nunca chega ao liberador de repasses do Stripe (`EligiblePayouts` faz a junção por meio de `participants`; verificação `TestEligiblePayouts_SkipsOperatorNodes`). A taxa de transporte em si ainda não está construída. Os nós de propriedade de participantes mantêm o repasse transitório do Stripe até migrarem; de um modo ou de outro, a liquidação permanece do lado da moeda fiduciária, nunca confundida com o crédito dos membros.
- **Nós registrados por operador recebem jobs apenas de seu operador (fatia 2).** Um operador aloca um job em um de seus próprios nós com `POST /operators/jobs` (apenas credencial de operador; a migração 031 registra `jobs.operator_id`, e um job tem exatamente um remetente). O comprador escolheu o produtor, e portanto o nó, no frontend do operador, onde ficam os preços (decisões 0002 e 0003 do Cloudy): a rota não aceita comprador nem preço, o coordenador não faz pareamento nem precificação para ele, não faz nenhuma consulta ao Stripe e não grava nenhuma linha de medição quando ele é concluído. A imagem é verificada em relação à lista de permissões, e o nó, em relação às mesmas verificações de alocação que o pareador usa; a propriedade é verificada primeiro, com uma só resposta para um nó desconhecido e para o nó de outro proprietário. Um job de operador nunca sai do nó do operador: o coletor de jobs parados o deixa agendado quando o nó fica offline (o nó pode voltar), e um job de operador recusado falha, para que o frontend possa escolher de novo, em vez de qualquer um deles ser revinculado ao nó de um participante. O operador pode escolher o id do job (`job_id` opcional, um UUID canônico em minúsculas), de modo que uma requisição repetida após uma resposta perdida é segura: o mesmo id com o mesmo operador, nó e trabalho devolve o job já alocado (200, nada novo gravado, qualquer que seja o seu estado), o mesmo id com trabalho diferente ou um id que outro job usa é recusado (409), e repetições concorrentes alocam exatamente um job. O pareador compartilhado (`matchLocked`, por trás de `FindMatch` e da pré-verificação de job) continua pulando os nós registrados por operador, de modo que os jobs do marketplace de participantes nunca caem neles. **Soluções provisórias:** apenas cargas de trabalho de computação (a impressão precisa do ciclo de vida de confirmação pelo contribuidor, o armazenamento funciona por arrendamentos); cada atribuição ainda carrega a antiga divisão de taxas contribuidor/plataforma até a mudança dos termos de taxa do protocolo (decisão 0002). Verificação: `TestOperatorJob_EndToEnd` (listagem, alocação, sondagem e relatório assinado no canal; outro operador, um nó de participante, um job grande demais, de tamanho zero ou de impressão recusados; uma só resposta para nós desconhecidos e de terceiros), `TestOperatorJob_NodeOffline_StaysOnOperatorNode`, `TestOperatorJob_NodeDeclines_FailsInPlace`, `TestOperatorJob_ChosenJobID_Repeatable`, `TestOperatorJob_ChosenJobID_ConcurrentRepeats`, `TestCreateOperatorJob_OwnNodeOnly`, `TestCreateOperatorJob_SameIDOnce`, `TestCompleteJob_OperatorJobIsNotMetered`, `TestSubmitOperatorJob_*`, `TestNodeRegistry_FindMatch_SkipsOperatorNodes`.
- **A aplicação do DCO está suspensa como medida interina nomeada (2026-07-12).** O workflow `dco.yml` está desativado — não excluído — para o esforço de estabelecimento da pilha, por decisão do curador. Conforme o padrão de proveniência da arquitetura: o pacto em si nunca é suspenso (as contribuições continuam entrando no comum AGPL com entrada = saída, o Contributor Covenant não é afetado); a reativação é um compromisso assumido e é uma única ação (`gh workflow enable DCO`); e a lacuna é honesta — commits feitos durante a janela não podem ser certificados retroativamente, por isso a janela é mantida curta e seu início e seu fim são matéria de registro. Os commits de autoria de agentes continuam carregando `Signed-off-by` durante toda a janela, independentemente disso.

## Declaração de dependências

Consome `sohocloud-protocol` em uma tag de versão publicada — a folha de dependência que este coordenador e os frontends compartilham. Não depende de nenhum frontend nem de nenhum código da economia dos membros; a economia dos membros vive acima desta camada e não deve migrar para baixo, para dentro dela.

## Notas específicas do produto (por último, conforme a regra de ordenação)

Implantação de referência em soholink.org; domínio de confiança `spiffe://soholink.org`. O Cloudy é o frontend de referência. Nenhum dos dois é privilegiado pelo protocolo.

O marketplace transitório de membros aponta para **Check my job** (Verificar meu job) em
`/consumer/job/check`. Hospedagem de aplicativos, computação em lote e inferência de IA
podem ser verificadas em relação à lista de permissões de imagens atual e ao hardware
registrado. As verificações de país, CPU, RAM, GPU, disco, exclusão por propriedade e
exclusão voluntária de recursos são as mesmas usadas pelo despacho. Cada nó excluído é
contado em sua primeira verificação reprovada, de modo que a contagem de um motivo não é
um censo separado de todos os nós que falham nessa condição. Os nós próprios, os nós
explicitamente excluídos e os nós registrados por operador (que ainda não recebem jobs;
ver soluções provisórias) são omitidos por completo.

A pré-verificação lê apenas o estado local do coordenador: ela não agenda, não reserva,
não cria jobs, não gera tokens de job, não toca em pagamentos nem registra a demanda
submetida. `TestJobPreflightIsReadOnlyAndRechecksAvailability` a exercita sem banco de
dados, segredo de token nem agendador. A confirmação usa `SubmitJob` novamente, de modo
que uma prévia não pode contornar uma exclusão voluntária ou uma mudança de imagem
posteriores. Todas as novas rotas do portal exigem a sessão de membro existente. O
coordenador abriga o catálogo de descrições de bloqueios, que somente o portal de frontend
transitório exibe. Essas frases são texto de apresentação, nunca campos do protocolo
compartilhado. Nenhum campo de pessoa nem mensagem de prévia é acrescentado ao protocolo
compartilhado.

**Limites:** prévias que não podem ser alocadas não são contadas como rejeições na sondagem
de demanda. O caminho de submissão existente usa `SLAStandard` (um nó). A prontidão informa
a elegibilidade anunciada, não a reserva de recursos livres nem o sucesso em tempo de
execução. Os heartbeats e a sincronização de exclusões voluntárias podem atrasar; as
barreiras locais do agente continuam prevalecendo. As regras de preços, crédito, reputação
e governança permanecem inalteradas. Estes testes comportamentais não são novos vínculos
do cadastro Janus e não certificam a conformidade da pilha inteira.

### Exemplos de Check my job (Verificar meu job)

A verificação de disponibilidade mostra a imagem verificada e os requisitos de recursos
antes da confirmação. A confirmação submete esse instantâneo verificado, mesmo que o
formulário editável de verificação tenha mudado desde então. SubmitJob valida novamente a
disponibilidade atual. Após um erro de submissão, verifique o painel antes de tentar de
novo; um erro pode deixar o resultado desconhecido. As requisições de pré-verificação
param quando a requisição do portal é cancelada. A telemetria de demanda de disco satura
no valor máximo em MB de 64 bits com sinal, em vez de dar a volta, para entradas de disco
aceitas que sejam incomumente grandes.

Estes exemplos locais usam nós de amostra; nenhum worker executou o job.

![Verificação de disponibilidade de job de computação](docs/screenshots/compute-preflight.png)

![Job agendado após a confirmação](docs/screenshots/compute-job-submitted.png)
