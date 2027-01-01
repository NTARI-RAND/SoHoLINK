> Traduction communautaire (brouillon) — politique NTARI P2-002, Diffusion multilingue mondiale. Source : CONFORMANCE.md (original anglais, instantané du 2026-12-31). Brouillon communautaire assisté par machine, en attente de relecture par le mainteneur régional conformément à P2-002 §3.1. Les spécifications techniques essentielles restent en anglais conformément au §2.2.
>
> Vous avez remarqué une erreur de traduction ? N'hésitez pas à la corriger
> vous-même : forkez le dépôt <https://github.com/NTARI-RAND/SoHoLINK> et
> ouvrez une pull request. Les corrections de traduction sont des
> contributions précieuses, tout autant que le code.

> L'original anglais est normatif. Cette traduction est proposée pour la lecture, non pour l'interprétation : là où elle diverge de `CONFORMANCE.md`, l'anglais prévaut. Les mots-clés normatifs (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), les noms de champs, les libellés et les identifiants sont conservés en anglais, car ils constituent le contrat de conformité.

# Conformité — architecture bifrons (Janus-Facing Architecture)

L'autodescription du dépôt dans les termes propres à l'architecture, énoncée **avant** tout élément propre au produit ou au déploiement, conformément à la règle d'ordonnancement de l'architecture. Chaque affirmation de conformité est rattachée au mécanisme et à la vérification qui la font respecter, ou bien elle est étiquetée comme substitution. Une prose non rattachée est du marketing.

L'architecture est l'**architecture bifrons (JFA)** — le document d'architecture unifié de NTARI, une documentation libre placée sous les communs AGPL-3.0 du projet. Elle nomme des rôles, jamais des produits ; ce dépôt déclare le rôle qu'il remplit.

## Déclaration de rôle

SoHoLINK est le **coordinateur** d'un **substrat** JFA : l'orchestration côté nœud — la reconnaissance des nœuds au moyen des annonces de capacités, l'appariement et la planification, le cycle de vie de l'emploi, les déclarations de frais, le règlement en monnaie fiduciaire, le traitement des litiges — et la fédération des frontends. Le coordinateur est un **rôle interchangeable** : toute implémentation conforme peut le remplacer, et un frontend peut exécuter le sien ou s'apparier directement avec des nœuds. La garantie du substrat qu'il sert : **une coordination sur une infrastructure que les participants peuvent détenir — aucun point d'étranglement d'hébergement inamovible.**

| Terme de ce dépôt | Rôle dans l'architecture |
|---|---|
| Coordinateur (ce dépôt) | le coordinateur : l'orchestration côté nœud, interchangeable, remplaçable |
| Frontend (Cloudy et autres) | un frontend : l'application destinée aux membres ; là où vivent les membres et l'économie des membres |
| Nœud | une infrastructure détenue par les participants |
| Table `participants`, portail, agent | **surfaces transitoires destinées aux membres** — des capacités détenues par le frontend, hébergées ici en attendant leur migration, étiquetées comme telles dans CLAUDE.md |

## Invariants et leurs rattachements

