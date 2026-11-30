# Identity authentication draft review — 2026-10-24

Historical review snapshot: the claims below describe the draft migration as it
was reviewed on 2026-10-24, not the current schema. Migration 00003 is now an
executable migration and has been applied to the local development database;
authentication routes remain gated. Later integration coverage and fixes do not
constitute a re-review of every finding below. Revalidate each item against the
current code before relying on its status. The accepted policy is summarized in
[ADR 0001](../../adr/0001-tenancy-identity-foundation.md); the proposed target
is in the [existing tenancy/identity specification](../TENANCY_IDENTITY.md).

At the time of this review, the user had requested review and incorporation of
the unexpected authentication migration. Its exact SQL body was preserved in
`identity-auth.sql.draft` as design input outside executable migrations. The
statements below record that review snapshot and do not describe the current
migration status.

The attempted migration failed transactionally: Goose split a dollar-quoted
function without StatementBegin/StatementEnd delimiters. No version 2 from that
draft was successfully applied by this session.

Findings requiring resolution before a login increment:

- It adds password, verification, challenge, MFA, recovery, bootstrap, rate-limit
  and outbox tables without corresponding application routes, workflows or tests.
- Its user-state trigger also intercepts operator disable actions; it requires a
  verification token even for deactivation. Revocation and recovery need separate
  authorized transitions, not a universal verification exception.
- It grants UPDATE(status) and then revokes it, leaving email verification unable
  to activate a pending user with those grants.
- Bootstrap state needs explicit privileges and a reviewed operational workflow.
- Worker claims need opaque lease ownership/fencing and tests for expired leases,
  concurrent claims, retries and send/crash ambiguity. A delivery timestamp must
  not imply receipt merely because a provider accepted a message.
- MFA key management, key rotation, pending-enrollment expiry, TOTP replay,
  recovery-code consumption and session revocation require application invariants.
- New email/credential data requires the processing inventory, retention decisions,
  notification provider review and authenticated recovery procedure.

Incorporated into the foundation: database-authoritative session expiry from the
associated code change, and the need for explicit row-lock UPDATE policies. The
new `00002_authorization_locks.sql` restricts UPDATE privilege to false-only guard
columns; runtime code cannot change users' status or school/membership state.
It avoids deploying unused authentication tables or adding a worker prematurely.

Next identity design must select the registration/onboarding policy, administrator
MFA and recovery mechanism before generating its contract and additive migrations.
