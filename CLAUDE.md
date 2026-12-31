# SoHoLINK v2 — Claude Code Context

## What This Project Is
SoHoLINK is the COORDINATOR of the Substrate compute economy (NTARI decision,
2026-07-04). Its job is orchestration: node recognition via capability listings,
matching and scheduling, the employment lifecycle, fee declarations, fiat
settlement, dispute handling — plus FEDERATION of frontends. Members contribute
idle personal machines — SOHO servers, phones, Smart TVs, laptops — as compute
nodes through a frontend platform (Cloudy) and earn fiat dollars; other members
buy compute, storage, print, and CDN capacity on demand. SoHoLINK never touches
member hardware, and long-term models no persons: its counterparties are
frontends and nodes.

Transitional reality: the node agent (`internal/agent`, `cmd/agent`), the member
portal (`internal/portal`, `cmd/portal`, `web/`), the `participants` table, and
the MSI installer are Cloudy-owned capabilities currently hosted in this
coordinator repo, pending migration. They keep working here; do not pretend the
move has happened, and do not describe them as SoHoLINK's long-term role. See
"Architectural Philosophy" and the MEMBER/PARTICIPANT/NODE glossary below.

No tokens, no wallets. Pure fiat via Stripe Connect — kept strictly separate
from Cloudy's member-issued credit (economy-layer invariant).
Members own and control their hardware. The coordinator never touches it.

This is a ground-up v2 rebuild. The old build is on the `legacy-v1` branch.
Do not reference it. Do not continue or fix it.

## Workflow Discipline
SoHoLINK uses a three-layer workflow. Claude Code is layer 2 — the execution layer.

1. **Claude Chat (design layer):** Produces the specification. Audits files, reads
   SDK source, identifies all changes needed, proposes the complete implementation
   plan. Does not write code.
2. **Claude Code (execution layer):** Receives precise, fully-specified instructions.
   Writes only what is specified. Does not deviate, does not add unrequested cleanup,
   does not take autonomous action between instructions.
3. **Human (review layer):** Reviews every diff before commit. Approves or rejects.

**Never act between instructions.** Autonomous cleanup, reformatting, memory writes,
or CLAUDE.md edits that were not requested are violations of this discipline.
When in doubt, stop and report — do not act.

Commit messages are drafted by Claude Code (which has direct diff visibility),
audited by Claude Chat, and authorized by the human. Do not append
Co-Authored-By or other tool/vanity attribution trailers. **`Signed-off-by`
IS required** on every commit (amended 2026-07-09): the repo adopted DCO
inbound=outbound governance (PR #4, `governance: DCO inbound=outbound (no
CLA)`), whose check enforces a `Signed-off-by` trailer per commit — commit
with `git commit -s`. This is NOT tool attribution: it is the human
contributor's Developer Certificate of Origin certification, and since Code
commits under the human's git identity the sign-off carries the human's name
(`Signed-off-by: Jodson Graves <info@ntari.org>`).

**Reply format.** Claude Chat replies are split into two parts to minimize
the human's reading load:

1. **For the human (top):** 1-3 lines. Decision point or status, plus
   judgment calls. End with explicit ask ("Approve?", "Which option?").
2. **For Code (block below):** Paste-ready, self-contained. Commands,
   `str_replace` pairs, verification, commit message verbatim. The human
   pastes without reading line-by-line.

Avoid ambiguity that Code can read as self-authorization — "I will draft
a proposal" not "I'll write the X."

**"Use this exact message" means exact.** When Chat provides commit-message
content that captures facts the audit-time diff doesn't show (incident
records, design rationale, cross-commit context), those facts must land
verbatim. Code reformatting or compressing such messages drops the
durable git-history record. Discipline: explicit emphasis on the dispatch
("THIS EXACT MESSAGE — no rewording, no reformatting"), and Chat audits
the final commit message against the dispatch before push.

**Re-show is reproduction, not redesign.** During re-show rounds Code
reproduces the approved artifact for confirmation. It is not an
opportunity to "freshen" or improve the design. Any change to an
already-approved spec must be flagged for re-audit before writing.

**Verify by content, not by anchor.** After any multi-paragraph edit
(`str_replace` with long `new_str`, heredoc splice, `sed` range insert),
view the spliced body in full and compare to the proposal. Header or
anchor match catches absence, not drift. Body drift commonly involves
SHAs, line numbers, port numbers, or citations that resemble the
proposal but differ in specifics.

**Heredoc-splice for multi-paragraph inserts; `str_replace` for short
edits only.** `str_replace` fails or silently improvises when `old_str`
matching is sensitive to whitespace, line endings, em-dashes, or
backticks. For multi-paragraph or formatted content, write the new
content to `/tmp/edit-foo.txt` via heredoc, delete the old range with
`sed -i "${start},${end}d"`, then insert with
`sed -i "$((start-1))r /tmp/edit-foo.txt"`. Tradeoff: heredoc-splice
produces CRLF warnings on Windows (sed writes LF into a CRLF-normalized
repo); git normalizes at commit time. Worth it.

**Pre-flight grep before `str_replace`.** Before invoking `str_replace`,
grep for the `old_str` text to confirm it exists exactly once. Zero
matches: STOP and report — do not retry with a different `old_str`, do
not improvise. Multiple matches: expand `old_str` to make it unique, or
switch to heredoc-splice on a range anchor.

**Raw strings for Go literals containing backslashes when inserting
via sed-heredoc.** When the content being inserted contains literal
backslashes (e.g., Windows path separators or service-account names
like `NT AUTHORITY\SYSTEM`), use raw string literals (backtick-quoted)
on the Go side rather than double-quoted strings with escaped
backslashes. The bash heredoc + `sed -i Nr` pipeline interacts with
backslash escaping in ways that can collapse two consecutive
backslashes into one at write time, producing an invalid Go escape
sequence at compile time. Encountered Dev XXVI commit 2 (`5961178`):
a Go double-quoted selector string that should have contained two
backslashes before "SYSTEM" arrived in the file with only one,
failing `go vet` with "unknown escape sequence". Resolution: backtick
raw string `` `NT AUTHORITY\SYSTEM` ``, which has no escape semantics
to lose.

**`gh api` endpoint paths must omit the leading slash on Windows/Git Bash.**
Git Bash rewrites arguments beginning with `/` as Windows filesystem paths:
`gh api "/repos/..."` resolves to `gh api "C:/Program Files/Git/repos/..."`
and fails with "invalid API endpoint". Use `gh api "repos/..."` (no leading
slash). On Linux hosts the leading slash is fine, but the no-slash form is
unambiguous across environments. Encountered Dev XXVII TODO 30 implementation.

**`core.autocrlf=true` means `cat -A` CRLF does not imply CRLF in the blob.**
On a Windows clone with `core.autocrlf=true`, git expands LF→CRLF on
checkout, so `cat -A` shows `^M$` even when the git blob stores bare LF.
To check what is actually in git: `git show HEAD:<file> | cat -A`. Use
`git add --renormalize` to confirm whether any file needs a blob update.
Encountered Dev XXVII TODO 30 prep: `cat -A deploy/redeploy.sh` showed CRLF
but `git show HEAD:deploy/redeploy.sh | cat -A` showed LF — the file was
already correct in the blob.

**Handoff documents must reconcile against CLAUDE.md before being
written.** Inter-session handoff docs are session-memory artifacts;
CLAUDE.md is the canonical state document. When the two diverge,
CLAUDE.md is authoritative. The first action of any session that
received a handoff doc is to verify TODO statuses, version numbers,
and resolved-vs-open claims against CLAUDE.md before acting on them.
Encountered Dev XXVII opener: the XXVI→XXVII handoff listed TODOs 21
and 24 as open scope; CLAUDE.md correctly recorded them as already
closed (line 421 and line 445 respectively). Catching this at
session start prevented redundant work.

**Prefer `gh api --jq` over piping to system jq in deploy scripts.**
`gh` statically links a jq library and exposes it via the `--jq`
flag, so any host that has `gh` installed also has jq for free —
no separate `apt install jq` step, no dependency check in the
script. Eliminates one moving part on production hosts. Encountered
Dev XXVII TODO 30: NTARIHQ has `gh` but not system `jq`;
restructuring the CI gate to use `gh api --jq` instead of a
`gh api | jq` pipeline avoided adding a new host dependency.

**`set -e` interaction with command substitution is shell-dependent;
add explicit empty-checks on captured output.** POSIX 2008
standardized the behavior so that `VAR=$(failing_command)` under
`set -e` aborts in bash and dash, but `#!/bin/sh` resolution varies
across Linux hosts (dash on Debian/Ubuntu, bash-in-sh-mode on RHEL,
busybox sh on Alpine) and the failure mode of a missed abort is
silent fall-through. For deploy scripts and other security-relevant
`sh` code, add an explicit `[ -z "$VAR" ]` guard immediately after
the assignment — four lines of belt-and-suspenders that close a
real silent-deploy path. Encountered Dev XXVII TODO 30 audit: if
`gh api` failed but `set -e` did not fire, all three downstream
`cut` extractions would return empty and all three guards would
evaluate false, silently letting the deploy through.

**Shell-script verification must run in the minimal `sh -c`
context, not the developer's interactive shell.** Interactive
shells inherit aliases, PATH augmentations, and shell options
that scripts will not have when executed by a different user, by
cron, or by docker. The right check for "does this work in
production" is `sh -c '<script body>'` — not running the commands
interactively. Encountered Dev XXVII TODO 30 prep: `gh api
"/repos/..."` worked in the interactive Git Bash session but
failed in `sh -c` with "invalid API endpoint" because MSYS path
conversion behaves differently in the two contexts. The bug was
production-relevant; the interactive test would have missed it.

**Half-implemented defenses are worse than absent ones.** A defensive
check whose precondition is never met (a column-conditional auth check
where the column is never populated) or whose enclosing function is
never called (an exported authorizer function with no caller) passes
code review as "the check is there" while providing zero security.
Both flavors look like security in a diff. Neither is. When adding a
defensive check that depends on persisted state, the registration
and population path must be implemented and tested in the same
commit as the check — or the check must be designed to fail-closed if
the state is absent. When adding a defensive helper as an exported
function, verify it has a caller before considering the work done;
exported-but-unused functions accumulate as future-reader landmines.
Two canonical examples codified after Dev XXVIII Finding 2 and
Finding 3: (a) `nodes.spiffe_id` column with conditional check — the
column was never populated, making the conditional always false;
(b) `identity.TLSServerConfig` with `tlsconfig.AuthorizeAny()` — the
function was orphaned in Dev XV when the server switched to
`TLSServerConfigOptional`, but remained exported and looked like a
security boundary for three sessions. Both are now removed (TODO 34
commits 2 and 3).

**When dispatch output surprises, first check the dispatch.** If Code
produces a result Chat did not expect, the first hypothesis must be
that the dispatch was malformed — not that Code overreached its role.
Chat's spec is the input Code worked from; if the input was
ambiguous, referenced off-block prose ("use the old_str from Patch 1"
when Patch 1 lives in the "For Jodson" section above), or
under-specified a structural requirement, the surprising output is
downstream of a Chat error, not a Code error. The propose-audit-write
discipline requires Chat to take responsibility for the dispatch
shape before attributing the result to executor judgment. If Chat
consistently blames Code for executing under-specified instructions,
the three-layer discipline breaks: Code starts being treated as
untrustworthy, audits become about Code's judgment instead of Chat's
spec, and the workflow collapses into "Chat tells Code what to do,
Code is occasionally wrong, Jodson referees." Codified after Dev
XXVIII Stage A of TODO 34 commit 2, where Chat's spec referenced
"Patch 1/2/3" blocks living above the For Code block, Code reasonably
interpreted what it could see, and Chat initially framed the result
as overreach before being corrected.

**Scope formatting to the lines you changed; never `gofmt -w` a whole
file to clean up your own additions.** Running `gofmt -w` to fix drift
on freshly-added lines also silently reformats every other
gofmt-non-canonical region in the file — unrelated struct-field
alignment, pre-existing whitespace drift — and folds it into the diff.
In a security or feature commit that collateral breaks atomicity: a
reader doing `git blame` on an untouched declaration sees it "changed"
by an unrelated commit, and the diff no longer reads as one coherent
change. The added lines were already gofmt-clean; the file-level flag
was pre-existing drift that is not this commit's to fix. Discipline:
write added lines already formatted, verify them with `gofmt -d`,
confirm the only suggested changes fall outside the added/edited
hunks, and hand-fix the rare in-hunk miss rather than reaching for
`gofmt -w`. Whole-file `gofmt -w` is the formatting equivalent of
granting autonomous cleanup authority — the same anti-pattern the
propose-audit-write loop exists to prevent. Codified after Dev XXIX
TODO 35 commit 1, where a `gofmt -w` run to fix a Windows CRLF/indent
artifact reformatted three unrelated structs and two test functions;
the diff was reverted and re-applied without `gofmt -w`.

## Organization
- **Project:** SoHoLINK
- **Organization:** NTARI (Network Theory Applied Research Institute)
- **Module:** `github.com/NetworkTheoryAppliedResearchInstitute/soholink`
- **Domain:** soholink.org
- **Trust domain:** spiffe://soholink.org
- **Working branch:** main (renamed from `master` 2026-07-12; GitHub redirects old refs, open PRs were retargeted automatically, and the `~DEFAULT_BRANCH` rulesets followed the rename. Historical references to `master` in the session records below are left as written.)

## Technology Stack
| Layer | Technology |
|---|---|
| Language | Go 1.24+ — all services and agent |
| Frontend | Server-rendered HTML/CSS via Go `html/template` — no JS framework, no build step |
| Database | PostgreSQL 16 + TimescaleDB, `pgx/v5` driver (no ORM) |
| Object storage | MinIO (S3-compatible) |
| Overlay network | WireGuard |
| Ingress | NGINX — TLS termination in front of portal |
| Identity | SPIFFE/SPIRE — mTLS, short-lived X.509 SVIDs (1hr TTL) |
| Payments | Stripe Connect (destination charges, split payouts) via `stripe-go/v82` |
| Monitoring | Prometheus + Grafana |
| Config management | Ansible |
| Container runtime | Docker + Portainer CE |
| Auto-update | Watchtower |
| CI/CD | GitHub Actions |

## Architectural Philosophy — Janus Facing Application
SoHoLINK was built as a Janus Facing Application (JFA) as defined by NTARI document
P3-011. Reference: https://www.ntari.org/post/janusfacingapplications

**Conformance self-description: see `CONFORMANCE.md`** — the repo's role
declaration in the unified architecture's terms (coordinator of a JFA
substrate), the invariant-to-binding table, and the named stand-ins. Per the
architecture's ordering rule it precedes product-specific description; per its
legibility rule, a change that alters any binding in CONFORMANCE.md updates
that file in the same PR.

Under the resolved Substrate architecture (NTARI, 2026-07-04), the JFA member
economy is a FRONTEND concern, and the frontend is Cloudy. Cloudy owns the
member's whole world: the JFA member economy (`internal/economy` member-issued
credit, `internal/covenant` LBTAS reputation, `internal/record` dialog-sealed
record — built as libraries in the Cloudy repo), the NODE AGENT (hardware
detection, resource profiles, capability-listing generation, heartbeat, job
executor, local opt-out/allowlist enforcement, telemetry, the member-machine
installer, eventually the mobile agent), and the MEMBER PORTAL
(register/login/dashboard/job submission/opt-out UI). SoHoLINK is the
COORDINATOR: orchestration, employment lifecycle, settlement, disputes, and
federation of frontends. The shared vocabulary between them is
`sohocloud-protocol` (the thin waist, unchanged): coordination only — node
recognition, capability listing, employment lifecycle, fees. Persons never
appear on the wire; frontends speak the node-side surface
(SubmitListing/Heartbeat/PollJobs/Decline/ReportJob/Fees) on behalf of member
machines, and coordinators implement the Coordinator interface.

JFA principles that remain load-bearing in this repo:
- Single participant identity (P3-011) — one account, simultaneous
  contributor/buyer roles; never split into producer/consumer identities
- No information asymmetry — pricing, metering, and earnings visible to all participants
- Governance layer architecturally separated — admin portal runs on a separate local-only
  port (8090), never exposed publicly, not hidden behind role flags on the public portal
- AGPL-3 licensed — permanent commons, prevents enclosure

The `participants` table (migration 011) replaces the separate `providers`/`consumers`
tables as the concrete implementation of unified identity. There are no "providers" or
"consumers" in the codebase — only participants who may contribute nodes, submit jobs,
or both. Under the resolved architecture, coordinator-side person-records — the
`participants` table and portal accounts — are TRANSITIONAL surfaces from
SoHoLINK's dual frontend+coordinator era: they are Cloudy-owned capabilities
hosted here until the frontend migration, kept honest by this labeling. The
agent, portal, and installer in this repo carry the same status.

### Glossary — MEMBER / PARTICIPANT / NODE
Use these words consistently in all docs and prose:

