# SchoolOS milestone tickets

Status: Draft backlog based on `DELIVERY_PLAN.md`, `PRD.md`, and the current
implementation. These are local, import-ready tickets; they have not been
created in an external issue tracker. Keep requirements, implemented behavior,
and release acceptance distinct.

## R0 — Foundation review

### SOS-R0-BE — Resolve backend policy decisions and record executable boundaries

**Track:** Backend · **State:** Open

**Scope:** Reconcile identity, school/campus tenancy, operator provisioning,
session/MFA lifecycle, retention, email delivery, and recovery assumptions with
the existing PRD, ADRs, migrations, and Go interfaces. Maintain the threat model
and define the migration/API boundary for the next identity increment.

**Acceptance criteria:**

- [ ] Each unresolved backend policy has an accountable decision owner and a recorded disposition.
- [ ] Operator provisioning is private and auditable; no public bootstrap path is accepted.
- [ ] Identity and tenancy ownership, transaction boundaries, and RLS contexts are documented.
- [ ] The proposed identity work has an additive migration and rollback/recovery strategy.
- [ ] No proposal is described as implemented or approved before the relevant decision is recorded.

### SOS-R0-FE — Approve the browser architecture and first-screen interaction specs

**Track:** Frontend · **State:** Open

**Scope:** Resolve ADR 0002 and specify the browser session, school chooser,
school profile, switching, logout, loading/error/empty states, and responsive
design before claiming a user-facing slice.

**Acceptance criteria:**

- [ ] ADR 0002 is approved or replaced with a recorded decision.
- [ ] Session and CSRF handling use the backend contract; no credential is stored in localStorage or URLs.
- [ ] 360px, 768px, and 1280px layouts and keyboard/focus behavior are specified.
- [ ] The screens show only implemented capabilities and explain expired/denied sessions.
- [ ] Design review criteria follow `docs/ui-ux/DESIGN_SYSTEM.md`.

## R1a — Backend foundation

### SOS-R1A-BE — Preserve the authorized tenancy foundation and its evidence

**Track:** Backend · **State:** Implemented; maintain regression evidence

**Scope:** Keep session validation, school discovery/profile reads, logout audit,
tenant isolation, and migration safety working as the base for later modules.

**Acceptance criteria:**

- [x] Real PostgreSQL integration suite covers RLS, cross-school denial, revocation, concurrency, HTTP behavior, and migration rollback/reapply.
- [x] Runtime access uses a non-owner role and school IDs do not grant access.
- [x] Logout and its audit record are transactional and CSRF protected.
- [ ] CI and documented local commands continue to execute these checks on supported environments.
- [ ] Changes to foundation authorization retain negative tenant tests.

### SOS-R1A-FE — Maintain the typed API client and honest foundation states

**Track:** Frontend · **State:** Partially implemented; not an accepted user-facing slice

**Scope:** Keep the generated client and same-origin proxy aligned to `/me`,
`/me/schools`, school profile, logout, and health contracts. Do not introduce a
fake login or imply unavailable modules work.

**Acceptance criteria:**

- [ ] OpenAPI remains authoritative and generated types have no drift.
- [ ] Requests include cookies, cancellation, normalized errors, and no-store-safe handling.
- [ ] 401/403 states do not retry as transient server failures.
- [ ] No protected UI state is presented without backend authorization.
- [ ] Auth flows that return 503 are clearly unavailable; they are not represented as working sign-in.

## R1b — Complete identity

### SOS-R1B-BE — Deliver invitation onboarding, restricted MFA, recovery, and private operator provisioning

**Track:** Backend · **State:** In progress; implementation and database integration review remain open

**Depends on:** SOS-R0-BE

**Design proposal:** [R1b identity flow and implementation proposal](backend/proposals/R1B_IDENTITY_FLOW.md)

**Current increment:** Invitation acceptance is implemented across identity,
authorization, tenancy, the application transaction, OpenAPI, generated client
types, and an invite-only frontend flow. Migration 00011 is additive. Go unit
tests, integration-package compilation, frontend typecheck, and lint pass.
Disposable PostgreSQL integration and browser/API verification remain pending;
authentication remains globally gated at 503.

**Scope:** Implement the accepted invitation-bound account lifecycle, verified
email, login challenges, mandatory role-based MFA, restricted first-time MFA
enrollment, recovery, session rotation/revocation, safe operator provisioning,
and durable verification delivery.

**Acceptance criteria:**