| Invariant (architecture) | Mécanisme ici | Vérification |
|---|---|---|
| **Les personnes n'apparaissent jamais sur le fil** | À long terme, le coordinateur ne modélise aucune personne : les contreparties sont des frontends et des nœuds ; l'identité sur le fil est l'identité de charge de travail (SPIFFE NodeID) via `sohocloud-protocol`. Un nœud qu'un opérateur enregistre (`POST /operators/nodes`, migration 030) ne porte absolument aucune personne : ni participant, ni nom d'hôte, ni pays, ni région, ni coordonnées — la contrainte `nodes_exactly_one_owner` de la base de données refuse chacun d'eux sur une ligne détenue par un opérateur, et le corps de la requête refuse tout champ autre que l'ID du nœud, la clé et l'algorithme | Protocole consommé à une étiquette publiée ; les surfaces transitoires relatives aux personnes sont étiquetées, non niées ; `TestMigration030_ExactlyOneOwner`, `TestRegisterOperatorNode_PersonFreeAndKeyed`, `TestRegisterOperatorNode_BadInput_400` |
| **Identité unique du participant** | Une seule table `participants` (migration 011) — aucune séparation fournisseur/consommateur n'existe dans le schéma ni dans le code | Schéma ; une recherche grep de `providers`/`consumers` ne renvoie que l'historique des migrations |
| **Lisibilité des frais** | Les frais n'existent que sous la forme de messages `FeeDeclaration` signés par le coordinateur — dotés d'un auteur, lisibles, contestables | Paquet `fees/` du protocole + SPEC |
| **La monnaie fiduciaire reste fiduciaire ; le crédit reste chez lui** | Le règlement se fait purement en monnaie fiduciaire (Stripe Connect) ; aucun jeton, aucun portefeuille ; strictement séparé du crédit émis par les membres de tout frontend | Invariant de CLAUDE.md ; le paquet de paiement ne touche qu'à Stripe |
| **Aucune asymétrie d'information** | La tarification, le comptage et les gains sont visibles par tous les participants | Surfaces du portail ; tables de comptage |
| **Lisibilité du placement** | Le contrôle préalable de calcul partage la validation d'image et les prédicats d'annuaire avec la soumission ; le portail vérifie l'annuaire en direct via l'API privée ; il renvoie les motifs agrégés de premier échec, sans identifiants de nœud ni de propriétaire ; les nœuds détenus en propre restent exclus | `TestMatchExplanationUsesPlacementFilters`, `TestMatchExplanationHidesOwnAndExcludedNodes`, `TestJobCheckRendersRealEligibilityWithoutIdentities`, `TestPreflightThroughInternalClient` |
| **Surface de gouvernance séparée** | Portail d'administration sur un port distinct, uniquement local, jamais exposé publiquement, et non des indicateurs de rôle sur le portail public | Configuration de déploiement |
| **Provenance entrant = sortant** | AGPL-3.0 ; DCO (`Signed-off-by` à chaque commit), aucun CLA | Licence ; workflow DCO (voir les substitutions : application suspendue à titre de mesure provisoire désignée) |

## Substitutions et résidus ouverts

