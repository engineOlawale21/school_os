# Privacy engineering and governance register

Status: Engineering baseline and open decisions, 2026-10-24. This is not a legal
compliance certification, approved privacy notice, or completed DPIA.

## Scope and sources

Nigeria is the initial market. Determine GDPR territorial applicability per school
and processing operation with qualified advice. Apply minimization and privacy by
default as engineering requirements regardless of that determination.

Authoritative starting points: [NDPC's NDP Act publication](https://ndpc.gov.ng/download/nigeria-data-protection-act-2023),
[NDPC 2025 implementation directive](https://ndpc.gov.ng/wp-content/uploads/2025/03/NDP-ACT-GAID-2025-MARCH-20TH.pdf),
and [GDPR official text](https://eur-lex.europa.eu/eli/reg/2016/679/oj/eng).
The directive calls for a documented processing purpose and justification of the
selected lawful basis. Counsel must confirm applicability, current instruments,
exceptions and organizational obligations before pilot processing.

## Current foundation processing inventory

All automated fixtures are synthetic. No production school/child data is needed.
UUIDs remain personal data when linkable to people; they are not anonymization.

| Record | Purpose and minimal fields | Access | Retention decision |
| --- | --- | --- | --- |
| User | Account identifier, status, creation time | Token-scoped identity lookup; own ID returned | Owner/legal review pending; no automated purge |
| Session | Credential digest, user reference, issue/expiry/revocation times | Token-scoped runtime access; raw token never stored/logged | Authentication validity at most 8 hours; storage retention is a separate pending decision |
| Membership | School/user references, one foundation role, active/revoked state and dates | Own membership discovery; resource authorization required for future modules | Preserve authorization history pending approved lifecycle; target multi-role model is proposed in [the tenancy/identity specification](../backend/TENANCY_IDENTITY.md) |
| School | ID, display name, timezone, active/suspended state | Active members only | School closure/archival policy pending |
| Logout audit | Actor/session references, event time/type, generated request ID | Append-only runtime grants; no API audit reads | Security evidence retention/legal holds pending |
| Operational log | Request ID, route template, status, duration | Operators with a defined operational need | Hosting/log-access and retention decisions pending |

Controller/processor allocation and lawful basis are **unapproved**, not inferred
from the existence of a school contract. A possible school-controller/platform-
processor arrangement requires validation; platform account/security purposes
may need separate analysis. Identify accountable school and platform owners,
document purposes and bases, and execute applicable agreements before real data.

No email provider, analytics service, media processor, payment processor or child
data transfer is integrated in the foundation. Development dependency registries
receive dependency requests, not application records. Hosting/subprocessor region,
backup location and transfer assessments remain deployment decisions.

## Feature privacy record required before delivery

For each feature record purpose; data fields and subjects; controller/processor
roles; justified lawful basis; access by role/resource; retention trigger, duration,
exceptions and disposal; recipients; hosting/transfers; rights handling; risk
assessment; safeguards; accountable approver; and evidence of tests. Unresolved
items must remain visible and block affected production processing.

Do not collect health data, photographs, precise location or biometrics just to
complete a generic student form. Guardian links require verification and custody/
restriction handling. Where consent is required, record the notice/version,
purpose, verified authority, decision and withdrawal; do not select consent as a
universal lawful basis. No such consent workflow exists yet.

## Retention and rights

The retention schedule must separately address learners, guardians, academic
history, attempts/answers, attendance, gate events, messages, recordings, finance,
audit, credentials, logs and backups. Record an event-based retention trigger,
justified period, owner, applicable holds, deletion/anonymization mechanism and
restore implications. No universal duration is approved here.

Rights requests require identity/authority verification, school scoping, a record
of the requested right, assessment of applicable exceptions, redaction of others'
data, authorized execution and a restricted decision history. Do not expose a
generic cross-school export or cascade-delete examinations, finance or safeguarding
evidence. Current foundation has no rights-request or deletion endpoint.

Deletion must account for legal holds and bounded backup lifetimes. A restore
procedure must reapply authorized deletions/restrictions before resumed access.
No backup or restoration compliance is claimed without an executed rehearsal.

## Child protection and risk assessment

Nursery/primary private messaging is prohibited by the locked project rules.
Secondary private messaging requires explicit safeguarding approval and moderation.
No unrestricted adult-child conversations, public student directory, biometric
identification, persistent tracking or automated punitive decisions are permitted.
Card scans, verified gate events and classroom attendance remain distinct facts.

Assess whether a DPIA is required before monitoring, entry/exit tracking, large-scale
children's records, private messages, recording, sensitive information or profiling.
Record necessity, alternatives, risks to individuals, mitigations, residual risk,
reviewer and approvals; do not treat a template as a completed assessment.

## Incident and provider readiness

Before pilot, assign security/privacy incident owners and backups, establish a
restricted reporting channel, rehearse containment/revocation and recovery, and
have counsel define applicable notification decisions and deadlines. Avoid bulk
personal-data extracts during investigation. Preserve necessary evidence with
restricted access and chain of custody.

Every provider review must cover data exchanged, processing location, subprocessors,
security, deletion/backup handling, contract/DPA, transfer safeguards, incident
notification and exit strategy. Approval evidence is required before integration.

## Open governance deliverables

Processing/lawful-basis register approval; school/platform role allocation;
age-appropriate privacy notices; guardian verification and custody policy;
retention schedule; rights-request procedure; processor register and agreements;
transfer assessments; incident response ownership; applicable DPIAs. These remain
open release gates, not implemented application features.
