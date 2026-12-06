# SchoolOS backend foundation

Internal Go modular-monolith foundation for PRD M01/M02. Implemented routes:

- `GET /docs`: local Swagger UI for the OpenAPI contract. Swagger UI assets load
  from the pinned unpkg CDN; the API contract and requests remain on this origin.
- `GET /openapi.yaml`: the embedded OpenAPI contract.
- `GET /api/v1/me`: active identity and session-bound CSRF token.
- `GET /api/v1/me/schools`: active school memberships, keyset pagination.
- `GET /api/v1/schools/{schoolId}`: authorized basic profile only.
- `DELETE /api/v1/session`: same-origin, CSRF-protected, audited logout.
- `GET /health/live` and `GET /health/ready`.

**Identity API availability:**

Authentication routes are **closed by default**. An explicit
`APP_ENV=shared-development` plus `SCHOOL_OS_ENABLE_AUTH_TESTING=true` opts in
only the existing password/MFA login and required-MFA enrollment routes for
testing with test accounts. The opt-in is rejected in every other environment.
It does not enable public signup, invitation acceptance, recovery, self-service
MFA changes, or operator bootstrap; those routes continue to return 503. Keep
the shared environment on test-only data, an isolated database, and a
non-delivering email sink. This is not a production identity release. See
[ADR 0001](../docs/adr/0001-tenancy-identity-foundation.md) and
[tenancy/identity specification](../docs/backend/TENANCY_IDENTITY.md) for the
accepted policy and proposed target API, and the
[historical review findings](../docs/backend/proposals/IDENTITY_IMPLEMENTATION_REVIEW.md).
- `POST /api/v1/auth/login/challenge` — test-gated rate-limited login challenge
- `POST /api/v1/auth/login/verify` — test-gated password verification and session issuance (or restricted MFA challenge)
- `POST /api/v1/auth/mfa/verify` — test-gated TOTP verification and session issuance
- `POST /api/v1/auth/mfa/enrollment` and `/confirm` — test-gated required first-factor enrollment
- All other auth routes and `POST /api/v1/bootstrap/operator` — remain unavailable (503)

**Local SMTP test worker:**
- `go run ./cmd/email-worker` processes the encrypted identity-email outbox,
  but accepts only a numeric loopback SMTP address. It uses bounded leases and
  retries, secret-safe logs, and no production email provider. A separate
  `schoolos_worker` role must be provisioned before migration 00003 to enable
  least-privilege outbox access.

---

## Tooling and configuration

Use the Go version in go.mod, PostgreSQL 18, and Node 22+ for contract tooling.
Go dependencies and npm tooling are pinned in their manifests and lockfiles.
The application does not automatically load `.env`; supply environment variables
through your shell or secrets manager. `.env.example` documents names only.

`DATABASE_URL` uses a non-owner, non-superuser login that inherits the
`schoolos_runtime` NOLOGIN role. `EMAIL_WORKER_DATABASE_URL` uses a separate
non-owner login that inherits `schoolos_worker`; it must not inherit
`schoolos_runtime`. The API and worker both require the same
`IDENTITY_ENCRYPTION_KEY`, a base64-encoded random 32-byte key. Keep it in a
secrets manager and preserve it: losing it makes queued verification messages
and encrypted TOTP secrets unreadable.
`MIGRATION_DATABASE_URL` uses separate migration credentials. Provision these
roles before applying migrations; migrations do not create login roles or passwords.
The migrator owns application schemas/tables;
the API login must not be a member of the migrator role. Runtime startup rejects
table ownership, BYPASSRLS, superuser and role/database creation privileges.

For production provisioning, a database administrator creates
`schoolos_runtime` as
NOLOGIN/NOSUPERUSER/NOBYPASSRLS/NOCREATEDB/NOCREATEROLE, plus a restricted
API login inheriting that role, with independently managed credentials. Also
create `schoolos_worker` as NOLOGIN/NOSUPERUSER/NOBYPASSRLS/NOCREATEDB/NOCREATEROLE
and a separate restricted worker login inheriting only that role. The migration
role needs database CREATE and schema ownership. Do not use the test provisioning
SQL outside a disposable test cluster.

