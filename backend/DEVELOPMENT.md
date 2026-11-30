# SchoolOS Intelligence — Backend Development Guide

**Status:** Proposed engineering standard | **Technology:** Go modular monolith, PostgreSQL | **Scope:** SchoolOS only (not Payvora)

## 1. Purpose and source of truth

Build a secure, maintainable multi-tenant school platform supporting admissions, students, guardians, academics, attendance, **verified gate clocking**, notifications, CBT, results, financial records, moderated messaging and managed media sessions. Read `../AGENTS.md`, `../docs/PRD.md` and approved ADRs before changing code. The PRD defines requirements; the implementation and migrations define existing behavior. Do not claim planned features are implemented.

## 2. Baseline stack and decisions

- Go: select an actively supported release and pin its exact minimum in `go.mod`; do not invent a Go version before initialization.
- HTTP: `net/http` + Chi (proposed), OpenAPI 3.1 API contract and generated typed client.
- Database: PostgreSQL with pgx and sqlc (proposed); migrations via Goose or equivalent, select once by ADR.
- PostgreSQL transactions and row-level security (RLS) for school data, plus application-layer authorization.
- Authentication: secure sessions or JWT-based flows after documenting clients, revocation and refresh strategy. Passwords hashed with Argon2id or appropriate library.
- Notifications: transactional outbox in PostgreSQL, separately runnable Go worker; email first, optional SMS/WhatsApp.
- Chat: authenticated WebSocket endpoints with durable message persistence; scale-out pub/sub only when traffic warrants it.
- Conferencing: managed or self-hosted WebRTC/SFU (e.g., LiveKit); Go issues scoped short-lived room grants.
- Video library: managed transcoding/streaming provider or object storage with protected, time-limited playback.
- Files: private object storage with scoped signed upload/download grants, validation and malware scanning where feasible.
- Monitoring: `slog`, metrics and health endpoints, tracing where needed; CI runs build, vet and tests.

## 3. Proposed project layout

```text
backend/
├── cmd/api/                 # HTTP composition root
├── cmd/worker/              # outbox, notification and other background tasks
├── cmd/migrate/             # database migration executable (if applicable)
├── internal/app/            # wiring, routes and shared startup
├── internal/modules/
│   ├── identity/            ├── tenancy/
│   ├── schools/             ├── admissions/
│   ├── students/            ├── guardians/
│   ├── academics/           ├── staff/
│   ├── attendance/          ├── clocking/
│   ├── examinations/        ├── results/
│   ├── finance/             ├── messaging/
│   ├── conferencing/        ├── video/
│   ├── notifications/       └── audit/
├── internal/platform/      # db, config, logs, authentication infrastructure
├── migrations/
├── api/openapi.yaml
├── tests/
├── go.mod
├── README.md
└── DEVELOPMENT.md
```

This is a *target* structure, not evidence these packages exist. Introduce a module when implementing its validated scope; do not scaffold empty packages.

## 4. Modular monolith rules

Each module owns domain rules, application use cases, persistence and transport adapters. Avoid database calls and business policy inside HTTP handlers. No private cross-module package imports, direct mutation of another module's tables, cycles, or universal shared repository. Cross-module interactions use public application interfaces; synchronous when consistency requires it, domain events for independently handled follow-up work. Use a transactional outbox for reliable post-commit notifications. Avoid Kafka and standalone microservices initially.

## 5. Schema and tenancy rules