- **Surfaces transitoires destinées aux membres.** L'agent de nœud, le portail des membres, la table `participants` et l'installateur sont des capacités détenues par le frontend, hébergées ici depuis l'époque du double rôle, en attendant leur migration. Elles sont étiquetées, maintenues en état de fonctionnement, et jamais décrites comme le rôle à long terme du coordinateur.
- **La fédération des coordinateurs est une cible de conception, non construite.** Les points de contrôle attestés par des témoins (le modèle de transparence des certificats réservé dans la couche Registre et l'ébauche `anchor/` du protocole) sont la cible désignée pour la non-équivocation entre coordinateurs. D'ici là, il s'agit d'un déploiement à coordinateur unique : le problème ouvert 7 de l'architecture — le calcul souverain procure une sortie mécanique, non économique — s'applique pleinement et est nommé, non résolu.
- **Authentification du frontend en tant qu'opérateur — BUILT (construite) sur le fil de coordination.** La surface `/v0` côté nœud et l'enrôlement des clés publiques de nœud acceptent désormais une transmission d'opérateur 2-sur-7 (jeu de sept clés en rotation, en-tête `X-SohoCloud-Operator`, fenêtre anti-rejeu par `(operator,coordinator)`) via un sélecteur opérateur-ou-SPIFFE : l'en-tête sélectionne le chemin opérateur ; son absence conserve le chemin SPIFFE existant pour les nœuds directs/satellites. Dans les deux chemins, l'authenticité du nœud provient de la signature ed25519 propre à chaque message (vérifiée par rapport à `node_protocol_keys`), de sorte que le chemin de relais par opérateur n'ajoute aucun SVID par nœud. Sur le chemin opérateur, l'adaptateur rattache chaque message à l'opérateur qui a enregistré le nœud (`nodes.operator_id`, migration 030) : un opérateur ne peut parler que pour ses propres nœuds, jamais pour ceux d'un autre opérateur et jamais pour ceux d'un participant. Vérification : tests unitaires `OperatorAuth`/`OperatorOrSPIFFE` ; Suite B du harnais de conformité ; `TestAdapter_Bind_OperatorPath` ; `TestV0_OperatorPath_EndToEnd` (annonce, battement de cœur et interrogation des tâches relayés sur le fil ; le justificatif d'identité d'un autre opérateur est refusé). Résidu : aucun opérateur n'a encore mené l'enrôlement à son terme de bout en bout (bloqué par le transport des e-mails de 2FA), de sorte que le chemin est vérifié en test, pas encore en production.
- **Contrepartie du règlement en monnaie fiduciaire.** Pour les nœuds enregistrés par un opérateur, la décision 0002 de Cloudy répond à cette question : le coordinateur ne règle qu'avec le frontend, uniquement pour des frais de transport, et ne paie aucun membre — un nœud détenu par un opérateur n'atteint jamais le mécanisme de libération des versements Stripe (`EligiblePayouts` fait sa jointure à travers `participants` ; vérification `TestEligiblePayouts_SkipsOperatorNodes`). Les frais de transport eux-mêmes ne sont pas encore construits. Les nœuds détenus par des participants conservent le versement Stripe transitoire jusqu'à leur migration ; dans les deux cas, le règlement reste du côté de la monnaie fiduciaire, sans jamais être confondu avec le crédit des membres.
- **Les nœuds enregistrés par un opérateur ne reçoivent des tâches que de leur opérateur (tranche 2).** Un opérateur place une tâche sur l'un de ses propres nœuds avec `POST /operators/jobs` (justificatif d'identité d'opérateur uniquement ; la migration 031 enregistre `jobs.operator_id`, et une tâche a exactement un soumetteur). L'acheteur a choisi le producteur, et donc le nœud, dans le frontend de l'opérateur, là où vivent les prix (décisions 0002 et 0003 de Cloudy) : la route n'accepte ni acheteur ni prix, le coordinateur ne fait pour elle ni appariement ni tarification, n'effectue aucune recherche Stripe et n'écrit aucune ligne de comptage lorsqu'elle se termine. L'image est vérifiée par rapport à la liste d'autorisation, et le nœud par rapport aux mêmes vérifications de placement que celles qu'utilise l'apparieur ; la propriété est vérifiée en premier, avec une seule réponse pour un nœud inconnu et pour le nœud d'un autre propriétaire. Une tâche d'opérateur ne quitte jamais le nœud de l'opérateur : le faucheur de tâches périmées la laisse planifiée lorsque le nœud passe hors ligne (le nœud peut revenir), et une tâche d'opérateur refusée échoue afin que le frontend puisse choisir de nouveau, au lieu que l'une ou l'autre soit réaffectée au nœud d'un participant. L'opérateur peut choisir l'identifiant de la tâche (`job_id` facultatif, un UUID canonique en minuscules), de sorte qu'une requête répétée après une réponse perdue est sans danger : le même identifiant avec le même opérateur, le même nœud et le même travail renvoie la tâche déjà placée (200, rien de nouveau n'est écrit, quel que soit son état), le même identifiant avec un travail différent, ou un identifiant qu'une autre tâche utilise, est refusé (409), et des répétitions concurrentes placent exactement une tâche. L'apparieur partagé (`matchLocked`, derrière `FindMatch` et le contrôle préalable de tâche) continue d'ignorer les nœuds enregistrés par un opérateur, de sorte que les tâches de la place de marché des participants n'y atterrissent jamais. **Substitutions :** charges de travail de calcul uniquement (l'impression nécessite le cycle de vie de confirmation par le contributeur, le stockage fonctionne sur des baux) ; chaque affectation porte encore l'ancienne répartition des frais contributeur/plateforme jusqu'à ce que les conditions de frais du protocole changent (décision 0002). Vérification : `TestOperatorJob_EndToEnd` (annonce, placement, interrogation et rapport signé sur le fil ; un autre opérateur, le nœud d'un participant, une tâche surdimensionnée, de taille nulle ou d'impression sont refusés ; une seule réponse pour les nœuds inconnus et ceux d'autrui), `TestOperatorJob_NodeOffline_StaysOnOperatorNode`, `TestOperatorJob_NodeDeclines_FailsInPlace`, `TestOperatorJob_ChosenJobID_Repeatable`, `TestOperatorJob_ChosenJobID_ConcurrentRepeats`, `TestCreateOperatorJob_OwnNodeOnly`, `TestCreateOperatorJob_SameIDOnce`, `TestCompleteJob_OperatorJobIsNotMetered`, `TestSubmitOperatorJob_*`, `TestNodeRegistry_FindMatch_SkipsOperatorNodes`.
- **L'application du DCO est suspendue à titre de mesure provisoire désignée (2026-07-12).** Le workflow `dco.yml` est désactivé — non supprimé — pour l'effort de mise en place de la pile, par décision de l'intendant. Conformément à la norme de provenance de l'architecture : le pacte lui-même n'est jamais suspendu (les contributions entrent toujours dans les communs AGPL selon le principe entrant = sortant, le Contributor Covenant n'étant pas affecté) ; le rétablissement fait l'objet d'un engagement et tient en une seule action (`gh workflow enable DCO`) ; et la lacune est honnête — les commits effectués pendant la fenêtre ne peuvent pas être certifiés rétroactivement, c'est pourquoi la fenêtre est maintenue courte, et son début comme sa fin sont consignés. Les commits rédigés par des agents continuent de porter `Signed-off-by` pendant toute la fenêtre, quoi qu'il en soit.