After provisioning and setting environment variables, from `backend/`:

```powershell
go mod download
go run ./cmd/migrate up
go run ./cmd/api
```

The local test worker uses `EMAIL_WORKER_DATABASE_URL`,
`IDENTITY_ENCRYPTION_KEY`, `APP_ORIGIN`, and `SMTP_ADDR=127.0.0.1:1025`. It
restricts SMTP destinations to IPv4/IPv6 loopback. Run it with
`go run ./cmd/email-worker` only after a local SMTP test sink is listening.
Delivery is at-least-once: a process crash after SMTP accepts a message but
before outbox acknowledgement can produce a duplicate. This is not a production
mail integration.

`APP_ORIGIN` is an exact HTTPS origin without a path, such as
`https://schoolos.example`. For local development only, HTTP origins are accepted
when the hostname is exactly `localhost` or a loopback IP (for example
`http://localhost:3000`). `APP_BIND_ADDRESS` defaults to `127.0.0.1:8080`.
For the isolated shared-development login test, explicitly set
`APP_ENV=shared-development` and `SCHOOL_OS_ENABLE_AUTH_TESTING=true`. The
server refuses to start with auth testing enabled under any other `APP_ENV`;
leave the variable unset or `false` in every other environment. Provision
test-only accounts through approved test setup because public account creation
and invitation acceptance remain closed.
Production traffic must use a trusted HTTPS reverse proxy on the same origin as
the browser application. Do not forward arbitrary public traffic to the cleartext
listener. Use verified TLS for remote PostgreSQL connections. There is no wildcard
CORS and no trust in forwarded identity headers.

The session cookie is `__Host-schoolos_session`: Secure, HttpOnly, SameSite=Lax,
Path=/, no Domain. Only a SHA-256 digest of a random 32-byte token is stored.
Sessions have at most eight hours of lifetime. `/me` returns a domain-separated
CSRF digest, never the session credential. Logout requires exact Origin and,
when a cookie is present, `X-CSRF-Token`. Responses are no-store.

## Database and authorization

Identity, tenancy and audit own their tables and expose Go application interfaces.
The application coordinates a single transaction. Transaction-local token/actor/
school settings support forced RLS. Every profile read also checks active school
and membership under row locks. A request authorized before revocation may finish;
requests starting after the revocation commits are denied. No cached role grants
or client-provided school ID can bypass these checks.

The runtime grants UPDATE only on false-only guard columns because PostgreSQL
row-locking SELECT requires UPDATE privileges and policies. Runtime credentials
cannot change user, school or membership business fields. Session revocation is the only implemented write;
its audit event commits in the same transaction. Audit reads/update/delete are not
granted. Separate operational tooling for user or membership changes is not yet
implemented; such operations must eventually use owning module interfaces with
atomic audit, not ad hoc production SQL.

School discovery is explicitly restricted to the actor's own memberships. Detail
reads additionally set school context. RLS does not protect against arbitrary SQL
execution using application credentials; all queries use parameters and modules
must retain application authorization.

## Email delivery boundary

There is no accepted worker command or delivery provider. The staged source is
preserved for review. Before enabling email, implement atomic enqueue, recoverable
encrypted payloads, lease ownership/fencing, bounded retries and failure handling.
A unique logical delivery key does not guarantee exactly-once external delivery:
the send/crash boundary requires provider idempotency or an explicit duplicate risk.

## Verification

Unit checks from `backend/`:

```powershell
go fmt ./...
gofmt -w tests/foundation_test.go
go vet ./...
go test ./...
go test -race ./...
go build ./...
```

The race detector requires a supported C compiler when running on Windows.
The CI job runs race checks on Linux with the PostgreSQL integration suite.

Integration tests are destructive and require a dedicated database ending in
`_test`. Create it on an isolated PostgreSQL cluster; provision the roles using
`tests/provision.sql` as that cluster's administrator. Set
`TEST_ADMIN_DATABASE_URL` and `TEST_DATABASE_URL` to that same database, then:

```powershell
go test -tags=integration ./... -count=1
go test -race -tags=integration ./... -count=1
```

The integration build tag fails when database configuration is missing; it does
not silently skip. It applies migrations, re-applies them, seeds fixtures, tests
real non-owner runtime access, then rolls down and reapplies. It tests cross-school
denial, revocation, connection reuse, cancellation, concurrency, audit rollback,
constraints and HTTP behavior. Never point it at a shared or valuable database.

Contract tooling from `backend/api/`:

```powershell
npm.cmd ci
npm.cmd run generate
npm.cmd run check
```

`generate` validates OpenAPI 3.1 and writes
`frontend/src/types/generated/api.d.ts`; `check` validates and fails on drift.
Use `npm` instead of `npm.cmd` on Linux/macOS. React/Next.js source is staged in
`frontend/`; it has not passed the frontend or visual acceptance gates.

## Migrations and operations

Goose uses a PostgreSQL session advisory lock to serialize migration runners.
The API never migrates on startup. `go run ./cmd/migrate down` is restricted to
databases ending in `_test`; production recovery requires forward migrations or a
rehearsed restore. Do not edit an applied migration.

Requests have five-second contexts; readiness uses one second. Database statement,
lock and idle-transaction timeouts bound work. HTTP header/read/write/idle timeouts
and graceful shutdown are configured. Logs contain generated request IDs, route
templates, status and duration; never credentials, bodies or database error strings.
Readiness checks runtime role safety and schema version as well as connectivity.

Migrations 00001–00012 are present in source. Schema v11 adds atomic invitation
acceptance policies and accepted-by audit linkage. Schema v12 records the
password and MFA verification times that established each session; existing
sessions are not backfilled and therefore do not satisfy recent-authentication
checks. MFA enrollment requires password authentication within five minutes;
disabling MFA or replacing recovery codes requires both password and MFA
authentication within five minutes. Users with an active role requiring MFA
cannot disable it. PostgreSQL integration tests cover these controls, including
stale or missing assurance, role policy, and rate limiting.
Schema v10 adds the identity/auth tables,
school-scoped role and permission catalog, role assignments, lifecycle states,
role-derived MFA challenge snapshots, RLS-protected custom-role management and
school-scoped invitation create/list/revoke operations.
Runtime readiness accepts schema versions 10 through 12. Migrations 00006–00008 remove recursive
row-security policy lookups from custom-role writes; v7/v8 carry the successful
application permission check into transaction-local RLS context. Migration
00009 keeps revoked roles visible only to existing school members at RLS level;
API list responses still filter them out, while enabling authorized revocation.
Migration 00010 stores invitation token digests, expires them after 72 hours,
and queues encrypted invitation email atomically with creation and audit.
Invitation acceptance is implemented but remains staged; this does not enable auth or
operator-bootstrap routes. The migration
grants `schoolos_runtime` enqueue-only access to the email outbox. If an
independently provisioned restricted `schoolos_worker` role exists before
applying v3, the migration grants its limited queue/lease permissions and schema
access; it does not create that role and rejects an unsafe or owner-inheriting
worker role.
Login challenges snapshot whether MFA is required by the user's active roles or
permissions, as well as whether MFA is enrolled; challenge consumption still
requires the applicable password and TOTP verification timestamps. The
school-scoped custom-role API permits only active permission-catalog entries
explicitly marked delegable and audits mutations transactionally. Invitation
management and transactional invite acceptance, restricted MFA enrollment, and
session-assurance checks are implemented and covered by the disposable
PostgreSQL integration suite. Authentication handlers remain globally disabled
until the remaining security, privacy, provider, and release gates are reviewed.
Outbox attempts are capped at ten. The
local SMTP worker is implemented, but database-backed lease/retry behavior has
not yet been integration-tested.

Release gates remain: reviewed MFA enrollment/recovery and operator provisioning,
frontend integration/visual QA, explicit retention policy, ingress rate limits,
dependency/security review, load tests, backup/restore rehearsal and operational
monitoring. Legal/privacy review required for email processing lawful basis and DPIA.
The implementation does not claim to satisfy those gates.
