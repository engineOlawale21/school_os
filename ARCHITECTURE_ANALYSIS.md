# SchoolOS Intelligence — Architecture Analysis & Implementation Roadmap

**Date:** 2026-10-24  
**Status:** Analysis complete; ready for milestone-based implementation

---

## 1. Repository State Summary

### Implemented (Backend Foundation - R0/R1a)
| Component | Status | Location |
|-----------|--------|----------|
| Go modular monolith bootstrap | ✅ Complete | `backend/cmd/api/main.go` |
| Database connectivity (pgx pool) | ✅ Complete | `backend/internal/platform/db/db.go` |
| Goose SQL migrations | ✅ Complete | `backend/internal/platform/migrate/migrate.go` |
| Session validation (opaque tokens, SHA-256 digest) | ✅ Complete | `backend/internal/modules/identity/service.go` |
| School tenancy & membership | ✅ Complete | `backend/internal/modules/tenancy/service.go` |
| Audited logout with CSRF protection | ✅ Complete | `backend/internal/app/http.go` |
| Forced RLS with transaction-local context | ✅ Complete | `backend/migrations/00001_foundation.sql` |
| Authorization lock guards (migration 00002) | ✅ Complete | `backend/migrations/00002_authorization_locks.sql` |
| OpenAPI 3.1 contract (foundation endpoints) | ✅ Complete | `backend/api/openapi.yaml` |
| TypeScript contract generation | ✅ Complete | `frontend/src/types/generated/api.d.ts` |
| Integration test suite (real PostgreSQL) | ✅ Complete | `backend/tests/foundation_test.go` |

### Not Implemented (All PRD Modules)
| Module | PRD Ref | Status |
|--------|---------|--------|
| Production login, MFA, recovery, bootstrap | M02 | 🔴 Not started |
| Academic structure (sessions, terms, grades, subjects) | M03 | 🔴 Not started |
| Admissions & student lifecycle | M04 | 🔴 Not started |
| Staff & assignments | M05 | 🔴 Not started |
| Classroom attendance | M06 | 🔴 Not started |
| Student ID cards & gate clocking | M07 | 🔴 Not started |
| Guardian notifications (outbox + worker) | M08 | 🔴 Not started |
| CBT / Examinations | M09 | 🔴 Not started |
| Assessments, results, report cards | M10 | 🔴 Not started |
| Recorded lesson streaming | M11 | 🔴 Not started |
| Live video conferencing | M12 | 🔴 Not started |
| Student chat & teacher Q&A | M13 | 🔴 Not started |
| School fees & finance | M14 | 🔴 Not started |
| Audit & analytics | M15 | 🔴 Not started |
| React frontend application | — | 🔴 Not started |

---

## 2. Documentation Conflicts & Gaps Identified

| Issue | Location | Resolution |
|-------|----------|------------|
| PRD labels live conferencing as both "Phase 2" (scope table) and "R4" (release table) | `docs/PRD.md` Appendix A | Use PRD release names R0-R5; defer conferencing until R4 after media provider decision |
| PRD Section 12 references `docs/openapi.yaml` but contract is at `backend/api/openapi.yaml` | `docs/PRD.md` §12 | Standardize on `backend/api/openapi.yaml` as authoritative; do not create duplicate |
| Authentication draft SQL (`identity-auth.sql.draft`) adds tables without routes/tests | `docs/backend/proposals/` | Preserved as design input only; not executed. Requires complete login increment design before implementation |
| Campus model undecided (independent tenant vs nested scope) | PRD §10, ADR 0001 | ADR 0001 reserves campus as future subordinate scope; do not create campus tables until validated |
| Retention schedules, guardian verification, custody exceptions, CBT policies, design tokens | PRD §10, DESIGN_SYSTEM §4 | All remain open release gates; must be resolved before affected features ship |
| Frontend framework: Next.js vs React Router/Vite | ADR 0002, FRONTEND_DEVELOPMENT.md | ADR 0002 proposes React Router/Vite for SPA; Next.js remains alternative if BFF/SSR needed later |

---

## 3. Proposed Module Boundaries & Ownership

Based on PRD, AGENTS.md, and backend/DEVELOPMENT.md:

