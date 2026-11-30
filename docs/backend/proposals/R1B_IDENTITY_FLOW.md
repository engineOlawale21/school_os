# R1b identity flow and implementation proposal

**Status:** Proposed; not approved and not implemented  
**Scope:** Invitation acceptance, sign-in, first-login MFA, recovery, and session
security for R1b  
**Release rule:** Existing authentication and operator-bootstrap routes continue
to return 503 until the implementation and every applicable release gate pass.

This proposal uses the accepted rules in PRD M02, ADR 0001, the tenancy/identity
specification, and the security baseline. It does not resolve organization-level
privacy, provider, or operator-provisioning decisions by assumption.

## Current implementation boundary

- Schema v10 supports school-admin invitation create/list/revoke with a 72-hour
  expiry, token digest, RLS, audit, and encrypted outbox enqueue.
- Login challenge, password credential, email verification, TOTP enrollment,
  recovery-code, and rate-limit tables exist. Go service code for these flows is
  staged; the HTTP middleware deliberately disables auth and bootstrap routes.
- Role assignment already determines whether a login challenge requires MFA.
- A password-verified challenge for an MFA-required user without a TOTP secret
  cannot currently complete enrollment: TOTP verification reports that no factor
  is enrolled, while staged enrollment requires a full session.
- The local SMTP worker is loopback-only. There is no accepted production email
  provider or delivery/recovery policy.

These facts describe code/schema; they are not an R1b completion claim.

### Current-source verification (2026-11-30)

- The router returns 503 for every `/api/v1/auth/*` request and operator
  bootstrap before handlers execute. This is a hard-coded safety gate, not a
  feature flag. The route descriptions below are proposed contracts, not
  callable endpoints.
- No invitation-acceptance handler or service method exists. Migration v10
  supports invitation administration and delivery only.
- `EnrollMFA` and `ConfirmMFA` both require a full authenticated session. They
  cannot serve a user whose required MFA factor has not yet been enrolled.
  `VerifyTOTP` requires a password-verified challenge and creates a session only
  after a valid code, but returns `ErrMFANotEnrolled` when no secret exists.
- `VerifyPassword` requires MFA if either the role snapshot requires it or the
  user already has TOTP. The frontend should represent both cases as
  `mfaRequired`.
- Staged MFA settings endpoints check session cookie and Origin/CSRF, but do not
  enforce the proposed recent reauthentication. That remains a requirement, not
  existing behavior.
- The current schema already has the required challenge fields, enrollment
  storage, audit policy, and session-creation policy for a restricted
  first-factor path. A code increment now stages challenge-bound enrollment at
  `/api/v1/auth/mfa/enrollment` and confirmation at
  `/api/v1/auth/mfa/enrollment/confirm`; both remain behind the global 503 gate
  and have not been integration-verified. The regular session-based MFA
  settings routes remain separate.
- The staged password-verification response includes a server-derived
  `mfaEnrollmentRequired` flag. The React login flow keeps the restricted
  challenge and one-time setup key in component memory and displays manual
  authenticator setup. It has not been exercised in a browser against a live
  API.
- The frontend no longer offers public account creation. `/signup` displays an
  invitation-only notice and explicitly says invitation acceptance is not yet
  available, matching the PRD and the backend release gate.

The first-login enrollment gap is an application and authorization state
machine gap. Reusing an ordinary session as the enrollment credential would
bypass the required-MFA boundary. The staged code uses the existing
password-verified `mfa_required` challenge and consumes it only after TOTP
confirmation; verify its transaction behavior, RLS contexts, persisted failure
counts and replay protection with PostgreSQL integration coverage before
exposing enrollment. This narrow increment does not add invitation acceptance
or resolve the other R1b release decisions.

## Recommended user journeys

### School-managed user invitation

1. An authorized school administrator selects an email and a delegable school
   role. Existing create/list/revoke behavior remains the entry point.
2. The invitee opens the single-use link delivered to that email. The opaque
   invitation token is sent in the request body, never retained in a URL after
   initial link handling, browser storage, logs, or analytics.
3. If the email has no account, the invitee sets a password. The acceptance
   transaction creates the verified global identity, credential, school
   membership, exact invited role assignment, invitation acceptance record, and
   audit event. If an account already exists, acceptance adds only the invited
   membership/role; it must not reset the existing password or reveal other
   account details. The invitee signs in separately.
4. If the assigned role requires MFA and the account has no enrolled factor, the
   server returns a short-lived, single-use **restricted enrollment challenge**.
   It is a bearer challenge in the response body, not a session cookie. It can
   call only enrollment/confirmation operations and cannot access `/me`, school
   data, invitations, or any other authenticated resource.
5. The user scans the QR code or enters the secret in an authenticator app, then
   submits a current code. Only after successful confirmation does the server
   consume the challenge and issue a new full session cookie. The server never
   sends the authenticator secret to the administrator or stores it in plaintext.