- **MEMBER** — a person, always relative to a frontend/platform. Identity
  (platform-scoped MemberID), credit, LBTAS standing, sealed records, PII
  (erasable, member-local), and contributed machines are membership facts.
  Membership is covenant language — mutual obligation to a particular platform;
  the same human is a different member on every platform by cryptographic
  construction.
- **PARTICIPANT** — a role, not an entity: a member acting in the coordinated
  economy (contributing nodes and/or submitting jobs). This is P3-011's unified
  identity — never split into producer/consumer identities. Coordinator-side
  person-records (SoHoLINK's `participants` table and portal accounts) are
  transitional surfaces from the dual frontend+coordinator era.
- **NODE** — a machine a member contributes, identified by NodeID with the
  SPIFFE binding `/node/<id>` (protocol identity package; the convention live
  here since TODO 34/35).

The surface formerly called the "participant portal" is henceforth Cloudy's
MEMBER PORTAL.

### Federation & frontend identity (design target)
The trust model between frontends, coordinators, and coordinator peers is
modeled on the Agrinet <-> fruitful reference implementation (NTARI decision;
reference code: `Development/Economy/Agrinet backend/lib/operatorKeys.js`,
`backend/middleware/operatorAuth.js`, migration `20260703_phase5_operators.js`).
Three distinct layers — do not conflate them:

1. **Workload identity (node <-> coordinator): UNCHANGED.** SPIFFE SVID under
   `/node/<id>`, coordinator-side authorization exactly per the protocol SPEC.
   This is machine identity; it is built and live (TODO 34/35).
2. **Frontend <-> coordinator ("frontend-as-operator"): DESIGN TARGET.** The
   frontend enrolls as an OPERATOR with the coordinator — an `operators` +
   `operator_keys` registry — and holds a rotating Ed25519 key set: 7 keys,
   each transmission signed with 2, canonical message
   `v1:operator_id:ts:nonce:seq:idx0:idx1`, replay bounded by a 5-minute
   timestamp window plus a nonce cache. In Agrinet this is built with
   enforcement deferred; for the Substrate it is the design target for how
   Cloudy authenticates to SoHoLINK. Not implemented here yet.
3. **Coordinator <-> coordinator / instance federation: DESIGN TARGET, with
   the reference's gaps named.** Registry-enrolled peers (URL-identified,
   node_registry pattern); authenticated export/import sync with incremental
   `since` cursors (interim auth: shared secret; target: operator-signed
   transmissions); last-write-wins as the acknowledged interim conflict
   stance; and WITNESSED CHECKPOINTS — the record/anchor
   Certificate-Transparency model already reserved in Cloudy's
   `internal/record` and the protocol's `anchor/` stub — as the named target
   for cross-operator non-equivocation.

Anti-patterns the Substrate must NOT inherit silently from the reference:
a static never-rotated shared key; no TLS/cert verification between peers;
silent last-write-wins overwrites with no audit trail; provenance fields
(`origin_node`) dropped on import.

**Open question (deliberately unanswered):** the fiat settlement counterparty
under the new spec — does the coordinator settle directly with the member's
payout identity (presented via the frontend), or with the frontend, which then
settles its members through the member economy? Either way it remains
fiat-side and must never be conflated with member credit (economy-layer
invariant).

## Repository Structure (current state)
```
cmd/
  agent/          ← Node agent daemon: main.go, service_windows.go, install_windows.go
                     (Cloudy-owned capability, transitionally hosted here)
  orchestrator/   ← Production orchestrator main: env validation, migrations, SPIFFE
                     source (degraded mode on failure), public API + internal submit
                     listener + metrics, eviction & decline-reroute loops
  portal/         ← Production portal main: env validation (incl. Ed25519 session-key
                     roundtrip), migrations, Stripe client, orchclient, uptime scorer,
                     payout releaser, metrics (Cloudy-owned capability, transitionally
                     hosted here)
  seed/           ← Dev/load-test seeder: migrations + 10 seed providers with Class A
                     nodes/resource profiles + 10 seed consumers (bcrypt password
                     "changeme"); reads DATABASE_URL — never point it at production
internal/
  agent/          ← Hardware detection, resource profiles, heartbeat,
                     executor (with allowlist enforcement, hardened HostConfig,
                     per-job network, tmpfs scratch, CUPS device mount on Unix,
                     contributor opt-out gate),
                     allowlist, optout, printers (cross-platform via build tags),
                     telemetry, config (NodeConfig, ClaimNode, LoadConfig, SaveConfig)
  types/          ← Cross-cutting vocabulary (MarketplaceWorkloadType enum,
                     Validate/Parse helpers); imported by portal and orchestrator
  api/            ← Control plane HTTP API (node registration, claim, heartbeat, telemetry,
                     plus internal submission endpoint /internal/jobs/submit on a separate
                     Docker-internal listener — see internal_server.go, jobs.go)
  identity/       ← SPIRE integration, TLSClientConfig, TLSServerConfig, RequireSPIFFE middleware
  orchestrator/   ← NodeRegistry, job submission, node matching, job token issuance
  orchclient/     ← HTTP client implementing the portal's jobSubmitter interface; targets
                     the orchestrator's /internal/jobs/submit over the Docker-internal network
  payment/        ← Stripe Connect: client, onboarding, charge, payout, webhook
  portal/         ← Portal HTTP server, session middleware, all handler implementations
  scheduler/      ← Scoring-based job placement (classScore + freshnessScore + capacityScore)
  store/          ← PostgreSQL pool, golang-migrate runner, migrations 001–020
  network/        ← WireGuard bootstrapper (stub)
web/
  templates/      ← layout.html, index.html, login.html, register.html,
                     join.html, dashboard.html, opt_out.html, download.html,
                     privacy.html, provider_onboarding.html, provider_provision.html,
                     consumer_marketplace.html, consumer_job_status.html,
                     dispute_queue.html
  static/css/     ← portal.css (complete design system)
installer/
  windows/        ← WiX v4 MSI: SoHoLINK.wxs, build.ps1, LICENSE.rtf, agpl-3.0.txt
scripts/
  allowlist-genkey/  ← Operator tool: generate Ed25519 signing keypair (one-time)
  allowlist-sign/    ← Operator tool: sign allowlist JSON with private key
docs/
  handoffs/       ← Session handoff records (one per session, Dev XVII forward)
  operations/     ← Operator runbooks (allowlist-signing.md)
examples/         ← Templates (allowlist.example.json + README)
test/integration/ ← Phase 1 end-to-end integration test (build tag: integration)
```

## Database Migrations (internal/store/migrations/)
| # | File | What it adds |
|---|---|---|
| 001 | `001_initial_schema` | providers, consumers, nodes, jobs, resource_profiles, node_class/job_status enums |
| 002 | `002_add_auth_columns` | `password_hash`, `is_staff` on providers; `password_hash` on consumers |
| 003 | `003_provider_onboarding` | `onboarding_complete`, `isp_tier`, `disclosure_accepted_at` on providers |
| 004 | `004_resource_pricing` | `resource_type` enum, `resource_pricing` table, seeded with 5 initial rates |
| 005 | `005_resource_profile_pricing` | `price_multiplier NUMERIC(4,3)` on resource_profiles |
| 006 | `006_disputes` | `dispute_status` enum, `disputes` table with evidence_log JSONB, arbiter fields |
| 007 | `007_uptime_tracking` | `node_heartbeat_events` table, `uptime_pct` column on nodes |
| 008 | `008_job_metering` | `job_metering` table, `started_at`/`completed_at` on jobs |
| 009 | `009_payout_released_at` | `payout_released_at TIMESTAMPTZ` on job_metering |
| 010 | `010_unique_node_hostname` | `uq_nodes_provider_hostname` unique index on nodes |
| 011 | `011_participants` | Unified `participants` table replacing `providers`+`consumers`; `participant_id` FKs on nodes/jobs/disputes |
| 012 | `012_container_image` | `container_image TEXT` nullable column on `jobs` |
| 013 | `013_node_registration_tokens` | `node_registration_tokens` table: single-use installer tokens tied to a participant |
| 014 | `014_opt_out_and_printers` | `opt_out_compute`, `opt_out_storage`, `opt_out_printing`, `opt_out_version`, `opt_out_updated_at` on `nodes`; `node_printers` table (columns: `printer_id TEXT`, `printer_name TEXT NOT NULL`, `enabled BOOLEAN DEFAULT FALSE`, `detected_at`; composite PK `(node_id, printer_id)`, FK → `nodes(id)` ON DELETE CASCADE); partial index `idx_node_printers_enabled WHERE enabled = TRUE` |
| 015 | `015_print_job_confirmation` | `awaiting_confirmation` and `declined` `job_status` values; `printer_id`, `spec_hash`, `confirmed_at`, `declined_at`, `confirmation_deadline` columns on `jobs`; partial index `idx_jobs_confirmation_deadline WHERE confirmation_deadline IS NOT NULL` for the auto-decline sweeper. `(node_id, printer_id)` pairing enforced at application layer — composite FK avoided due to cascade-semantics conflict with the existing `node_id` FK. See "Migration writing rules" below. |
| 016 | `016_print_workload_types` | `print_traditional` and `print_3d` added to `workload_type` enum. Values consumed by B4 commit 3 dispatcher and existing `FindMatch` opt-out filter. Enum values cannot be removed by rollback — snapshot restore required (see down migration). |
| 017 | `017_job_node_declines` | `job_node_declines` table: tracks which nodes have declined each job; composite PK `(job_id, node_id)`, both FKs `ON DELETE CASCADE`. Used by `RerouteDeclinedJob` to populate `ExcludedNodeIDs` in `FindMatch`, preventing re-dispatch to a node that already declined. |
| 018 | `018_job_lifecycle_statuses` | Extends `job_status` enum with `dispatched`, `awaiting_pickup`, `picked_up`, `delivered`. Adds columns `picked_up_at`, `delivered_at`, `exit_code`, `failure_cause` on `jobs`. Enum down migration is one-way (Postgres limitation, documented in down SQL). |
| 019 | `019_awaiting_pickup_anchor` | `awaiting_pickup_at TIMESTAMPTZ` on `jobs`. Timestamp set when print job transitions `running → awaiting_pickup`; used as the anchor for the 7-day no-show and dispute windows. |
| 020 | `020_drop_nodes_spiffe_id` | Drops `nodes.spiffe_id`. The column (from 001) was never populated; pre-TODO-34 handlers gated SPIFFE checks on `COALESCE(spiffe_id,'') != ''`, which was always false — inert. TODO 34 replaced that with deterministic construction from `jobs.node_id`; the column had no remaining consumer. Down migration re-adds `spiffe_id TEXT UNIQUE` (always NULL in practice, so nothing to restore). |
| 027 | `027_participant_geo` | `country_code CHAR(2)`, `region TEXT` (both nullable) on `participants`. Requester-side geo for the B3 locality-first SOFT scoring term; unpopulated until the portal register/profile form collects them (named follow-up), and NEVER copied into the hard `CountryConstraint` residency filter. |
| 028 | `028_node_protocol_keys` | `node_protocol_keys` table: per-node Ed25519 verification key for sohocloud-protocol messages (`node_id` PK -> nodes ON DELETE CASCADE, `public_key BYTEA`, `algo` default 'ed25519', `last_listing_seq`/`last_heartbeat_seq` BIGINT default 0). Enrolled via SPIFFE-bound first-write-wins `POST /nodes/pubkey`; the seq columns persist SPEC 5.5 strict monotonicity across restarts. (Rows 021-026 are documented in their federation-track sub-phase sections, not this table.) |

To apply all migrations: run the Phase 1 integration test with TEST_DATABASE_URL set:
```
TEST_DATABASE_URL="postgres://postgres:changeme@localhost:5432/soholink_test?sslmode=disable" \
  go test -tags integration -v -run TestPhase1EndToEnd ./test/integration/
```
golang-migrate is idempotent — safe to run repeatedly.

### Migration writing rules
- `ALTER TYPE … ADD VALUE` works inside a transaction on PG 12+, but the new
  value cannot be USED in the same transaction. This includes references in
  `CREATE INDEX … WHERE` predicates, `INSERT` rows, `UPDATE … SET … = 'newvalue'`,
  or any other place the literal is parsed as an enum. PG raises "unsafe use of
  new value". Either split into two migrations (one adds the value, the next
  uses it), or write the migration to not reference the new value (a looser
  WHERE clause, no enum-typed defaults). This bit migration 015 — see commits
  `de2c091` → `9fa58ba`.
- Signed artifacts placed under `deploy/` must be paired with a `-text` rule
  in `.gitattributes` so Git never converts line endings (signatures are
  computed over raw file bytes). This covers Authenticode/EV-signed binaries
  (`.exe`/`.msi`) the same as signed JSON: the build scripts
  (`scripts/build-all.ps1`, `scripts/build-gui.ps1`,
  `scripts/build-installer-windows.ps1`, `installer/windows/build.ps1`)
  EV-sign their outputs by default via `scripts/codesign.ps1`, so any such
  artifact committed under `deploy/` needs its own `-text` rule before the
  commit that adds it.

## Test Coverage (current state — all green in CI)
| Package | File | Tests |
|---|---|---|
| `internal/agent` | `*_test.go` (8 files) | 91 tests: allowlist verification, executor hardening (allowlist + root rejection, HostConfig baseline, tmpfs presence, CUPS device mount, USB printer device mapping, opt-out gate ordering and fail-closed), hardware detection, opt-out store concurrency, printer detection (Unix + Windows), profile scheduling, telemetry signing |
| `internal/types` | `workload_test.go` | 3 tests: IsValid coverage, ParseMarketplaceWorkloadType round-trip and unknown-rejection |
| `internal/portal` | `middleware_test.go` | Ed25519 token create/verify, tampered sig, expiry, RequireAuth redirect |
| `internal/portal` | `handlers_test.go` | 19 handler tests: login, register, job submission, dispute resolution |
| `internal/store` | `payouts_test.go` | EligiblePayouts query with seeded DB |
| `internal/store` | `metering_test.go` | 4 metering integration tests |
| `internal/store` | `uptime_test.go` | TestRunUptimeScorer — seeds 19152 heartbeats, verifies uptime_pct update |
| `internal/api` | `*_test.go` | 7 API handler tests: node registration, heartbeat, job completion |
| `internal/orchestrator` | `orchestrator_test.go` | 9 registry tests: geo match, GPU filter, offline exclusion, eviction, stale eviction |
| `internal/orchestrator` | `workload_test.go` | 5 tests: marketplace→agent mapping coverage, MustValidateWorkloadMapping pass and panic-on-missing |
| `internal/orchestrator` | `orchestrator_test.go` (Validate) | TestSubmitJobRequest_Validate — table-driven, 4 cases (valid, empty consumer, empty workload type, unknown workload type) |
| `internal/orchestrator` | `orchestrator_test.go` (Defense 3) | 2 tests: TestSubmitJob_RejectsImageNotInAllowlist, TestSubmitJob_RejectsMappingInconsistency. Happy path covered by integration test |
| `internal/api` | `allowlist_test.go` | 2 tests: TestHandleGetAllowlist_ServesFile, TestHandleGetAllowlist_ReturnsNotFoundWhenMissing |
| `internal/agent` | `allowlist_test.go` (Sign) | 2 additional tests: TestAllowlist_SignVerifyRoundTrip, TestAllowlist_SignRejectsBadKey |
| `internal/scheduler` | `scheduler_test.go` | 8 scheduler tests: classScore, freshnessScore, ordering, tier size, insufficient candidates |
| `test/integration` | `phase1_test.go` | End-to-end: migrations, SubmitJob, token round-trip, Stripe (skipped without key) |
| `internal/orchestrator` | `orchestrator_integration_test.go` | 6 integration tests (build tag: integration): `awaiting_confirmation` write path with printer resolve, registry/DB drift error, compute scheduled path, flag-off print path, `RerouteDeclinedJob` success + no-candidates → failed |

## Local Dev Services
All running in Docker on localhost:

| Service | Port | Credentials |
|---|---|---|
| PostgreSQL 16 + TimescaleDB | 5432 | user: postgres / pw: changeme |
| MinIO S3 API | 9000 | user: admin / pw: changeme |
| MinIO Console | 9001 | user: admin / pw: changeme |
| SPIRE Server | 8081 | trust domain: soholink.org |

Stripe keys are environment variables — never hardcode them.
Use `STRIPE_SECRET_KEY` and `STRIPE_PUBLISHABLE_KEY`.

For agent MSI builds, `ALLOWLIST_PUBLIC_KEY` (base64-encoded Ed25519 public
key, produced by `scripts/allowlist-genkey`) is read by `installer/windows/build.ps1`.
Set `RELEASE=1` for production builds — the build will hard-fail if the public
key is missing. Dev builds without `RELEASE=1` warn and continue, producing a
binary that will fail at first allowlist fetch.

Operator runbooks for allowlist keypair bootstrap, signing, deployment, key
rotation, and loss recovery: `docs/operations/allowlist-signing.md`.
Unsigned template: `examples/allowlist.example.json`.

## Known TODOs
These are acknowledged gaps, not bugs — do not silently fix them without discussion:

1. **Orchestrator test binary blocked on NTARIHQ**: Windows Application Control
   (AppLocker/WDAC) blocks `internal/orchestrator` test binary execution on the
   dev machine. Tests pass in CI (Linux). Not a code issue — do not attempt to fix.

2. **`/nodes/claim` — node class always `C`**: The claim endpoint inserts all
   installer-claimed nodes as Class C. Class should be derived from hardware profile
   or set by the participant during onboarding. Deferred until hardware classification
   logic is defined.

3. **Telemetry HMAC verification not server-side**: `token_secret` is returned by
   `/nodes/claim` and stored in `agent.conf`. The control plane does not yet verify
   HMAC signatures on telemetry payloads — it only checks SPIFFE identity. Add
   server-side verification when the dispute evidence layer is hardened.

4. **WiX installer bitmap assets**: `banner.bmp` and `dialog.bmp` are generated by
   `build.ps1` as solid-color placeholders. Replace with branded artwork before
   public release.

5. **Orchestrator `/jobs/<id>/complete` ignores JSON body — RESOLVED (B5 commit 3,
   Dev XXIII; see deployment checkpoint `7dc6c96`)**: `/complete` now parses `{exit_code, failure_cause, tmpfs_exhausted}`.
   Exit-code-conditioned metering and print lifecycle branching implemented in the
   same commit (see TODO 6 RESOLVED).

6. **Job completion fires on any non-error return regardless of ExitCode — RESOLVED
   (B5 commit 4, Dev XXIII; see deployment checkpoint `7dc6c96`)**: `exit_code != 0` → `failed`, no meter. `exit_code == 0`
   → `completed` for compute/storage, `awaiting_pickup` for print. Pre-existing bug
   discovered during B2 audit; closed in B5.

7. **CUPS bind-mount path untested in CI**: `executor_devices_unix.go` is only
   exercised by inspection on the Windows dev box. `TestBuildHostConfig_CUPSDeviceAccess`
   skips on Windows. Needs a Linux GitHub Actions matrix entry or first run on
   Shenandoah pilot host.

8. **`AllowedDestinations` egress filtering deferred (carry-forward)**:
   `EgressOutbound` allows arbitrary outbound. `AllowedDestinations` field is fetched
   from the allowlist but not consumed in the executor.

9. **`DeviceUSBPrinter` device-mapping RESOLVED (B4 commits 1 + agent wiring · `b1500f6`, `0431188`)**:
   `ContainerSpec.ConnectionPath` field + `deviceMountsFor` wired in commit 1. Agent-side wiring
   completed in `0431188`: `handleGetJobs` in `internal/api/nodes.go` surfaces `printer_id` from
   the DB (with `omitempty` for backward compat); `internal/agent/printers.go` gains
   `ResolveConnectionPath` (pure function, 3 unit tests); `cmd/agent/main.go`'s `runJob` calls
   `ResolveConnectionPath` before starting the telemetry goroutine and passes the result as
   `ContainerSpec.ConnectionPath`. Also fixes a pre-existing goroutine leak where image-empty
   and printer-not-found early returns came after the goroutine start. TODO 9 fully closed.