```
backend/internal/modules/
├── identity/           ✅ Global users, sessions, authentication, MFA, recovery
├── tenancy/            ✅ Schools, memberships, school-scoped configuration
├── audit/              ✅ Append-only security/business events
├── schools/            🔴 School branding, settings, subscriptions, campus (future)
├── admissions/         🔴 Applications, offers, enrolment workflows
├── students/           🔴 Student profiles, enrolment history, class allocation, progression
├── guardians/          🔴 Verified guardian links, custody, communication preferences
├── academics/          🔴 Sessions, terms, levels, grades, arms, subjects, timetables, curricula
├── staff/              🔴 Teacher profiles, class/subject assignments, authorization
├── attendance/         🔴 Classroom attendance (separate from gate clocking)
├── clocking/           🔴 Verified gate events, card credentials, reader stations
├── examinations/       🔴 Question banks, test scheduling, attempts, server timers
├── results/            🔴 Gradebook, approval workflow, publication, report cards
├── finance/            🔴 Term billing, family accounts, discounts, instalments, reconciliation
├── messaging/          🔴 School/class-scoped channels, moderation, age-gated DMs
├── conferencing/       🔴 Live class scheduling, room grants, moderation, recording policy
├── video/              🔴 Recorded lessons, upload/transcoding, playback grants
├── notifications/      🔴 Outbox, delivery tracking, retries, channel preferences
└── platform/           ✅ Shared infrastructure (db, config, logging, identifiers)
```

**Cross-module rules:**
- Modules own domain rules, application use cases, persistence, transport adapters
- No private cross-module imports or direct table mutations
- Cross-module interactions via public application interfaces
- Synchronous calls for strong consistency; transactional outbox for reliable async work
- No Kafka, no standalone microservices initially

---

## 4. Database Design Plan

### Current Schema (Migrations 00001-00002)
```sql
-- identity.users: id, status, created_at
-- identity.sessions: id, user_id, token_hash, created_at, expires_at, revoked_at
-- tenancy.schools: id, display_name, timezone, status, created_at
-- tenancy.memberships: school_id, user_id, role, status, created_at, revoked_at
-- audit.events: id, school_id, actor_user_id, event_type, subject_id, request_id, occurred_at
-- platform.schema_version: version
```

### Upcoming Aggregate Boundaries & Tables (Per Delivery Plan)

| Module | Aggregate Roots | Key Tables | Constraints |
|--------|----------------|------------|-------------|
| **academics** | AcademicSession, Term, Grade, Subject | academic_sessions, terms, grades, subjects, curricula, grading_policies | Versioned grading policies; term/session ordering |
| **students** | Student, Enrolment | students, enrolments, student_documents | Admission number unique per school; enrolment history immutable |
| **guardians** | Guardian, GuardianStudentLink | guardians, guardian_students | Verified links; custody restrictions; communication prefs |
| **staff** | Staff, Assignment | staff, staff_assignments | Active assignment required for class operations |
| **attendance** | AttendanceSession, AttendanceRecord | attendance_sessions, attendance_records | Class-scoped; separate from clocking |
| **clocking** | CardCredential, GateStation, ClockEvent | card_credentials, gate_stations, clock_events | Revocable credentials; authenticated readers; state machine |
| **examinations** | QuestionBank, QuestionVersion, Test, Attempt | question_banks, question_versions, tests, test_questions, exam_attempts, answers | Immutable published versions; server-authoritative timer |
| **results** | GradeEntry, ResultPublication | grade_entries, result_publications, report_cards | Approval required; auditable corrections |
| **finance** | Invoice, Payment, Allocation | invoices, payments, allocations, fee_schedules | NUMERIC money; idempotent webhook handling |
| **messaging** | Conversation, Message | conversations, messages, moderation_actions | School/class-scoped; nursery/primary DMs disabled |
| **video** | Lesson, ProcessingJob | lessons, lesson_processing_jobs, playback_grants | Time-limited grants; school-scoped access |
| **conferencing** | LiveClass, RoomGrant | live_classes, room_grants, recording_consents | SFU integration; short-lived tokens |
| **notifications** | NotificationOutbox | notification_outbox | Unique (event, guardian, channel); delivery status tracking |