## Déclaration de dépendances

Consomme `sohocloud-protocol` à une étiquette de version publiée — la feuille de dépendances que partagent ce coordinateur et les frontends. Ne dépend d'aucun frontend ni d'aucun code de l'économie des membres ; l'économie des membres vit au-dessus de cette couche et ne doit pas migrer vers le bas, dans celle-ci.

## Notes propres au produit (en dernier, conformément à la règle d'ordonnancement)

Déploiement de référence sur soholink.org ; domaine de confiance `spiffe://soholink.org`. Cloudy est le frontend de référence. Aucun des deux n'est privilégié par le protocole.

La place de marché transitoire des membres renvoie vers **Check my job**
(Vérifier ma tâche) à l'adresse `/consumer/job/check`. L'hébergement d'applications, le
calcul par lots et l'inférence d'IA peuvent être vérifiés par rapport à la liste
d'autorisation d'images actuelle et au matériel enregistré. Les vérifications de pays, de
CPU, de RAM, de GPU, de disque, d'exclusion liée à la propriété et de retrait volontaire
de ressources sont les mêmes que celles utilisées par la répartition. Chaque nœud exclu
est compté à sa première vérification échouée, de sorte qu'un décompte par motif n'est
pas un recensement distinct de tous les nœuds qui échouent à cette condition. Les nœuds
détenus en propre, les nœuds explicitement exclus et les nœuds enregistrés par un
opérateur (qui ne reçoivent pas encore de tâches ; voir les substitutions) sont
entièrement omis.

Le contrôle préalable ne lit que l'état local du coordinateur : il ne planifie pas, ne
réserve pas, ne crée pas de tâches, ne génère pas de jetons de tâche, ne touche pas aux
paiements et n'enregistre pas la demande soumise.
`TestJobPreflightIsReadOnlyAndRechecksAvailability` le met à l'épreuve sans base de
données, sans secret de jeton et sans planificateur. La confirmation utilise de nouveau `SubmitJob`, de
sorte qu'un aperçu ne peut pas contourner un retrait volontaire ou un changement d'image
ultérieurs. Toutes les nouvelles routes du portail exigent la session de membre existante.
Le coordinateur héberge le catalogue des descriptions de blocage, que seul le portail
transitoire du frontend affiche. Ces phrases sont du texte de présentation, jamais des
champs du protocole partagé. Aucun champ de personne ni message d'aperçu n'est ajouté au
protocole partagé.

**Limites :** les aperçus qui ne peuvent pas être placés ne sont pas comptés comme des
rejets dans le sondage de la demande. Le chemin de soumission existant utilise
`SLAStandard` (un nœud). L'état de préparation indique l'éligibilité annoncée, et non la
réservation de ressources libres ni la réussite à l'exécution. Les battements de cœur et
la synchronisation des retraits volontaires peuvent prendre du retard ; les barrières
locales de l'agent continuent de faire autorité. Les règles de tarification, de crédit,
de réputation et de gouvernance sont inchangées. Ces tests de comportement ne sont pas de
nouveaux rattachements de l'annuaire Janus et ne certifient pas la conformité de la pile
entière.

### Exemples de Check my job (Vérifier ma tâche)

La vérification de disponibilité montre l'image vérifiée et les exigences de ressources
avant la confirmation. La confirmation soumet cet instantané vérifié, même si le
formulaire de vérification modifiable a changé depuis. SubmitJob valide de nouveau la
disponibilité actuelle. Après une erreur de soumission, consultez le tableau de bord avant
de réessayer ; une erreur peut laisser le résultat inconnu. Les requêtes de contrôle
préalable s'arrêtent lorsque la requête du portail est annulée. La télémétrie de la
demande de disque sature à la valeur maximale signée sur 64 bits en MB au lieu de
reboucler pour les entrées de disque acceptées inhabituellement grandes.

Ces exemples locaux utilisent des nœuds d'exemple ; aucun worker n'a exécuté la tâche.

![Vérification de disponibilité d'une tâche de calcul](docs/screenshots/compute-preflight.png)

![Tâche planifiée après confirmation](docs/screenshots/compute-job-submitted.png)