6. If the role does not require MFA, a full session can be issued after the
   accepted credential flow. It remains subject to normal session validation.

**Policy interpretation to confirm:** role assignment by the authorized
administrator is the enrollment authorization. The challenge snapshots the
role-derived MFA requirement at password verification; later role changes do
not silently upgrade an already-issued challenge. If product/security intends
an additional approval action, that must be recorded and checked explicitly.

### Returning user sign-in

1. The browser posts an email to create a rate-limited challenge. Known and
   unknown addresses receive the same response shape and no account-existence
   detail.
2. Password verification consumes a valid challenge once. No full session is
   issued when the challenge requires MFA.
3. An enrolled user submits a TOTP code against the password-verified challenge.
   A valid, non-replayed code atomically consumes the challenge and creates a
   full session. An unenrolled MFA-required user follows the restricted
   enrollment path above.
4. Session expiry, revocation, account suspension, and membership revocation
   remain server-authoritative on every protected request.

### Recovery and MFA settings

- Recovery uses a single-use recovery code, rate limits, password update, code
  consumption, session revocation, and audit in one transaction. Responses do
  not disclose whether an email or account exists.
- Enroll/confirm/disable/regenerate operations require exact Origin and
  session-bound CSRF when they use a full session. Sensitive settings changes
  also require recent reauthentication; recommended default is current password
  plus current TOTP for disabling MFA or replacing recovery codes.
- A recovery code may replace the current TOTP only in the recovery flow. It
  cannot be replayed or used to skip invitation, membership, or account checks.

## Route and response shape proposal

These are target contracts, not currently usable auth endpoints while the
global 503 gate remains enabled. Invitation acceptance is implemented but not
yet PostgreSQL-integration-verified. Use the existing `/api/v1` namespace and
RFC 9457 problem response conventions.

| Route | Purpose | Success | Key security behavior |
| --- | --- | --- | --- |
| `POST /api/v1/auth/invitations/accept` | Consume invite; create new account or add invited membership to an existing account | `200 { accepted: true }`; user signs in separately | Token digest, verified email match, active role, expiry/revocation/replay checks, one DB transaction; endpoint currently returns 503 under the auth gate |
| `POST /api/v1/auth/login/challenge` | Begin sign-in | `200` generic challenge response | Uniform response, abuse controls, no identity enumeration |
| `POST /api/v1/auth/login/verify` | Verify password | `200` with `mfaRequired`; HttpOnly cookie only if no factor is required | Challenge single-use/expiry, persisted failure state, role MFA snapshot |
| `POST /api/v1/auth/mfa/enrollment` | Begin restricted enrollment | `200` secret and `otpauth` URI for one-time display | Requires password-verified MFA-required challenge; creates no session |
| `POST /api/v1/auth/mfa/enrollment/confirm` | Confirm first TOTP factor | `200`; sets full HttpOnly session cookie only after success | Challenge locked and consumed atomically; TOTP time-step replay protection; audit |
| `POST /api/v1/auth/mfa/verify` | Verify an existing TOTP factor | `200` with full HttpOnly session cookie | Requires password-verified challenge; factor-counter and challenge replay protection |
| `POST /api/v1/auth/mfa/enroll` and `/confirm` | Manage MFA for an existing session | `200` / `204` | Session-bound Origin and CSRF checks; step-up reauthentication remains required before release |
| `POST /api/v1/auth/mfa/verify` | Complete MFA for enrolled user | `200` with full session cookie | Same one-time challenge and counter rules |
| `POST /api/v1/auth/recover` | Recover account | Generic `204` or documented generic success | Rate limited; consumes one code; changes password and revokes sessions atomically |
| `POST /api/v1/auth/mfa/disable` | Disable MFA after step-up | `204` | Exact Origin/CSRF, fresh password/TOTP, role policy rechecked, audit |
| `POST /api/v1/auth/recovery-codes` | Replace recovery codes | `200` once with codes | Exact Origin/CSRF and fresh step-up; old codes invalidated atomically |

Public generic signup and HTTP operator bootstrap are excluded. The operator
provisioning route remains unavailable until a private operational channel,
credential ownership, one-time behavior, recovery, and audit review are
approved. The existing optional `schoolos_operator_provisioner` database role
is not itself proof that a safe operator workflow exists.

## Migration and module strategy

Do not rewrite migrations 00001–00010. Preserve their applied behavior and add
forward-only schema changes after review. Keep identity, tenancy, and audit
ownership; coordinate them through application interfaces using one transaction.

### v11 expand migration (implemented; integration verification pending)

- Add `accepted_by_user_id` to `identity.invitations`, with an FK and a check
  tying it to `accepted_at`; preserve inviter and revocation history.
- Add narrowly scoped RLS policies and column grants for invitation acceptance,
  account creation, password credential creation, membership/role assignment,
  challenge creation, and identity audit. Acceptance must be bound to the
  invitation token digest and invited email; school/role IDs are read from the
  locked invitation row, not trusted from the client.