**Tenant isolation:** Every tenant-owned table includes `school_id` with composite FKs to parent unique keys. RLS as defense in depth; application authorization mandatory.

---

## 5. API Contracts Strategy

### Current Contract (`backend/api/openapi.yaml`)
- Foundation endpoints only: `/me`, `/me/schools`, `/schools/{id}`, `/session`, `/health/*`
- RFC 9457 problem responses, session cookie auth, CSRF header
- Keyset pagination for school listing

### Contract-First Development Process
1. **Design** OpenAPI for each vertical slice before implementation
2. **Generate** TypeScript types: `npm run generate` in `backend/api/`
3. **Validate** drift check: `npm run check` in CI
4. **Implement** Go handlers against contract
5. **Test** contract conformance in integration tests

### Endpoint Patterns (Per Backend DEVELOPMENT.md)
```
POST   /api/v1/schools/{schoolId}/clock-events
GET    /api/v1/schools/{schoolId}/students/{studentId}/clock-events
POST   /api/v1/schools/{schoolId}/exams
POST   /api/v1/schools/{schoolId}/exams/{examId}/publish
POST   /api/v1/schools/{schoolId}/exam-attempts/{attemptId}/answers
POST   /api/v1/schools/{schoolId}/exam-attempts/{attemptId}/submit
GET    /api/v1/schools/{schoolId}/conversations
POST   /api/v1/schools/{schoolId}/video-rooms/{roomId}/join-token
```

**All endpoints require:** authentication, authorization, tenant context, validation, RFC 9457 errors, pagination/filtering where appropriate, idempotency for mutations, audit events.

---

## 6. Authentication & Authorization Design

### Current (Foundation)
- Opaque session tokens (32-byte random), SHA-256 digest stored
- HttpOnly `__Host-schoolos_session` cookie (Secure, SameSite=Lax)
- Session max 8 hours, database-authoritative expiry
- CSRF token derived from session token (domain-separated)
- RLS + application checks: active user, unexpired session, active school, active membership

### Required for Production Identity (R1b)
| Feature | Requirement |
|---------|-------------|
| User registration/onboarding | Email verification, account activation, approved policy |
| Login | Argon2id password hashing, rate limiting, login challenges |
| Privileged MFA | TOTP for admin/finance roles; enrollment, recovery codes |
| Account recovery | Verified email + recovery codes; no universal "forgot password" |
| Administrator bootstrap | Secure initial provisioning workflow with audit |
| Session rotation | Refresh strategy without exposing tokens to browser storage |
| Rate limiting | Per-account/device/IP; ingress limits at reverse proxy |

**Authorization Model:**
- Roles: `school_admin`, `academic_officer`, `teacher`, `finance_officer`, `gate_officer`, `student`, `guardian`, `safeguarding_moderator`
- One role per membership (multi-role additive later)
- Resource-level checks: teacher → assigned classes; guardian → verified children; gate_officer → clocking only
- No generic admin bypass for student messages, recordings, health data

---

## 7. Privacy & Child-Safety Controls

### Engineering Requirements (Per PRIVACY_COMPLIANCE.md & AGENTS.md)
| Control | Implementation |
|---------|----------------|
| Data minimization | Only collect fields with documented purpose & lawful basis |
| Guardian verification | Explicit verification workflow; custody exception handling |
| Age-tier policies | Nursery/primary: no private messaging; Secondary: DMs require safeguarding approval |
| Retention | Event-based triggers per record type; no universal duration |
| Access restrictions | RLS + application checks; no cross-school leakage |
| Audit | Privileged changes, result publication, card issuance, gate corrections, moderation |
| DPIA assessment | Required before gate tracking, large-scale children's data, recordings, profiling |
| Third-party review | Email, SMS, media, payment providers need DPA, transfer safeguards, incident notification |

### Child-Safety Invariants (Locked in AGENTS.md)
- Card scan ≠ physical presence; only verified gate events trigger guardian notifications
- Classroom attendance ≠ gate clocking (separate modules, separate status)
- No student access to another student's data without explicit policy
- Nursery/primary private messaging disabled by default
- Secondary DMs require safeguarding approval + moderation
- CBT: immutable published versions, server timers, deterministic objective grading
- Recordings/messages/guardian relations/location events: restrictive access, retention, age-appropriate safeguarding