- [x] Invitation acceptance binds verified email, school, role, expiry, revocation, and single-use consumption atomically in the application transaction; RLS behavior still needs PostgreSQL integration verification.
- [ ] MFA-required users cannot receive a full session before factor verification; enrollment is restricted and administrator-authorized.
- [ ] MFA/recovery lifecycle mutations require session revalidation, CSRF, appropriate reauthentication, audit, and rate limits.
- [ ] Login, verification, recovery, duplicate, replay, lockout, and revocation paths have negative integration coverage.
- [ ] Email provider, retry/idempotency boundary, retention, lawful basis, and DPIA gates have documented decisions.
- [ ] Public general signup and public operator bootstrap remain unavailable.
- [ ] OpenAPI, generated contracts, migrations, runtime grants, and worker behavior are reviewed together before lifting the 503 gate.

### SOS-R1B-FE — Build the invitation, MFA, recovery, and session UI against accepted contracts

**Track:** Frontend · **State:** In progress against staged OpenAPI contracts; live API acceptance remains blocked

**Current increment:** First-factor MFA setup is represented in the login flow;
the public signup form has been replaced with an invitation-only notice, and
`/accept-invitation` now accepts the invite fragment token in memory and clears
it from browser history before submitting. The endpoint remains API-unavailable
while the 503 gate remains enabled.

**Depends on:** SOS-R1B-BE, SOS-R0-FE

**Scope:** Replace staged auth screens with the approved invite-first flow,
restricted MFA enrollment, login challenge, recovery, and session-expiry
experiences. Do not use public signup or a mock login.

**Acceptance criteria:**

- [ ] Screens use only the accepted OpenAPI contract and generated types.
- [ ] MFA-required accounts remain in a restricted state until backend confirmation.
- [ ] CSRF stays in memory; secrets and tokens never enter localStorage, URLs, logs, or analytics.
- [x] Invitation token is read from a URL fragment and cleared from browser history before API submission.
- [ ] Loading, invalid/expired invitation, throttling, MFA failure, recovery, and server errors are accessible and actionable.
- [ ] Keyboard, screen-reader, responsive, and real-backend browser flows are reviewed.

## R1c — First full-stack slice

### SOS-R1C-BE — Stabilize the browser session and school-read contract

**Track:** Backend · **State:** Pending integration acceptance

**Depends on:** SOS-R1B-BE

**Scope:** Keep browser session issuance/revalidation, current-user, school list,
school detail, CSRF logout, error semantics, and same-origin deployment aligned
for the first complete school journey.

**Acceptance criteria:**

- [ ] Session cookie flags, expiry, revocation, and CSRF behavior match OpenAPI and browser deployment.
- [ ] Every school read rechecks membership/resource access; cross-school IDs return the documented non-disclosing response.
- [ ] Logout clears the session and commits its audit event atomically.
- [ ] Contract tests run against PostgreSQL using the non-owner runtime role.
- [ ] Operational configuration supports one trusted same-origin HTTPS deployment.

### SOS-R1C-FE — Complete login to school profile, switch, and logout

**Track:** Frontend · **State:** In progress; not accepted until session issuance is available

**Depends on:** SOS-R1B-FE, SOS-R1C-BE

**Scope:** Connect the typed frontend to `/me`, `/me/schools`, authorized school
profile, school switching, and logout. The current frontend is wired to the read
contracts, but login is still unavailable while backend auth routes return 503.

**Acceptance criteria:**

- [ ] A real accepted session loads the current user and active school memberships.
- [ ] The chooser selects only a school returned by the API; backend authorization remains authoritative.
- [ ] Switching cancels old-school requests and clears prior-school sensitive query data.
- [ ] Profile reads display server data and handle 401/403/404/network failures without stale data.
- [ ] Logout clears sensitive query state and returns to the signed-out flow.
- [ ] Playwright/browser checks cover 360px/768px/1280px, keyboard access, and late responses after switch/logout.

## R1d — Core school slices

### SOS-R1D-BE — Implement academic structure, admissions, student records, and verified guardian links

**Track:** Backend · **State:** Open

**Depends on:** SOS-R1B-BE and approved campus, age, guardian-verification, and custody policies

**Scope:** Add owning Go modules and additive PostgreSQL contracts for academic
structure, admissions/enrolment history, student records separate from user
accounts, guardian requests/approval/revocation, and staff assignments.

**Acceptance criteria:**

