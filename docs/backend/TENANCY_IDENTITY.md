# Tenancy and identity: foundation implementation proposal

Status: The initial school-read foundation, additive role/lifecycle schema and
school invitation-management slice are implemented. Migrations 00001–00010 are
executable; schema v10 includes RLS-protected, audited invitation
create/list/revoke operations and encrypted outbox delivery. The authenticated
API lists delegable catalog permissions and school roles, creates/updates
custom roles using only explicitly delegable permissions, and revokes roles
without deleting history. Invitation acceptance remains unavailable. Password/MFA login, restricted MFA
enrollment, and session issuance are enabled only by the explicit
shared-development test mode; authentication is closed by default.
Production identity release gates remain open.

This document records the foundation and the accepted target identity design in
one place, summarized in [ADR 0001](../adr/0001-tenancy-identity-foundation.md).
The legacy single-role membership column is retained for compatibility; the
normalized role-assignment table is the target policy. The proposed identity and authentication flows below remain gated by default;
the narrowly scoped shared-development login test mode is documented in the
backend README. Only the separately described school-scoped custom-role API is
generally available.

Sources: PRD M01/M02/M15, AGENTS.md, backend/DEVELOPMENT.md and
[ADR 0001](../adr/0001-tenancy-identity-foundation.md).

## Original foundation scope and delivery order

The first increment establishes a testable authorization boundary: an authenticated
user can list their active schools and read one school's basic profile. A revoked
user cannot access that school, even with an existing session. No learner data,
public school directory or public registration is included in that foundation.
The later custom-role API is documented separately below.

1. Review schema, module boundaries and proposed ADR.
2. Bootstrap Go API, migrations, PostgreSQL integration fixtures and CI; implement
   session validation and read-only school endpoints against seeded test sessions.
   Test session creation is restricted to test code, never a production route.
3. Define and implement the production login, privileged MFA, recovery and initial
   administrator provisioning journey as a complete identity increment. Step 2
   alone is an internal foundation, not a deployable authentication product.

## Ownership and invariants

| Owner | Responsibilities and public application interfaces |
| --- | --- |
| identity | Global users and sessions; authenticate a session, revoke sessions, lock/check active principal inside a transaction |
| tenancy | Schools and memberships; list own active schools, authorize school access, read authorized school profile, revoke membership internally |
| audit | Append restricted security/business events through an application interface using the caller's transaction |
| platform | Pool, transaction lifecycle, request IDs, configuration, logging and HTTP problem rendering; no role/business rules |

Global user IDs do not grant school access. Each request checks active user,
unexpired/unrevoked session, active school and active membership. School paths only
select context. Never infer teacher assignment, guardian relations or student
ownership from membership; these require future module-specific authorization.
No global user listing is exposed. School reads disclose only ID, display name and
timezone. Roles are deny-by-default; this increment grants active members only
basic school-profile read access. No role implicitly grants future operations.

## Proposed schema and constraints

Use UUID identifiers, timestamptz timestamps and database-generated timestamps
where appropriate. UUIDs are identifiers, not access controls. No monetary data
is introduced. No cascading deletion of identity, memberships or audit history.

| Table | Keys, constraints and indexes |
| --- | --- |
| identity.users | UUID PK; status constrained to active/disabled; created_at; no password/email fields until the login contract is designed |
| identity.sessions | UUID PK; user_id FK; unique token_hash bytea with 32-byte check; created_at, expires_at, revoked_at; expires_at > created_at; index user_id and expiry for revocation/cleanup |
| tenancy.schools | UUID PK; nonempty bounded display_name; timezone validated against supported IANA names by application; status active/suspended; created_at |
| tenancy.memberships | Composite PK (school_id, user_id); restrictive FKs to schools/users; status active/revoked; role constrained to school_admin, academic_officer, teacher, finance_officer, gate_officer, student, guardian, safeguarding_moderator; created_at, revoked_at; check revoked status matches revoked_at presence; index (user_id, school_id) for own-school discovery |
| audit.events | UUID PK; school_id nullable only for global identity events; actor_user_id nullable for system actions; event_type, subject_id, request_id, occurred_at and bounded structured metadata; school/time index; append-only runtime grants |

One role per membership was the deliberately limited foundation schema, not the
target policy. Replace it additively with normalized school-role assignments;
do not implement a comma-list workaround. All future tenant-owned child FKs
must include school_id with a corresponding parent unique key. Membership
revocation preserves its row and history.

## RLS and transaction boundary

For tenant operations, begin a transaction, authenticate/lock the session and user,
then set actor and requested school using parameterized `set_config(..., true)`.
Validate membership and school state before accessing the profile. Commit or roll
back on every path; never use session-level SET on pooled connections.

