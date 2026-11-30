# SchoolOS Intelligence — Product Requirements Document

**Version:** 3.0 (Go + React) | **Status:** Draft for validation | **Market:** Nursery, primary and secondary schools (Nigeria first)

**Architecture decision:** Go modular monolith with transactionally reliable events and workers; React + TypeScript frontend. **AI/ML is optional and not needed for the MVP.**

> This PRD consolidates the earlier SchoolOS v2 modules and updates the frontend from Nuxt to React. Product scope, policy choices and roadmap remain proposed until school-user validation.


## 1. Executive summary

SchoolOS Intelligence is a secure, multi-school operating platform combining administration, academics, computer-based testing, recorded and live classes, moderated communication, fee management, and independently verified student entry/exit alerts for guardians. It serves nursery, primary and secondary schools while preserving the different policies of each level.

Primary product promise: a trusted, auditable connection between school, teacher, learner and guardian. Success depends on reliable workflows and safeguards, not artificial intelligence.


## 2. Scope and product decisions

See Appendix A's scope table for initial and deferred capabilities, and Section 10 for unresolved product decisions. These are proposed requirements, not implemented features.


## 3. Personas, access and safeguarding

Student communication must be age-gated: nursery and primary students use teacher-moderated spaces only by default. Secondary-student direct messaging is a separate policy decision and must not ship automatically. Guardian links, student identities, video recordings and message records require documented retention and privacy policies.


## 4. Functional modules and acceptance criteria


### M01 Tenancy and campus management

Requirements: School registration, campuses, branding, subscriptions, academic settings, tenant-scoped configuration.

Acceptance: Two schools cannot read or mutate one another’s records; platform support access is separately authorized and audited. A person may have multiple memberships, roles and permissions across schools, and selecting a school in the client never grants access by itself.


### M02 Identity and authorization

Requirements: A global user identity with independent school-scoped memberships and role assignments; secure invitation-based provisioning for operators and school-managed users; guardian self-registration with school-approved child relationships; student records separate from login accounts; MFA, account lifecycle, password recovery and revocable sessions.

Requirements: Invitations are securely tokenized, bound to one school, verified email and assigned role, revocable, single-use, auditable and expire after 72 hours by default. School membership does not imply access to every resource. Role-based permissions are school-scoped and combined with resource-level ownership, assignment and relationship checks.

Account policy: Public general/operator signup is disabled. Operators and school-managed users are provisioned by an authorized operator or school administrator. Guardians may self-register, verify their email and request a relationship to a child; the school must approve that relationship before any child data is visible. A guardian may have multiple children and a child may have multiple authorized guardians. Students are school records independent of login identities; individual student accounts are linked only where age and school policy permit.

MFA policy: MFA is required for school administrator, academic officer, finance officer, safeguarding moderator, teacher, student and guardian accounts before a full session is issued. An administrator authorizes/provisions enrollment before the user's first full login. The administrator must not learn or retain the user's authenticator secret. Gate officer is not in this initial mandatory role list; sensitive gate permissions remain subject to a separate step-up/supervision decision.

Acceptance:
- Every protected request revalidates the active global account, selected school's active membership, effective role permissions and resource-level authorization. A school switch is a new authorization decision.
- Revoking or suspending a membership immediately denies access to that school without deleting historical records; global suspension revokes all sessions.
- An invitation cannot be accepted by a different email, school or role, after expiry or revocation, or more than once.
- A pending guardian relationship grants no student access. Only an authorized school approval grants the scoped relationship; revocation immediately removes access.
- Student records, account links, guardian relationships and transfers preserve history and cannot be inferred from a client-supplied ID.
- A user requiring MFA cannot receive a full session until the required MFA factor is verified. Recovery and MFA lifecycle changes are authorized, rate-limited and audited.


### M03 Academic structure

Requirements: Sessions, terms, nursery/primary/secondary levels, grades, arms, subjects, timetables, curricula and versioned grading policies.

Acceptance: A published grading policy cannot silently alter previously approved results.