---

## 8. Frontend Architecture

### ADR 0002 Decision (Proposed)
- **Framework:** React + TypeScript, React Router (SPA), Vite
- **State:** TanStack Query for server state; hooks/context for UI state; Zustand/Redux only with justification
- **API Layer:** Centralized typed client from OpenAPI; same-origin credentials; AbortSignal; problem responses
- **Caching:** Keys include `['school', schoolId, ...]`; clear on school switch/logout
- **Auth:** Server-managed HttpOnly cookies; CSRF in memory via `/me`; no tokens in localStorage
- **Components:** shadcn/ui + Tailwind CSS (proposed); accessible, feature-oriented

### Design System Requirements (DESIGN_SYSTEM.md)
- **Tokens:** 4px spacing base; accessible sans-serif; tabular numerals for finance/timers; ≤8px radii; semantic color tokens; WCAG 2.2 AA
- **Layouts:** Collapsible sidebar (desktop); adaptive nav (tablet); bottom nav/compact menu (mobile); breakpoints at 360/768/1280/1440px
- **Components:** Buttons, forms, dialogs, tables, cards, status displays, feedback, skeletons, charts — all with anatomy, variants, accessibility specs
- **Key Screens:** Gate scanning (large controls, verification states), Guardian timeline (verified events only), CBT builder/player, Gradebook, Class messaging, Video library, Finance

### Visual Quality Gates (DESIGN_SYSTEM.md §13, §15.10)
- No nested cards, no decorative heroes on dashboards, no color-only safety status
- Lucide icons for actions; explicit text labels for critical states
- Real-browser verification: Playwright screenshots at mobile/desktop; check overflow, clipping, hydration errors, layout shifts

---

## 9. Milestone-Based Implementation Roadmap

### R0 — Discovery & Architecture (Current)
- [x] Read all documentation, identify conflicts
- [x] Analyze PRD, define module boundaries, database plan, API contracts
- [x] Document authentication, privacy, frontend architecture
- [ ] **This analysis document completes R0**

### R1a — Backend Foundation (✅ Mostly Complete)
- [x] Go bootstrap, config, database, migrations
- [x] Session validation, school reads, audited logout
- [x] RLS, migration safety, CI-ready test infrastructure
- [ ] **Remaining:** CI pipeline (GitHub Actions), dependency scanning, `go vet`/`race` in CI

### R1b — Complete Identity (Next Major Milestone)
| Task | Description | Gates |
|------|-------------|-------|
| 1. Login contract design | Define registration, login, verification, MFA, recovery flows; threat model | Privacy, Security |
| 2. Additive migrations | users.email, password_credentials, email_verifications, login_challenges, totp_secrets, recovery_codes, email_outbox, auth_rate_limits, bootstrap_state, audit.identity_events | Backend, Security |
| 3. Identity module routes | POST /signup, POST /login, POST /verify-email, POST /mfa/enroll, POST /recovery | Backend, Security, API |
| 4. Worker service | `cmd/worker` for email outbox; lease-based claiming; retry/backoff; idempotency keys | Backend, Security |
| 5. Operator bootstrap | Secure initial admin provisioning (CLI or seeded migration with audit) | Security, Privacy |
| 6. Integration tests | Abuse/replay/lockout/recovery; cross-school negatives; rate limit; MFA replay | Backend, Security |
| 7. OpenAPI + types sync | Update contract; generate frontend types; verify clean regeneration | API, Frontend |

### R1c — First Full-Stack Slice (School Selection)
| Task | Description | Gates |
|------|-------------|-------|
| 1. Frontend bootstrap | React + Vite + Router + TanStack Query + shadcn/ui + Tailwind | Frontend, UI/UX |
| 2. Auth integration | Login page, session handling, CSRF fetch, logout, route guards | Frontend, Security |
| 3. School chooser | List authorized schools, select, switch, logout journey | Frontend, UI/UX, Privacy |
| 4. School profile | Authorized school read with loading/error/empty states | Frontend, UI/UX |
| 5. Cache isolation tests | Tenant switch clears sensitive state; late responses handled | Frontend, Privacy |
| 6. Accessibility/visual QA | Keyboard, contrast, 200% zoom, Playwright mobile/desktop screenshots | UI/UX, Privacy |