- [ ] Tenant-aware composite keys/FKs, lifecycle constraints, indexes, and migration recovery are reviewed.
- [ ] Guardian requests grant no child access until verified and approved; revocation takes effect immediately.
- [ ] Student account links and transfers preserve history and require explicit authorization.
- [ ] Teachers are limited to assigned classes/subjects; cross-school and unrelated-child access is denied.
- [ ] Mutations and sensitive approvals are transactional and audited.
- [ ] PostgreSQL integration tests cover negative authorization, revocation, transfer, and history preservation.

### SOS-R1D-FE — Build school administration and guardian/student lifecycle screens

**Track:** Frontend · **State:** Open

**Depends on:** SOS-R1D-BE and approved role/age/custody workflows

**Scope:** Deliver academic setup, admissions/enrolment, authorized student
records, staff assignments, and guardian relationship request/review journeys.

**Acceptance criteria:**

- [ ] Screens call generated APIs and show server-authoritative permission outcomes.
- [ ] Pending guardian links never reveal child data; revoked links remove access and cached content.
- [ ] Student records remain distinct from login accounts and preserve transfer history.
- [ ] Forms support validation, loading, empty, error, success, keyboard, and responsive states.
- [ ] Teacher, school-admin, and guardian journeys are verified against a real test backend.

## R2 — Safety and assessment

### SOS-R2-BE — Deliver verified gate events, guardian outbox, CBT, and reviewed results

**Track:** Backend · **State:** Open

**Depends on:** R1d student/guardian records, station policy, retention policy, and exam rules

**Scope:** Implement classroom attendance separately from verified gate
clocking, replay-safe gate state transitions, durable notification delivery,
immutable CBT versions/server timers, deterministic grading, and reviewed result
publication.

**Acceptance criteria:**

- [ ] A raw card scan alone never creates a physical arrival/departure claim or guardian notification.
- [ ] Gate verification, direction/state transition, idempotency, audit, and notification outbox commit atomically.
- [ ] Retries, duplicate events, provider timeout, worker crash, and recovery are integration tested.
- [ ] CBT attempts use published snapshots, server-authoritative timing, deterministic objective grading, and audited human essay marking.
- [ ] Results require review/approval; corrections preserve version and audit history.
- [ ] Cross-school, wrong-class, duplicate submission, and unauthorized guardian tests pass.

### SOS-R2-FE — Build attendance, gate, guardian event, CBT, and results journeys

**Track:** Frontend · **State:** Open

**Depends on:** SOS-R2-BE

**Scope:** Deliver the teacher attendance view, supervised gate workflow,
guardian verified-event timeline, CBT teacher/student experiences, and reviewed
results screens.

**Acceptance criteria:**

- [ ] Classroom attendance is visually and semantically separate from gate status.
- [ ] UI reports verified entry only after the server confirms the approved verification method.
- [ ] CBT deadlines come from the server; autosave/submit states reflect confirmed API outcomes.
- [ ] Essay marks require human review and results are shown only after publication.
- [ ] Network loss, duplicate/replay, denied access, keyboard, and accessibility states are checked.

## R3 — Learning community

### SOS-R3-BE — Deliver protected lessons and safeguarded class communication

**Track:** Backend · **State:** Open

**Depends on:** R1d authorization, approved media provider/retention, and safeguarding policy

**Scope:** Add protected recorded lessons and moderated teacher Q&A/class
channels with durable persistence, resource-level authorization, reporting, and
retention controls.

**Acceptance criteria:**

- [ ] Playback grants are short-lived, resource-scoped, and school/class authorized.
- [ ] Messages persist before acknowledgement and authorize each send/read/subscribe operation.
- [ ] Nursery/primary private messaging remains disabled; secondary private messaging requires explicit safeguarding approval and moderation.
- [ ] Reporting, moderator audit, abuse controls, attachment restrictions, and retention are implemented.
- [ ] Provider failures, reconnects, duplicates, and revoked access have integration tests.

### SOS-R3-FE — Build protected lesson, teacher Q&A, and moderated channel interfaces

**Track:** Frontend · **State:** Open

**Depends on:** SOS-R3-BE

**Scope:** Add eligible lesson playback, accessible Q&A, and only those class
channels permitted by age-tier policy.

**Acceptance criteria:**

- [ ] Playback uses expiring grants and handles denied/expired access safely.
- [ ] No open student directory or nursery/primary private messaging is exposed.
- [ ] Reporting/moderation status is clear without exposing restricted investigation data.
- [ ] Reconnect, missed messages, empty/loading/error, and permission-revocation states work.
- [ ] Keyboard, screen-reader, low-bandwidth, and responsive behavior is reviewed.

## R4 — Interactive learning

### SOS-R4-BE — Deliver scheduled, moderated live-class access through an SFU