- Add an invitation acceptance audit event in the same transaction as account
  and membership changes.
- Reuse `login_challenges` and `totp_enrollments` only if schema checks can
  unambiguously represent a password-verified restricted enrollment challenge.
  Otherwise add explicit state/authorization fields with constraints and
  indexes. Never overload a client-supplied role or `mfaRequired` value.
- Keep current active runtime behavior compatible during deployment. Ship the
  additive migration and application code with routes still returning 503;
  enable routes only in a later reviewed release after integration evidence.

### Transaction ownership

- Identity owns invitation consumption, account credentials, challenge/session
  state, TOTP, recovery codes, and identity audit events.
- Tenancy owns membership and role-assignment writes. It exposes an application
  method accepting the caller's transaction; identity does not mutate tenancy
  tables directly.
- The application service coordinates both modules and audit/outbox writes in
  one transaction. Any failed step rolls back all account, role, invitation,
  membership state changes. Acceptance deliberately issues no session; the user
  signs in through the existing MFA-gated flow.
- Email or other external work is never called inside that transaction. Delivery
  is through the durable outbox with lease fencing, bounded retries, attempts,
  outcome visibility, and an operator recovery path.

### Rollout and recovery

1. Review the API/state machine and confirm product decisions listed below.
2. Add v11 as an additive, reversible-on-disposable-database migration; verify
   role grants, forced RLS, indexes, constraints, and rollback/reapply from empty
   and from v10.
3. Deploy code that can read/write the expanded schema while every auth route
   still returns 503.
4. Run integration tests as the non-owner runtime role for invitation replay,
   email mismatch, wrong role/school, expiry, revoked invite, transaction
   rollback, restricted challenge scope, MFA replay, full-session issuance,
   password/recovery lockout, and session revocation.
5. Complete provider, security, privacy, operations, and independent review
   gates. Enable only accepted routes; retain forward-fix/backup recovery, not
   destructive production rollback.

## Frontend design and state model

The frontend is a client of these contracts, not the source of authorization.
Use a compact, low-distraction flow with a single primary action, visible
progress, semantic field errors, keyboard focus, and no unnecessary student
information.

1. **Invitation opened:** validate the token with the server; show expired,
   revoked, used, or invalid states without leaking unrelated account details.
2. **Set password / sign in:** only show password setup for a new account;
   existing account path never resets the password through an invite link.
3. **MFA setup required:** state that the account is restricted until setup
   completes. Display the manual setup key once, provide a code-entry field, and
   include safe instructions to keep the key private. Do not persist the key in
   browser storage, URL, analytics, or logs.
4. **MFA verification:** use a one-time challenge held in memory and a code
   input. Expired/used challenge restarts sign-in; repeated failures show
   bounded retry guidance.
5. **Recovery:** clearly explain one-time recovery codes and show them only once
   after server confirmation; offer an explicit acknowledgement before leaving.
6. **Signed in:** fetch `/me`, then `/me/schools`; only display API-authorized
   schools and permitted navigation. Clear sensitive query state on logout,
   school switch, 401, and account change.

Required visual evidence: phone, tablet, and desktop layouts; contrast and 200%
zoom; keyboard-only setup/sign-in/recovery; screen-reader announcements for
errors/progress; and a real API browser run. A mock login or fixture token in the
browser is not acceptable evidence.

## Unresolved decisions before implementation

- Confirm that assigning an MFA-required role through an approved invitation is
  sufficient authorization for restricted self-enrollment, or define a separate
  administrator enrollment-approval record.
- Define invite acceptance for an already-registered but globally suspended or
  disabled account; default recommendation is deny and require an audited
  administrative lifecycle action.
- Approve the private first-operator provisioning channel and credential
  custody/rotation procedure.
- Select and approve a production email provider, verified domain, bounce/abuse
  handling, idempotency behavior, processing region, and recovery runbook.
- Confirm password policy and step-up factor requirements for disabling MFA and
  regenerating recovery codes.
- Approve lawful basis/controller allocation, retention for auth/invite/audit
  records, privacy notice, and whether a DPIA is required before pilot.

Until these decisions and the acceptance criteria are evidenced, R1b remains
blocked and all auth/operator-bootstrap HTTP routes must continue to return
503.

## Implementation gate checklist

- [ ] Product/security approves the role-derived enrollment interpretation and suspended-account behavior.
- [ ] Operator provisioning and email/privacy decisions have owners and approval evidence.
- [ ] v11 migration design and API contracts receive review before implementation.
- [ ] OpenAPI and generated client match only the approved flows.
- [ ] PostgreSQL integration and negative authorization cases pass using runtime credentials.
- [ ] MFA, recovery, CSRF, reauthentication, audit, and rate-limit security review passes.
- [ ] Email delivery and operational recovery pass provider review and tests.
- [ ] Frontend browser/accessibility journey is verified against the real API.
- [ ] Auth route gate removal is a separately reviewed release action.
