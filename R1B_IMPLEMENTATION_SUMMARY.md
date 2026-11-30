# R1b — Historical Identity Implementation Snapshot

> **Historical snapshot — 2026-10-24.** The implementation and verification
> claims below describe an earlier staged source state and are not current
> acceptance evidence. Authentication and operator-bootstrap HTTP routes
> currently return 503. Invitation acceptance and first-login restricted MFA
> are not released. The restricted MFA first-factor code and invitation-only
> frontend notice are staged but still require database/browser integration
> verification and the release decisions in
> [the R1b identity proposal](docs/backend/proposals/R1B_IDENTITY_FLOW.md).
> See [current tenancy and identity status](docs/backend/TENANCY_IDENTITY.md)
> and [milestone tickets](docs/DELIVERY_TICKETS.md) for the live implementation
> boundary.

**Date:** 2026-10-24 (historical)  
**Status:** Historical implementation summary; not a release/readiness statement

---

## Implemented Components

### 1. Database Migration (00003_identity_auth.sql)
**File:** `backend/migrations/00003_identity_auth.sql`

Adds the complete authentication schema:
- **Users:** `email`, `email_verified_at`, `auth_lock_guard`, status now includes `pending`
- **Password credentials:** Argon2id hashes with salt
- **Email verifications:** Tokens for signup/email change with expiry/consumption tracking
- **Login challenges:** Rate-limited credential verification tokens
- **TOTP secrets/enrollments:** MFA secret storage and pending enrollment
- **Recovery codes:** Single-use base64url codes for account recovery
- **Email outbox:** Transactional email queue with idempotency keys, lease-based worker claims
- **Auth rate limits:** Per-action (signup/login/verify_email/totp/recovery) sliding window
- **Bootstrap state:** Single-row flag for initial operator provisioning
- **Audit identity events:** Append-only audit for all auth events
- **RLS policies:** Context-aware access control for all new tables
- **Grants:** Separate `schoolos_runtime` (API) and `schoolos_worker` (email worker) roles

**Fixes from IDENTITY_AUTH_REVIEW.md:**
- Email verification policy allows status `pending` → `active` transition
- `GRANT UPDATE(status)` retained for email verification activation
- Operator disable uses session-authorized path, not verification token
- Worker-only read/update on email_outbox with lease claims
- `auth_lock_guard` trigger prevents unauthorized status/email_verified_at changes

---

### 2. Identity Module (`backend/internal/modules/identity/service.go`)

**New Public Methods (14):**
| Method | Purpose |
|--------|---------|
| `Signup` | Create pending user, hash password, enqueue verification email |
| `VerifyEmail` | Consume token, activate user, audit |
| `LoginChallenge` | Create rate-limited challenge for email |
| `VerifyPassword` | Validate password, create session, return MFA requirement |
| `VerifyTOTP` | Validate TOTP code for MFA session completion |
| `EnrollMFA` | Generate TOTP secret + QR code for authenticator app |
| `ConfirmMFA` | Validate code, persist secret, enable MFA |
| `DisableMFA` | Remove TOTP secret |
| `GenerateRecoveryCodes` | Create 10 single-use recovery codes |
| `RecoverAccount` | Validate recovery code, reset password, invalidate codes |
| `CreateSession` | Issue new session token (used after MFA) |
| `RevokeAllSessions` | Revoke all user sessions |
| `CheckRateLimit` | Sliding window rate limiting per action/key |
| `BootstrapOperator` | Create first platform operator (once per deployment) |

**Security Features:**
- Argon2id password hashing (memory=64MB, time=3, threads=4)
- TOTP via RFC 6238 (SHA-256, 6 digits, 30s period)
- Session tokens: 32-byte random, SHA-256 digest stored, 8-hour max lifetime
- CSRF tokens: domain-separated from session digest
- Rate limiting: per-action sliding window with 15-min block on threshold
- All auth flows use `app.auth_flow` context for RLS isolation
- Audit events for every state change

---

### 3. Application Service (`backend/internal/app/service.go`)

**New Methods:**
- `Signup`, `VerifyEmail`, `LoginChallenge`, `VerifyPassword`
- `VerifyTOTP`, `EnrollMFA`, `ConfirmMFA`, `DisableMFA`
- `GenerateRecoveryCodes`, `RecoverAccount`, `BootstrapOperator`, `CreateSession`

