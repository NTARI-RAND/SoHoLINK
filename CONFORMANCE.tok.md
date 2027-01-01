# nasin sama — nasin JFA (Janus-Facing Architecture) (toki pona)

> **toki lili pi lipu ni:** lipu ni li lipu pi kulupu, li tan nasin NTARI "P2-002". lipu suli li lipu Inli "CONFORMANCE.md" (tenpo pi 2026-12-31). ilo sona li pali e lipu ni; kulupu li wile lukin e ona kepeken nasin "P2-002" kipisi "3.1".
>
> **Note:** This is a community rendering under NTARI policy P2-002. The authoritative document is the English original CONFORMANCE.md (snapshot 2026-12-31). Machine-assisted draft pending community review per P2-002 section 3.1.
>
> sina lukin e pakala lon toki ni la o pona e ona: o pali e "fork" lon
> <https://github.com/NTARI-RAND/SoHoLINK>, o pana e "pull request". pana sina
> li pona tawa mi mute.
>
> **lipu Inli li lawa.** lipu ni li tawa lukin, li tawa ala sona pi nasin lawa: lipu ni li ante tan `CONFORMANCE.md` la lipu Inli li lawa. nimi lawa (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), nimi pi poki sona, nimi sitelen en nimi ilo li awen lon toki Inli, tan ni: ona li lipu lawa pi nasin sama.

---

poki lipu ni (repo) li toki e ona sama kepeken nimi pi nasin JFA. ona li toki e ni **lon open**: ijo ale pi ijo esun wan (product) anu pi ma pali wan (deployment) li kama lon monsi; ni li tan lawa pi nanpa toki (ordering rule) pi nasin JFA. toki ale pi nasin sama (conformance claim) li kama wan (bound) tawa ilo wawa (mechanism) en lukin (check) ni: ona tu li wawa e toki ni; ante la toki ni li jo e sitelen ni: ijo pi tenpo lili (stand-in). toki pi wan ala (unbound) li toki esun (marketing).

nasin ni li **nasin JFA** — ona li lipu nasin wan pi kulupu NTARI (unified architecture document), li lipu pi ken ale (free documentation) lon lipu pi jan ale (commons) pi pali ni, kepeken ken AGPL-3.0. ona li toki e nimi pi nasin pali (role), li toki ala e nimi pi ijo esun lon tenpo ale; poki lipu ni li toki e ni: ona li pali e nasin pali seme.

## toki pi nasin pali

ilo SoHoLINK li **ilo insa** (coordinator) pi **kipisi ilo** (substrate) pi nasin JFA: ni li lawa pali pi poka pi ilo Node (node-side orchestration) — kama sona pi ilo Node kepeken lipu pi ken pali (capability listing), wan pi pali en ilo Node (matching) en pana pi tenpo pali (scheduling), tenpo ale pi pali wan tan open tawa pini (employment lifecycle), toki pi mani pana (fee declaration), pini esun kepeken mani pi ma suli (fiat settlement), lawa utala (dispute handling) — en kulupu pi lupa lukin mute (federation of front ends). ilo insa li **nasin pali ni: ilo ante li ken kama lon ona** (pluggable role): ilo ale pi nasin sama (conformant implementation) li ken kama lon ma ona; lupa lukin li ken lawa e ilo insa pi ona sama, anu li ken wan e pali tawa ilo Node lon nasin pi ona sama (directly). ilo insa li pali tawa toki wawa ni pi kipisi ilo (substrate guarantee): **pali wan (coordination) li lon ilo ni: jan pali jo (participant) li ken jo e ona — lupa lili wan pi tomo ilo (hosting chokepoint) pi ken ala weka li lon ala.**