### M04 Admissions and student lifecycle

Requirements: Applications, offers, enrolment, student profiles, guardian relationships, class allocation, transfers, progression.

Acceptance: Enrolment history is not overwritten by promotion; duplicate applications can be reviewed. A transfer preserves the sending school's historical record and creates an explicitly authorized receiving-school record; it does not silently move or expose the original tenant's data.


### M05 Staff and assignments

Requirements: Teacher profiles, class/subject assignments, authorization based on active responsibility.

Acceptance: A teacher cannot publish or change marks outside assigned scope.


### M06 Attendance

Requirements: Class attendance, lateness, absence reasons, corrections, term summaries. Keep classroom attendance separate from gate-entry verification.

Acceptance: A classroom attendance mark alone cannot trigger a verified school-arrival claim.


### M07 Student ID cards and access events

Requirements: Issue, bind, activate, replace, revoke cards. Scan reader token, resolve card, verify at gate, store direction and operator/station.

Acceptance: Revoked card denied; scan replay cannot create extra entry; exit requires rules for current occupancy state.


### M08 Guardian notifications

Requirements: Email on verified entry and exit; templates, opt-in/consent as applicable, preferences, queue, delivery tracking, retries, failure handling.

Acceptance: Arrival event commits even if email fails; each guardian receives at most one logical notification per event/channel.


### M09 Tests and CBT

Requirements: Teacher question bank, MCQ/true-false/short-answer/essay, test scheduling, assignment, secure attempt, timer, submission, grading.

Acceptance: Autoscore only deterministic supported types; essays require human marking; each attempt obeys published test policy.


### M10 Assessments, results and report cards

Requirements: Continuous assessment weights, gradebook, reviewed publication, versions, downloadable reports, nursery observation reports.

Acceptance: Published results require approval; corrections create auditable revisions.


### M11 Recorded lesson streaming

Requirements: Teacher upload, transcoding status, media metadata, lesson-to-class mapping, approval, authorization, progress.

Acceptance: Playback grants are time-limited and scoped to eligible learners; a user in another school cannot stream a lesson.


### M12 Live video conferencing

Requirements: Schedule online classes, moderated room admission, audio/video, screen-share, participant controls, optional recording and consent.

Acceptance: Only authorized participants can join; teacher can remove/mute participants; recordings protected by policy.


### M13 Student chat and teacher Q&A

Requirements: Moderated class channels, subject discussions, lesson threads, student questions, teacher answers, reporting/blocking.

Acceptance: A student cannot access unrelated class channels; moderators can investigate reports with auditable actions.


### M14 School fees

Requirements: Term billing, family account, discounts, instalments, receipts, payment gateway callback verification and reconciliation.

Acceptance: Duplicate gateway callbacks never issue duplicate credits; invoices and allocations use exact money.


### M15 Audit and analytics

Requirements: Operation audit events, school dashboards, permitted exports, attendance trends, exam status, fee reconciliation.

Acceptance: Reports honor permissions and cannot leak data across tenants.


### M16 AI-assisted insights (optional)

Requirements: Teacher-reviewed learning suggestions and aggregate trends only after adequate evidence, testing and governance.

Acceptance: No autonomous punitive decisions about minors; human review and reason explanations required.


## 5. Detailed journey — entry/exit clocking

School provisions a gate station and registers a card identifier to an enrolled student; the identifier is opaque and revocable.

Student presents an RFID/NFC card or approved barcode/QR ID to a trusted reader. A card alone does not establish real physical presence.

Gate officer or suitably protected entrance equipment validates direction, active enrollment, station and scan freshness; staff-assisted verification is MVP default.

API uses a unique event/idempotency key, enforces state transitions, commits a verification event plus notification-outbox rows atomically.

Worker sends a minimal email to guardians permitted for that student and event, recording accepted/delivered/failed statuses separately.

Exit scan similarly verifies departure and generates a distinct check-out notification. Repeated, accidental or disputed scans require auditable correction and alert suppression/reissue rules.