Enable and FORCE RLS. Missing context must produce no rows, not a default tenant.
Membership read policy allows only the current actor's memberships; it enables
school discovery without an unscoped membership directory. School read policy
requires an active membership for the current actor and active school status;
school-detail queries also explicitly filter the requested school ID. Discovery
returns only the caller's active schools. RLS policies must avoid recursive policy
lookups and SECURITY DEFINER helpers. Integration tests must execute policies as
the real non-owner runtime role.

Use separate restricted credentials for session lookup if necessary to avoid
granting tenant query code unrestricted identity-table access; decide exact grants
in executable migrations and verify them. No unrestricted migration credential in
the API. Audit writes use the module interface and tenant context; API credentials
cannot update/delete events or freely read audit records.

## Revocation and concurrency

For authorized operations, hold shared row locks on user, session, school and
membership through transaction completion. Revocation updates acquire conflicting
locks. Lock in that order everywhere; sort identifiers for bulk operations. This
establishes a boundary: work authorized before revocation may finish before its
commit; operations starting after revocation commits must fail. Do not claim
already transmitted responses can be recalled.

Revoke membership and append audit atomically. Repeated revocation is a no-op
without duplicate transition events. Session revocation is likewise idempotent.
Keep transactions short and never perform network calls inside them. Do not
automatically retry arbitrary writes; bounded retries may wrap a fully rollback-safe
transaction on serialization/deadlock errors only. Context cancellation rolls back.

## Proposed HTTP contracts

All application routes use /api/v1. No public login endpoint is implied by this
table; these routes require a valid server session provisioned by test fixtures
until the complete login increment exists.

| Method and path | Success | Authorization and failures |
| --- | --- | --- |
| GET /api/v1/me | 200: user id and session-bound csrfToken for logout | 401 for missing, malformed, expired, revoked session or disabled user |
| GET /api/v1/me/schools | 200: items [{id, displayName, timezone}], nextCursor | Active memberships only; limit default 20/max 100, bounded opaque cursor ordered by school UUID; invalid cursor/limit 422; 401 |
| GET /api/v1/schools/{schoolId} | 200: {id, displayName, timezone} | Authenticate first; malformed UUID 422; missing, suspended or unauthorized school uniformly 404 |
| DELETE /api/v1/session | 204; expire cookie | Same-origin/CSRF checks; valid, absent or already expired session produces idempotent 204 after checks; audit only an actual revocation |

Use application/problem+json with type, title, status, safe detail, instance and
requestId; validation errors use stable field codes. Do not expose SQL, tokens or
membership existence in errors. Unexpected failures return 500; transient database
unavailability returns 503. Rate limiting returns 429 and Retry-After. Authenticated
responses use Cache-Control: no-store. OpenAPI must enumerate these responses,
cookie authentication, CSRF header and pagination before route implementation.

Session lifetime proposal: fixed 8-hour maximum without sliding renewal in the
foundation. Mutations require an exact configured Origin and a session-bound CSRF
token; no wildcard credentialed CORS. The complete login design must define CSRF
token issuance, session rotation, rate limits, MFA, password hashing and recovery.
Privileged production access stays blocked until that design is implemented.

## Observability and reliable jobs

Use slog with request ID, route template, status, duration and safe error category.
Never log cookies, authorization headers, request bodies or child data. Bound request
size, header/read/write/idle timeouts and database deadlines. Readiness checks the
database with a short deadline; liveness reports process health without DB dependence.
Metrics avoid user/school identifiers as labels. Audit failures roll back sensitive
mutations; do not silently drop them. Audit retention and access policy remain a
production release gate.

This read-focused increment requires no worker or outbox. When onboarding introduces
email, commit invitation and outbox atomically. Use unique logical delivery keys,
leased claims, bounded exponential backoff with jitter, exhausted-attempt status and
audited requeue. A send/crash boundary may duplicate external delivery unless the
provider supports idempotency; never promise exactly-once external delivery.

## Migration and rollback strategy

Create schemas, tables, constraints, indexes, grants and RLS through versioned
migrations. Provision non-superuser runtime and migrator roles separately; do not
embed credentials or require API startup to migrate. Goose migration locking must
serialize concurrent runners. Fail readiness on incompatible schema versions.

On a disposable database ending in _test, apply from empty, reapply without changes,
verify constraints and runtime grants, roll back and reapply. Destructive rollback
is test-only. Production recovery uses forward corrective migrations or rehearsed
backup restore; never delete identity/audit rows to undo deployment. Future changes
use expand/backfill/validate/contract with compatibility across deploy versions.

## Remaining target identity work