| nimi pi poki lipu ni | nasin pali lon nasin JFA |
|---|---|
| Coordinator (poki lipu ni) | ilo insa: lawa pali pi poka pi ilo Node; ilo ante li ken kama lon ona, li ken kama lon ma ona (replaceable) |
| Frontend (ilo Cloudy en ilo ante) | lupa lukin: ilo kepeken ni: ona li lukin tawa jan kulupu (member-facing application); jan kulupu en esun pi jan kulupu (member economy) li lon ni |
| Node | ilo ni: jan pali jo li jo e ona (participant-owned infrastructure) |
| lipu leko `participants` (table), lupa kama (portal), ilo pali (agent) | **sinpin pi jan kulupu pi tenpo tawa** (transitional member surfaces) — ona li ken pali pi lupa lukin (front-end-owned capability); ona li awen lon ni (hosted) tawa tenpo pi tawa ona (pending migration); lipu CLAUDE.md li pana e sitelen ni tawa ona |

## nasin awen (invariant) en wan ona (binding)

| nasin awen (nasin JFA) | ilo wawa lon ni | lukin |
|---|---|---|
| **jan li kama ala lon linja lon tenpo ale** (wire) | lon tenpo suli kama la ilo insa li jo ala e nasin sona jan (models no persons): poka ante ona (counterparty) li lupa lukin, li ilo Node; nimi lon linja (wire identity) li nimi pali (workload identity) (SPIFFE NodeID) kepeken `sohocloud-protocol`. jan pi ilo suli (operator) li kama awen e ilo Node (register) (`POST /operators/nodes`, lipu ante 030 (migration)) la ilo Node ni li jo ala e jan lon nasin ale: ona li jo ala e jan pali jo, e nimi pi ilo nanpa (hostname), e ma suli (country), e kipisi ma (region), e nanpa pi lon ma (coordinates) — lawa `nodes_exactly_one_owner` pi poki pi sona awen (database constraint) li weka e ijo ale ni lon linja leko (row) pi jan pi ilo suli; insa pi toki wile (request body) li weka e poki ale (field) pi ijo ni ala: nimi pi ilo Node (node ID), ilo open (key), nasin nanpa (algorithm) | poki lipu ni li kepeken nasin insa (protocol) lon nimi pi nanpa nasin pi pana pini (published tag); sinpin jan pi tenpo tawa (transitional person-surface) li jo e sitelen; jan li toki ala e ni: ona li lon ala; `TestMigration030_ExactlyOneOwner`, `TestRegisterOperatorNode_PersonFreeAndKeyed`, `TestRegisterOperatorNode_BadInput_400` |
| **nimi wan taso pi jan pali jo** | lipu leko `participants` wan taso (lipu ante 011) — tu pi jan pana en jan kama jo (provider/consumer split) li lon ala nasin pi lipu leko (schema), li lon ala lipu ilo (code) | nasin pi lipu leko; alasa sitelen (grep) tawa `providers`/`consumers` li pana e lipu pi tenpo pini pi lipu ante taso (migration history) |
| **ken lukin pi mani pana** (fee legibility) | mani pana li lon kepeken nasin wan taso: toki `FeeDeclaration`; ilo insa li pana e sitelen nimi lon ona (coordinator-signed) — tan ona li lon sona (authored), jan li ken lukin e ona (legible), jan li ken utala e ona (contestable) | poki ilo `fees/` (package) pi nasin insa + lipu SPEC |
| **mani pi ma suli li awen mani pi ma suli; mani kulupu (credit) li awen lon tomo ona** | pini esun li kepeken mani pi ma suli taso (ilo Stripe Connect); mani sitelen (token) li lon ala, poki mani (wallet) li lon ala; ona li weka ale tan mani tan jan kulupu (member-issued credit) pi lupa lukin ale | nasin awen lon lipu CLAUDE.md; poki ilo pi pana mani (payment package) li kepeken ilo Stripe taso |
| **sona pi sama ala li lon ala** (information asymmetry) | jan pali jo ale li ken lukin e mani wile (pricing), e nanpa kepeken (metering), e mani kama (earnings) | sinpin pi lupa kama (portal surface); lipu leko pi nanpa kepeken (metering table) |
| **ken lukin pi pana lon ilo Node** (placement legibility) | lukin open pi pali nanpa (compute preflight) en pana pi wile pali (submission) li kepeken ijo sama: lukin pona pi sitelen pi poki ilo (image validation) en lukin pi lon anu lon ala pi lipu nimi (registry predicate); lupa kama li lukin e lipu nimi pi tenpo ni (live registry) kepeken lupa API len (private API); ona li pana e tan pi pakala nanpa wan lon nanpa kulupu (aggregate first-failure reason), li pana ala e nimi pi ilo Node anu pi jan jo (node/owner identifier); ilo Node pi ona sama (own node) li awen weka (excluded) | `TestMatchExplanationUsesPlacementFilters`, `TestMatchExplanationHidesOwnAndExcludedNodes`, `TestJobCheckRendersRealEligibilityWithoutIdentities`, `TestPreflightThroughInternalClient` |
| **sinpin pi lawa kulupu li lon ma ante** (governance surface) | lupa kama pi jan lawa (admin portal) li lon lupa nanpa ante (port); lupa nanpa ni li open tawa ilo nanpa sama taso (local-only), li open ala tawa jan ale lon tenpo ale; ona li sitelen pi nasin pali (role-flag) ala lon lupa kama pi jan ale (public portal) | lipu nasin pi ma pali (deploy configuration) |
| **tan pi ijo pana (provenance): kama = tawa** (inbound = outbound) | ken AGPL-3.0; nasin DCO (`Signed-off-by` lon ante awen ale (commit)); lipu CLA li lon ala | lipu ken (license); linja pali DCO (workflow) (o lukin e ijo pi tenpo lili: wawa lawa (enforcement) li lape lon tenpo insa pi nimi lon (named interim)) |