- School is the primary tenant. Decide and document whether campus is nested scope; include `school_id` on tenant-owned rows and relevant composite keys/uniques/FKs.
- Keep global `identity.users` separate from school-owned student records. A user may have multiple school memberships and different school-scoped roles; membership is not resource authorization.
- Represent memberships independently from role grants. Use school-scoped roles mapped to a centrally defined permission catalog; custom roles may combine approved permissions but cannot create or grant arbitrary capabilities.
- Link student login identities to student records only where the school's age/access policy permits it. Preserve student history and school ownership across transfers; never move or expose a source-school record implicitly.
- Model guardian-to-student access as an explicit many-to-many, school-scoped relationship. Guardian self-registration and relationship requests confer no child access; a designated school authority must approve and may revoke each relationship.
- Provision operators and school-managed users by authorized invitation, not public general signup. Invitation tokens are random, stored only as digests, single-use, revocable and bound to the exact school, verified email and role; expiry is 72 hours by default.
- Require MFA for `school_admin`, `academic_officer`, `finance_officer`, `safeguarding_moderator`, `teacher`, `student` and `guardian`. Administrator-authorized enrollment must complete before a full session; administrators must not handle or retain a user's authenticator secret. Gate-officer MFA is not included in this initial list and remains an explicit policy/risk decision.
- Distinguish global account suspension from school-membership suspension/revocation. Global suspension revokes all sessions; school membership changes deny only that school's access immediately. Preserve lifecycle and transfer history; do not hard-delete identity, student, guardian-link or audit records.
- Database constraints protect immutable IDs, unique admission numbers per school, class/term scope, payment allocation and exam attempts.
- Use `NUMERIC` or integral minor units for money, never floating-point; use timezone-aware timestamps and school timezones for display and policy.
- Row-level security uses a least-privilege, non-bypass runtime role and transaction-local tenant context. Every pool reuse/isolation path must be tested. RLS is defense-in-depth, not a substitute for authorization.
- Class attendance, gate arrival/departure and school pickup verification are *different facts* with different authority and event records.
- Make migrations additive where possible, don't rewrite executed migrations, and use disposable `_test` databases for destructive migration verification.
- Query plans, indexes, paginated lists and N+1 prevention are part of schema review. Preserve audit history for post-publication edits.

## 6. Critical invariants by module

**Clocking:** an ID card is a revocable *credential*, not proof of physical arrival. Gate scans need registered reader/station identity, trained staff oversight or other verified process, direction, source timestamp, server receipt timestamp, duplicate/replay protection and safe offline reconciliation where introduced. Only verified entry/exit triggers a guardian message. An exit event must satisfy an explicit state machine; corrections append an audit record.

**Guardian notifications:** write verified clock event and outbox message atomically. Delivery retries are idempotent per `(event, guardian, channel)`. Track queued, provider-accepted, delivered when supported, failed; don't equate provider acceptance with being read. Do not put unnecessary learner information in SMS/email. Respect authorized guardian links and communication preferences.

**CBT:** question bank supports MCQ, true/false, short answer and essays as specified. Publish immutable test/question versions; attempts verify enrolment/assignment, start/deadline rules, attempts allowed, autosave sequence and server-authoritative timer. Enforce exactly-once finalization logically with constraints/idempotency. Objective marking is deterministic; staff review essays and published corrections. Never trust client time or client-reported scores.

**Messaging:** conversations/channels are school- and class-scoped; authorization verified on connection and each send/join action. Nursery and primary student private messaging is disabled. Secondary student private messaging is disabled unless safeguarding policy explicitly approves it and moderation is in place. Moderation, abuse reports, attachments, retention and staff escalation are required before rollout. Rate-limit and cap payloads; sanitize rendered content.

**Video:** Go application authorizes lesson watch grants, teacher upload rights, room membership and recording policy. Delegate encoding, delivery and real-time media forwarding to specialist infrastructure. Use short-lived token grants and audit publication/recording decisions. Guardian/student recording consent and retention decisions are explicit.

**Finance:** immutable or fully auditable payment records; exact currency accounting, transaction-backed allocations and idempotent payment webhook handling. External providers are not the source of truth until verified. Do not handle stored value or execute payments without appropriate authorization/regulatory review.

**Identity and authorization:** invitation acceptance must bind the verified email, school and assigned role in one transaction. Global identity is distinct from school membership; effective access is the intersection of active account, active membership, effective school-role permissions and resource-level policy. Recheck this on every school-scoped request and after school switching. Guardian access requires an approved, active relationship to the specific student. Student-account links are separate from student records and obey age/school policy. Sensitive membership, role, account, invitation, guardian relationship, transfer, recovery, MFA and session actions require actor authorization, audit history and transactional consistency. Enforce MFA for the roles listed above before issuing a full session; do not expose public operator bootstrap.

## 7. API design