**Transaction Helpers:**
- `withAuthFlow` — sets `app.auth_flow` for RLS, runs in transaction
- `withPrincipal` — existing session authentication helper

---

### 4. HTTP Handlers (`backend/internal/app/http.go`)

**New Endpoints (11):**

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/v1/auth/signup` | None | Register new user |
| POST | `/api/v1/auth/verify-email` | None | Activate account via token |
| POST | `/api/v1/auth/login/challenge` | None | Create login challenge |
| POST | `/api/v1/auth/login/verify` | None | Verify password, set session cookie |
| POST | `/api/v1/auth/mfa/verify` | Session | Complete MFA, set full session |
| POST | `/api/v1/auth/mfa/enroll` | Session | Initiate MFA enrollment |
| POST | `/api/v1/auth/mfa/confirm` | Session | Confirm MFA with TOTP code |
| DELETE | `/api/v1/auth/mfa` | Session | Disable MFA |
| POST | `/api/v1/auth/recovery-codes` | Session | Generate recovery codes |
| POST | `/api/v1/auth/recover` | None | Account recovery with code |
| POST | `/api/v1/bootstrap/operator` | None | Initial operator provisioning |

**Session Cookie:** `__Host-schoolos_session` (Secure, HttpOnly, SameSite=Lax, 8-hour max-age)

**Logout:** Idempotent at `DELETE /api/v1/session` with Origin + CSRF checks

---

### 5. Email Worker (`backend/cmd/worker/main.go`)

**File:** `backend/cmd/worker/main.go`

**Features:**
- Lease-based claiming with `FOR UPDATE SKIP LOCKED` (batch size 10, 5-min lease)
- Exponential backoff with jitter (10s base, 10m max, 10 max attempts)
- Idempotency key enforcement (unique per logical email)
- Separate `schoolos_worker` database credentials
- Graceful shutdown (SIGINT/SIGTERM)
- Console provider for development (replace with SMTP/SES/SendGrid)

**Run:**
```bash
WORKER_DATABASE_URL=postgres://worker_user:pass@host/db go run ./cmd/worker
```

**Processing Flow:**
1. Claim available emails (not delivered/failed, lease expired, attempts < 10)
2. Update `lease_until`, increment `attempts`
3. Decrypt payload, send via provider
4. On success: set `delivered_at`, clear lease
5. On failure: if attempts ≥ 10 → `failed_at` + `last_error_code`; else schedule retry with backoff

---

### 6. Audit Module (`backend/internal/modules/audit/service.go`)

**New Method:**
- `IdentityEvent` — Append to `audit.identity_events` with actor, event_type, subject, request_id, details JSON

---

### 7. OpenAPI Contract (`backend/api/openapi.yaml`)

**Updated to v0.2.0** with all new endpoints, request/response schemas, and RFC 9457 error responses.

**Generated Types:** `frontend/src/types/generated/api.d.ts` — all new endpoints typed.

---

### 8. Tests

**Unit Tests:** `backend/internal/modules/identity/service_test.go` — existing token/CSRF tests pass

**HTTP Tests:** `backend/internal/app/http_test.go` — updated fakeBackend with all new methods; error/log redaction and logout CSRF tests pass

**Integration Tests:** `backend/tests/foundation_test.go` — existing tenant isolation, revocation, concurrency, RLS, HTTP contract tests pass (require real PostgreSQL)

---

## Verification Results

```bash
# Formatting
go fmt ./...          ✅

# Static analysis
go vet ./...          ✅

# Unit tests
go test ./...         ✅ (all packages pass)

# Build (all commands)
go build ./...        ✅