## ijo pi tenpo lili en ijo pi pini ala

- **sinpin pi jan kulupu pi tenpo tawa.** ilo pali pi ilo Node (node agent), lupa kama pi jan kulupu (member portal), lipu leko `participants`, en ilo pi open ilo (installer) li ken pali pi lupa lukin; ona li awen lon ni tan tenpo pini pi nasin pali tu (dual-role era), tawa tenpo pi tawa ona. ona li jo e sitelen, li awen pali; jan li toki ala e ni lon tenpo ale: ona li nasin pali pi tenpo suli kama (long-term role) pi ilo insa.
- **kulupu pi ilo insa mute (coordinator federation) li pini wile pi sitelen nasin (design target); jan li pali ala e ona.** sitelen awen pi jan lukin (witnessed checkpoint) (ni li nasin pi ken lukin pi lipu lon (certificate-transparency model); ma ona li awen (reserved) lon kipisi sona (record layer), lon ijo pi insa ala `anchor/` (stub) pi nasin insa) li pini wile pi nimi lon (named target) tawa awen tan toki tu lon insa pi ilo insa mute (cross-coordinator non-equivocation). tenpo pi pini wile ni li kama ala la ni li ma pali pi ilo insa wan taso (single-coordinator deployment): wile sona nanpa 7 pi pini ala (open problem) pi nasin JFA — pali nanpa pi lawa sama (sovereign compute) li pana e ken pi weka ilo (mechanical exit), li pana ala e ken pi weka esun (economic exit) — li lon ale, li jo e nimi taso, li pini ala (named, not solved).
- **lukin nimi (authentication) pi lupa lukin sama jan pi ilo suli (frontend-as-operator) — BUILT (pali pini) lon linja pi pali wan (coordination wire).** tenpo ni la sinpin `/v0` pi poka pi ilo Node en kama awen pi ilo open pi jan ale pi ilo Node (node-pubkey enrollment) li kama jo e toki pi jan pi ilo suli kepeken nasin 2 tan 7 (operator transmission) (kulupu pi ilo open luka tu li ante lon tenpo (rotating seven-key set), linja sewi `X-SohoCloud-Operator` (header), lupa pi pana sin (replay window) tawa `(operator,coordinator)` wan wan) kepeken ilo ni: ona li wile e nasin pi jan pi ilo suli anu e nasin SPIFFE (operator-or-SPIFFE selector): linja sewi ni li lon la ona li wile e nasin pi jan pi ilo suli; ona li lon ala la nasin SPIFFE pi tenpo ni li awen tawa ilo Node pi nasin ona sama (direct) anu ilo Node poka (satellite). lon nasin tu la nimi lon pi ilo Node (node authenticity) li kama tan sitelen nimi ed25519 pi toki wan wan (ilo li lukin e ona kepeken `node_protocol_keys`); tan ni la nasin pi pana tawa pi jan pi ilo suli (operator-relay path) li pana ala e lipu SVID sin tawa ilo Node wan wan. lon nasin pi jan pi ilo suli la ilo linja (adapter) li wan e toki wan wan tawa jan pi ilo suli ni: ona li kama awen e ilo Node ni (`nodes.operator_id`, lipu ante 030): jan pi ilo suli li ken toki lon nimi pi ilo Node pi ona sama taso; ona li ken ala toki lon nimi pi ilo Node pi jan ante pi ilo suli lon tenpo ale, li ken ala toki lon nimi pi ilo Node pi jan pali jo lon tenpo ale. lukin: lukin ilo lili `OperatorAuth`/`OperatorOrSPIFFE` (unit test); kulupu lukin Suite B pi ilo pi lukin ilo pi nasin sama (conformance harness); `TestAdapter_Bind_OperatorPath`; `TestV0_OperatorPath_EndToEnd` (lipu pi ken pali, toki pi lon awen (heartbeat) en alasa pali (job poll) li kama pana tawa lon linja (relayed); sitelen ken (credential) pi jan ante pi ilo suli li kama weka). ijo pi pini ala (residual): tenpo ni la jan ala pi ilo suli li pini e kama awen tan open tawa pini (end-to-end) (ni li awen tan nasin tawa pi lipu toki tawa nasin 2FA (mail transport)); tan ni la lukin pi nasin ni li pini lon lukin ilo (test), li pini ala lon kepeken lon (production) lon tenpo ni.
- **poka ante pi pini esun kepeken mani pi ma suli (fiat settlement counterparty).** tawa ilo Node pi kama awen tan jan pi ilo suli (operator-registered node) la lipu wile 0002 pi ilo Cloudy (decision) li toki e ni: ilo insa li pini e esun lon poka pi lupa lukin taso, tawa mani pana pi nasin tawa taso (transport fee), li pana ala e mani tawa jan kulupu — ilo Node pi jan pi ilo suli (operator-owned node) li kama ala lon tenpo ale tawa ilo ni: ona li open e pana mani Stripe (payout releaser) (`EligiblePayouts` li wan e lipu leko kepeken `participants` (join); lukin: `TestEligiblePayouts_SkipsOperatorNodes`). jan li pali ala e mani pana pi nasin tawa lon tenpo ni. ilo Node pi jan pali jo (participant-owned node) li awen jo e pana mani Stripe pi tenpo tawa; ni li awen tawa tenpo pi tawa ona; nasin tu la pini esun li awen lon poka pi mani pi ma suli, li kama ala wan tawa mani tan jan kulupu lon tenpo ale.
- **ilo Node pi kama awen tan jan pi ilo suli li kama jo e pali tan jan ona pi ilo suli taso (kipisi pali 2, slice).** jan pi ilo suli li pana e pali lon ilo Node wan pi ona sama (place) kepeken `POST /operators/jobs` (sitelen ken pi jan pi ilo suli taso; lipu ante 031 li awen e `jobs.operator_id`; pali li jo e jan pana wan taso (submitter)). jan esun (buyer) li wile e jan pali (producer) lon lupa lukin pi jan pi ilo suli; tan ni la ona li wile e ilo Node kin; mani wile li lon lupa lukin ni (lipu wile 0002 en 0003 pi ilo Cloudy): nasin lupa ni (route) li kama jo ala e jan esun, li kama jo ala e mani wile; ilo insa li wan ala e pali tawa ilo Node, li pana ala e mani wile tawa pali ni, li alasa ala e sona lon ilo Stripe (lookup), li sitelen ala e linja leko pi nanpa kepeken (metering row) lon pini pi pali ni. sitelen pi poki ilo (image) li kama lukin kepeken lipu pi ijo ken (allowlist); ilo Node li kama lukin kepeken lukin sama pi pana lon ilo Node (placement check) ni: ilo pi wan pali (matcher) li kepeken ona; lukin pi jan jo (ownership) li nanpa wan; ilo Node pi sona ala en ilo Node pi jan jo ante li kama jo e toki pana sama wan (one answer). pali pi jan pi ilo suli (operator job) li weka ala tan ilo Node pi jan pi ilo suli lon tenpo ale: ilo Node li weka tan linja (offline) la ilo pi weka pali pi tenpo pini (stale-job reaper) li awen e pali ni lon tenpo pana ona (scheduled) (ilo Node li ken kama sin); ilo Node li wile ala e pali pi jan pi ilo suli (declined) la pali ni li pakala (fail); tan ni la lupa lukin li ken wile sin; nasin tu ni la pali li kama ala wan sin tawa ilo Node pi jan pali jo (rebound). jan pi ilo suli li ken wile e nimi pi pali wan (job id) (`job_id`: ona li ken lon, li ken lon ala (optional); ona li nimi UUID pi nasin wan pi sitelen lili (lowercase canonical UUID)); tan ni la toki pana (answer) li weka la toki wile sin sama li pakala ala (safe): nimi sama en jan sama pi ilo suli en ilo Node sama en pali sama la pali pi pana pini li kama (200; ijo sin ala li kama sitelen; nasin lon ona (state) li seme la ni li ante ala); nimi sama en pali ante, anu nimi ni: pali ante li kepeken ona, la toki wile li kama weka (409); toki wile sin mute pi tenpo sama (concurrent repeat) li pana e pali wan taso lon ilo Node. ilo pi wan pali pi kepeken sama (shared matcher) (`matchLocked`; ona li lon monsi pi `FindMatch` en lukin open pali) li awen lukin ala e ilo Node pi kama awen tan jan pi ilo suli (skip); tan ni la pali pi ma esun pi jan pali jo (participant marketplace job) li kama ala lon ona lon tenpo ale. **ijo pi tenpo lili:** pali nanpa taso (compute workload) (sitelen ijo (print) li wile e tenpo ale pi toki lon tan jan pana, tan open tawa pini (contributor-confirmation lifecycle); ma awen (storage) li pali kepeken ken jo pi tenpo lili (lease)); pali pana wan wan (assignment) li awen jo e kipisi pi mani pana pi tenpo pini lon jan pana en ilo suli (contributor/platform fee split); ni li awen tawa ante pi lawa pi mani pana pi nasin insa (protocol fee-terms change) (lipu wile 0002). lukin: `TestOperatorJob_EndToEnd` (lipu pi ken pali, pana lon ilo Node, alasa pali, en toki pi pali pini pi sitelen nimi (signed report) li lon linja; jan ante pi ilo suli, ilo Node pi jan pali jo, pali pi suli ike (oversized), pali pi suli ala (zero-size), en pali pi sitelen ijo li kama weka; ilo Node pi sona ala en ilo Node pi jan ante li kama jo e toki pana sama wan), `TestOperatorJob_NodeOffline_StaysOnOperatorNode`, `TestOperatorJob_NodeDeclines_FailsInPlace`, `TestOperatorJob_ChosenJobID_Repeatable`, `TestOperatorJob_ChosenJobID_ConcurrentRepeats`, `TestCreateOperatorJob_OwnNodeOnly`, `TestCreateOperatorJob_SameIDOnce`, `TestCompleteJob_OperatorJobIsNotMetered`, `TestSubmitOperatorJob_*`, `TestNodeRegistry_FindMatch_SkipsOperatorNodes`.
- **wawa lawa pi nasin DCO li lape lon tenpo insa pi nimi lon (2026-07-12).** linja pali `dco.yml` li lape (disabled) — jan li weka ala e ona — tawa pali wawa pi open pi kulupu ilo (stack-establishment push), tan wile pi jan awen (steward). tan nasin lawa pi nasin JFA pi tan pi ijo pana (provenance standard): toki awen (covenant) li lape ala lon tenpo ale (ijo pana (contribution) li awen kama lon lipu pi jan ale pi ken AGPL kepeken nasin kama = tawa; lipu Contributor Covenant li ante ala); kama sin pi wawa lawa (reinstatement) li wile awen (committed), li pali wan taso (`gh workflow enable DCO`); jan li toki lon e lupa ni (gap) — ante awen pi lupa tenpo ni (window) li ken ala kama jo e sitelen lon (certified) lon tenpo kama (retroactively); tan ni la lupa tenpo li awen lili; open ona en pini ona li lon lipu awen (matter of record). ante awen tan ilo pali (agent-authored commit) li awen jo e `Signed-off-by` lon lupa tenpo ale; ijo ante li ante ala e ni (regardless).