The following extends the existing foundation. Migrations 00001–00003 remain
immutable; current `/me`, school-read and logout behavior stays compatible.
Authentication remains gated until replacement flows pass security review.
The v4-v10 role schema, custom-role API and invitation administration are
implemented; invitation acceptance, safe MFA enrollment and other target
identity flows below remain pending unless stated.

### Coverage, gaps and conflicts

- **Covered:** global user IDs; opaque revocable sessions; active school
  memberships; school-scoped RLS; deny-by-default school reads; session expiry
  and logout; a permission catalog, school-scoped roles and normalized role
  assignments; distinct account/membership suspension states; role-derived MFA
  challenge snapshots; custom-role list/create/update/revoke APIs enforced
  by effective school permissions and the delegable permission catalog; and
  school-admin invitation create/list/revoke with 72-hour, single-use token
  digests and transactional audit/outbox enqueue.
  Migration 00005 narrows `school.roles.read` from the broad v4 built-in role
  seed to `school_admin`, matching the documented profile-only baseline for
  other roles; custom delegation of that permission remains explicit. v3
  credential, email verification, login-challenge, MFA, recovery, rate-limit
  and outbox tables remain staged.
- **Not covered:** invitation acceptance and account/membership provisioning;
  membership and role assignment management APIs; restricted MFA enrollment;
  guardian-specific self-service
  and approval; student records/login links; resource-level authorization;
  end-to-end account lifecycle and operator provisioning acceptance.
- **Conflicts:** staged generic signup and HTTP operator-bootstrap routes
  conflict with the accepted onboarding policy and remain unavailable. The
  legacy `memberships.role` column is retained during cutover; application code
  has not yet migrated to the normalized assignments. Role-derived MFA is
  captured at login-challenge creation, but no safe enrollment flow yet allows
  a user without an enrolled factor to complete the required MFA step. Auth
  routes return 503 and must stay gated.

### Proposed database changes

Keep global `identity.users` and opaque sessions. Keep memberships as the
school/user relationship, but move grants to a many-to-many
`tenancy.membership_role_assignments` table. Add school-scoped roles and
role-permission mappings to the centrally defined permission catalog. Backfill
each existing `memberships.role` into one equivalent role assignment; retain
the legacy column during cutover and remove it only after all application code
uses the normalized relation.

`identity.invitations` now stores the school, normalized intended email, role,
single-use token digest, inviter, expiry, revocation/acceptance timestamps and
delivery key under forced RLS. Admin create/list/revoke operations require the
nondelegable `school.membership.invite` permission. Creation, audit and
encrypted outbox enqueue share a transaction; listing never exposes token
material. Acceptance is not implemented and the `/accept-invitation` email
destination must not be treated as operational until the restricted MFA
enrollment and session flow is complete. Future acceptance must require the
verified matching email and atomically consume the invitation while
activating/linking the account and membership.

Add school-owned student records separately from login identities; explicit
revocable student-account links; pending guardian relationship requests; and
approved, revocable many-to-many guardian/student relationships. Child-resource
authorization requires the specific active relationship or student-account
link, not just a role. Preserve transfer and lifecycle history with restrictive
foreign keys and audit records. Add distinct global-account and school-
membership suspension states; never hard-delete to revoke access.

Proposed transaction behavior: approving the first guardian relationship in a
school also ensures an active guardian membership and guardian role; the
relationship remains mandatory for child-level access. Linking an eligible
student login similarly requires the school-scoped student role, while the
account link and policy check remain mandatory. These are implementation
proposals, not existing behavior.

### Proposed API changes

Retain the existing authenticated `GET /api/v1/me`,
`GET /api/v1/me/schools`, `GET /api/v1/schools/{schoolId}` and
`DELETE /api/v1/session` contracts. Replace staged generic signup with
guardian-specific registration, and do not enable public operator bootstrap.

Proposed additions not yet implemented:

- `POST /api/v1/auth/invitations/accept`: accept a single-use invitation for
  the verified invited email, school and role.
- `POST /api/v1/auth/guardians/register`: create/verify a guardian identity;
  registration alone creates no student access.
- `POST /api/v1/guardian-relationship-requests`: submit a relationship request
  without disclosing whether an unrelated student exists.
- `GET /api/v1/schools/{schoolId}/guardian-relationship-requests` and
  `PATCH /api/v1/schools/{schoolId}/guardian-relationship-requests/{requestId}`:
  authorized, audited school review and approval/rejection.
- `GET /api/v1/schools/{schoolId}/role-permissions`,
  `GET|POST /api/v1/schools/{schoolId}/roles`,
  `PUT|DELETE /api/v1/schools/{schoolId}/roles/{roleId}` are implemented.
  Custom roles accept active catalog permissions only when `delegable=true`;
  system roles cannot be edited or revoked; changes and audit append are atomic.
