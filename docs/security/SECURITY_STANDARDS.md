# Security standard and foundation threat model

Status: Engineering baseline, 2026-10-24. Implementation evidence belongs in the
engineering report; this document is not a passed security review.

## Trust boundaries

Browser -> same-origin HTTPS ingress -> Go API -> non-owner PostgreSQL runtime role.
Migration credentials and operational administration are separate. Future workers
must have distinct least-privilege credentials and no implicit school bypass.
No browser claim, URL school ID, forwarded header or role label grants access.

## Foundation controls and required negative evidence

| Threat | Control | Required test |
| --- | --- | --- |
| School ID substitution | Membership and school checks plus forced RLS | A reads B, B reads A, fabricated ID, suspended school |
| Stale authorization | User/session/school/membership row locks and checks on every request | Revocation during an in-flight request and after commit |
| Pool context leakage | Transaction-local settings, bounded rollback on cancellation | Commit, rollback and canceled-query connection reuse |
| Session database disclosure | Store digest only; minimal token-scoped lookup | No raw credential persisted or logged |
| CSRF logout | Exact Origin and session-bound CSRF token; secure HttpOnly cookie | Missing/foreign Origin, missing/wrong token, repeated logout |
| Role privilege escalation | Runtime is neither owner nor bypass role; only guard-column UPDATE for locks | Startup refuses privileged role; business field updates denied |
| Partial security write | Session revocation and append-only audit in one transaction | Audit insert failure rolls back logout; parallel logout emits one event |
| Internal error exposure | Stable problem responses; request IDs and safe log fields | Database error and secret-bearing request never appear in responses/logs |
| SQL injection | Bound parameters; allowlisted structure | Invalid IDs/cursors/limits; no dynamic user-supplied SQL identifiers |

RLS contexts are application-controlled, so RLS cannot contain arbitrary SQL
execution under application credentials. Authorization interfaces, parameterized
queries, dependency review and minimal grants are all required.

## Authentication release boundary

The foundation validates sessions; it does not issue production sessions. A full
identity increment must implement privileged MFA, rotation/revocation, verified
account onboarding, rate-limited login/recovery, uniform account-discovery errors,
appropriate password hashing, replay-safe challenges and auditable administrator
provisioning. No seeded test credential or development auth route may ship.

API admission must be bounded before production: ingress limits, trusted proxy
configuration, per-account/device controls where relevant, payload and upload
limits, timeouts, connection caps and measurable overload behavior. The current
foundation has timeouts/pool limits; it does not yet implement general API rate
limiting. Never call this item passed merely because infrastructure could add it.

## Modules beyond the foundation

Use resource checks for assigned classes and verified guardian-child links. No
generic administrator role grants unrestricted messages, recordings or health
records. Student channels need per-action authorization, abuse/reporting controls,
age policy, retention and moderation before WebSocket rollout.

Gate devices need authenticated station/operator identity, verified physical
process, state transitions, freshness and replay protection. Notifications require
atomic outbox writes and current authorized recipient policy. Published exams use
immutable versions, server timers and idempotent finalization. Payments require
verified callbacks, exact amounts and unique logical crediting.

Private files need scoped grants, type/size validation, safe content handling and
appropriate scanning. Media transport belongs to specialist infrastructure; room
and playback grants are short-lived and resource-authorized.

## Operations

Keep secrets out of repository, logs and client builds. Separate runtime/migrator/
worker roles and environments; use verified TLS remotely and managed key rotation.
Use synthetic fixtures. Scan dependencies and images, define patch ownership,
restrict production access, audit sensitive operational actions, rehearse recovery
and incident handling. Do not disable RLS or broaden grants to make tests pass.

No production readiness claim until auth, authorization, privacy, retention,
monitoring, rate limits, restore procedures and relevant security tests have
executed evidence and accountable review.