## toki pi ijo pi wile kepeken (dependency declaration)

poki lipu ni li kepeken `sohocloud-protocol` lon nimi pi nanpa nasin pi pana pini — ona li ijo pini pi linja pi wile kepeken (dependency leaf); ilo insa ni en lupa lukin li kepeken ona sama. poki lipu ni li wile kepeken ala e lupa lukin, li wile kepeken ala e lipu ilo pi esun pi jan kulupu (member-economy code); esun pi jan kulupu li lon sewi pi kipisi ni; ona o tawa ala anpa, o kama ala lon insa pi kipisi ni.

## toki pi ijo esun ni taso (lon pini, tan lawa pi nanpa toki)

ma pali pi lipu sama (reference deployment) li lon soholink.org; ma pi pilin pona (trust domain) li `spiffe://soholink.org`. ilo Cloudy li lupa lukin pi lipu sama (reference front end). nasin insa li pana ala e ken sewi tawa ona tu (privileged).

ma esun pi jan kulupu pi tenpo tawa (transitional member marketplace) li pana e nasin tawa
**Check my job** (o lukin e pali mi) lon `/consumer/job/check`. jan li ken lukin e tomo pi
ilo kepeken (app hosting), e pali nanpa kulupu (batch compute), e pali pi ilo sona
(AI inference) kepeken lipu pi ijo ken pi tenpo ni tawa sitelen pi poki ilo
(image allowlist), kepeken ilo kiwen pi kama awen (registered hardware). lukin pi ma suli,
pi ilo CPU, pi ilo RAM, pi ilo GPU, pi ma awen kiwen (disk), pi weka tan jo sama
(ownership exclusion), en pi toki pi wile ala pi ken ilo (resource opt-out) li sama lukin
ni: pana pali (dispatch) li kepeken ona. ilo Node weka wan wan (excluded node) li kama
nanpa lon lukin pakala nanpa wan ona taso; tan ni la nanpa pi tan wan (reason count) li
nanpa ante ala pi ilo Node ale ni: ona li pakala lon lukin ni (separate census). ilo Node
pi ona sama, ilo Node pi weka tan toki lon (explicitly excluded), en ilo Node pi kama
awen tan jan pi ilo suli (ona li kama jo ala e pali lon tenpo ni; o lukin e ijo pi tenpo
lili) li weka ale.