If internet is unavailable, reader queue stores signed, timestamped events with secure replay handling; offline gate support is deferred until validated.

Security decision: the initial product should not claim a child “definitely entered/left” solely because a card was scanned. Guardian messages state “checked in/out and verified by [approved method]”; schools must define physical supervision and emergency exception policies.


## 6. Detailed journey — online test

Teacher selects assigned class/subject and creates a draft assessment with duration, availability window, allowed attempts and scoring policy.

Questions are created in a typed bank with possible media attachments and controlled visibility; draft preview and authorized publication follow.

Student accesses only an assigned published test and obtains a server-validated attempt lease/session.

Timer uses authoritative server start/end timestamps; auto-save may retry idempotently and displays network status.

Student submits, or the system finalizes at an explicit timeout policy; answers remain auditable.

MCQ and true/false use deterministic scoring; text/essay questions enter teacher marking workflow.

Teacher reviews and submits results; authorized academic reviewer approves before guardian/student publication.

Online exam anti-cheating measures should be proportionate: question order randomization, attempt policy, access window, server-side timestamps and integrity logs. Do not promise foolproof cheating prevention or require invasive camera surveillance.


## 7. Detailed journey — video and school communication

Teacher uploads recorded lesson, links it to a subject/grade and sends for school-defined approval.

Approved lesson is processed by managed video service and played through short-lived authorized playback grants.

Teacher can schedule a live class; room participant tokens are scoped to a class and session; moderator permissions are enforced.

Students post questions in subject/class discussions; teachers answer, pin and resolve; school moderation rules apply.

Messages are checked against membership, age-tier rules, rate limits and reporting policies. Deleted or moderated material follows retention policy.


## 8. Non-functional and security requirements

See Appendix A's non-functional requirements table and the cross-cutting invariants below. Performance objectives require a defined workload and measured evidence before acceptance.


## 9. Delivery roadmap and release gates

Roadmap timing is deliberately not fixed: school interviews, compliance review, reader procurement and media provider pricing will determine delivery effort.


## 10. Key decisions before implementation

Target school model: independent tenant per school vs group-owned tenants with campuses.

ID card technology: NFC/RFID reader integration vs barcode/QR kiosk; reader identity and physical verification procedure.

Notification policy: which guardians get entry, exit, late-arrival, missing-checkout and correction notices.

Guardian relationship evidence, custody exceptions, approval/appeal workflow and who may revoke access.

Age thresholds and school/legal policy for student login eligibility, guardian consent and age-appropriate access.

Whether gate-officer permissions require MFA or a supervised/step-up verification control; gate officer is excluded from the initial mandatory MFA role list.

Whether nursery and primary pupils may use any chat at all (default: teacher-moderated only).

Secondary school direct messaging approval, safeguarding supervision and retention.

Live conferencing/recording provider, media hosting region, cost and bandwidth assumptions.

CBT timing rules, retakes, offline interruptions, auto-marking limits and exam publication workflows.

Curriculum/versioning and marking scheme by school level.

Payment provider integration and school billing legal/accounting rules.

Privacy, data retention, cross-border processing, safeguarding and local regulatory review.


## 11. Engineering quality and definition of done

Feature PRD and explicit acceptance criteria approved.

Schema and constraints reviewed with safe migrations.

OpenAPI contract defined and generated types synchronized.

Go module boundaries respected; no cross-module direct table mutations.

Authorization, school scoping and sensitive-data protection verified.

Unit, integration and end-to-end happy-path/negative-path tests executed.

UI responsive and accessible, all loading/error/empty states handled.

README, engineering guide, security assumptions and operational runbook updated.

Important product assumptions remain marked unverified until school pilot validation.


## 12. Separate engineering document obligations

Backend: backend/DEVELOPMENT.md governs idiomatic Go, modular monolith, PostgreSQL schema design, RLS, migration safety, REST/OpenAPI, reliable jobs, media integration, WebSockets, hardware check-ins and tests.

