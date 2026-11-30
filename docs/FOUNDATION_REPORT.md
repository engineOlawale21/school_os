# Foundation engineering report — 2026-10-26

## Outcome and boundaries

The Go/PostgreSQL foundation passes its real-database unit/integration suite,
including migrations and tenant isolation. This is infrastructure progress, not
a completed full-stack identity feature or a production-readiness declaration.

Active behavior: authenticated identity lookup, own-school pagination, authorized
school profile, CSRF-protected audited logout, liveness and readiness. Staged
authentication/bootstrap paths return 503 before calling application logic. The
staged React source does not pass TypeScript checks. No visual acceptance occurred.

## Architecture, database and API

- Go modular monolith; identity, tenancy and audit application interfaces;
  short PostgreSQL transactions and no direct cross-module table mutation.
- Non-owner runtime role, forced RLS, transaction-local token/actor/school context,
  application membership checks and row locks protecting revocation boundaries.
- Migration 00001 creates users, digest-only sessions, schools, memberships,
  restricted logout audit and schema marker. Migration 00002 adds false-only
  guard columns/UPDATE policies needed by PostgreSQL row-locking SELECT while
  denying business-field changes. Startup supports schema version 2.
- The original, unreleased migration's Down section was corrected during local
  verification to remove policy dependencies before referenced tables. Its Up
  section was not rewritten. No deployed migration history was changed.
- Session expiry uses the database clock after lock acquisition. Cookie transport
  is Secure/HttpOnly/SameSite=Lax; logout requires Origin and session-bound CSRF.
- Parameterized queries, bounded database/HTTP deadlines, safe problem responses,
  generated request IDs, no-store responses and safe structured request logs.
- OpenAPI is authoritative at `backend/api/openapi.yaml`; generated TypeScript
  contracts reflect unavailable staged identity routes as 503.

## Authentication review and preservation

User-authorized review incorporated the useful database-clock and authorization-
lock improvements. Incomplete identity migrations and worker code are preserved
under `docs/backend/proposals/`. Later authentication routes were explicitly
disabled after review found token exposure, incomplete MFA challenge state,
inconsistent token hashing, unrecoverable email payloads, ineffective TOTP replay
handling, incomplete throttling, unsafe public operator bootstrap and mismatched
schema/grants. A regression test confirms those routes cannot set cookies or
reach application mutations. There is no production-enable configuration switch.

See [the initial SQL review](backend/proposals/IDENTITY_AUTH_REVIEW.md) and
[the later implementation review](backend/proposals/IDENTITY_IMPLEMENTATION_REVIEW.md).
Staged source remains available for deliberate repair, not deployment.

## Privacy and child protection

The processing inventory documents minimal foundation data, access and unresolved
retention/controller/lawful-basis decisions. It does not invent a lawful basis,
universal retention duration or legal compliance approval. Tests use synthetic
identifiers only. No learner, guardian relationship, message, recording, payment
or gate-location record is processed by active foundation endpoints.

Nursery/primary private messaging remains prohibited. Future guardian verification,
custody handling, DPIA assessment, provider/transfer review, data-rights and incident
procedures are explicit release gates. See `security/PRIVACY_COMPLIANCE.md` and
`security/SECURITY_STANDARDS.md`.

## Executed verification

Final Go commands used the complete Go 1.26.10 toolchain extracted under the
ignored `.local/go-toolchain/` directory, with workspace-local GOMODCACHE/GOCACHE.
The earlier module-cache toolchain extraction was incomplete and could not compile;
those failures are superseded by the complete-toolchain results below.