lukin open (preflight) li lukin e sona pi tenpo ni pi ilo insa ni taso
(local coordinator state): ona li pana ala e tenpo pali, li awen ala e ken ilo (reserve),
li pali ala e pali sin, li pali ala e nimi ken pali (job token), li ante ala e pana mani
(payment), li sitelen ala e wile esun pi pana pini (submitted demand).
`TestJobPreflightIsReadOnlyAndRechecksAvailability` li pali e ona lon tenpo ni: poki pi
sona awen (DB), nimi len pi nimi ken (token secret), en ilo pi pana tenpo (scheduler) li
lon ala. toki lon (confirmation) li kepeken sin e `SubmitJob`; tan ni la lukin sinpin
(preview) li ken ala tawa lon poka (bypass) pi toki pi wile ala pi tenpo kama anu pi ante
pi sitelen pi poki ilo. nasin lupa sin ale pi lupa kama (portal route) li wile e tenpo
kepeken pi jan kulupu, pi tenpo ni (existing member session). ilo insa li awen e lipu
kulupu pi toki pi tan pi ken ala (blocker-description catalog); lupa kama pi lupa lukin
pi tenpo tawa taso li pana e ona tawa lukin. toki ni li toki tawa lukin
(presentation text), li poki ala pi nasin insa pi kepeken sama (shared protocol field) lon
tenpo ale. poki jan (person field) en toki pi lukin sinpin (preview message) li kama ala
lon nasin insa pi kepeken sama.