Frontend: frontend/DEVELOPMENT.md governs React, TypeScript, typed API clients, TanStack Query, server-side session/BFF evaluation, safe tenant cache keys, CBT interactions, responsive video/chat and E2E testing. Next.js versus React Router/Vite remains an explicit ADR decision.

UI/UX: docs/ui-ux/DESIGN_SYSTEM.md governs modern enterprise visual standards, accessibility, responsive layouts, typography, components, student/teacher/guardian journeys and visual acceptance.

Planned locations (not yet implemented): authoritative API contract at backend/api/openapi.yaml, matching the backend guide; product feature specifications at docs/backend/ and docs/frontend/; architecture records at docs/adr/. Generate frontend client types from that single API contract.


## 13. Final product criteria

The platform is ready for a controlled school pilot when school and child data is segregated, verified gate events reliably notify authorized guardians, teachers can publish and mark CBT tests, results require review, video and chat are appropriately access-controlled, and all critical safety and security tests have passed. AI functionality is explicitly optional.


## Appendix A — Original scope, role, nonfunctional and milestone tables

| In scope (initial target) | Deferred / conditional |
| --- | --- |
| Multi-school onboarding; roles; student/guardian records; classes; staff; attendance | Advanced AI predictions; autonomous student scoring/discipline |
| Teacher-set online tests and objective auto-marking; subjective manual marking | Proctored high-stakes exams with biometric surveillance |
| ID-card reader check-in/check-out with staff verification; email alerts | Automatic physical-presence guarantees from card scan alone |
| Recorded educational videos; controlled video access | Interactive live conferencing (Phase 2) |
| Teacher-led student classroom chat and Q&A | Unrestricted direct messaging for young learners |
| School fees/invoicing/reconciliation; term results and reports | Banking, loans, full payroll and native mobile apps |

| Persona | Typical permissions |
| --- | --- |
| Platform operator | Provision tenants, billing plans, platform support; tightly audited break-glass access |
| School owner / administrator | School setup, staff permissions, academic policies and school reports |
| Principal / academic officer | Class, curriculum, exam and result approval |
| Teacher | School-scoped role; authorized classes: attendance, question banks, tests, marks, lessons, moderated discussions; MFA required |
| Finance officer | Billing, receipts, allocations, reconciliation; no automatic access to private chat |
| Gate officer | Verify ID scan and physical presence; record entry and exit; no access to grades or fees |
| Student | Assigned tests, lessons, class discussions, own approved results; separate student record and age/policy-controlled login; MFA required |
| Guardian | Only approved linked children, fee records, approved grades, verified entry/exit alerts; self-registration does not grant child access; MFA required |
| Safeguarding moderator | Scoped review of reported messages and safety incidents, with audit trails |

| Area | Requirement |
| --- | --- |
| Privacy & child protection | Minimum necessary personal data; verified guardian relationships; age tiers; consent/legal-basis review; secure media and messaging retention |
| Tenant isolation | All school-owned data scoped by school_id, membership and resource ownership; use PostgreSQL RLS as defense in depth if adopted |
| Authorization | Least privilege and object-level checks on tests, chat, videos, gate stations, events, billing and reports |
| Payments | Webhook signatures verified; idempotency and exact money; no assumption that pending transaction means settled |
| Availability | Aim for 99.9% monthly service availability after pilot infrastructure maturity; measure and revise |
| Performance | Pilot objectives: common authenticated GET p95 < 400 ms excluding network/media; gate event commit p95 < 600 ms under defined load |
| Durability | Outbox for reliable alerts; retries, dead-letter handling and audit of failures |
| Media | Managed transcoding, time-limited playback, reasonable upload size; bandwidth/cost controls |
| Accessibility | WCAG 2.2 AA target; low-bandwidth and mobile-first flows; keyboard-capable CBT |
| Data integrity | Versioned grades, immutable event history with corrections, consistent UTC timestamps and school timezone display |
| Security testing | Broken object authorization, school isolation, message attachment safety, exam attempt replays, card cloning/revocation scenarios |

