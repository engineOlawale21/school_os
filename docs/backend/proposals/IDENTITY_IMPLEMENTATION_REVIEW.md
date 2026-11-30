# Staged identity and frontend review — 2026-10-26

Historical review snapshot: this report records defects found in staged source
on 2026-10-26. Migration 00003 is now executable and applied locally, and auth
routes remain deliberately gated. Subsequent implementation and integration
tests may address some findings, but this report has not been re-run against the
latest source; treat the findings as requiring current-source verification, not
as a current audit verdict. The accepted policy is summarized in
[ADR 0001](../../adr/0001-tenancy-identity-foundation.md); the proposed target
architecture is in the [existing tenancy/identity specification](../TENANCY_IDENTITY.md).

At the time of this review, additional authentication, worker and React source
had appeared between foundation verification runs. Public `/api/v1/auth/*` and
operator bootstrap returned 503 before application execution, with a negative
regression test; there was no configuration switch to enable these flows.
Migration v3 and worker source were then preserved as drafts outside executable
migration/build paths. The migration status has since changed as stated in the
historical-snapshot notice above.

Critical findings in the staged source:

- Login JSON returns the session token despite the HttpOnly-only contract.
- Password verification creates a full session before completing MFA; the MFA
  route requires an already authenticated session instead of a restricted pending
  challenge. Privileged-role MFA enforcement is absent.
- Verification/challenge/recovery generation hashes decoded random bytes, while
  verification hashes encoded strings. Tokens therefore fail verification.
- Verification email payload is hashed, not encrypted; the worker cannot recover
  the token. TOTP ciphertext columns contain plaintext secrets.
- TOTP checks increment a counter rather than atomically recording and checking
  the accepted time-step. Enrollment and validation algorithms differ.
- Login failure increments roll back with the application error; a rate-limit
  function exists but is not wired into the authentication paths.
- Public first-operator bootstrap lacks an independent provisioning secret or
  trusted operator channel and is unsafe even if intended to run once.
- MFA changes/recovery/session creation lack a complete reauthentication, CSRF,
  locking and audit contract. Several audit writes use an empty request ID.
- Email verification does not perform the documented user activation transition.
- Schema v3 conflicts with startup's supported schema version 2 and the current
  foundation fixtures. Several SQL operations lack matching grants/RLS contexts.
- The console email provider is not real delivery; worker lease/ack and send/crash
  behavior need dedicated tests and secret-safe logging.
- React route nesting omits Outlet in some guards, a relative empty API base fails
  URL construction, and planned module links/placeholder pages appear functional.
  No reviewed end-to-end auth or tenant-cache/visual evidence accompanies the UI.

Preserving source does not imply acceptance. Next work must repair the full
identity state machine and contracts with integration tests, then wire the React
slice to accepted endpoints. Do not deploy this staged code, run stale worker
binaries, or describe R1b/R1c as complete.