**Track:** Backend · **State:** Open

**Depends on:** R3 safeguarding controls and approved SFU/recording policy

**Scope:** Own scheduling, participant eligibility, moderation, lifecycle, and
short-lived room grants. Use specialist WebRTC/SFU infrastructure; Go must not
forward media.

**Acceptance criteria:**

- [ ] Only authorized participants receive session-scoped grants; revocation/removal is enforced.
- [ ] Teacher moderation and recording/consent decisions are audited.
- [ ] Provider outage, reconnect, expired grant, and duplicate join behavior are defined and observed.
- [ ] No media forwarding is introduced into the Go API.
- [ ] Security, privacy, and retention reviews approve the selected provider and data flow.

### SOS-R4-FE — Build the scheduled live-class and participant moderation experience

**Track:** Frontend · **State:** Open

**Depends on:** SOS-R4-BE

**Scope:** Add class schedule/join, device state, teacher moderation, and clear
recording/consent indicators using backend-issued room grants.

**Acceptance criteria:**

- [ ] The UI requests a grant only for an authorized scheduled class.
- [ ] Expired, revoked, and provider-unavailable states cannot appear as joined/successful.
- [ ] Camera/microphone, reconnect, moderation, and recording indicators are accessible.
- [ ] Android/iOS browser or supported device behavior is verified where applicable.

## Finance — Scoped increment

### SOS-FIN-BE — Implement the approved exact-money fee ledger and reconciliation flow

**Track:** Backend · **State:** Open; provider/product decision required before gateway work

**Depends on:** Finance sequencing decision, accounting rules, and provider/legal review

**Scope:** Implement school-scoped invoices, allocations, receipts, and either a
manual ledger or explicitly approved payment-provider integration.

**Acceptance criteria:**

- [ ] Money uses exact numeric/integer minor units and immutable/auditable ledger entries.
- [ ] Payment status is server/provider verified; callbacks are authenticated and idempotent.
- [ ] Duplicate/concurrent callbacks cannot issue duplicate credits; reversals are explicit.
- [ ] Authorization, reconciliation, audit, and failure recovery are tested.
- [ ] Applicable accounting, provider, and regulatory decisions are documented before external processing.

### SOS-FIN-FE — Build invoice, receipt, and payment-state screens for the approved finance scope

**Track:** Frontend · **State:** Open

**Depends on:** SOS-FIN-BE

**Scope:** Present invoices, allocations, transaction status, receipts, and
recovery actions from backend-confirmed finance resources.

**Acceptance criteria:**

- [ ] UI renders exact amounts without floating-point total calculations.
- [ ] Pending/failed/reversed/success states match server truth; no optimistic payment success is shown.
- [ ] Retry behavior follows backend idempotency rules.
- [ ] Role authorization, accessibility, and reconciliation details are verified.

## Pilot hardening

### SOS-PILOT-BE — Close operational, security, privacy, and recovery release gates

**Track:** Backend · **State:** Open

**Depends on:** Pilot feature scope and accountable security/privacy/operations reviews

**Scope:** Validate ingress abuse limits, dependency review, observability,
worker recovery, backups/restores, retention enforcement, incident response, and
production access controls.

**Acceptance criteria:**

- [ ] API and ingress limits/timeouts are measured under an agreed workload.
- [ ] Dependency and deployment artifact review has recorded evidence and owners.
- [ ] Pending/failed outbox work, provider failures, and recovery actions are observable and rehearsed.
- [ ] Backup restore and post-restore privacy restriction/deletion handling are rehearsed.
- [ ] Retention, DPIA/privacy, safeguarding escalation, incident ownership, and legal gates are approved.
- [ ] No production-readiness claim is made until each applicable gate has evidence.

### SOS-PILOT-FE — Complete browser accessibility, responsive, and end-to-end release review

**Track:** Frontend · **State:** Open

**Depends on:** Applicable feature tickets and approved release scope

**Scope:** Verify critical guardian, teacher, school-admin, student, and finance
journeys against the production-like backend before pilot.

**Acceptance criteria:**

- [ ] Core journeys pass in supported browsers at mobile, tablet, and desktop sizes.
- [ ] Keyboard, screen-reader, focus, contrast, zoom, and reduced-motion checks are recorded.
- [ ] Tenant switching, logout, session expiry, revoked permissions, and late responses do not expose stale data.
- [ ] Loading, empty, offline, permission-denied, and recovery states are reviewed.
- [ ] Screenshots and defects are attached to the release review; mocks are not treated as backend E2E evidence.