- `GET|POST /api/v1/schools/{schoolId}/invitations` and
  `DELETE /api/v1/schools/{schoolId}/invitations/{invitationId}` are implemented.
  Creation queues encrypted email and records its audit event atomically.
  Acceptance and account/membership provisioning remain unavailable.
- School-scoped invitation and membership/role-assignment resources for
  authorized administrators remain unimplemented; student record, account-link
  and transfer paths belong to the owning admissions/students contract.
- Authentication, restricted MFA enrollment, recovery and session-revocation
  paths must be specified in OpenAPI before any auth route is enabled.

Every school-scoped request revalidates global account state, session, school
state, membership, effective role permissions and resource ownership. School
selection is context only. A pending guardian request grants nothing.

### Proposed additive migration order

1. **00004, roles and lifecycle (implemented):** create the permission catalog,
   school-scoped roles and role assignments; add global-account and membership
   suspension states with audit coverage; backfill current role values while
   retaining the legacy column. Do not infer local development database state
   from the migration files; readiness requires schema v10.
2. **00005, custom-role API access (implemented):** grant narrowly scoped
   school-role mutations, enforce RLS requiring `school.roles.manage`, restrict
   role-permission writes to active delegable catalog entries and permit only
   role-management audit events.
3. **00006–00009, custom-role RLS fixes (implemented):** remove policy
   self-reference, use transaction-local authorization context set only
   after application checks the normalized active role assignment and
   `school.roles.manage` permission, and allow a school member's API-authorized
   revocation to update the role's RLS-visible lifecycle state. API listings
   continue to filter revoked roles.
4. **00010, invitation administration (implemented):** add invitation storage,
   72-hour constraints, RLS/grants, token digest, email outbox enqueue and
   transactional audit; expose administrator create/list/revoke operations.
   Invitation acceptance remains gated; no public registration or HTTP
   bootstrap path is enabled.
5. **00011, student and guardian relationships:** add student records,
   student-account links, relationship requests/approvals and transfer history
   with school-scoped composite keys/FKs and restrictive deletes.
6. **Application cutover:** update Go owning modules, authorization and OpenAPI
   together; add negative PostgreSQL tests for wrong email/school/role,
   expiry/replay/revocation, multi-school isolation, role escalation, pending
   and revoked guardian links, student-link eligibility, suspension and MFA.
   Test with the real non-owner runtime role and disposable `_test` databases.
6. **Contract later:** remove `memberships.role` only after deployed code no
   longer reads it and backfill/reconciliation evidence is verified. Recovery
   in shared environments is forward-fix or rehearsed restore, not destructive
   rollback.

Confirm unresolved product-policy items below before creating migrations. Do
not lift the auth 503 gate until migration, implementation, OpenAPI/client
generation, negative authorization tests and security review all pass.

## Required evidence before acceptance

- Unit: malformed tokens and role
  defaults, cursor validation, safe error mapping and duplicate revocation.
- PostgreSQL integration: constraints reject invalid rows; RLS with missing/wrong
  context; school A cannot read B; unrelated membership invisible; disabled user,
  revoked session/membership, suspended school; session expiry compared against
  the database clock after acquiring the session lock; pooled connection reuse
  after commit, rollback and cancellation; audit failure rolls back revocation.
- Concurrency: synchronized competing authorization/revocation transactions prove
  the documented lock boundary; lock ordering and cancellation release connections.
- HTTP/contract: 401/404 non-disclosure, pagination isolation, logout CSRF/origin,
  cookie flags, no-store, response schemas and no secret-bearing error/log output.
- Run `gofmt -l` on project sources, `go vet ./...`, `go test ./...`,
  `go test -race ./...` and `go build ./...`. Run database tests against real
  PostgreSQL with separate runtime credentials;
  CI must fail rather than skip missing DB setup.
- Generate TypeScript contracts from OpenAPI and verify regeneration is clean;
  record exact commands, versions and results in the implementation report.

## Unresolved release decisions

Campus model validation; the non-public first-platform-operator provisioning
channel; guardian verification evidence, custody exceptions and appeals; student
login age/consent policy; gate-officer MFA or step-up/supervision; and school-admin
delegation limits for catalogued permissions. The accepted invitation, guardian,
student-link, multi-school, MFA-role and lifecycle policies do not by themselves
resolve these implementation/release gates. Also resolve audit retention/access,
email-provider review and production backup recovery objectives before pilot.
The existing PRD live-video release-label inconsistency does not affect this
identity increment and remains open.