| Release | Functional content | Release gate |
| --- | --- | --- |
| R0 Discovery & architecture | School stakeholder interviews, data model, rules/ADRs, test fixtures, threat model, UI workflows | Approved grading, guardian, ID-card and security policies |
| R1 Core school MVP | Tenancy, identity, academics, admissions, student/guardian records, staff, attendance, basic fees | Cross-tenant tests, student records, financial invariants |
| R2 Safety & assessment MVP | Gate-reader check-in/out, email notifications, teacher CBT, gradebook and result approval | Verified scan workflows, deduplication, end-to-end exam tests |
| R3 Learning community | Recorded videos, teacher Q&A, moderated class chat, guardian portal | Media isolation, moderation escalation, permission testing |
| R4 Interactive teaching | Live video conferencing, richer learner experience, SMS/WhatsApp adapters | Classroom safety, live-session authorization, operational load tests |
| R5 Intelligence & offline | Optional AI insights, offline attendance, advanced finance and school analytics | Independent validation, privacy assessment, conflict resolution tests |


## Engineering delivery boundary

The requirements above define **what** to build. `backend/DEVELOPMENT.md` defines Go engineering practices; `frontend/DEVELOPMENT.md` defines React engineering and API integration; `docs/ui-ux/DESIGN_SYSTEM.md` defines visual quality. `AGENTS.md` binds these documents together.

### Cross-cutting invariants

- Distinguish *card scanned*, *gate check-in verified*, *classroom present*, and *picked up/departed*; a card scan is not proof of physical entry or exit.
- Gate event and outbox notification are persisted atomically; message failure never reverses a true recorded check-in.
- A student card credential is revocable; readers/stations are authenticated; repeated scans and event retries are idempotent.
- CBT uses immutable published exam versions, server-enforced time windows and attempt eligibility; MCQs can be auto-marked, essays require staff grading.
- Messaging is school-bounded and moderated. Nursery and primary student private messaging is disabled; secondary DMs require safeguarding approval and moderation.
- Live conferencing uses approved WebRTC/SFU infrastructure; the application controls rooms, short-lived join grants and recording consent, not raw video forwarding.
- Every student/guardian/teacher API enforces school, membership and resource ownership; audit sensitive access and changes.
- School-managed accounts are invited, not created through public general/operator signup. Invitation tokens are stored as digests, scoped to school/email/role, single-use, revocable, audited and expire after 72 hours by default.
- Guardian registration creates no child access. A school-approved, revocable guardian relationship is required for every child-resource authorization.
- Student records are not login accounts. A school-policy-approved link may associate a student's identity with a login; transfers preserve source-school history and enforce explicit cross-school authorization.
- School selection is context only. Each request must revalidate membership and scoped permissions; if custom school roles are introduced, they cannot exceed the centrally defined permission catalog.
- User and membership suspension, role changes, invitation/relationship decisions, password recovery, MFA changes and session revocation are authorized and audited transactionally.

### Outstanding decisions (must resolve before relevant delivery)

- School is the primary tenant; decide whether campuses are sub-scopes or independent tenants.
- Define the evidence, custody exceptions, appeals and authorized approvers for guardian-child relationship approval. Pending requests must never grant child access.
- Validate the age threshold and legal/school policy for student login eligibility, including consent and age-appropriate access; do not assume one universal threshold.
- Decide whether gate officers need mandatory MFA or a documented step-up/supervision control before receiving permissions to write verified gate events.
- Define the trusted, audited, non-public platform-operator provisioning channel; do not implement public operator bootstrap.
- Define which centrally catalogued permissions school administrators may delegate through custom school roles.
- Card hardware: supervised USB barcode/QR first versus NFC/RFID; select after a real gate pilot.
- Guardian messaging channel priorities and cost model; initial email, SMS/WhatsApp by integration agreement.
- Student communications by age band, supervision policy, reports escalation, and retention.
- CB assessment retry, reconnect, grading and exam integrity policies.
- Provider choice for live conferencing and recorded media, including recording residency/retention.
- Payments: manual ledger first versus direct provider integration and associated regulatory review.
