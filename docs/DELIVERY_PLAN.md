# Milestone delivery plan

Status: Incremental plan, 2026-10-24. No fixed delivery dates or production
compliance claims. Preserve the Go/PostgreSQL modular monolith and React stack.

Ticket-sized backend and frontend work for each release milestone is tracked in
[`DELIVERY_TICKETS.md`](DELIVERY_TICKETS.md). Those entries are local,
import-ready drafts until they are created in a connected issue tracker.

## Source reconciliation

- `backend/api/openapi.yaml` is authoritative. The attachment asks to read
  `docs/openapi.yaml` if present; none exists. Do not create a second contract.
- The attachment says younger learners' private messages are disabled by default;
  AGENTS.md prohibits nursery/primary private messaging. Keep the stricter locked
  prohibition; secondary DMs require approved safeguarding and moderation.
- The PRD labels live conferencing both Phase 2 and R4. Use PRD release names
  R0-R5 for planning and retain this product decision as open; do not silently
  bring conferencing into the initial pilot.
- Authentication draft SQL has been reviewed and preserved under
  `docs/backend/proposals/`; it is not a completed authentication implementation.

## Ownership and database design sequence

Identity owns global accounts/sessions; tenancy owns schools/memberships; audit
owns append-only security records. Academic structure owns terms/classes/subjects;
students owns learner lifecycle; guardians owns verified links; staff owns teaching
assignments. Attendance owns classroom marks; clocking owns verified gate events.
Examinations owns snapshots/attempts; results owns approval/publication. Finance
owns exact ledgers; messaging owns authorized conversations; video/conferencing
own access metadata; notifications owns delivery, not the underlying event truth.

Each increment defines aggregate invariants, composite tenant keys/FKs, exact data
types, status constraints, query indexes, transactions, locks/idempotency, access
policy, audit, retention and migration compatibility before persistence changes.
No direct cross-module writes. Use application interfaces for atomic operations,
outbox events for reliable independent work. Do not add brokers or microservices.

Current relationships: user -> sessions; user + school -> membership; session +
actor -> logout audit. Upcoming learner/guardian/enrolment ERDs belong to their
approved slices, not speculative universal tables. Campus scoping remains open.

## Milestones and acceptance

| Milestone | Deliverable | Evidence and release gate |
| --- | --- | --- |
| R0 / foundation review | Sources, ownership, threat model, privacy inventory, contracts, frontend ADR | Conflicts explicit; accountable governance decisions tracked |
| R1a / backend foundation | Session validation, school reads, audited logout, RLS, migrations, CI | Real PostgreSQL isolation/revocation/concurrency tests; no production auth claim |
| R1b / complete identity | Approved onboarding, login, privileged MFA, recovery, operator bootstrap and reliable verification delivery | Abuse/replay/lockout/recovery tests; privacy/provider review; API and types synchronized |
| R1c / first full-stack slice | Login -> choose school -> school profile -> switch/logout | Typed real API, tenant-cache tests, keyboard/mobile/desktop and accessibility evidence |
| R1d / core school slices | Academic structure, assigned staff, learner admission/enrolment and verified guardian links | Resource-level negative tests, academic history, custody/privacy decisions and complete UI journeys |
| R2 / safety and assessment | Classroom attendance, separately verified gate clocking and outbox, CBT, reviewed results | Device replay/state machine tests; immutable exam versions/timers; delivery failures and publication approval |
| R3 / learning community | Authorized recorded lessons, teacher Q&A and moderated class channels | Provider/retention decisions, media isolation, safeguarding/reporting and age restrictions |
| R4 / interactive learning | Live-class scheduling/admission/moderation | Specialist SFU; authorized tokens; explicit recording policy and operational evidence |
| Finance / scoped increment | Manual ledger or approved provider, invoices, receipts/reconciliation | Product decision first; exact amounts, signed callbacks, duplicate-credit/race tests |
| Pilot hardening | Operational, privacy and security release review | Dependency/image review, ingress limits, load/restore rehearsals, monitoring, legal/governance approval |

Finance's PRD initial-target status requires product sequencing against core school
work. This table does not change that scope or promise an early regulated payment
integration. Optional AI and offline gate reconciliation remain deferred.

## Five evidence gates per significant vertical slice

1. Backend: module ownership, schema constraints, transactions, contracts and tests.
2. Security: auth, resource/tenant negatives, abuse, secrets and operational controls.
3. Frontend: types, real API, query lifecycle, error states and integration tests.
4. UI/UX: design review, working interactions, keyboard/accessibility and actual
   mobile/desktop browser evidence.
5. Privacy/child protection: inventory, lawful-basis/controller decisions, minimal
   disclosure, retention/provider/DPIA assessment and safeguarding evidence.

Record each gate as passed, failed, pending or not applicable with evidence and
reviewer. Separate the reviews; do not claim independent reviewers were involved
unless they actually were. A backend-only milestone is infrastructure progress,
not a complete user-facing feature or a passed full-stack release gate.

## Verification strategy

Unit tests cover domain and validation boundaries. Real PostgreSQL tests use a
non-owner runtime role and disposable `_test` databases, including migration
upgrade/reapply/rollback and pooled-connection isolation. API tests check documented
success/error contracts. CI runs formatting, vet, unit/integration/race, build and
generated-contract drift checks. Frontend milestones add typecheck, components,
real API E2E, cache isolation, accessibility and screenshot review. Never use real
student data or infer success from an unexecuted workflow file.

Report exact commands and outcomes, affected files, schema/API decisions, five-gate
status, unresolved risks and the next bounded task after each milestone.
