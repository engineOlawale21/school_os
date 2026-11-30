# SchoolOS Intelligence — React Frontend Development Guide

**Status:** Proposed | **Frontend:** React + TypeScript | **Framework decision:** React is approved; Next.js vs React Router/Vite remains an ADR choice. **Do not use Nuxt or Vue.**

## 1. Purpose

Implement modern, reliable, accessible school administration, teacher, guardian and student interfaces on top of the Go backend. Read `../docs/PRD.md`, `../AGENTS.md`, approved screen PRDs and `../docs/ui-ux/DESIGN_SYSTEM.md` before designing screens. Visual requirements and frontend engineering standards are separate but both mandatory.

## 2. Proposed tools and framework decision

- React with strict TypeScript, current stable maintained releases at implementation time.
- Framework: **choose with ADR**. Next.js is useful if server-side BFF/session handling is needed; React Router + Vite is viable for an SPA. Do not lock in until authentication, SEO and deployment needs are understood.
- TanStack Query for server data, typed OpenAPI client, react-hook-form with Zod where justified, accessible components (shadcn/ui + Tailwind CSS proposed), Vitest/React Testing Library, Playwright.
- Avoid unnecessary global state managers; use hooks/context for modest UI state, and introduce Zustand/Redux only with justification.

## 3. Proposed feature layout

```text
frontend/
├── src/
│   ├── app/                  # app composition/routing (framework dependent)
│   ├── features/
│   │   ├── auth/             ├── schools/
│   │   ├── admissions/       ├── students/
│   │   ├── guardians/        ├── academics/
│   │   ├── attendance/       ├── clocking/
│   │   ├── examinations/     ├── results/
│   │   ├── finance/          ├── messaging/
│   │   ├── video/            └── notifications/
│   ├── shared/components/
│   ├── shared/lib/api/
│   ├── shared/hooks/
│   └── types/generated/
├── tests/
├── README.md
└── DEVELOPMENT.md
```

Adapt to the chosen React framework; never scaffold all empty features up front.

## 4. API design and data boundaries

- OpenAPI document from backend is authoritative; generate TypeScript types, avoid manual drifting DTO definitions and don't invent unsupported endpoints.
- A single HTTP client handles base URL, credentials, scoped school context, timeouts, cancellation and normalized errors; React components call feature services/hooks, not ad-hoc `fetch` across pages.
- School-scoped query keys must include school ID and relevant resource/filters, e.g. `['school', schoolId, 'students', filters]`. Reset sensitive client state and cancel/invalidate old-school queries on school switching/logout.
- Handle 401 authentication expiry, 403 forbidden, 404 missing, 409 conflict, 422 field errors, 429 retry guidance and 5xx safely according to real server contracts.
- No automatic retry on exam finalization, attendance clocking, fee payments or other non-idempotent writes unless backend contract establishes safe idempotency.
- Use optimistic UI only on safe reversible interactions; never show a gate check-in, exam submission, published result or payment as complete before server confirmation.
- Date/time is server-authoritative; present school timezone clearly. Treat money as decimal strings/integer minor units, not JS float calculations for totals.

## 5. Authentication and authorization

Choose and ADR-document browser session design with the Go backend. Prefer secure server-managed HttpOnly cookies/BFF where appropriate, with CSRF protection; never persist refresh tokens in localStorage. Frontend route guards are usability only; backend enforces membership, school and resource-level permissions. Display only permitted navigation and actions; handle role changes and revoked sessions.

## 6. Feature-specific experiences

**Gate check-in (staff):** clear scanner status, student identity verification, entry/exit selection controlled by workflow, duplicate/revoked/unrecognized card states, offline state only when supported, audit correction controls. Never tell a parent “arrived” based solely on raw card scan.

**Guardian portal:** linked children only, clear verified arrival/departure timestamps, notification delivery state where available, attendance distinct from gate status, invoices and published results; accessible help for disputed records.

**CBT student:** explicit instructions, eligibility, server-sourced deadline, autosave acknowledgement, connectivity loss/recovery, review unanswered questions, submit confirmation, no client-side trusted marking. **CBT teacher:** question version management, scheduling, attempt monitoring, grading/review and controlled publication.

**Student chat/Q&A:** age-scoped rooms, moderated class channels, mute/report/block where policy enables, permission revocation, safe attachments; no open student directory. Nursery/primary private messaging is disabled; secondary private messaging requires safeguarding approval and moderation.

**Video lessons/conferencing:** protected playback, upload processing/approval, subtitles where available, live-room join checks, teacher moderation, camera/microphone state, clear recording/consent indications. Media token issuance is backend-controlled.

**Finance:** clear fee invoices, amount allocation, transaction state, receipts and error recovery. Do not render financial success before verification.

## 7. Engineering rules

- Strict TypeScript, typed props, no unreviewed `any`, feature boundaries, focused React components and reusable hooks.
- Accessible error/loading/empty/success states for every major screen; keyboard and screen reader support.
- No hardcoded role permissions, unscoped cached student data, raw HTML from messages, secret-bearing client config or unsupported API assumptions.
- Use pagination/virtualization for large student, message and exam lists; lazy-load heavy conferencing/video interfaces.
- Secure file uploads; validate types/sizes, rely on server authorization and use expiring grants.
- Support reduced-motion, responsive tables, usable low-bandwidth states and age-appropriate interfaces.

## 8. Testing and acceptance

- Typecheck, lint, unit and component tests in CI; Playwright E2E for core journeys.
- Test tenant switch while requests are in flight; guardian trying unrelated child's records; teacher crossing class scope; expired session; exam reconnect/finalize; duplicate scan; chat moderation; permission changes; blocked video room join.
- Use mocked API only for fast component tests; contract/integration E2E must run against a real compatible test backend.
- Record test results rather than asserting unrun tests succeeded.

## 9. UI/UX boundary and visual quality

The **visual standard** lives in `../docs/ui-ux/DESIGN_SYSTEM.md`; this guide defines *how* to implement it. The design system includes palette, typography, spacing, components, responsive layouts, information density, motion and accessibility. Meet WCAG 2.2 AA where applicable. Avoid generic template dashboards or visual polish that obscures crucial school safety, exam or financial status.

## 10. README and done criteria

Once bootstrapped, document exact package manager, Node LTS/version, scripts, environment variables, local start, generated OpenAPI client workflow, testing and deployment in `frontend/README.md`. Do not invent commands before scaffold exists.

A feature is complete when it satisfies PRD acceptance, secure permissions, API contract, school isolation, loading/error flows, accessibility, visual QA, responsive checks, tests and documentation. No AI/ML dependency for MVP workflows.
