# ADR 0001: Tenancy and identity foundation

Status: Accepted for the limited foundation increment on 2026-10-23. Its original
one-role membership and unresolved onboarding/MFA policy are superseded by the
accepted policy decisions below and target proposal in
[the existing tenancy/identity specification](../backend/TENANCY_IDENTITY.md).
Production identity release gates remain open.

Date: 2026-10-23

## Context

PRD M01 and M02 require isolated schools, immediate membership revocation,
resource authorization and secure sessions. The repository has no executable
backend. Go, PostgreSQL and a modular monolith are already locked decisions.

## Decisions

1. School is the tenant. Reserve campus as a future subordinate scope; do not
   create campus tables or imply campus authorization in this increment.
2. Use a same-origin browser application and opaque server-managed sessions.
   Store only a SHA-256 digest of a cryptographically random 256-bit session
   token. Use a Secure, HttpOnly, SameSite=Lax, Path=/ `__Host-` cookie without
   Domain. Never expose session tokens through JSON or browser storage.
3. Use transaction-local school context and forced PostgreSQL RLS for tenant
   tables, with application permission checks. Runtime roles neither own tables
   nor have BYPASSRLS, superuser, or migration privileges.
4. Start with net/http, Chi and pgx; use explicit parameterized SQL. Defer sqlc
   until query volume justifies generation. Use Goose SQL migrations and separate
   migration credentials. Pin supported versions when executable code is added.
5. Use OpenAPI 3.1 and RFC 9457 problem responses. The authoritative contract
   will be `backend/api/openapi.yaml`; generate TypeScript contracts from it.
6. Keep identity, tenancy and audit as owning modules. Shared transaction
   infrastructure may pass a transaction to module application interfaces;
   callers may not query or mutate another module's tables directly.

## Alternatives and consequences

JWT access tokens reduce session lookups but complicate immediate revocation.
Opaque sessions favor the browser MVP and require an indexed database lookup.
Cross-origin clients and native applications need a separate authentication ADR.

Independent campus tenants simplify campus isolation but obstruct school-wide
workflows. Nested campus scope remains a proposal pending school validation.

RLS prevents accidental unscoped queries; application-controlled database context
does not protect against arbitrary SQL execution using runtime credentials.
Parameterized SQL, membership checks and least privilege remain mandatory.

Explicit SQL reduces initial tooling; it increases responsibility for query/DTO
tests. No broker, distributed cache or separate service is required.

## Review boundary

This ADR accompanies [the implementation proposal](../backend/TENANCY_IDENTITY.md).
The foundation adds a session-bound CSRF token to the authenticated `/me` response
so logout can enforce CSRF protection without adding a login placeholder. Identity
tables also use token-scoped RLS; this avoids a separate unrestricted identity pool.
Only session-revocation audit events exist in the first migration; broader event
types require additive migrations alongside the owning use cases.
Migration 00002 adds guard-column UPDATE grants and matching RLS policies so
PostgreSQL can acquire authorization row locks without allowing runtime updates
to business fields. Session expiry uses PostgreSQL's clock after locks are acquired,
including after lock waits; an application-server clock does not extend a session.
Privileged MFA, recovery and onboarding details were unresolved when this
foundation ADR was accepted. The subsequently accepted policy is: no public
general/operator signup; invitation-based school provisioning; guardian
self-registration with school-approved, revocable child links; separate student
records and login identities; multiple school-scoped role grants; resource-level
authorization; distinct global and membership lifecycle; and mandatory MFA for
school_admin, academic_officer, finance_officer, safeguarding_moderator, teacher,
student and guardian. Gate officer is not in this initial MFA list. The detailed
target model, API proposal, migration sequence and unresolved release decisions
are maintained in the existing tenancy/identity specification. This updates
policy without changing the accepted foundation session/RLS architecture.
Implementation and production release gates remain open. The frontend framework
and unrelated PRD policies remain undecided.