- Prefix public endpoints `/api/v1`; use nouns/resources and appropriate verbs/statuses; define error structure consistently (RFC 9457 where chosen by ADR).
- Separate DTOs from storage models; enforce validation, allowed sort/filter fields, maximum page sizes, upload size/content restrictions and resource-level authorization.
- Document endpoints, examples, auth, school scope, success/error codes and idempotency behavior in OpenAPI. Generate client types from the same contract; prohibit undocumented endpoints.
- Use a version-safe deprecation policy before breaking consumers. Use request IDs and propagate context and deadlines.
- Scope all queries by authorized school; `x-school-id` (if selected as header) only selects context, never grants membership.

The [identity API and additive migration proposal](../docs/backend/TENANCY_IDENTITY.md)
is maintained in the existing specification. Those endpoints are proposals, not
implementations; keep staged auth routes unavailable until the complete
authorization policy, migrations, negative integration tests, OpenAPI and
generated clients are reviewed together. General public signup and public
operator bootstrap must not be used as shortcuts.

### Illustrative endpoints (proposals, not implemented)

```text
POST /api/v1/schools/{schoolId}/clock-events
GET  /api/v1/schools/{schoolId}/students/{studentId}/clock-events
POST /api/v1/schools/{schoolId}/exams
POST /api/v1/schools/{schoolId}/exams/{examId}/publish
POST /api/v1/schools/{schoolId}/exam-attempts/{attemptId}/answers
POST /api/v1/schools/{schoolId}/exam-attempts/{attemptId}/submit
GET  /api/v1/schools/{schoolId}/conversations
POST /api/v1/schools/{schoolId}/video-rooms/{roomId}/join-token
```

## 8. Security, privacy and safeguarding

- Default deny, least privilege, MFA for high-privilege roles, robust session expiry/revocation, CSRF mitigations if cookie-based, explicit CORS, TLS and secret rotation.
- Enforce teacher's assigned classes, guardian-child authorized links, student age controls, staff role and institution/campus access.
- Protect minors' personal records, gate movements, message histories and video recordings. Define lawful basis, retention, consent handling where applicable, child safeguarding review and incident escalation before launch.
- Audit privileged changes, result publication, grade revisions, card issuance/revocation, gate corrections, school access, finance adjustments and moderation actions. Restrict audit access.
- Threat-model unauthorized child access, spoofed card/reader, cross-school IDOR, message abuse, replayed payments, exam cheating, recording leakage and SSRF/file-upload risks.

## 9. Local development (after repository bootstrap)

Pin actual commands, environment variables and selected tooling in `README.md` when scaffolded. Never pretend the following is an existing working setup.

```bash
go mod download
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./...
```

Use `.env.example` with dummy values only; secrets from environment/manager. Suggested settings: `DATABASE_URL`, `APP_BIND_ADDRESS`, auth/session secrets, object storage, media provider and email provider, with test-specific variables. Prefer separate migration and runtime DB credentials.

## 10. Testing and quality gates

- Unit/domain: enrolment progression, grade arithmetic, fee allocation, permission rules, clocking state transitions, exam versioning and CBT grading.
- Integration: transaction isolation, RLS + connection reuse, outbox, payment webhook idempotency, card replay, failed email delivery, exam finalization races.
- API: auth/ownership negative cases, OpenAPI contract consistency, validation, filtering, pagination, expired session, revoked card and denied access.
- Identity: invitation expiry/revocation/replay/wrong-school/wrong-email/wrong-role; per-school multi-role grants; guardian pending/approval/revocation and cross-child denial; student/account separation and age-policy denial; role/permission escalation; school switching; global vs membership suspension; session revocation; MFA-required and recovery negative paths.
- End-to-end: admissions → enrolment; gate verified entry → guardian notification; CBT create → take → mark → publish; supervised chat; video room eligible join.
- Security/safeguarding: guardian tries another child; teacher tries unassigned class; student seeks another school's chat; disabled membership attempts file access.
- Run `go fmt`, `go vet`, `go test`, `go test -race` when appropriate, and `go build`; report which checks actually ran and blockers. Do not claim unexecuted tests passed.

## 11. Documentation and definition of done

Read `../docs/PRD.md`, maintain `api/openapi.yaml`, `README.md`, ADRs, data dictionary, migration notes, event contracts and deployment runbooks. Update docs on actual changes. Definition of done: PRD acceptance evidenced, authorization tested, schema reviewed, audit and errors covered, API contract correct, migration tested, accessible frontend integration possible, security reviewed, tests run, and outstanding risks declared.