### R1d — Core School Slices
| Slice | Modules | Key Deliverables |
|-------|---------|------------------|
| Academic Structure | academics | Sessions, terms, grades, arms, subjects, timetables, versioned grading policies |
| Admissions & Students | admissions, students | Applications, offers, enrolment, profiles, guardian links, class allocation, progression history |
| Guardians | guardians | Verified links, custody, communication preferences, consent where required |
| Staff | staff | Teacher profiles, class/subject assignments, authorization by active responsibility |

**Each slice requires:** schema + migrations, module interfaces, API contracts, resource-level auth, negative tests, OpenAPI sync, frontend journeys, UI/UX review.

### R2 — Safety & Assessment MVP
| Feature | Modules | Critical Requirements |
|---------|---------|----------------------|
| Classroom Attendance | attendance | Separate from clocking; term summaries; corrections |
| Gate Clocking | clocking | Verified events, card credentials, reader auth, state machine, idempotency, offline queue (deferred) |
| Guardian Notifications | notifications + clocking | Transactional outbox, email worker, delivery tracking, opt-in/preferences, minimal PII in messages |
| CBT | examinations | Question bank, versioning, scheduling, secure attempts, server timer, autosave, deterministic + manual grading |
| Results | results | Gradebook, approval workflow, publication, report cards, nursery observations |

### R3 — Learning Community
| Feature | Modules | Critical Requirements |
|---------|---------|----------------------|
| Recorded Lessons | video | Teacher upload, transcoding, approval, time-limited playback grants, school-scoped |
| Teacher Q&A | messaging | Class/subject channels, moderation, reporting, age-gated (nursery/primary: no DMs) |
| Moderated Class Chat | messaging | School-scoped, teacher moderators, safeguarding escalation, retention |

### R4 — Interactive Learning
| Feature | Modules | Critical Requirements |
|---------|---------|----------------------|
| Live Video Conferencing | conferencing + video | SFU provider (LiveKit), room grants, moderation, recording consent, operational load tests |

### Finance — Scoped Increment (Sequence per Delivery Plan)
- Manual ledger first or approved provider; exact money, idempotent webhooks, reconciliation, receipts

### Pilot Hardening
- Security review, privacy assessment, DPIA, load testing, accessibility audit, disaster recovery rehearsal, monitoring, legal/governance approval

---

## 10. Five Quality Gates Per Slice

| Gate | Verification Evidence |
|------|----------------------|
| **1. Backend Engineering** | Module boundaries respected; schema constraints; transaction safety; API correctness; error handling; unit/integration/race tests pass |
| **2. Application Security** | Auth/authorization/tenant isolation tested; input validation; secrets management; negative tests (cross-school, revoked, escalation); threat scenarios exercised |
| **3. Frontend Engineering** | Type safety; real API integration; TanStack Query lifecycle; error/loading/empty states; component/integration tests; tenant cache isolation |
| **4. UI/UX Quality** | Design system compliance; visual consistency; WCAG 2.2 AA; usability; functional interactions; real-browser mobile/desktop screenshots; no console errors |
| **5. Privacy/Child Protection** | Processing purpose documented; lawful basis justified; data minimization; authorized access only; retention policy defined; third-party review; safeguarding controls; DPIA where required |

**Do not mark a gate passed without executed verification evidence.**

---

## 11. Immediate Next Steps (R1b — Complete Identity)

### Priority 1: Design Login Contract (This Week)
1. Define registration flow: email → verification → activation → session
2. Define login flow: email + password → challenge → MFA (if enrolled) → session
3. Define recovery flow: email → recovery code → password reset → session rotation
4. Document lawful basis for email/password/MFA data; retention schedule
5. Review with privacy/security stakeholders

### Priority 2: Additive Migrations (Week 2)
1. Create migration 00003_identity_auth.sql (based on draft, with fixes from IDENTITY_AUTH_REVIEW.md)
2. Fix: separate verification token for activation vs operator disable
3. Fix: GRANT UPDATE(status) for email verification activation
4. Add worker role `schoolos_worker` and email_outbox grants
5. Test migration up/down/up on disposable `_test` database

