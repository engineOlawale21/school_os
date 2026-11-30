# Engineering review — 2026-10-23

## Scope and conclusion

Reviewed all five files present at the start: AGENTS.md, docs/PRD.md, backend/DEVELOPMENT.md, frontend/DEVELOPMENT.md and docs/ui-ux/DESIGN_SYSTEM.md. The standards provide a sound engineering baseline, but implementation compliance cannot be established: this workspace has no source code, manifests, migrations, tests, API contract or CI. This is a specification review, not a security certification or runtime audit.

## Findings and disposition

| Priority | Evidence | Finding and action |
| --- | --- | --- |
| High — fixed | PRD section 12 versus AGENTS.md locked decisions | Stale Nuxt/Vue instructions contradicted React. Aligned with React/TypeScript; framework choice remains pending ADR. |
| High — fixed | Backend section 6, frontend section 6, design section 7.8, PRD invariants versus AGENTS.md | Messaging language could imply exceptions for younger pupils. Made nursery/primary private messaging prohibition explicit; secondary messaging requires approval and moderation. |
| Medium — fixed | PRD section 12 versus backend sections 3 and 11 | Conflicting OpenAPI locations risked contract drift. Standardized the planned location as backend/api/openapi.yaml and identified absent artifacts as planned. |
| Medium — fixed | PRD sections 2 and 8 | Empty sections obscured existing scope and non-functional tables. Added pointers to Appendix A without inventing requirements. |
| Medium — open | PRD Appendix A scope table and release table | Live conferencing is labeled Phase 2 in scope but R4 in the roadmap. Product owner should select one release vocabulary and explicitly define the pilot's media requirements before delivery. No release policy changed in this review. |
| Readiness gap | No docs/adr/ or approved decision records | Resolve frontend framework, session/revocation model, tenant/campus scope and migration tooling before dependent implementation. Record alternatives, tradeoffs and approval; do not treat proposals as accepted. |
| Readiness gap | No application, contract, migrations or tests | Module ownership, tenant constraints/RLS, transactional integrity, authorization and safeguarding are requirements only. Verify them through implementation and negative tests before claiming compliance. |
| Readiness gap | No CI, dependency manifests or operational runbooks | Add pinned tooling, reproducible builds, generated-client checks, dependency/security checks, backup/restore verification and operational recovery procedures with the first relevant increment. Define recovery objectives with stakeholders. |
| Readiness gap | PRD section 10 and design sections 4/12 | Retention, guardian verification, custody exceptions, CBT policies and design tokens remain unresolved. Obtain accountable decisions before affected features ship. |

## Recommended implementation sequence

1. Resolve the decisions needed for tenancy and identity, document the threat model and propose schema/migration strategy before code changes.
2. Deliver one complete Go/PostgreSQL/React increment with school membership and resource authorization, least-privilege RLS, API contract and generated client, plus cross-school and revoked-membership negative tests.
3. Add actual setup commands and CI for formatting, lint/type checks, build, unit/integration tests and applicable race tests. Exercise database connection reuse and in-flight frontend tenant switches.
4. Deliver further modules incrementally. Gate financial, exam and verified-entry workflows on transaction, idempotency, concurrency and audit tests; exercise outbox failure/retry paths.
5. Before pilot, verify restore/recovery, retention enforcement, safeguarding escalation, accessibility and real-browser core journeys. Record executed evidence and unresolved risks.

## Verification record

- `rg --files --hidden`: passed; enumerated the original five documentation files.
- `Get-Content -Encoding utf8 ...` and targeted `rg -n` searches: passed; inspected requirements, development and design rules and conflicting references.
- `git status --short`: failed because this directory is not a Git repository. No Git diff/history review was possible.
- Documentation assertions after edits: see the executed review check reported with this change; verifies source links, React wording, contract path and messaging constraints.
- Go build/vet/tests/race tests, frontend lint/typecheck/tests, database/RLS tests, OpenAPI generation and browser/accessibility QA: not run because their implementation and configuration do not exist.

No framework, schema, service or dependency was introduced by this review. Runtime engineering compliance remains unverified until executable code and evidence exist.