10. **`FindMatch` opt-out filter** — RESOLVED `fe83d19` (B6 commit #4): `NodeEntry`
    now carries opt-out state refreshed by `handleHeartbeat`; FindMatch maps
    `WorkloadType` → agent category and skips opted-out nodes. Agent-side gate (B2)
    remains canonical; this is defense-in-depth at dispatch time. Staleness window
    bounded by heartbeat interval. Printing branch covers `WorkloadPrintTraditional`
    + `WorkloadPrint3D` and additionally requires an enabled printer.

11. **Orchestrator unit tests don't hit a real database (B3 carry-forward)**: B3
    fixed the dead `"inference"` / `"batch"` test fixture values. The underlying
    gap remains: `SubmitJob`'s DB cast (`$4::workload_type`) is never exercised in
    unit tests because they don't hit a real DB. Test-rigor concern, not a
    B-phase blocker.

12. **Orchestrator unhealthy in production — SPIRE Workload API unreachable**:
    **RESOLVED via Option A, 2026-05-01** (commits `303744b`, `6a6f3e3`,
    `0a28f88`). `identity.NewSource` now runs under a 5-second bounded context;
    on failure the orchestrator continues in degraded mode: plain HTTP,
    SPIFFE-protected routes return 503 with JSON body, `/health` always returns
    200 with `"identity":"unavailable"`. Production container is healthy.
    *Dev XXIX addendum (2026-06-16):* The agent's join token was consumed on initial attestation and its cached SVID expired 2026-06-10, putting the orchestrator back into degraded mode (`"identity":"unavailable"`) for six days. Resolution: issued a fresh join token via `spire-server token generate`, updated `.env`, force-recreated the agent container, and re-registered the orchestrator workload entry under the new parentID (which encodes the token value). After `bash deploy/redeploy.sh`, orchestrator reports `{"identity":"ready","status":"ok"}`. See Dev XXIX prod deploy checkpoint and TODO 36 for the durable attestation fix.
    Option B (full SPIRE wiring) remains the correct long-term path — see TODO 13.

13. **RESOLVED (2026-05-07, Dev XV).** Full SPIRE agent wired into Compose stack. Option B implemented across four commits (`a3cce4b`, `095db23`, `f1f84be`, plus the `pid: "host"` fix). Key design decisions locked:
    - `spire-agent` service uses `pid: "host"` — required for the `unix` WorkloadAttestor to resolve caller PIDs across container namespaces. Gives the agent container read access to all host process metadata; cannot control processes. Accepted trade-off for single-host deployment; documented in SPIRE's own Docker guidance.
    - `deploy/spire/agent.conf` uses `insecure_bootstrap = true` — acceptable on Docker internal bridge network.
    - `TLSServerConfigOptional` added to `internal/identity/spiffe.go`: uses one-way TLS (`tlsconfig.TLSServerConfig`) + `tls.RequestClientCert`. Server presents SVID; client cert is requested but not required at TLS layer. `/health` and `/allowlist` reachable without client cert; `RequireSPIFFE` enforces SPIFFE identity at HTTP layer for protected routes.
    - Workload entry registered (one-time, in SPIRE server datastore): entry ID `9197354b-0ef7-4fec-a151-7cb7a7f9f4a0`, SPIFFE ID `spiffe://soholink.org/orchestrator`, selector `unix:uid:0`, parent `spiffe://soholink.org/spire/agent/join_token/dcd15ddf-68f8-4975-b854-0af818412fd2`.
    - Probe confirmed: `POST https://api.soholink.org/nodes/register` returns `mTLS required` (not 503). SPIFFE middleware is live.
    - **Re-attestation (if `spire_agent_data` volume is wiped):** generate new token, update `SPIRE_AGENT_JOIN_TOKEN` in `.env`, delete old workload entry (`entry delete -id 9197354b-...`), `docker compose up -d`, re-run `deploy/register-entries.sh`.
    - New env vars in `.env`: `SPIFFE_ENDPOINT_SOCKET=unix:///run/spire/sockets/agent.sock`, `SPIRE_AGENT_JOIN_TOKEN=<token>`.

14. **B7 commit 4b deferred until worker images exist**: B7 shipped the keypair
    tooling, the `/allowlist` endpoint, the build-time public-key injection,
    Defense 3, and the operations runbook (commits `4514c10`, `1481cf6`,
    `dd8ffd1`, `17a63f8`, `9710f32`). The remaining piece — generating the
    production keypair, signing v1 with real Shenandoah worker image digests,
    and placing the signed file at `/etc/soholink/allowlist.json` on the
    orchestrator host — is blocked on the worker images existing. References
    to `soholink/compute-worker` and `soholink/storage-worker` exist only in
    test fixtures today. When the worker images are built and published,
    follow `docs/operations/allowlist-signing.md` to complete this step.

15. **`/health` endpoint moved off SPIFFE auth (B7 commit 2)**: As part of
    restructuring the orchestrator mux to expose `/allowlist` plain-HTTP, the
    `/health` route was also moved to the plain top-level mux. External monitors
    and load balancers can now reach `/health` without an SVID. Documented as
    deliberate, not regression. No action item — listed for visibility.

16. **NTARIHQ Application Control — elevated subprocess required for boot-path
    management**: Windows Application Control (AppLocker/WDAC) on NTARIHQ blocks
    non-elevated PowerShell from managing scheduled tasks and stopping processes in
    Session 0. `Disable-ScheduledTask` and `Stop-Process` fail with access denied.
    Workaround: `Start-Process powershell -Verb RunAs -ArgumentList "-NoProfile
    -Command ""<cmd>""" -Wait`. Any future automation that manages boot-path
    services on NTARIHQ must either run elevated or use a pre-authorized scheduled
    task. Host policy constraint — not a code issue, do not attempt to bypass.

17. **soholink.org 502 — Cloudflare Zero Trust remote tunnel config**: **RESOLVED 2026-05-06**
    (Cloudflare dashboard manual fix; no code commit). Two issues found and fixed:
    (a) `soholink.org` routed to `https://portal:8080` (wrong scheme — portal is plain HTTP),
    causing 502; (b) `api.soholink.org` was missing from the dashboard's public hostname list
    entirely (orphan DNS record only), causing 404 at the edge via the catch-all
    `http_status:404` ingress rule. Fixed by editing the `soholink.org` rule HTTPS→HTTP,
    deleting the orphan `api` Tunnel-type DNS record, and adding a new public hostname
    `api.soholink.org → http://orchestrator:8082`. Verified externally:
    `soholink.org` 200, `api.soholink.org/health` 200, `api.soholink.org/nodes/register` 503
    (fail-closed via TODO 13 — see below). Follow-up: see TODO 18 for canonical sync tooling
    so this category of dashboard-vs-local drift cannot happen silently again.

18. **`deploy/sync-tunnel-config.sh` — canonical local→Cloudflare-dashboard tunnel config sync**:
    Today's outage (TODO 17) was caused by silent drift between local `~/.cloudflared/config.yml`
    and the Cloudflare Zero Trust dashboard's remote-managed tunnel config. Local file is the
    intended source of truth. A script should `PUT /accounts/{account}/cfd_tunnel/{tunnel}/configurations`
    with the local ingress translated to the API's JSON shape, on demand or as part of every
    deploy. Account UUID `52f1117eaaa85f885309416a052b0687`, tunnel UUID
    `bb7b7f0d-0d50-4d58-858b-abc52f1d7cd4`, cert at `~/.cloudflared/cert.pem`. Auth format
    requires research before implementation — Cloudflare's modern API typically uses
    `Authorization: Bearer <api-token>` with a token scoped to "Cloudflare Tunnel:Edit",
    not raw cert.pem contents. Defer to a focused follow-up session. Not blocking
    participant testing.

19. **EV code signing — RESOLVED (artifacts); signed-service-start gate pending a live node.** Sectigo EV cert (thumbprint `8EE8F29DC1096452C2FF042C4549AE0E9E8921A1`, expires 2027-06-03, private key on SafeNet USB token) is wired into `installer/windows/build.ps1` behind `-Sign`: signs `soholink-agent.exe`, `spire-agent.exe`, and the MSI in sequence (commits `9b55e0e`, `7e8facc`). Download/privacy Code-Signing copy flipped to present-tense EV (commit `8c006e0`). A release MSI was built, EV-signed, deployed via `bash deploy/redeploy.sh`, and verified live against the Sectigo chain (live download byte-for-byte identical to the signed artifact; leaf thumbprint `8EE8F29D…`). Installed on NTARIHQ: both `soholink-agent.exe` and `spire-agent.exe` report Authenticode `Valid`; UAC elevation shows the verified publisher name. SignPath Foundation was denied (May 2026); EV is the path. Token signing is an operator-only step (PIN cannot be entered unattended in CI). **Still open:** the signed services have not been started on a live node — that gate is blocked by TODO 37 (SPIRE control-plane exposure). Note: `signtool` is provided on NTARIHQ via the NuGet `microsoft.windows.sdk.buildtools` package at `%USERPROFILE%\.signtool\` (User PATH extended); the Windows SDK is not installed.

20. **Sign-verify roundtrip check on `mustEd25519Key` startup** — RESOLVED Dev XVIII (`547374d`).
    `mustEd25519Key` performs a sign-then-verify probe ("soholink-key-self-test-v1")
    against the derived public key after the length check. Catches the
    64-bytes-pass-length-but-public-half-doesn't-match-seed failure mode that
    motivated this TODO. Codified as a coding convention so any future
    asymmetric-key loader picks up the same check.

21. **GitHub Actions Node.js 20 deprecation deadline 2026-06-02** — RESOLVED (Dev XIX,
    `0dd2d77`). `actions/checkout` and `actions/setup-go` bumped to v6 ahead of
    GitHub's 2026-06-02 Node 20 end-of-life. CI green.

22. **Printer-type discrimination missing in `node_printers`**: Migration 014's
    `node_printers` table has no `printer_type` column. The B4 commit 3 dispatcher
    picks the lowest `printer_id` lexicographically among enabled printers regardless
    of whether the workload is `print_traditional` or `print_3d`. A node enabled for
    one will match jobs for the other. Acceptable for the single-printer-per-node
    pilot; correct fix is a migration adding `printer_type` (enum: `traditional` /
    `threed`) populated from the agent's `PrinterInfo` detection, and a `WHERE`
    clause filter in the printer-resolve query. Tracked for B8 — Windows-native print
    agent will need this anyway since print spooler discrimination is
    platform-specific.

23. **`SubmitJob` DB-path integration test gap** — RESOLVED `dc1de1d` (Dev XXI): Six integration
    tests in `internal/orchestrator/orchestrator_integration_test.go` (build tag: integration).
    Covers: `awaiting_confirmation` write path with printer resolve (verifies `printer_id`,
    32-byte `spec_hash`, future `confirmation_deadline`), registry/DB drift error, compute
    scheduled path, flag-off print scheduled path, `RerouteDeclinedJob` success path, and
    `RerouteDeclinedJob` no-candidates → failed. All six tests green against local Postgres.
    Also surfaced that `printer_name TEXT NOT NULL` was missing from the migration 014
    description in CLAUDE.md (now corrected). Carry-forward from TODO 11 closed.

24. **Zombie `running` rows — RESOLVED (B5 commit 2, Dev XXIII; see deployment checkpoint `7dc6c96`)**: `handleGetJobs` now
    flips `scheduled → dispatched` (not `running`). Agent calls `POST /jobs/{id}/started`
    after successful `ContainerStart`, transitioning `dispatched → running`. `expireDispatched`
    reaper reverts stale `dispatched` rows (> 60s without `/started`) back to `scheduled`.
    `running` is now unambiguous — a job in `running` has a confirmed container start.

25. **Portal's orphaned registry — `cmd/portal/main.go` constructs a `NodeRegistry` that never receives heartbeats** — RESOLVED Dev XXIV via the "expose orchestrator-side HTTP submission endpoint" fix path. Three commits:
    - **`b8143f5`** — Orchestrator gains a second HTTP listener bound to `INTERNAL_ADDR` (Docker-internal, `:8083`), serving `POST /internal/jobs/submit`. Not exposed via the Cloudflare tunnel; reachable only from within the `soholink_default` Docker network.
    - **`bee5d67`** — New `internal/orchclient` package: HTTP client implementing the portal's `jobSubmitter` interface, posting to the orchestrator's internal endpoint over plain HTTP within the Docker network.
    - **`e4a6e92`** — `cmd/portal/main.go` swaps the in-process `orchestrator.New(...)` construction for `orchclient.New(...)`. Adds `ORCHESTRATOR_INTERNAL_URL` (`http://orchestrator:8083`) to the portal service environment in `docker-compose.yml` plus `depends_on: orchestrator: service_healthy`. Portal main stops reading `ORCHESTRATOR_TOKEN_SECRET`, `PRINT_CONFIRMATION_ENABLED`, `ALLOWLIST_PATH` — these are orchestrator-only after this commit. Per-service env hygiene cleanup deferred.

    `POST /consumer/job` now reaches the orchestrator's heartbeat-fed `NodeRegistry`. End-to-end smoke test (register → heartbeat → job → payout) pending hardware re-registration (see Dev XXIV deployment checkpoint).

26. **Integration tag missing from exported-signature audit workflow** — RESOLVED `27157dc`:
    B4 commit 3 (`0115d41`) extended `orchestrator.New` with two new parameters. The audit grep
    for callers scoped to `cmd/` and `internal/`, missing `test/integration/phase1_test.go:108`.
    The stale call site compiled fine without the `integration` build tag, so local
    `go build ./cmd/...` and `go test ./internal/...` passed on every B4 commit. CI runs with
    the tag set and broke on #68 through #71. Rule now documented in Critical API Notes
    (Exported function signature changes); pre-commit verification flow gained
    `go build -tags integration ./...` and `grep -rn "FuncName(" .` on signature-changing
    commits.

27. **`pg_basebackup` for true PITR + TimescaleDB hypertable handling**: The Dev XXIV pg_dump sidecar (`1aade8a`) is logical SQL text. TimescaleDB hypertable handling is known incomplete — both `1aade8a` and `5ff8461` flag this in their commit messages, and `docs/backups.md` records the limitation in its scope section. End-to-end restoration is untested (see TODO 28). Separately, WAL replay (`5ff8461`) requires a binary base backup to serve as the replay starting point; a logical dump cannot. Both concerns resolve by adding `pg_basebackup` alongside (or replacing) the current pg_dump sidecar. Once landed, the WAL archive becomes load-bearing for actual PITR.

28. **Restoration testing in sandbox**: Stand up a separate Postgres stack (separate compose file, separate volume), execute the documented restoration procedure from `docs/backups.md`, verify the restored DB is functional. Output is either confirmation that the procedure works as written, or an updated procedure that does. Likely merged with TODO 27 since the procedure changes when the backup format changes.

29. **Off-host backup replication**: `D:\SoHoLINK-backups\` is local to NTARIHQ. A hardware failure on the host destroys both the postgres data volume and the backups simultaneously. Documented as a known limitation in `docs/backups.md`. Candidate solutions: `rclone` or `restic` to S3-compatible storage (Backblaze B2 is cheapest at NTARI's scale).

30. **CI gating in `deploy/redeploy.sh`** — RESOLVED Dev XXVII (`638a794`, `3c7c2f2`): `deploy/redeploy.sh` now calls the GitHub check-runs API for the exact HEAD SHA, aborting unless all check runs are complete and every conclusion is `success`, `skipped`, or `neutral`. Four guards: empty `gh api` output, no check runs found, incomplete runs, any non-success conclusion. Uses `gh api --jq` (gh bundles jq; no system jq required). Implementation deviated from spec (`gh run list`) in favor of `check-runs/<SHA>`: the branch-list approach has a race condition where a newer passing run green-lights an older deployed commit. Companion commit `638a794` pins `*.sh` to LF in `.gitattributes` (forward-looking policy; blob was already LF via `core.autocrlf` normalization).

31. **Printer-telemetry-based failure-cause reporting** (re-housed from original B5 commit plan, item 6): The B5 lifecycle ships the `failure_cause` schema (migration 018) and generic population via the agent's `/complete` JSON body. What's not implemented: agent-side detection of print-specific failure modes (filament runout, thermal runaway, print detachment) via printer telemetry, with the orchestrator persisting the cause. The placeholder comment at `cmd/agent/main.go:425` marks the intended location. Effectively blocked on B8 (Windows-native print agent) since native print spooler telemetry is platform-specific anyway.

32. **Payout eligibility query gates exclusively on `completed`** (re-housed from original B5 commit plan, item 7): `internal/store/payouts.go::EligiblePayouts` selects `WHERE j.status = 'completed' AND j.completed_at < NOW() - INTERVAL '24 hours'`. Print jobs terminate at `delivered`, so the existing query never selects them — print payouts are effectively disabled under the running code. Fix: extend the status filter to `IN ('completed', 'delivered')`. Per C5 implementation both terminal statuses set `completed_at`, so the 24-hour dispute window applies uniformly across workload types. This is the print-metering gap documented as an operational note in the Dev XXIII deployment checkpoint.

34. **SPIFFE peer ID binding on job-route handlers — RESOLVED Dev XXVIII** (`6641aef` → `b130fc7` → `56a2f03`): `handleCompleteJob`, `handleStartedJob`, and `handleTelemetry` now bind the peer's SPIFFE ID to the node UUID extracted from `jobs.node_id`. The binding uses deterministic construction (`spiffeID.Path() == "/node/" + jobs.node_id`) rather than a per-node DB lookup, valid because `registerNodeSpireEntry` is the only SVID issuance site and always uses that exact format. 401 for missing identity, 403 for path mismatch, 404 for nonexistent job (lookup precedes identity check). Pre-fix: the three handlers gated on `if nodeSpiffeID != ""` after reading `nodes.spiffe_id`, which was never populated — making the checks entirely inert. Commit 1 (`6641aef`) exported `identity.WithSPIFFEID` to unblock test-side SPIFFE injection. Commit 2 (`b130fc7`) shipped the three handler patches plus 6 new tests covering missing/mismatch cases (including no-side-effect assertions on mutating handlers) and added 13 SPIFFE injections to existing tests. Commit 3 (`56a2f03`) dropped the unused `nodes.spiffe_id` column (migration 020) and deleted dead `identity.TLSServerConfig` (which used `tlsconfig.AuthorizeAny()` but had no callers since Dev XV). The TLS listener continues to use `TLSServerConfigOptional` (see TODO 13/15); SPIFFE enforcement is at the HTTP layer by design. Two follow-on TODOs filed: see TODO 35 for the remaining three node-id-in-body handlers that did not get binding in this series, and the "half-implemented defenses" lesson in Workflow Discipline above.

35. **SPIFFE peer ID binding for `handleHeartbeat`, `handleReportPrinters`, `handleGetJobs` — RESOLVED Dev XXIX** (`ca62261`): the three remaining node-id-in-body handlers now bind the peer's SPIFFE ID to the request's `node_id`, completing the coverage TODO 34 began on the job-route handlers. Guard is the canonical form, applied immediately after `node_id` is decoded and empty-checked, before any registry or DB call: `spiffeID, ok := identity.SPIFFEIDFromContext(r.Context())` → 401 if `!ok`; then 403 if `spiffeID.Path() != "/node/"+<node_id>`. `handleHeartbeat` and `handleReportPrinters` key off `req.NodeID` from the body; `handleGetJobs` off the `nodeID` local read from `r.URL.Query()`. The 403 message is "SPIFFE identity does not match node" — node-scoped, not "job owner" as in the job-route handlers. Pre-fix: any agent holding any valid node SVID could submit heartbeats, printer reports, or job-poll requests on behalf of any other node. Single code commit (`ca62261`): three handler guards; 6 new tests (SPIFFEMissing_401 + SPIFFEMismatch_403 per handler, with no-side-effect assertions on the mutating handlers); a new `postJSONAs` test helper (`postJSON` plus a SPIFFE identity in request context); and 11 existing happy-path tests retrofitted with a matching identity so they pass the new guard — the same in-commit retrofit as TODO 34 commit 2. Deployed to production in Dev XXIX (2026-06-16): orchestrator rebuilt from `4ba5f21` via `bash deploy/redeploy.sh`, reports `{"identity":"ready","status":"ok"}`, migration 020 applied; all six SPIFFE guards (TODO 34 + 35) are now live in production. End-to-end validation — a node attesting, then a forged `node_id` rejected 403 — is still pending, since no live nodes exist yet. See the Dev XXIX prod deploy checkpoint.

36. **SPIRE agent `join_token` attestation does not survive SVID expiry** (filed Dev XXIX): `join_token` is one-time-use — on attestation the token is consumed and the SVID is cached in `spire_agent_data`. If the SVID expires and the agent restarts, it tries to re-attest with the already-consumed token and crash-loops indefinitely ("join token does not exist or has already been used"). Recovery: `spire-server token generate` → update `SPIRE_AGENT_JOIN_TOKEN` in `.env` → `docker compose up -d --force-recreate spire-agent` → re-run `bash deploy/register-entries.sh` (the orchestrator workload entry `parentID` encodes the token value; old entry becomes orphaned). The durable fix is switching to a persistent attestation method (`x509pop` for a dedicated host) that survives restarts without a one-time token. Deferred; the rotation procedure above is the interim mitigation.

37. **SPIRE control-plane exposure (`spire.soholink.org:8081`) — IMMEDIATE; blocks all node bring-up.** `spire.soholink.org` is NXDOMAIN and port 8081 is not externally routed, so a node's bundled SPIRE agent cannot attest and `cmd/agent/main.go`'s `waitForSPIRE` fatals after 90s. `spire-server` already publishes `8081:8081` in `docker-compose.yml`. Decision (Dev XXX): expose via **Cloudflare tunnel (gRPC/TCP route) for now** — Spectrum's setup blocks inbound; revisit a direct DNS + port-forward after the pending modem/router swap. Verify a possible host-port collision first: `spire-server` publishes host `8081` while `configs/default.yaml` sets `portal_address: 0.0.0.0:8081`. Gates TODO 19's signed-service-start gate and the "node broadcasts hardware capabilities to the DB over the site" test, plus NTARI1 and Shenandoah node bring-up. **Addendum 2026-07-08 (Jodson decision B8):** SPIRE is RETAINED — kept "in case we put Cloudy on a satellite" (a remote/off-LAN deployment needs cross-network workload identity). Under the Cloudy-as-operator model members attest to Cloudy (the frontend), not directly to SoHoLINK's SPIRE, so PUBLIC internet exposure of `:8081` is no longer IMMEDIATE — LAN-only is the current default, and public exposure is deferred until a satellite/remote Cloudy actually needs it. The host-port-collision check and the exposure mechanism above still apply if/when that day comes.

38. **master README build badge points at dead legacy repo — IMMEDIATE (docs).** README line 5 build-status badge URL still references `NetworkTheoryAppliedResearchInstitute/soholink` (archived legacy repo). Repoint to the `NTARI-RAND/SoHoLINK` Actions badge.

39. **Surface installer download from the dashboard.** The signed MSI is reachable only from the public `/download` page; add a download affordance on the authenticated dashboard.

40. **Add SPDX license headers to Go sources.** No `.go` file carries an `SPDX-License-Identifier: AGPL-3.0-or-later` header. Planned in `docs/legacy/PLAN.md` (Task 13.3) and ROADMAP but never executed. Project is uniformly AGPL-3.0 (canonical `LICENSE.txt`).

## Critical API Notes
These have caused bugs before — read before touching related code:

**Docker Compose exec on Windows/Git Bash:**
- `docker compose exec <svc> /absolute/path/in/container` — Git Bash (MSYS2) rewrites
  arguments beginning with `/` as Windows filesystem paths before Docker sees them.
  `/opt/spire/bin/spire-server` becomes `C:/Program Files/Git/opt/spire/bin/spire-server`
  and the exec fails with "no such file or directory". Use PowerShell (`pwsh`) for any
  `docker compose exec` that passes absolute container paths. Alternatively prefix the
  command with `MSYS_NO_PATHCONV=1` in Git Bash. Encountered Dev XXIX during SPIRE
  agent join-token rotation; the token generate command silently produced no output
  until switched to PowerShell.

**SPIFFE:**
- Use `spiffeid.RequireFromString(...)` — NOT `RequireIDFromString` (doesn't exist).

**Stripe (`stripe-go/v82`):**
- Use V1 API only. V2 account creation params (`stripe.V2...`) do not exist in v82.
- `CreateConnectedAccount(ctx, displayName, email string)` — args in that order.
- `CreateOnboardingLink(ctx, accountID, refreshURL, returnURL string)`.
- `CheckOnboardingStatus` returns `OnboardingStatus{TransfersActive, RequirementsPending}`.
- Do not use Stripe Products. Use dynamic destination charges from metered usage.

**Docker SDK (`docker/docker v28+incompatible`):**
- Storage quotas: `container.HostConfig.StorageOpt["size"]` (a `map[string]string`).
- `dockerclient.IsErrNotFound(err)` to check image presence before pulling.
- Deferred `ContainerRemove` must use `context.Background()`.
- `ImageInspect` is variadic: `(ctx context.Context, ref string, opts ...ImageInspectOption)`.
  Fakes and interface definitions must include the variadic parameter — omitting it
  causes a compile error even when no options are passed.
- `Devices []DeviceMapping` is on `container.Resources`, not directly on
  `container.HostConfig`. Go struct literals do not promote embedded fields — set it
  inside `Resources: container.Resources{..., Devices: ...}`.
- `mount.Mount` with `TypeTmpfs`: `Source` must be empty string. Options go in
  `TmpfsOptions{SizeBytes, Mode}`. Setting `Source` on a tmpfs mount causes a
  Docker daemon error.

**golang-migrate:**
- Use `stdlib.OpenDBFromPool(pool)` to bridge pgx pool to `database/sql`.
- Call `defer m.Close()` after `migrate.NewWithDatabaseInstance` to avoid deadlock.

**Go `html/template`:**
- All pages define `{{define "content"}}` — portal uses per-request
  `template.ParseFiles(layoutPath, pagePath)` to avoid last-parsed-wins collision.
  Do not revert to a shared parsed set.
- `template.ParseFiles` names templates by base filename only — keep base names unique.

**Scheduler placement scoring (post-B3, feat/protocol-integration):**
- `orchestrator.ScheduleFunc` is now `func(candidates []NodeEntry, tier SLATier, pctx PlacementContext) ([]NodeEntry, error)`; `scheduler.Schedule` matches. `PlacementContext{RequesterParticipantID, RequesterRegion, RequesterCountry}` lives in the orchestrator package (scheduler imports orchestrator; defining it scheduler-side would cycle). Pass `orchestrator.PlacementContext{}` where geo is irrelevant. RequesterCountry is NEVER copied into `MatchRequest.CountryConstraint` - the hard residency filter stays consumer-stated.
- Score = classScore + freshnessScore + capacityScore + `wLocality`(10.0)*localityScore + `wIdle`(2.0)*idleScore - `perInFlightPenalty`(0.5)*InFlight. localityScore soft tiers: same region 0.6, same country 0.3, else 0 (empty never matches). wLocality is deliberately dominant (max 6.0 >= legacy max 6.0); wIdle deliberately below it (idle is self-reported/spoofable). Constants are defined and documented in `internal/scheduler/scheduler.go`.
- INVARIANT: an absent or stale load sample (older than `loadSampleTTL` = 3x the 60s heartbeat interval) scores idleScore 0.0 - never a neutral 0.5. Silence must never outrank an honest node reporting 100% CPU. `OwnerActive` also zeroes the idle term.
- `MatchRequest.ExcludeConsumerParticipantID` now excludes same-owner nodes for ALL workload types (approved operator decision) - the C5 print-only carve-out is superseded.
- No deterministic NodeID tie-break: Go map iteration randomness in FindMatch remains the load-spreading mechanism.

**Exported function signature changes:**
- When adding parameters to any exported function, grep the full repo for callers:
  `grep -rn "PackageName\.FuncName(" .` — `test/integration/` is a peer of `cmd/`
  and `internal/` and will be missed by a narrower scope.
- After the change, verify with `go build -tags integration ./...` before committing.
  Build-tagged files are invisible to ordinary `go build ./...` and `go test ./...`.
  CI runs with the tag set; missing this locally means CI is the first build attempt.
  (Root cause of `test/integration/phase1_test.go` stale call, CI #68–#71.)

**CI verification (in-loop via gh):**
- After pushing to master, run `gh run list -R NTARI-RAND/SoHoLINK --limit 1`
  to confirm the latest commit passes CI before continuing work. Without this,
  failures can compound across multiple commits unobserved (CI #68–#71 in
  Dev XXI ran red for four commits before being surfaced externally).
- `gh` was installed in Dev XXI via `winget install --id GitHub.cli` and
  authenticated with `gh auth login`. If missing on a fresh shell, reinstall
  the same way.
- **GitHub Actions platform outages can produce zero check runs** — a push
  with `total_count: 0` from `gh api .../commits/{sha}/check-runs` is not
  necessarily a passing commit. Cross-reference against
  `https://www.githubstatus.com/` before concluding the commit is clean.
  (Incident `gnftqj9htp0g` on 2026-05-26 caused commit `5ff8461` to have
  zero check runs despite a clean push.) Specific outage signature:
  `gh api "repos/<org>/<repo>/commits/<sha>/check-runs"` returns
  `total_count: 0` when no run was ever queued — distinguishes outage
  from actual CI failure, which would show a populated `check_runs`
  array with `conclusion: "failure"`.

**Workload type vocabulary (post-B3):**
- Two enums, by design — they evolve independently:
  - `types.MarketplaceWorkloadType` (in `internal/types/workload.go`) is the
    customer-facing enum. Seven values: `app_hosting`, `batch_compute`, `ai_inference`,
    `object_storage`, `cdn_edge`, `print_traditional`, `print_3d`. Constants prefixed
    `Marketplace*`. Values match the PostgreSQL `workload_type` enum (migrations 001 + 016).
  - `agent.WorkloadType` (in `internal/agent/`) is the hardware-affinity / opt-out
    enum: `compute`, `storage`, `print_traditional`, `print_3d`. Note: there is
    NO `agent.WorkloadPrinting` constant — both print constants share the single
    `opt_out_printing` DB flag and the single `node_printers.enabled` check.
    Agent's `optout.go` groups them via `case WorkloadPrintTraditional,
    WorkloadPrint3D:`; orchestrator's `FindMatch` mirrors this exactly.
- Translation lives in `internal/orchestrator/workload.go` as the
  `marketplaceToAgent` map. Multiple marketplace values may map to the same agent
  value (`app_hosting`, `batch_compute`, `ai_inference`, `cdn_edge` → `compute`).
- `MustValidateWorkloadMapping()` panics if any marketplace value lacks a mapping
  entry. Wired as the **very first action** in `cmd/orchestrator/main.go` —
  before env validation, before DB connection. Mapping staleness is a noisy boot
  failure, never a silent dispatch-time failure.
- **Opt-out enforcement reads workload type from `AllowlistEntry.Type`, not from
  the wire.** The orchestrator is not a security boundary for opt-out. A
  misbehaving or compromised orchestrator that mislabels a job's workload type
  cannot route past a contributor's opt-out — the agent ignores the wire claim
  entirely. Mirror this on any future similar gate.
- **Print jobs require contributor consent per job, not anonymous matching.**
  `print_traditional` and `print_3d` are in the marketplace enum (migration 016)
  and dispatched by the same `SubmitJob` path as compute/storage, but routed through
  a confirmation lifecycle when `PRINT_CONFIRMATION_ENABLED` is set. With the flag
  off (production default), print jobs write `status='scheduled'` and behave
  identically to compute/storage. With the flag on, `SubmitJob` writes
  `awaiting_confirmation` with `printer_id`, `spec_hash`, and `confirmation_deadline`
  populated; the agent's `scheduled`-filtered poll never sees these jobs until later
  B4 commits implement the forward steps. Do not flip the flag in production
  until B4 is fully deployed — without the auto-decline sweeper (commit 6,
  `0475943`), expired confirmations stall in `awaiting_confirmation` indefinitely.
- **Validation lives on a method, not inline.** `SubmitJobRequest.Validate()`
  exists so tests can exercise validation logic without constructing an
  `Orchestrator`. Tests that require "this constructor must never be hardened"
  are wrong tests, not right constructors.

**Build-time ldflags injection (post-B7 commit 3):**
- `internal/agent.AllowlistPublicKey` is a package-level `var string` injected
  at build time via `-ldflags "-X ..."`. The full ldflags target is
  `github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/agent.AllowlistPublicKey`
  (full module path, not relative).
- `installer/windows/build.ps1` reads `$env:ALLOWLIST_PUBLIC_KEY` and injects
  it. Behavior on empty: hard-fail when `$env:RELEASE -eq "1"`, warn-and-continue
  otherwise. Production MSI builds must set `RELEASE=1`.
- `.github/workflows/ci.yml` reads `${{ secrets.ALLOWLIST_PUBLIC_KEY }}` and
  injects it into the agent build. Empty key produces a binary that fails at
  first allowlist fetch with `ErrAllowlistNoKey` — fine for CI verification,
  not fine for distributable builds.
- An empty `AllowlistPublicKey` is a runtime fail-closed condition (Verify
  returns `ErrAllowlistNoKey`), not a build error. The fail-closed behavior is
  why warn-and-continue is acceptable for dev builds.

**Orchestrator-side allowlist consumption (post-B7 commit 5 / Defense 3):**
- Both `cmd/orchestrator/main.go` and `cmd/portal/main.go` read `ALLOWLIST_PATH`
  (default `/etc/soholink/allowlist.json`) and pass it to `orchestrator.New`.
  Both binaries construct Orchestrators that handle SubmitJob, so both need
  the path.
- `internal/orchestrator/orchestrator.go` defines `loadAllowlist(path)` which
  reads + parses on every call. **The orchestrator does not verify the
  Ed25519 signature** — by design (Defense 3 design call A1). The agent is
  the security boundary for workload identity; the orchestrator's check is
  consistency only. This means the orchestrator binary does not need
  `AllowlistPublicKey` baked in.
- `SubmitJob` calls `loadAllowlist` after `req.Validate()` and before
  `FindMatch`. Three rejection conditions: (a) file missing/unparseable,
  (b) image not in allowlist, (c) `marketplaceToAgent[req.WorkloadType] !=
  allowlistEntry.Type`. All three return errors with `"submit job: ..."`
  prefix and a descriptive sub-message.
- Fail-closed: missing or malformed allowlist file rejects all submits.
  Matches the agent's "no allowlist = no work" posture.
- Per-submit file read is intentional. Allowlist updates are rare; an
  `os.ReadFile` is cheap relative to the existing DB calls in `SubmitJob`.
  If submit performance ever becomes a bottleneck, swap to startup-load
  with reload-on-SIGHUP — interface stays the same.

**Integration test isolation (post-Dev XXIV data loss incident):**
- Integration tests must read `TEST_DATABASE_URL`, never `DATABASE_URL`.
  Sharing an env var between production binaries and destructive test
  fixtures cost 109 participants, 72 nodes, and 57 jobs on 2026-05-24 —
  see Dev XXIV deployment checkpoint for the incident record.
- Every test fixture that issues `TRUNCATE`, `DELETE`, or `DROP` must guard
  its target with `current_database()` and refuse to act unless the
  connected database name contains `"test"`. The guard fires before any
  destructive statement; on mismatch the test fails fast.
- The signature `n_tup_ins > 0 AND n_tup_del = 0 AND n_live_tup = 0 AND
  n_dead_tup = 0` in `pg_stat_user_tables` is the unmistakable fingerprint
  of a TRUNCATE event. DELETEs leave dead tuples; TRUNCATE bypasses MVCC
  and reclaims pages directly. Useful for forensic identification.
- Generalize: any destructive operation in any test fixture must verify
  its target before firing. Tests that share a credential with production
  are loaded weapons.

## Coding Conventions
- All errors handled explicitly — no blank `_` discards (except `//nolint:errcheck` on fire-and-forget cleanups)
- All inter-service calls use mTLS via SPIRE SVIDs
- No secrets in source or committed config — use env vars
- Database queries use `pgx/v5` directly — no ORM
- HTML templates use Go `html/template` — never `text/template`
- All monetary amounts stored and calculated in cents (`int64`)
- Telemetry payloads HMAC-SHA256 signed
- Job tokens use the same HMAC-SHA256 pattern
- Session tokens signed with Ed25519 — `SESSION_PRIVATE_KEY` env var (64-byte key, 128 hex chars)
- JSON struct tags always snake_case
- `RequireAuth(sm, handler)` — auth wraps all protected routes; staff-only routes additionally check `is_staff` from DB
- `context.Background()` in deferred cleanups that must outlive the request context
- Signed artifacts (allowlists, signed JSON, EV-signed `.exe`/`.msi` binaries) must be marked `-text` in `.gitattributes` so Git never converts line endings — signatures are computed over raw file bytes and any LF↔CRLF translation breaks verification (see `deploy/allowlist/*.json` in `.gitattributes`); anything signed that lands under `deploy/` needs a `-text` rule. Since 2026-07-04 the Windows build scripts EV-sign their `.exe`/`.msi` outputs by default (shared helper `scripts/codesign.ps1`; skip with `-NoSign`, auto-skip with a warning when the Sectigo token/cert or signtool is absent; `installer/windows/build.ps1 -Sign` requires signing for release builds).
- Any function that loads an asymmetric private key from env (e.g. `mustEd25519Key`) must perform a sign-then-verify roundtrip on a constant probe message before returning. Catches the failure mode where the byte length is valid but the embedded public-key half doesn't correspond to the seed.

## Key Design Decisions
**Identity:** Single `participants` table — every account can contribute nodes, submit
jobs, or both. No role column. Contributor capability is inferred from whether the
participant has nodes registered. Staff access is gated by `is_staff BOOLEAN`.

**Payment:** Stripe Connect destination charges. NTARI collects from participants
buying compute, pays out to participants contributing nodes. 60–70% to contributors,
30–40% platform fee. 24-hour payout hold for dispute window.

**Frontend:** Server-rendered HTML via Go `html/template`. No React, no Vue, no
Node.js, no npm, no build step. Vanilla JS only where strictly necessary.
Must work on a 2019 Android phone on 3G. Must work in Smart TV browsers.

**Hardware detection:** Agent-side only via gopsutil. Never browser-side.

**Resource profiles:** Default profile + scheduled overrides per node.
Per-resource toggles: CPU on/off, GPU %, RAM %, storage GB, bandwidth Mbps,
price_multiplier (0.5–2.0×). cgroup v2 enforces caps on launched containers.

**Identity/mTLS:** SPIFFE/SPIRE, short-lived X.509 SVIDs (1hr TTL). Portal sits
behind NGINX (plain HTTP to NGINX, mTLS between internal services).

**Geo scheduling:** Every node geo-tagged at registration. Jobs may specify
country/region constraints. Scheduler refuses to violate hard residency.

**Disputes:** NTARI arbitrates via the Dispute Terminal (`/dispute/queue` —
staff-only, enforced by `is_staff` DB check). Signed telemetry is primary evidence.
Default 50/50 split if unresolved after 5 business days.

**Node self-registration (installer flow):** Participants generate a single-use token
on their dashboard (`POST /node/token`). The Windows MSI wizard collects this token,
the agent binary calls `POST /nodes/claim` on first run (SPIFFE mTLS, validated against
`node_registration_tokens`), receives its `node_id` + `token_secret`, and writes
`%PROGRAMDATA%\SoHoLINK\agent.conf`. Subsequent starts load the conf and skip the
claim step. On every start, and after a hardware change, the agent calls
`/nodes/register` with its own SPIFFE identity; that refreshes the hardware and printers
of that node only. Creating a node through `/nodes/register` (seeding, CI) requires an
`X-Register-Secret` header matching the `CONTROL_PLANE_REGISTER_SECRET` env var.

**Node classes:**
- Class A: SOHO servers — full Docker runtime, all workload types, ≥95% uptime
- Class B: Mobile GPU — Android/iOS, idle-only, batch + AI inference, ≥85% uptime
- Class C: Smart TV — Tizen/webOS/AndroidTV, CDN edge cache, ≥70% uptime
- Class D: NAS/storage devices — object storage, CDN, ≥80% uptime

## Production Deployment
soholink.org live on NTARIHQ via Cloudflare Tunnel (`soholink-prod bb7b7f0d`).
Docker Compose stack (8 services as of Dev XXIV): postgres + pg-backup + spire-server +
spire-agent + portal + NGINX + cloudflared + orchestrator. Orchestrator obtains SPIRE
SVID on startup via the unix Workload API; full SPIFFE/SPIRE wiring complete (see TODO 13
RESOLVED, Dev XV).
- **`docker-compose.yml`** — all 8 services; `D:/` drive must be attached (pg-backup volume mount)
- **`Dockerfile.portal`** — multi-stage Go build; final image copies binary + `web/` + `spire-server` binary (for portal-side token generation)
- **`Dockerfile.orchestrator`** — multi-stage Go build; final image copies orchestrator binary
- **`deploy/pg-backup/`** — Alpine 3.20 + postgresql16-client sidecar; runs daily `pg_dump` to `/backups` (host: `D:/SoHoLINK-backups/`); 90-day retention; `BACKUP_INTERVAL_SECONDS=86400`
- **`deploy/spire/agent.conf`** — SPIRE agent config: `unix` WorkloadAttestor, `join_token` NodeAttestor, `insecure_bootstrap = true` (acceptable on internal Docker bridge network)
- **`deploy/register-entries.sh`** — one-time SPIRE workload entry registration; re-run if `spire_agent_data` volume is wiped (see TODO 13 RESOLVED for procedure)
- **`nginx.conf`** — reverse proxy to `portal:8080` for `soholink.org`
- **`.env`** — `DATABASE_URL`, `SESSION_PRIVATE_KEY`, `ORCHESTRATOR_TOKEN_SECRET`, `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `SPIFFE_ENDPOINT_SOCKET`, `SPIRE_AGENT_JOIN_TOKEN`; gitignored
- **Cloudflare Tunnel** — `soholink-prod` (`bb7b7f0d-0d50-4d58-858b-abc52f1d7cd4`)
- **DNS** — CNAME `soholink.org` → tunnel (proxied); CNAME `api.soholink.org` → tunnel (proxied), live
- **Public pages** — `/`, `/login`, `/register`, `/join`, `/download`, `/privacy`, `/static/*` (auth-free)
- **MSI installer** — live at `https://soholink.org/static/SoHoLINK-Setup.msi` (~16 MB; EV-signed — Sectigo cert issued to Network Theory Applied Research Institute Inc; see TODO 19)
- **Backup paths** — `D:/SoHoLINK-backups/` (daily pg_dump, 90-day retention); `D:/SoHoLINK-backups/wal/` (WAL archive segments — forensic only, not PITR; see TODO 27)
- **`docs/backups.md`** — backup architecture, restore procedures, WAL archive notes

## First Live Pilot
**Shenandoah Condominiums, 1 Dupont Way, Louisville KY 40207** — dense residential
building adjacent to NTARI HQ. Target: onboard residents as contributors (personal
laptops, smart TVs, idle phones) and validate the full node registration → heartbeat
→ job completion → payout flow against real residential NAT and ISP conditions.

Pre-pilot checklist:
- Validate agent installer on Windows laptops and Android devices
- Test node registration and heartbeat stability through residential NAT
- Verify `residential` ISP tier classification and ACH payout flow end-to-end
- Validate uptime scorer thresholds (A ≥95%, B ≥85%, C ≥70%) against real hardware
- Document a non-technical onboarding flow for Shenandoah residents

## Executor Security Baseline (post-B1)
Every container launched by the agent enforces this baseline — do not relax without
a signed-off design change:

1. **Allowlist lookup first** — rejects tag-only refs and unknown digests before any
   Docker call. `Allowlist.Lookup` is the gate; if it returns an error, `Run` returns
   immediately.
2. **Root-user rejection** — image inspect reads `Config.User`; empty, "0", "0:0",
   "root", and "root:<group>" all count as root. A nil `Config` is treated as uid 0.
3. **Per-job Docker network** — `EgressNone` → internal bridge (no host routing);
   `EgressOutbound` → standard bridge. Network created before container, removed
   after container is gone (LIFO defer order enforces this).
4. **Hardened HostConfig** — `ReadonlyRootfs: true`, `CapDrop: ["ALL"]`,
   `SecurityOpt: ["no-new-privileges:true"]`. Default seccomp profile preserved
   automatically by Docker (verified: `Seccomp_filters: 2` with no-new-privileges,
   vs. 1 for `seccomp=unconfined`).
5. **tmpfs scratch** — `/tmp` mounted tmpfs, capped at 256 MiB (`tmpfsScratchSize`),
   mode `01777`. `Source` field is empty — required for `TypeTmpfs` mounts.
6. **Device mounts** — `deviceMountsFor(entry.DeviceAccess)` dispatches per platform:
   Unix wires CUPS socket bind-mount; Windows stub returns empty set.
7. **ENOSPC detection** — on non-zero exit, last 100 lines of stderr scanned for
   "no space left on device" / "enospc". Result forwarded as `TmpfsExhausted` in
   `ExecutionResult` and in the JSON completion body to the control plane.

## Build Phases

### Sub-phase A — Foundation (complete)
Portal, database migrations 001–013, SPIFFE/SPIRE identity, Stripe Connect onboarding,
job submission, scheduler, node registration (claim + token flow), Windows MSI installer,
Phase 1 end-to-end integration test.

### Sub-phase B1 — Executor Hardening (complete, 2026-04-26)
Commits `43db91d` and `665ef44` on master. Allowlist enforcement, root-user rejection,
per-job Docker network, hardened HostConfig, tmpfs scratch, CUPS bind-mount on Unix,
ENOSPC detection. Carry-forwards → see Known TODOs 5, 6, 9, 10.

### Sub-phase B2 — Job-Poll Opt-Out Wiring (complete, 2026-04-26)
Commit `85b8498` on master. `Executor.optout` is a fail-closed constructor
dependency (`NewExecutor` returns an error on nil store). Opt-out gate sits
inside `Executor.Run` immediately after `Allowlist.Lookup` and before
`ImageInspect` — single enforcement point, mirrors B1's pattern. New sentinel
`ErrWorkloadOptedOut`. Workload type read from trusted `AllowlistEntry.Type`,
never from wire (see Critical API Notes). `cmd/agent/main.go` loads
`opt-out.json` via `agent.OptOutCachePath()`; missing or malformed file →
warn-and-fall-back to `agent.DefaultOptOut()` (all categories disabled — fresh
agents accept no work until contributor opts in via portal in B6). `printerID=""`
threading deferred to B4. 5 new agent unit tests.

### Sub-phase B3 — Typed Marketplace Enum + Mapping (complete, 2026-04-27)
Commits `7f6919e` and `0121be4` on master. New `internal/types/` package owns
`MarketplaceWorkloadType` (5 values matching the migration 001 `workload_type`
enum). `internal/orchestrator/workload.go` owns `marketplaceToAgent` map
translating to `agent.WorkloadType`. `MustValidateWorkloadMapping()` is the
first action in orchestrator `main()` — mapping staleness is a noisy boot
failure, not a silent dispatch failure. `SubmitJobRequest.Validate()` lifted
out of inline checks for testability. Portal handler validates form input at the
HTTP boundary, defaulting empty `workload_type` through the typed
`MarketplaceAppHosting` constant. `MatchRequest.WorkloadType` carries an
explicit field comment documenting that `FindMatch` does not yet filter on it
(see TODO 11). Resolved former TODO 6 (WorkloadType string mismatch).
8 new unit tests across `internal/types` (3) and `internal/orchestrator` (5).
Defense 3 deferred to B7 (see TODO 13).

### Sub-phase B4 — Print Job Confirmation Flow (complete, Dev XXII · `0475943`)
Pending-confirmation state for print workloads. Tray notification + portal page surface
job spec to contributor with explicit acknowledgment text. Acceptance logged with
timestamp + spec hash. Decline → orchestrator routes to next printer node. Auto-decline
timeout (~4 hours). Threads `PrinterInfo.ConnectionPath` through `ContainerSpec` so
`DeviceUSBPrinter` finally produces a device mapping (resolves TODO 9).

- **Commit 1 (`b1500f6`)** — `ContainerSpec.ConnectionPath` field added; `deviceMountsFor`
  on Unix consumes it and produces a `DeviceMapping` with rwm cgroup permissions when
  non-empty. Windows stub takes the new parameter and ignores it. New table-driven
  test `TestBuildHostConfig_USBPrinterDeviceMapping` (populated + empty cases,
  skips on Windows like the existing CUPS test).
- **Commit 2 (`de2c091` corrected by `9fa58ba`)** — Migration 015: `awaiting_confirmation`
  and `declined` `job_status` values; `printer_id`, `spec_hash`, `confirmed_at`,
  `declined_at`, `confirmation_deadline` columns on `jobs`; partial index for the
  auto-decline sweeper. `(node_id, printer_id)` pairing enforced at application
  layer, not by composite FK (cascade semantics conflict with the existing
  `node_id` FK from migration 001). Initial commit had a same-transaction enum
  reference in the index predicate (PG "unsafe use of new value" error); the
  follow-up corrected to `WHERE confirmation_deadline IS NOT NULL`. Schema-only:
  no code reads or writes the new columns yet — behavior unchanged until commit 3.
- **Commit 3 (`0115d41`)** — Print confirmation dispatcher gate. When
  `PRINT_CONFIRMATION_ENABLED` is set and the workload is `print_traditional` or
  `print_3d`, `SubmitJob` writes `status='awaiting_confirmation'` with `printer_id`
  (resolved from `node_printers`), `spec_hash` (SHA-256 over contributor-visible spec
  fields including container image; `ConsumerID` excluded as orchestrator-internal),
  and `confirmation_deadline` (now + 4h, hardcoded). With the flag off, identical to
  scheduled-path; production default keeps the flag off. Migration 016 adds
  `print_traditional`/`print_3d` to the `workload_type` enum. Six modified files +
  two new migrations; 4 new unit tests (3 hash determinism, 1 flag-off gate behavior).
- **Commit 4 (`93d5381`)** — Portal `/provider/job/{id}/confirm` page (GET + POST).
  Contributor sees job spec, spec fingerprint, deadline; accepts (→ `scheduled`) or
  declines (→ `declined` + `job_node_declines` row, transaction-guarded). Race
  detection via `RowsAffected() == 0`. `JobConfirmData` struct; two new routes;
  `contributor_job_confirm.html` template. Imports `"errors"` and `"github.com/jackc/pgx/v5"`.
- **Agent wiring (`0431188`)** — `printer_id` surfaced in `handleGetJobs` poll response
  (`omitempty` for backward compat); `ResolveConnectionPath` pure function in
  `internal/agent/printers.go` maps printer ID → `ConnectionPath`; `runJob` in
  `cmd/agent/main.go` calls it before the telemetry goroutine start (also fixes
  pre-existing goroutine leak). 3 new agent unit tests. Closes TODO 9.
- **Commit 5 (`ad2dda2`)** — Decline reroute + worker loop. Migration 017 adds
  `job_node_declines` table (composite PK, both FKs ON DELETE CASCADE).
  `MatchRequest.ExcludedNodeIDs` + exclusion map in `FindMatch`. `RerouteDeclinedJob`
  reads declines, calls FindMatch with exclusions, re-dispatches or fails job.
  `StartDeclineRerouteLoop` 30s ticker goroutine. Also wires `StartEvictionLoop`
  (defined Dev XV, never called from `main.go`). 1 new unit test.
- **Integration coverage (`dc1de1d`)** — `orchestrator_integration_test.go` (build tag:
  integration): 6 tests against real Postgres covering all SubmitJob print-gate paths
  and both RerouteDeclinedJob outcomes. Closes TODO 23.
- **Commit 6 (`0475943`)** — Auto-decline sweeper. Exported per-job function
  `ExpireConfirmation(ctx, jobID) (bool, error)` with a race-safe UPDATE that
  re-checks status and deadline; `flipped=false, err=nil` is the lost-race case.
  Unexported batch tick handler `expireConfirmations` mirrors the
  `rerouteDeclined` pattern (SELECT ids → iterate → UPDATE, LIMIT 100). Wired
  into `StartDeclineRerouteLoop` before `rerouteDeclined` so freshly-expired
  jobs reroute in the same 30s tick. `idx_jobs_confirmation_deadline` from
  migration 015 powers the SELECT. 2 new integration tests.

### Sub-phase B5 — Long-Running Job Lifecycle (complete, Dev XXIII)

Closes TODOs 5 (`/complete` JSON body), 6 (exit-code-conditioned metering), and
24 (zombie `running` rows). Adds the print-specific lifecycle statuses
`awaiting_pickup`, `picked_up`, `delivered` named in the original scope, plus
failure-cause reporting for print workloads.

**State machine.**

Compute / storage: `scheduled → dispatched → running → completed | failed`

Print: `scheduled → dispatched → running → awaiting_pickup → picked_up → delivered | failed`

`dispatched` is a new intermediate status that closes TODO 24. `handleGetJobs`
flips `scheduled → dispatched` as the atomic claim; the agent transitions
`dispatched → running` via `POST /jobs/{id}/started` after `ContainerStart`
succeeds. A reaper reverts stale `dispatched` rows (> 60s without `/started`)
back to `scheduled`. Chosen over the alternative of keeping the
`scheduled → running` flip with a `started_at IS NULL` reaper — the new
intermediate status gives `running` an unambiguous meaning at the cost of one
enum value.

**Commit plan (7 commits).**

1. Migration 018 — extend `job_status` with `dispatched`, `awaiting_pickup`,
   `picked_up`, `delivered`; add columns `picked_up_at`, `delivered_at`,
   `exit_code`, `failure_cause` on `jobs` (`started_at` already exists from
   migration 001). Enum down migration is one-way (Postgres limitation,
   documented in down SQL).
2. Start-confirmation endpoint (`POST /jobs/{id}/started`) + `dispatched`-timeout
   reaper. `handleGetJobs` switches to `scheduled → dispatched`. Closes TODO 24.
3. `/complete` parses JSON body `{exit_code, failure_cause, tmpfs_exhausted}`.
   Closes TODO 5.
4. Exit-code-conditioned metering. `exit_code != 0` → `failed`, no meter.
   `exit_code == 0` → `completed` for compute/storage, `awaiting_pickup` for
   print. Closes TODO 6.
5. Print lifecycle endpoints `POST /jobs/{id}/pickup` and
   `POST /jobs/{id}/delivered`; transition logic; ownership/authorization per
   policy answers below.
~~6. Failure-cause reporting: agent detects filament runout, thermal runaway,
   print detachment via printer telemetry; orchestrator persists the cause.~~
~~7. Payout eligibility query update — prints metered on `delivered`; compute
   and storage on `completed`.~~

*Commits 6 and 7 were not shipped in Dev XXIII. Re-housed as TODO 31
(printer telemetry failure-cause reporting) and TODO 32 (print payout
eligibility query update) for a future session.*

**Open policy questions.**

- Who confirms `awaiting_pickup → picked_up`: contributor, consumer, or
  NTARI admin?
- Who confirms `picked_up → delivered`: most likely consumer; needs lock.
- Payout trigger for prints: fire at `picked_up` or hold until `delivered`?
  Working preference: hold until `delivered`; `picked_up → delivered` window
  acts as the dispute window.

### Sub-phase B6 — Portal UI for Opt-Out Management (complete, 2026-05-05 · `ff1e08d`, `101a6f3`, `5e6c8f5`, `fe83d19`)
- **Commit `ff1e08d`** — migration 014: `opt_out_compute`, `opt_out_storage`,
  `opt_out_printing`, `opt_out_version`, `opt_out_updated_at` on `nodes`;
  `node_printers` table with composite PK, ON DELETE CASCADE, `enabled` DEFAULT FALSE;
  partial index `idx_node_printers_enabled WHERE enabled = TRUE`.
- **Commit `101a6f3`** — bidirectional heartbeat protocol: `Printers` in register
  payload; `OptOutVersion` + `PrinterHash` in heartbeat request;
  `heartbeatResponse` with optional `OptOut` push (only when `agent < DB version`)
  and `RequestPrinterReport` flag; new `POST /nodes/printers` endpoint.
  Agent: `ResourceOptOut.Version`, `HeartbeatAgent.optOutStore`, `PrinterHash`
  helper, `ReportPrinters` method. 12/12 API integration tests pass, 3/3 agent
  hash tests pass.
- **Commit `5e6c8f5`** — Portal `/opt-out` page lists owned nodes with three
  category toggles (compute/storage/printing) + nested per-printer toggles;
  `GET`/`POST /api/opt-out` endpoints; ownership failures return 404 (not 403)
  to avoid leaking node existence; dashboard gains `Opt-out →` column. Also
  fixes latent `ExpiresAt` bug in `authenticatedRequest` test helper.
- **Commit `fe83d19`** — Orchestrator `FindMatch` filters by opt-out: `NodeEntry`
  gains `OptOutCompute`/`Storage`/`Printing` and `HasEnabledPrinter` fields;
  new `UpdateOptOut` method; `handleHeartbeat` extends opt-out SELECT with
  `EXISTS(node_printers.enabled)` and refreshes registry on every beat.
  FindMatch maps `WorkloadType` → agent category via `MarketplaceToAgent` and
  skips opted-out nodes. `WorkloadPrintTraditional` + `WorkloadPrint3D` share
  one case label (matching agent `optout.go`) and require an enabled printer.
  Closes TODO 10. 5 new orchestrator tests + full-repo sweep green.

### Sub-phase B7 — Allowlist Signing + Distribution + Defense 3 (complete, 2026-04-29)
Five commits on master closing TODO 5 (orchestrator `/allowlist` endpoint) and
TODO 13 (Defense 3). Operator action to generate the actual production
keypair and sign v1 deferred to TODO 13 (post-worker-image existence).

- **Commit `4514c10`** — `feat(agent): add Allowlist.Sign + allowlist-genkey + allowlist-sign tools`.
  New `Sign` method on `*Allowlist` mirroring existing `Verify` (reuses
  `canonicalSigningBytes` so they cannot diverge). Two operator binaries
  under `scripts/`: `allowlist-genkey` (one-time keypair bootstrap, refuses
  to overwrite, 0600 perms on private key) and `allowlist-sign` (signs an
  unsigned allowlist JSON, supports stdin/stdout or file flags).
- **Commit `1481cf6`** — `feat(api): publish GET /allowlist endpoint`. New
  `internal/api/allowlist.go` handler reads `ALLOWLIST_PATH` file on every
  request, serves as `application/json` with `Cache-Control: no-store`.
  `internal/api/server.go` restructured: top-level mux holds plain routes
  (`/allowlist` + `/health`), nested mux holds SPIFFE-protected node/job
  routes. `/health` deliberately moved off SPIFFE auth so external monitors
  can reach it (TODO 14).
- **Commit `dd8ffd1`** — `build(installer,ci): inject AllowlistPublicKey via ldflags`.
  `installer/windows/build.ps1` reads `$env:ALLOWLIST_PUBLIC_KEY`,
  hard-fails when `$env:RELEASE -eq "1"` and key is missing, otherwise
  warns and continues. `.github/workflows/ci.yml` reads
  `${{ secrets.ALLOWLIST_PUBLIC_KEY }}` and injects on every build. Doc
  comment in `internal/agent/allowlist.go` corrected to show the full
  module path (was misleading `internal/agent.AllowlistPublicKey`).
- **Commit `17a63f8`** — `docs(b7): allowlist signing runbook + example template`.
  `docs/operations/allowlist-signing.md` (213 lines): one-time keypair
  bootstrap, building/signing allowlist, deployment, key rotation, loss
  recovery. `examples/allowlist.example.json` template with placeholder
  digests. `examples/README.md` explaining usage.
- **Commit `9710f32`** — `feat(orchestrator): Defense 3 submit-time mapping consistency check`.
  `Orchestrator` struct gains `allowlistPath`. `New()` constructor signature
  extended (also threaded through `cmd/orchestrator/main.go` and
  `cmd/portal/main.go` — both binaries construct orchestrators).
  `loadAllowlist()` helper parses but does not verify signature (operator
  trusts local file; agent is the security boundary). `SubmitJob` now
  rejects unknown images, mapping-inconsistent submissions, and missing/
  unparseable allowlist files. Two new unit tests cover rejection paths;
  integration test (`phase1_test.go`) covers the happy path with a real DB.

Operator action remaining (deferred to TODO 13): generate production
keypair via `scripts/allowlist-genkey`, store private key per the four
storage requirements in the runbook, upload public key to GitHub Actions
secret + local env var, build v1 allowlist with real worker image digests,
sign, deploy to `/etc/soholink/allowlist.json` on the orchestrator host.
Blocked on worker images (`soholink/compute-worker`,
`soholink/storage-worker`) being built and published.

### Deployment checkpoint — `6f8d9a2` (2026-04-30) · resolved `0a28f88` (2026-05-01)
Orchestrator added to production Compose stack (`Dockerfile.orchestrator`,
`docker-compose.yml` orchestrator service, `deploy/allowlist/` mount point).
`api.soholink.org` ingress added to cloudflared config; CNAME live in Cloudflare.
Orchestrator image builds cleanly and container is healthy in production following
TODO 12 Option A resolution (commits `303744b`, `6a6f3e3`, `0a28f88`): degraded
mode with plain HTTP, 503 on SPIFFE-protected routes, 200 on `/health`.
Full SPIRE wiring (Option B) still pending — see TODO 13.

### Deployment checkpoint — `101a6f3` (2026-05-05)
Migration 014 applied at portal startup (confirmed `migrations: at version 14`).
B6 wire protocol complete (2/4 commits). Build clean; all tests green.
Production: portal healthy, orchestrator healthy (degraded mode, TODO 13 unchanged).
soholink.org returning 502 — Cloudflare tunnel remote config issue (see TODO 17);
api.soholink.org healthy.

### Deployment checkpoint — `5e6c8f5` (2026-05-05)
B6 commit #3 of 4 shipped: Portal `/opt-out` page + `GET`/`POST /api/opt-out` endpoints.
Build clean; 4 new portal tests green (23/23 portal tests pass overall).
Production unchanged at `101a6f3` until next `deploy/redeploy.sh` cycle.

### Deployment checkpoint — `fe83d19` (2026-05-05)
B6 commit #4 of 4 shipped — **B6 fully complete**. Orchestrator `FindMatch`
now filters opted-out nodes at dispatch time (TODO 10 closed). 5 new
orchestrator tests green; full repo sweep passes. Production unchanged
at `101a6f3` until next `deploy/redeploy.sh` cycle.

### Deployment checkpoint — `6eccf64` (2026-05-06)
Production rolled forward from `101a6f3` to `6eccf64` — B6 fully live, new opt-out
participant UI publicly accessible, orchestrator's `FindMatch` opt-out filter active
under real dispatch. Includes script fix `0a8b3e8` (`deploy/redeploy.sh` now rebuilds
orchestrator alongside portal — previous omission would have silently dropped
`fe83d19`'s orchestrator changes from production on any prior `redeploy.sh` invocation).
Cloudflare Zero Trust dashboard reconciled to local `config.yml` ingress (TODO 17 RESOLVED):
`soholink.org` rule HTTPS→HTTP, new `api.soholink.org → http://orchestrator:8082` public
hostname, orphan `api` DNS record deleted and recreated as part of the new public
hostname rule. All public routes green; SPIFFE-protected routes correctly fail-closed
pending TODO 13. No agent traffic yet — agents not deployed; participant testing
blocked on TODO 13.

### Deployment checkpoint — `f1f84be` (2026-05-07, Dev XV)
TODO 13 Option B complete. SPIRE agent service added to Compose stack (`pid: "host"`, `insecure_bootstrap = true`, `unix` WorkloadAttestor). Orchestrator obtains SVID on startup — no degraded mode. TLS listener uses `TLSServerConfigOptional` (optional client cert). Cloudflare `api.soholink.org` backend updated to HTTPS with no-verify. All routes healthy: `soholink.org` 200, `api.soholink.org/health` 200, `api.soholink.org/nodes/register` returns `mTLS required` (expected). Participant testing remains blocked on end-to-end self-test (next priority).

### Deployment checkpoint — `2675402` (2026-05-08, Dev XVI)
First-run participant onboarding overhaul. Dashboard empty state replaced with
inline 3-step panel (token → MSI download → install steps); reordered so agent
install precedes Stripe Connect setup. `HasStripe` field added to `DashboardData`;
Stripe nudge card visible only when `HasNodes && !HasStripe`. Token persistence:
`buildDashboardData` surfaces unused unexpired tokens across page reloads.
Max-1-unused cap enforced in `handleGenerateNodeToken`. New public pages:
`GET /download` (with SignPath Foundation forward-looking attribution) and
`GET /privacy` (full data practices, dated 2026-05-08). Tagline "Clouds Are
Everywhere" added to homepage hero. SignPath Foundation application submitted
same day; awaiting verification (see TODO 19). Login broke and was resolved
separately this session — `SESSION_PRIVATE_KEY` was malformed (bytes 32–63
didn't match seed-derived public key); rotated via `scripts/genkey/main.go`,
`.env` only, no code commit needed. See TODO 20 for proposed defensive
sign-verify roundtrip check at portal startup.

### Deployment checkpoint — `4c76919` (2026-05-14, Dev XVIII)
Eight commits, no production deploy. **B small wins**: gitignored dev allowlist
keys with `.gitattributes -text` rule for signed-artifact integrity (`a2a8e3a`),
Ed25519 sign-verify roundtrip on portal key load (`547374d`, closes TODO 20),
near-white installer bitmap backgrounds for wizard text legibility (`ff35b8b`).
**B4 commits 1–2**: `ContainerSpec.ConnectionPath` threading through
`deviceMountsFor` to produce USB printer `DeviceMapping` on Unix (`b1500f6`,
resolves device-mapping half of TODO 9); migration 015 for the print job
confirmation lifecycle (`de2c091`, corrected by `9fa58ba`). **CI fix**: workflow
Go version drift resolved via `go-version-file: go.mod` (`4c76919`) — green CI
restored. **Process record**: Dev XVII handoff doc landed at
`docs/handoffs/dev-xvii.md` (`97b3cef`); `docs/handoffs/` is now the canonical
location.

Production state unchanged from Dev XVII. Migration 015 applied at the Dev XIX
orchestrator rebuild. Dispatcher gate (B4 commit 3) shipped in Dev XX (see checkpoint
below); production behavior remains unchanged until `PRINT_CONFIRMATION_ENABLED` is
flipped. Service-start blocker remains open on TODO 19 (SignPath).

### Deployment checkpoint — `9af4c16` (2026-05-15, Dev XIX)
Two commits, no new features; recovery + hardening session. **SPIRE recovery**: a
56-hour host outage (router and machine shared a circuit, brought down by a
router-off sleep test) left the agent's cached trust bundle stale; production was
silently in SPIFFE-degraded mode for ~34 hours before symptoms surfaced. Recovery
sequence — evict attested node, generate new join token, redirect workload entry,
rotate `.env`, wipe `spire_agent_data` volume contents, restart — restored stack to
healthy. Detailed runbook in `docs/handoffs/dev-xix.md`. **`ca_ttl` 24h → 720h
(`9af4c16`)**: widens manual-recovery window to 30 days; does not eliminate the
recurrence vector (re-attestable node attestor is the proper fix, on the TODO list).
**CI Node 24 bump (`0dd2d77`)**: `actions/checkout` and `actions/setup-go` bumped
to v6 ahead of GitHub's 2026-06-02 deadline (closes TODO 21). **Orchestrator
rebuild**: live image was a 2026-05-09 snapshot missing migration 015 and commit
`b1500f6`; rebuilt to current master, applied migration 015. Tagged prior image
`:pre-rebuild` for rollback. Production: `api.soholink.org/health` 200 (genuine,
no longer degraded-mode masked); all seven containers healthy.

### Deployment checkpoint — `0115d41` (2026-05-16, Dev XX)
One commit, no production behavior change (flag-gated). **B4 commit 3 (`0115d41`)**:
print confirmation dispatcher gate behind `PRINT_CONFIRMATION_ENABLED`; migration 016
adds `print_traditional`/`print_3d` to the `workload_type` enum; `canonicalJobSpecHash`
helper added for spec-drift detection (portal confirm page, commit 4, will use this
hash). Eight files (six modified + two new migrations); 4 new unit tests. Flag stays
off in production until at least commit 5 lands. Migration 016 will apply at the next
orchestrator restart and is a no-op until application code references the new enum
values (which it does, gated on the flag).

### Deployment checkpoint — `dc1de1d` (2026-05-16, Dev XXI)
Four commits, no production deploy (production still at `0115d41`; flag remains off).
**B4 commit 4 (`93d5381`)**: portal confirm page for print jobs (`GET`/`POST /provider/job/{id}/confirm`).
**Agent wiring (`0431188`)**: `printer_id` threaded through job-poll → `ResolveConnectionPath` →
`ContainerSpec.ConnectionPath`; goroutine leak in `runJob` fixed; 3 agent unit tests. Closes TODO 9.
**B4 commit 5 (`ad2dda2`)**: decline reroute — migration 017 (`job_node_declines`), `ExcludedNodeIDs`
on `FindMatch`, `RerouteDeclinedJob`, `StartDeclineRerouteLoop`, `StartEvictionLoop` wired. 1 new unit test.
**TODO 23 (`dc1de1d`)**: 6 integration tests in `internal/orchestrator/orchestrator_integration_test.go`
against real Postgres; all green. `printer_name TEXT NOT NULL` missing from migration 014 CLAUDE.md
description corrected. Do not deploy until B4 commit 6 (auto-decline sweeper) is ready and reviewed — the
portal decline action without the sweeper leaves jobs in `awaiting_confirmation` indefinitely if the 4-hour
window expires without a sweeper running.
**CI fix (`27157dc`)**: `test/integration/phase1_test.go` stale 5-arg `orchestrator.New` call updated
to 7-arg (`false, 4*time.Hour`). CI #68–#71 were all failing on this; #72 green. Root cause documented
in TODO 26 and Critical API Notes (exported signature change workflow).

### Deployment checkpoint — `0475943` (2026-05-18, Dev XXII) · resolved `2528e79` (2026-05-18)
**`027ac81`**: Codifies the three-layer commit message convention (Code drafts →
Chat audits → human authorizes) that had emerged in practice but was not yet
written down.
**B4 commit 6 (`0475943`)**: Auto-decline sweeper. `ExpireConfirmation` exported
per-job function + `expireConfirmations` batch tick handler co-located on the
existing `StartDeclineRerouteLoop` 30s ticker (expire-then-reroute ordering).
2 new integration tests. B4 lifecycle complete — the dc1de1d deploy hold ("Do
not deploy until B4 commit 6") is resolved.

### Deployment checkpoint — `7dc6c96` (2026-05-23, Dev XXIII)

B5 commits 1-5 shipped. Migration 018 applied (job_status extended with
`dispatched`, `awaiting_pickup`, `picked_up`, `delivered`; columns
`picked_up_at`, `delivered_at`, `exit_code`, `failure_cause` on `jobs`).
Migration 019 applied (`awaiting_pickup_at timestamptz` on `jobs`).
`handleGetJobs` flips `scheduled → dispatched` (C2) with the C5 self-print
SQL predicate on both SELECT and UPDATE — skip print jobs assigned to a
node owned by the job's consumer.
`POST /jobs/{id}/started` (C2) flips `dispatched → running`.
`expireDispatched` reaper reverts stale dispatched rows (C2).
`/complete` (C3 + C4) parses `{exit_code, failure_cause, tmpfs_exhausted}`
and branches terminal status: nil/non-zero → `failed`; zero + print →
`awaiting_pickup` (sets `awaiting_pickup_at`); zero + compute/storage →
`completed` with metering.
`POST /consumer/job/{id}/picked-up` (C5) flips `awaiting_pickup → picked_up`.
`POST /consumer/job/{id}/delivered` (C5) flips `picked_up → delivered`,
sets `delivered_at` and `completed_at`.
`POST /provider/job/{id}/no-show` (C5) flips `awaiting_pickup → failed`
with `failure_cause='no_show_after_7d'` when the awaiting window has
elapsed.
`expirePickedUp` reaper (C5) auto-advances `picked_up → delivered` after
the 7-day dispute window, wired into `StartDeclineRerouteLoop` between
`expireDispatched` and `rerouteDeclined`.
`NodeRegistry.FindMatch` (C5) excludes consumer-owned nodes from print
workload matches via `ExcludeConsumerParticipantID`.
`NodeEntry.ProviderID` renamed to `ParticipantID` (C5).

**Operational note (agent binaries)**: agent binaries built before commit
`129729e` do not POST `/jobs/{id}/started` and will see their dispatched
jobs reverted to `scheduled` by `expireDispatched` after ~2 minutes. No
stuck rows; the job re-enters the dispatch pool on the next agent poll.
Rebuild and redistribute agent binaries before enabling participant traffic.

**Operational note (C5→C7 dispute gap)**: in C5 no-show is contributor-
unilateral. The provider can flag a job as no-show after 7 days and the
job fails immediately. There is no consumer recourse in-band — contested
no-shows are handled out-of-band by NTARI admin (manual DB inspection)
until C7 introduces the disputes table and admin review flow.

**Operational note (C5→C9 metering gap)**: print payout metering is
deferred to C9. Print jobs reach `delivered` in C5 (via consumer attest
or 7d auto-advance) and accumulate as terminal-payout-eligible rows, but
no money moves on prints until C9 updates the payout eligibility query
AND adds the `ComputeMetering` call to `handleConsumerDelivered` and
`expirePickedUp`. Compute and storage payouts are unaffected.

**Operational note (window tunings)**: the 7-day windows for no-show
(`awaiting_pickup → failed`) and dispute (`picked_up → delivered`) are
pilot-specific tunings for the hyper-local Shenandoah Condominiums
context, where in-person inspection is near-immediate. Broader deployments
(e.g. mobile distribution via Hip Hop Cares) may warrant different
tunings; the windows are SQL literals `INTERVAL '7 days'` in
`handleProviderNoShow` and `expirePickedUp` — tuning will require either
a migration to parameterize them or hardcoded changes.

### Deployment checkpoint — `5ff8461` (2026-05-26, Dev XXIV)

Six commits shipped across two threads: TODO 25 closure (three commits) and an unscheduled data safety initiative (three commits). The data safety work interrupted the original Dev XXIV scope after a production data loss event surfaced during an end-to-end smoke test of the TODO 25 fix.

**TODO 25 closure** (`b8143f5` → `bee5d67` → `e4a6e92`): Portal no longer constructs an orphaned in-process `NodeRegistry`. Orchestrator binary gains a Docker-internal HTTP listener (`INTERNAL_ADDR=:8083`) serving `POST /internal/jobs/submit`; new `internal/orchclient` package implements the portal's `jobSubmitter` interface as an HTTP client targeting `http://orchestrator:8083`; `cmd/portal/main.go` swaps the in-process construction for the HTTP client. `POST /consumer/job` now reaches the orchestrator's heartbeat-fed registry. Portal main stops reading `ORCHESTRATOR_TOKEN_SECRET`, `PRINT_CONFIRMATION_ENABLED`, `ALLOWLIST_PATH` — orchestrator-only after this commit; per-service env hygiene cleanup deferred.

**Critical incident: production data loss (2026-05-24).** During an attempted end-to-end smoke test (register → heartbeat → job → payout) of the TODO 25 fix, login attempts with previously working accounts failed. Forensic analysis of `pg_stat_user_tables` showed the fingerprint of a TRUNCATE event: `n_tup_ins > 0, n_tup_del = 0, n_live_tup = 0, n_dead_tup = 0`. DELETEs leave dead tuples; TRUNCATE bypasses MVCC and reclaims pages directly. Root cause: integration test fixtures in six files read `DATABASE_URL` (same env var as production binaries) and unconditionally called `TRUNCATE participants CASCADE` at fixture setup. Any `go test ./...` invocation with `DATABASE_URL` exported in the shell — the documented workflow for running integration tests — would propagate via CASCADE through `participants` to `nodes` and `jobs`. **Loss: 109 participants, 72 nodes, 57 jobs. Unrecoverable** — no backups existed. Documented in `docs/backups.md` and the commit message of `2efe5e2` for durable git-history record.

**Data safety initiative — Steps 1–3 shipped:**
- **Step 1 (`2efe5e2`)**: Tests now read `TEST_DATABASE_URL` (renamed across six fixtures); `current_database()` guard refuses any destructive operation unless the connected database name contains `"test"`. CI spins up `POSTGRES_DB: soholink_test` and passes `TEST_DATABASE_URL` to the integration test step. New `scripts/setup-test-db.sh` creates the `soholink_test` database in the local Postgres container. New `docs/test-database.md` documents the workflow.
- **Step 2 (`1aade8a`)**: pg-backup sidecar (Alpine 3.20 + postgresql16-client) writing daily `pg_dump` snapshots to `D:/SoHoLINK-backups/`. Loop/once dispatcher, UTC ISO timestamps, partial-file cleanup on failure, 90-day prune via `find -mtime +N -delete`. First backup confirmed: `dump-20260526T095040Z.sql.gz`.
- **Step 3 (`5ff8461`)**: WAL archiving. Postgres compose service gains a `command:` override setting `archive_mode=on` and `archive_command` to copy WAL segments to `/wal-archive` (idempotent test-then-cp pattern). New bind mount `D:/SoHoLINK-backups/wal:/wal-archive`. Verified via `pg_stat_archiver` (`archived_count=1, failed_count=0` after forced `pg_switch_wal`).

**Honest scope of the data safety work.** WAL archiving alone does NOT deliver true PITR. WAL replay requires a binary base backup (`pg_basebackup`) as the replay starting point; the current logical pg_dump backups cannot serve. The archived WAL provides forensic capability and a foundation for future PITR. Deferred follow-ups: pg_basebackup with TimescaleDB hypertable handling (TODO 27), restoration testing in sandbox (TODO 28), off-host backup replication (TODO 29), CI gating in `redeploy.sh` (TODO 30).

**Workflow discipline lessons codified** (added to the Workflow Discipline and Critical API Notes sections above): test infrastructure is not safe by default; "use this exact message" means exact; re-show is reproduction, not redesign; bind mounts from removable drives have a boot-order constraint (see Production Deployment); GitHub Actions outages are observable via the check-runs and status APIs (see Critical API Notes).

**CI state at session close.** Five of six commits passed CI green. The sixth (`5ff8461`) was pushed during GitHub Actions incident `gnftqj9htp0g` (still investigating at session close) and never queued a check run. No re-push needed; runs auto-queue once GitHub recovers.

**Operational notes:**
- **Hardware re-registration blocking**: production database is essentially empty after the data loss. Jodson needs to re-register his hardware nodes via the portal `/register` flow before participant traffic can flow. Blocks end-to-end smoke test (register → heartbeat → job → payout) of the TODO 25 fix.
- **postgres container restarted** during Step 3 (`archive_mode=on` requires postgres recreation). Uptime stamp at session close: postgres ~1 hour, all other services ~2 hours.

### Sub-phase - Protocol integration (branch `feat/protocol-integration`, UNCOMMITTED, pending review)

SoHoLINK-side sohocloud-protocol integration (approved 2026-07-08): implements
`coordinator.Coordinator` and serves the protocol `/v0` httpjson wire, plus
locality-first / idle-first placement. Work is on the branch working tree
only - no commits yet.

- **Phase B (placement)**: same-owner exclusion for ALL workloads in
  `FindMatch`; transitional advisory `owner_active`/`cpu_pct` fields on the
  JSON heartbeat (signed protocol Heartbeat untouched - no float in canon);
  `PlacementContext` + weighted scoring (see Critical API Notes); advisory
  `InFlight` counter (`AddInFlight`, clamped >= 0, incremented on placement/
  rebind, decremented on decline/terminal-for-placement completion); new
  `RescheduleStaleJob` + `rescheduleStale` reaper on the 30s loop rebinding
  scheduled non-print jobs off dead nodes - on no-candidates it LEAVES the
  job scheduled (idle-first machines may wake; deliberate divergence from
  reroute's fail-the-job). `RerouteDeclinedJob` gained a non-print branch
  (rebind straight to `scheduled`, no printer resolve) so protocol Declines
  of compute jobs reroute correctly. Migration 027 (participant geo).
- **Phase A (adapter)**: migration 028 + SPIFFE-bound first-write-wins
  `POST /nodes/pubkey` (the ONE net-new bespoke surface); shared logic
  extracted downward to `internal/store/dispatch.go` (`PollScheduledJobs`,
  `CompleteJob`, `RecordNodeHeartbeat` - behavioral no-op for the bespoke
  handlers); new `internal/protocoladapter` package (Adapter + NewHandler +
  bindNodeID middleware). SubmitListing UPDATES an existing node only
  (bespoke `/nodes/claim` stays the onboarding path); ComputeClass map
  server->A, standard->B, micro->C (ordinal-preserving, transitional);
  printers upserted with derived `printer_id = <kind>:<model>`. PollJobs is
  fail-closed on fees BEFORE the dispatch flip (no unsigned/zero-fee offers,
  no stranded claims). `/v0` mounted in `api.New` via a new `protocolV0
  http.Handler` param (nil = not mounted; api does NOT import
  protocoladapter - wiring is in cmd/orchestrator/main.go).
- **Phase C (fees on the wire)**: `GET /v0/fees` is PLAIN (SPEC 6) and maps
  `operator.ErrNoFeeDeclaration` -> 404; declaration signing/publishing
  stays exactly on loopback :8090 (`POST /admin/fees`).
- **Key decision**: `COORDINATOR_SIGNING_KEY` (new REQUIRED orchestrator env
  var, loaded via the `mustEd25519Key` roundtrip loader; `COORDINATOR_ID`
  defaults "soholink") enters the orchestrator process because
  `employment.Assignment` offers are coordinator-signed. Fee-declaration
  signing remains :8090-only. OPERATOR STEP before deploy: add both to .env
  (see docker-compose.yml note).
- **Transitional coexistence**: every bespoke route is untouched and stays
  live alongside `/v0`.

### Sub-phase B8 — Windows-Native Print Agent
Post-pilot architectural workstream. Native execution path separate from the
containerized agent, targeting Windows print spooler integration. Likely native
agent with Win32 API bindings, separate trust model from containerized workloads.

### Deployment checkpoint — `3c7c2f2` (2026-06-03, Dev XXVII)

Two commits shipped. No production redeploy in this session — the gate is landed on master and CI is green, but `redeploy.sh` has not yet been exercised against a live deploy; first use will be the next invocation on NTARIHQ.

**TODO 30 closure** (`638a794` → `3c7c2f2`): `deploy/redeploy.sh` gains a CI gate. `638a794` adds `*.sh text eol=lf` to `.gitattributes` as forward-looking policy (blob was already LF; discovered via `git show HEAD:<file> | cat -A` vs `cat -A` discrepancy under `core.autocrlf=true`). `3c7c2f2` replaces the 6-line script body with a 35-line CI gate: one `gh api "repos/.../check-runs"` call with compound `--jq` expression (no system jq dependency), four guards (empty output / no runs / incomplete / non-success), allowlist of `success|skipped|neutral` conclusions. Deviated from CLAUDE.md spec (`gh run list`) in favor of per-SHA check-runs API: spec was written before an implementer considered the branch-advancement race condition.

**Workflow discipline lessons codified** (added to Workflow Discipline above): six lessons total. (1) Handoff documents must reconcile against CLAUDE.md before being written. (2) `gh api` endpoint paths must omit the leading slash on Windows/Git Bash. (3) `core.autocrlf=true` blob vs working-copy CRLF divergence: use `git show HEAD:<file>` to inspect actual stored bytes. (4) Prefer `gh api --jq` over piping to system jq in deploy scripts (gh bundles jq). (5) `set -e` + command substitution is shell-dependent; add explicit empty-checks on captured output. (6) Shell-script verification must run in minimal `sh -c` context, not interactive shell.

**CI state at session close.** Both commits green. `3c7c2f2` CI run #26888560834 completed in 1m25s.

### Deployment checkpoint — `56a2f03` (2026-06-15, Dev XXVIII)

Three commits shipped, all green. TODO 34 closed (job-route SPIFFE binding); TODO 35 filed for the deferred binding work on heartbeat, report-printers, and get-jobs handlers. No production redeploy this session — Dev XXVI orchestrator changes (`9c8800e`, `5961178`) still pending Dockerfile rebuild deploy; that's a separate operational step.

**TODO 34 closure** (`6641aef` → `b130fc7` → `56a2f03`): bound the peer SPIFFE identity to the node UUID extracted from `jobs.node_id` across `handleCompleteJob`, `handleStartedJob`, and `handleTelemetry`. Replaced the inert `if nodeSpiffeID != ""` gates (the column was never populated) with deterministic `spiffeID.Path() == "/node/" + jobs.node_id` checks. 401 for missing identity, 403 for mismatch, 404 for nonexistent job. Three commits across the series:

- `6641aef` — Exported `identity.WithSPIFFEID(ctx, id)` as the test-side write counterpart to `SPIFFEIDFromContext`. Two-line addition; unblocks SPIFFE injection in tests without exposing the `contextKey` type.
- `b130fc7` — Three handler patches in `internal/api/nodes.go` replacing the inert checks with strict deterministic construction; added `APIServer.handleTelemetry` method wrapper; updated 13 existing tests with `r = withNodeSPIFFE(r, nodeID)` injection; added 6 new tests (missing-401, mismatch-403 per handler) including side-effect-non-occurrence assertions on the mutating handlers; closed the deferred `TestHandleStartedJob_ForbiddenSPIFFE_403` placeholder.
- `56a2f03` — Cleanup: migration 020 dropped `nodes.spiffe_id`; deleted dead `identity.TLSServerConfig` (orphaned in Dev XV when the server switched to `TLSServerConfigOptional`); added schema-compatibility note to `docs/backups.md` covering pre-TODO-34 dump restoration via the standard `migrate up` flow.

**Two workflow discipline lessons codified** (added to Workflow Discipline above):

1. *Half-implemented defenses are worse than absent ones.* Two canonical examples now in CLAUDE.md: `nodes.spiffe_id` (column conditional check where the column was never populated) and `identity.TLSServerConfig` (exported function with `tlsconfig.AuthorizeAny()` that had no callers). Both passed code review as security boundaries while providing zero security.

2. *When dispatch output surprises, first check the dispatch.* Chat's first hypothesis when Code produces an unexpected result must be that the dispatch was malformed, not that Code overreached. Codified after the Stage A incident in commit 2 where Chat's spec referenced "Patch 1/2/3" blocks living above the For Code block, Code reasonably executed against what it could see, and Chat initially framed the divergent result as overreach before Jodson corrected the record.

**Two findings worth noting for future sessions:**

- *Reconnaissance discipline before each commit pays.* Commit 3 was originally specced as "tighten `tlsconfig.AuthorizeAny()` to a `/node/*`-only authorizer." Read-only reconnaissance during commit 3 planning revealed `identity.TLSServerConfig` (the function containing the `AuthorizeAny()` call) had zero callers — making the planned change a syntactically-correct no-op. Reconnaissance turned the commit from a misleading "security tightening" into the honest cleanup it needed to be (function deletion). The cost was one read-only dispatch; the saving was committing a no-op as a security fix.

- *Per-handler discipline-dependent risk acknowledged.* The TODO 34 binding pattern is added at the top of each affected handler (after body decode, before any work). A future handler that takes `node_id` from the wire and forgets to call the canonical guard will silently skip the check. Mitigation: TODO 35 will codify the canonical guard at the top of every node-id-in-body handler in `nodes.go`, and CLAUDE.md now records the pattern explicitly so reviewers know what to check for. Long-term mitigation would be a middleware that decodes `node_id` and enforces the check uniformly, but that requires body buffering and is deferred until a fourth handler appears.

**CI state at session close.** All three commits green: `6641aef` (1m32s), `b130fc7` (1m38s), `56a2f03` (1m33s). Working tree clean.

**Operational notes:**
- *Production deploy still pending.* `5961178` (Dev XXVI orchestrator with TODO 33 SPIRE workload entry registration) requires a Dockerfile rebuild deploy on NTARIHQ before TODO 34's binding is end-to-end testable in production. The handlers will build and deploy correctly with the existing image, but the per-node SVIDs that exercise the binding paths are produced by Dev XXVI's code. Sequencing: deploy Dev XXVI first, then end-to-end smoke (register → heartbeat → job → confirm SPIFFE check rejects a forged node_id).
- *Sectigo EV certificate procurement.* No status change this session; awaiting Sectigo validation + SafeNet token shipping. Order placed late Dev XXVI per that session's handoff; no Sectigo-side activity observed.

### Deployment checkpoint — `ca62261` (2026-06-16, Dev XXIX)

One code commit shipped, CI green (`ca62261`, run #27617933494, 1m33s). TODO 35 closed (SPIFFE binding on the three node-id-in-body handlers). No production redeploy this session — Dev XXVI orchestrator changes (`9c8800e`, `5961178`) remain pending the Dockerfile rebuild deploy on NTARIHQ, unchanged from Dev XXVIII.

**TODO 35 closure** (`ca62261`): extended TODO 34's canonical SPIFFE guard to `handleHeartbeat`, `handleReportPrinters`, and `handleGetJobs`. Each binds the peer SPIFFE ID to the request's `node_id` (`req.NodeID` from the body for the first two; the `nodeID` local read from `r.URL.Query()` for `handleGetJobs`), 401 for missing identity, 403 for path mismatch, fired immediately after the existing empty-check and before any registry/DB work. 403 message is node-scoped ("SPIFFE identity does not match node"). Single code commit: three handler guards, 6 new tests (missing-401 + mismatch-403 per handler, with side-effect-non-occurrence assertions on the mutating handlers), a new `postJSONAs` test helper, and 11 existing happy-path tests retrofitted with a matching SPIFFE identity. CLAUDE.md docs closed separately from the code (this commit).

**One workflow discipline lesson codified** (added to Workflow Discipline above):

1. *Scope formatting to changed lines; never `gofmt -w` a whole file to clean your own additions.* A `gofmt -w` run to fix a Windows CRLF/indent artifact on the new lines also reformatted three unrelated structs and two test functions, folding pre-existing alignment drift into a security commit and breaking atomicity. The diff was reverted and re-applied without `gofmt -w`; the added lines were verified clean with `gofmt -d`.

**Findings worth noting for future sessions:**

- *The existing-test retrofit is part of the guard commit, not a follow-on.* Adding a SPIFFE guard to a handler immediately reds every pre-existing happy-path test that never injected an identity (11 here). Per TODO 34's precedent those injections ship in the same commit as the guard — a guard commit that reds the package is not shippable. The commit-1 spec initially under-scoped this; it was corrected before commit.
- *str_replace anchoring on repeated test bodies needs uniquely-identifying spans.* The four `handleGetJobs` happy-path tests have byte-identical request-construction blocks (matching the new `_401` test too); each retrofit anchor had to widen to include the unique workload_type or participant variable. Mechanical repetitive edits are where anchor ambiguity compounds.

**CI state at session close.** `ca62261` green (1m33s). Working tree clean after the code commit; this docs commit follows.

**Operational notes:**
- *Production deploy still pending (unchanged).* `5961178` (Dev XXVI orchestrator, TODO 33 SPIRE workload entry registration) still needs the Dockerfile rebuild deploy on NTARIHQ before the TODO 34 + TODO 35 bindings are end-to-end testable in production. Until then no agent obtains a per-node SVID and the guards have nothing to validate against. Sequencing unchanged: deploy Dev XXVI, then end-to-end smoke (register → heartbeat → job → forged-node_id rejection).
- *Sectigo EV certificate procurement.* No status change this session.

### Deployment checkpoint — `4ba5f21` prod deploy (2026-06-16, Dev XXIX continued)

SPIRE agent recovery + full stack redeploy. All containers healthy; orchestrator reports `{"identity":"ready","status":"ok"}` for the first time since the agent's join token expired 2026-06-10.

**SPIRE agent recovery:** The agent's SVID expired and, on restart, re-attestation with the already-consumed join token failed indefinitely. Fix: issued fresh join token via `spire-server token generate` (PowerShell — Git Bash MSYS path mangling silently swallowed the command; see Critical API Notes), updated `SPIRE_AGENT_JOIN_TOKEN` in `.env` (backup at `.env.bak.20260616101641`), force-recreated the agent container. New agent SPIFFE ID: `spiffe://soholink.org/spire/agent/join_token/ca790387-b350-4351-9c58-76fb8f17656c`. Re-registered orchestrator workload entry under new parentID (entry `06e026ab`); old orphaned entry `294713e0` (token `b7672db6-...`) left in place — harmless, never issues an SVID.

**Redeploy:** `bash deploy/redeploy.sh` passed CI gate on `4ba5f21` (green), rebuilt `soholink-orchestrator` and `soholink-portal` from source, applied migration 020 (`ALTER TABLE nodes DROP COLUMN spiffe_id`), brought up all containers. Stack came up fully healthy on first attempt — orchestrator's `depends_on: spire-agent: condition: service_healthy` correctly sequenced startup.

**TODO 12 + TODO 34 + TODO 35 now fully live:** SPIFFE guards in all six handlers are active in production. `{"identity":"ready"}` confirms the orchestrator obtained its SVID on startup.

**TODO 36 filed:** `join_token` attestation is a one-time bootstrap mechanism that doesn't survive SVID expiry. Durable fix: switch to `x509pop` or equivalent persistent attestation. Interim: the rotation procedure above is documented in TODO 36 and Critical API Notes.

**Operational notes:**
- *End-to-end smoke still needed.* No live nodes exist (total_nodes=1, last_hb=NULL). The register → heartbeat → job → forged-node_id 403 smoke requires a real agent install. Unblocked now that the orchestrator is SPIFFE-ready.
- *Orphaned SPIRE entry* `294713e0` can be pruned at any time: `docker compose exec spire-server /opt/spire/bin/spire-server entry delete -socketPath /run/spire-server/private/api.sock -entryID 294713e0-1eb8-4003-8880-a38ea1b2bf9f` (use PowerShell, not Git Bash, to avoid MSYS path mangling).
- *Sectigo EV certificate procurement.* No status change.

### Federation track — three-repo topology seeded (Dev XXX)

Federation work began: SoHoLINK gains a coordination protocol and a sibling
frontend, without SoHoLINK itself being renamed or migrated. This is a
documentation checkpoint only — no SoHoLINK code, config, migration, or deploy
changed in this commit.

**Topology (A): SoHoLINK stays the coordinator.** Two new private, AGPL-3.0
repos were created and seeded on `main`:
- `NTARI-RAND/sohocloud-protocol` — the shared "thin-waist" Go module (Go 1.22,
  stdlib only): node recognition, capability listing, and the job-employment
  lifecycle. Coordination only — NOT the JFA member economy. Signed messages use
  a deterministic length-prefixed canonical encoding (not JSON); ed25519
  throughout. Its `identity` package homes the exact `/node/<id>` SPIFFE binding
  convention already live here (see TODO 34/35). `SPEC.md` is the normative
  conformance spec. `anchor/` is a labeled, unbuilt stub for a future witnessed
  employment-claim log (open problem #6).
- `NTARI-RAND/Cloudy` — the Go frontend. `internal/coord` is a thin client over
  the protocol's reference httpjson transport. The three JFA member-economy
  tracks are BUILT with test suites — NOT stubs: `internal/economy` (member
  credit), `internal/covenant` (LBTAS reputation), `internal/record`
  (dialog-sealed record). (Corrected 2026-07-08: the seed note read "stubbed";
  they were implemented in the 2026-07-03/04 substrate build.)

**Import-graph invariant (load-bearing — do not break):** nothing imports
SoHoLINK or Cloudy; both import ONLY `sohocloud-protocol`, which is a dependency
leaf (stdlib + intra-module only). This is enforced by the import graph, not by
prose, and it is what prevents any coordinator — SoHoLINK included — from
becoming a hub every consumer must route through (open problem #7). A future
change that adds a dependency edge into SoHoLINK or Cloudy breaks this.

**TODO 35 affirmed (not changed):** the six-handler SPIFFE binding closed in
Dev XXIX (`ca62261`, live at `4ba5f21`) is the canonical source of the
`/node/<id>` convention the protocol's `identity` package now mirrors.

**SoHoLINK-side protocol integration (APPROVED 2026-07-08, not yet built):**
SoHoLINK will implement `coordinator.Coordinator` (serving the protocol `/v0`
httpjson wire by generalizing its existing handlers) and sign+publish a
`FeeDeclaration` on `/v0/fees`. Jodson approved both this session (B4 "integrate
the protocol", B7 "do it"). This is the main Cloudy-integration milestone,
sequenced AFTER: (1) versioning the sohocloud-protocol + Cloudy repos, and
(2) committing the operator model. See the 2026-07-08 Cloudy-readiness audit.

**Workflow correction — direct-push-to-`master` is dead.** `master` is now
covered by the org ruleset "Org Baseline - Protect main" (deletion,
non_fast_forward, required_linear_history, pull_request) plus repo-level
code-scanning. All commits now require branch → PR → merge; the PR CI gate is
2x `test`, `Analyze (go)`, and `CodeQL`. The "Working branch: master, direct
push" convention elsewhere in this file is superseded.

**Governance blocker for the ~70-dev ramp (flagged, unresolved):** the org
baseline requires 1 approving review with `require_last_push_approval`, which
DEADLOCKS the sole author — GitHub forbids self-approval — so every merge this
session used a repo-admin `--admin` override. That means the review gate is
currently bypassable by any repo-admin token. Before headcount arrives, this
needs a deliberate governance pass (teams/permissions, required checks,
CODEOWNERS, a considered bypass-actor policy) — not an expedient. Also open:
PR #4 (`dco-inbound-outbound`) would, if merged, require `Signed-off-by`
trailers, which conflicts with this project's no-trailers commit convention;
reconcile before merging.