### Priority 3: Identity Module Implementation (Weeks 2-3)
1. `identity.Service` methods: `Signup`, `Login`, `VerifyEmail`, `CreateSession`, `EnrollMFA`, `VerifyMFA`, `GenerateRecoveryCodes`, `RecoverAccount`
2. Rate limiting: `auth_rate_limits` table with per-action windows
3. Password hashing: Argon2id via `golang.org/x/crypto/argon2`
4. TOTP: `github.com/pquerna/otp` for secret generation/verification
5. Email outbox: transactional enqueue from identity module; worker processes separately

### Priority 4: Worker Service (Week 3)
1. `cmd/worker/main.go`: email outbox processor with lease claiming
2. Exponential backoff with jitter; max attempts; dead-letter status
3. Idempotency keys prevent duplicate sends
4. Separate `schoolos_worker` database login (no API credentials)

### Priority 5: Operator Bootstrap (Week 3)
1. CLI command or seeded migration for first platform operator
2. Creates user, pending status, sends verification email, bootstraps school
3. Audit event `identity.admin_bootstrapped` with restricted access

### Priority 6: Tests & Contract Sync (Week 4)
1. Integration tests: signup/login/verify/MFA/recovery/rate-limit/replay
2. Negative tests: cross-school, revoked membership, expired sessions, MFA replay
3. Update OpenAPI with new endpoints; generate types; verify frontend compile

---

## 12. Risks & Open Decisions Requiring Resolution

| Risk/Decision | Impact | Owner | Target Resolution |
|---------------|--------|-------|-------------------|
| Campus model (nested vs independent) | Schema, authorization, UI navigation | Product/Architecture | Before R1d (academics) |
| ID card hardware (NFC/RFID vs barcode/QR) | Clocking module, reader integration | Product/Ops | Before R2 (clocking) |
| Guardian notification policy (which guardians, which events) | Notifications module, privacy | Product/Legal | Before R2 (notifications) |
| Guardian verification & custody workflow | Guardians module, admissions | Product/Legal | Before R1d (guardians) |
| Secondary DM safeguarding approval process | Messaging module | Product/Legal/Safeguarding | Before R3 (messaging) |
| Live conferencing provider (LiveKit vs self-hosted) | Conferencing module, costs, residency | Architecture/Ops | Before R4 |
| CBT timing/reconnect/retake policies | Examinations module | Product/Academic | Before R2 (CBT) |
| Payment provider integration (manual vs gateway) | Finance module, regulatory | Product/Finance/Legal | Before Finance increment |
| Retention schedules for all record types | All modules, privacy compliance | Legal/Privacy | Before Pilot Hardening |
| Design token approval (colors, typography, radii) | UI/UX consistency | Design/Product | Before R1c (frontend) |

---

## 13. Commands to Execute Next

### Backend (from `backend/`)
```powershell
# Verify current foundation
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build ./...

# Integration tests (requires TEST_ADMIN_DATABASE_URL, TEST_DATABASE_URL)
go test -tags=integration ./... -count=1
go test -race -tags=integration ./... -count=1
```

### Contract Tooling (from `backend/api/`)
```powershell
npm.cmd ci
npm.cmd run generate
npm.cmd run check
```

### Frontend (when scaffolded)
```powershell
# From frontend/
npm ci
npm run dev
npm run test
npm run lint
npm run typecheck
```

---

## 14. Conclusion

The repository has a **solid, verified backend foundation** (R0/R1a complete) with:
- Proper modular monolith structure
- Secure session-based authentication (validation only)
- Tenant isolation via RLS + application checks
- Comprehensive integration tests proving cross-school denial, revocation, concurrency
- Authoritative OpenAPI contract with generated TypeScript types

**Next milestone (R1b)** requires designing and implementing the complete production identity system: registration, login, MFA, recovery, operator bootstrap, and email worker — all with privacy/security review, negative tests, and contract synchronization.

**No frontend runtime exists yet.** The React application will be bootstrapped in R1c after production identity is complete.

All architectural decisions are documented in ADRs. Module boundaries, database ownership, API patterns, and privacy controls are established. The roadmap sequences work to deliver complete, tested vertical slices rather than partial horizontal layers.

**Ready to begin R1b — Complete Identity implementation.**