**selo (limits):** lukin sinpin li ken ala kama lon ilo Node (placed) la ona li kama ala
nanpa sama weka (rejection) lon alasa sona pi wile esun (demand sounding). nasin pi pana
pi wile pali, pi tenpo ni (existing submission path), li kepeken `SLAStandard` (ilo Node
wan). sona pi pali ken (readiness) li toki e ken ni: ilo Node li toki e ona
(advertised eligibility); ona li toki ala e awen pi ken ilo pi pali ala
(free-resource reservation) anu e pona pi tenpo pali (runtime success). toki pi lon awen
en sama pi toki pi wile ala (opt-out synchronization) li ken kama kepeken tenpo suli
(lag); lupa awen pi ilo pali lon ilo Node ona (local gate) li awen lawa (authoritative).
lawa pi mani wile, pi mani kulupu, pi sona jan (reputation), pi lawa kulupu (governance)
li ante ala. lukin ilo ni pi pali lon (behavioral test) li wan sin ala pi lipu nimi Janus
(Janus registry binding), li pana ala e sitelen lon pi nasin sama pi kulupu ilo ale
(whole-stack conformance).

### pali lukin: Check my job (o lukin e pali mi)

toki lon li kama ala la lukin pi ken lon (availability check) li pana e sitelen pi poki
ilo, pi lukin pini, e wile pi ken ilo (resource requirement) tawa lukin. toki lon li pana
e sitelen ni pi tenpo wan pi lukin pini (checked snapshot); lipu pana pi lukin ni, pi ken
ante (editable check form), li ante lon tenpo kama la ni li sama. ilo SubmitJob li lukin
sin e ken lon pi tenpo ni. pakala lon pana pi wile pali (submission error) li kama la o
lukin e sinpin sona (dashboard); ni li pini la o pali sin; pakala li ken pana e ni: jan li
sona ala e pini (outcome). toki wile pi lukin open (preflight request) li pini lon tenpo
ni: toki wile pi lupa kama li kama weka (cancelled). sona kama pi wile pi ma awen kiwen
(disk demand telemetry) li awen lon nanpa MB sewi nanpa wan pi nanpa pi kipisi lili 64 pi
ken lili tan ala (maximum signed MB value), li kama ala nanpa sike (wrapping), tawa nanpa
suli nasa pi ma awen kiwen ni: ilo li kama jo e ona (unusually large accepted disk input).

pali lukin ni pi ilo nanpa sama (local example) li kepeken ilo Node pi lukin taso
(sample node); ilo ala pi pali lon (worker) li pali e pali ni.

![lukin pi ken lon tawa pali nanpa](docs/screenshots/compute-preflight.png)

![pali pi tenpo pana, lon monsi pi toki lon](docs/screenshots/compute-job-submitted.png)