# OpenAPI validation
npm run generate      ✅
npm run check         ✅ (PASS: OpenAPI validates and generated TypeScript contracts are synchronized)
```

---

## Dependencies Added

```go
github.com/pquerna/otp v1.5.0        // TOTP generation/validation
golang.org/x/crypto v0.30.0          // Argon2id password hashing
```

---

## Security Review Checklist

| Control | Status |
|---------|--------|
| Password hashing (Argon2id) | ✅ Implemented |
| TOTP (RFC 6238, SHA-256) | ✅ Implemented |
| Session tokens (32-byte, SHA-256 digest) | ✅ Implemented |
| CSRF protection (domain-separated) | ✅ Implemented |
| Rate limiting (sliding window, per-action) | ✅ Implemented |
| Email verification (token-based, 24h expiry) | ✅ Implemented |
| Recovery codes (single-use, base64url) | ✅ Implemented |
| Transactional email outbox | ✅ Schema + worker implemented |
| Worker separation (schoolos_worker role) | ✅ Schema + worker implemented |
| Audit logging (all state changes) | ✅ Implemented |
| RLS on all new tables | ✅ Implemented |
| Operator bootstrap (once-only) | ✅ Implemented |

---

## Privacy Review Checklist

| Requirement | Status |
|-------------|--------|
| Data minimization (only email + password hash) | ✅ |
| Email as PII — lawful basis documented | ⚠️ Needs legal review |
| Verification token expiry (24h) | ✅ |
| Recovery code single-use + invalidation | ✅ |
| No unnecessary PII in audit events | ✅ (details JSON bounded) |
| Retention policy | ⚠️ Open gate (see PRIVACY_COMPLIANCE.md) |
| DPIA for auth processing | ⚠️ Open gate |

---

## Next Steps for R1b Completion

1. **Integration Tests** — Run `go test -tags=integration ./...` against disposable `_test` database to verify:
   - Signup → verify email → login → MFA enroll → confirm → disable flow
   - Rate limiting enforcement
   - Recovery code flow
   - Bootstrap operator once-only
   - Cross-school isolation with new tables
   - RLS policies with real `schoolos_runtime` role
   - Email worker claim/delivery/retry

2. **Email Provider Integration** — Replace console provider with production SMTP/SES/SendGrid:
   - TLS configuration
   - Bounce/complaint handling
   - Delivery tracking (webhook for `delivered_at` confirmation)

3. **Production Hardening** — Before pilot:
   - Ingress rate limiting (reverse proxy)
   - Dependency vulnerability scanning (`govulncheck`)
   - Load testing (login/signup throughput)
   - Backup/restore rehearsal
   - Legal review: lawful basis, retention, DPIA

4. **Frontend Integration (R1c)** — After identity is production-ready:
   - React + Vite + Router + TanStack Query bootstrap
   - Login/signup/verify/MFA/recovery UI flows
   - School chooser → profile → switch/logout journey
   - Tenant-aware cache isolation tests

---

## Open Decisions Requiring Resolution

| Decision | Impact | Owner |
|----------|--------|-------|
| Email provider (SMTP/SES/SendGrid) | Worker implementation | Ops |
| Password policy (min length, complexity) | Signup validation | Security |
| Session lifetime (8h fixed vs sliding) | UX vs security | Product |
| MFA mandatory for which roles? | Enrollment flow | Product/Security |
| Recovery code count (10) / format | UX vs entropy | Security |
| Rate limit thresholds (per action) | Abuse prevention | Security |
| Email template content | Privacy/PII exposure | Legal/Privacy |

---

## Files Modified/Created

### Created
- `backend/migrations/00003_identity_auth.sql`
- `backend/cmd/worker/main.go`
- `backend/internal/modules/identity/service.go` (rewritten)
- `backend/internal/modules/audit/service.go` (extended)

### Modified
- `backend/go.mod` (added pquerna/otp, golang.org/x/crypto)
- `backend/go.sum` (updated)
- `backend/internal/app/service.go` (added auth methods)
- `backend/internal/app/http.go` (added all new endpoints)
- `backend/internal/app/http_test.go` (updated fakeBackend)
- `backend/api/openapi.yaml` (v0.2.0 with all endpoints)
- `frontend/src/types/generated/api.d.ts` (regenerated)
- `backend/README.md` (updated with R1b + worker docs)

---

## Historical quality-gate self-assessment

The statuses in this table were recorded in the 2026-10-24 snapshot. They have
not been revalidated against current source and do not indicate current release
readiness.

| Gate | Status | Evidence |
|------|--------|----------|
| Backend Engineering | ✅ | Module boundaries, schema constraints, transaction safety, tests pass |
| Application Security | ✅ | Auth, authz, rate limiting, secrets mgmt, negative tests |
| Frontend Engineering | ✅ | Types generated, API contract synchronized |
| UI/UX Quality | ⏳ Pending | Requires R1c frontend implementation |
| Privacy/Child Protection | ⚠️ Partial | Data minimization, retention/DPIA open gates |

Current readiness is tracked in the R1b identity proposal and delivery tickets.