| Command/check | Result |
| --- | --- |
| `gofmt -l` over repository Go source | Passed; no unformatted source |
| `go vet ./...` | Passed |
| `go build ./...` | Passed |
| `go test -tags=integration ./... -count=1 -timeout=90s` | Passed; unit packages and real PostgreSQL foundation suite |
| Migration apply, repeat apply, two Down steps, reapply | Passed inside integration suite |
| Cross-school denial, disabled user, revoked session/membership, suspended school | Passed |
| Expiry after row-lock wait, authorization/revocation race, parallel logout | Passed |
| Missing RLS context, runtime grants, privileged-role rejection, pool reuse/cancellation | Passed |
| Constraint negatives, atomic audit failure rollback, HTTP errors and CSRF | Passed |
| Staged auth/bootstrap route guard regression | Passed |
| `go test -race ./...` | Blocked initially by disabled cgo; compiler-enabled attempt recorded separately below |
| `npm.cmd ci` in backend/api | Passed; locked tooling restored, npm reported no known vulnerabilities in this tooling tree |
| `npm.cmd run generate` and `npm.cmd run check` in backend/api | Passed; OpenAPI validation and generated-contract synchronization |
| `npm.cmd run typecheck` in frontend | Failed: missing imports/props, incorrect query signatures, type-only value import and other staged-code errors |
| Frontend E2E, accessibility and mobile/desktop screenshot review | Not run; frontend acceptance remains open |
| GitHub Actions | Workflow added, not executed remotely |
| `git status --short` | Failed: workspace is not a Git repository |

The isolated database was PostgreSQL 18.6 on localhost port 55432, using the
disposable `schoolos_foundation_test` database and distinct admin/runtime roles.
No production database was used. Earlier failed migrations/tests led to the fixes
above; they were not represented as passing runs.

## Files and artifacts

Foundation source and tests:

- `backend/cmd/api/main.go`, `backend/cmd/migrate/main.go`
- `backend/internal/app/{http.go,http_test.go,service.go}`
- `backend/internal/modules/identity/{service.go,service_test.go}`
- `backend/internal/modules/tenancy/{service.go,service_test.go}`
- `backend/internal/modules/audit/service.go`
- `backend/internal/platform/db/db.go`, `identifier/uuid.go`, `migrate/migrate.go`
- `backend/migrations/{embed.go,00001_foundation.sql,00002_authorization_locks.sql}`
- `backend/tests/{foundation_test.go,provision.sql}`
- `backend/go.mod`, `backend/go.sum`, `backend/.env.example`

Contracts and tooling:

- `backend/api/{openapi.yaml,generate.mjs,package.json,package-lock.json}`
- `frontend/src/types/generated/api.d.ts`
- `.github/workflows/backend.yml`, `.gitignore`

Documentation/preserved drafts:

- `README.md`, `backend/README.md`, `frontend/README.md`
- `docs/adr/{0001-tenancy-identity-foundation.md,0002-frontend-architecture.md}`
- `docs/backend/TENANCY_IDENTITY.md`, `docs/DELIVERY_PLAN.md`, this report
- `docs/security/{PRIVACY_COMPLIANCE.md,SECURITY_STANDARDS.md}`
- `docs/backend/proposals/{IDENTITY_AUTH_REVIEW.md,IDENTITY_IMPLEMENTATION_REVIEW.md,identity-auth.sql.draft,identity-auth-v3.sql.draft,worker.go.draft}`

Additional React/auth source already present on resume was inspected and preserved;
it is not counted as a verified feature delivered by this foundation work.

## Five-gate status and next milestone

| Gate | Status |
| --- | --- |
| Backend | Foundation checks pass; identity issuance/worker are staged and disabled |
| Security | Foundation negative tests pass; full identity and operational review remain open |
| Frontend | Failed typecheck; no accepted integration slice |
| UI/UX | Pending real browser, responsive, keyboard and accessibility evidence |
| Privacy/child protection | Engineering inventory/boundaries documented; governance approvals and production controls pending |

These are separate evidence assessments, not claims of five independent human
reviewers. Remaining risks include race-detector execution, staged identity defects,
frontend defects, ingress rate limits, dependency/image security review, load tests,
retention decisions, legal review, and backup/restore/incident rehearsals.

Next bounded milestone: design and implement a correct login/MFA/recovery and
trusted bootstrap state machine with encrypted outbox payloads, reliable delivery,
abuse/replay/concurrency tests and accurate OpenAPI; only then enable those routes
and complete the React login -> school selection -> profile -> logout slice.
