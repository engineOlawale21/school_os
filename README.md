# SchoolOS Intelligence

School management platform for nursery, primary and secondary schools.

## Current state

This workspace contains a Go/PostgreSQL backend foundation for session validation,
authorized school reads and audited logout, with migrations, OpenAPI, generated
TypeScript contracts and tests. Production login, MFA, recovery and onboarding
have staged, security-blocked implementations; their routes return 503. React
screens are also staged and are not a verified user-facing slice. See the
[backend README](backend/README.md) for actual setup
and verification commands; this is not yet a production authentication product.

## Source documents

- [Agent engineering instructions](AGENTS.md)
- [Product requirements](docs/PRD.md)
- [Go backend guide](backend/DEVELOPMENT.md)
- [React frontend guide](frontend/DEVELOPMENT.md)
- [Design system](docs/ui-ux/DESIGN_SYSTEM.md)
- [Engineering review and outstanding gaps](docs/ENGINEERING_REVIEW.md)
- [Tenancy and identity implementation proposal](docs/backend/TENANCY_IDENTITY.md)
- [Proposed tenancy and identity ADR](docs/adr/0001-tenancy-identity-foundation.md)
- [Milestone delivery plan and quality gates](docs/DELIVERY_PLAN.md)
- [Backend and frontend milestone tickets](docs/DELIVERY_TICKETS.md)
- [Security baseline and threat model](docs/security/SECURITY_STANDARDS.md)
- [Privacy engineering and open governance decisions](docs/security/PRIVACY_COMPLIANCE.md)
- [Proposed frontend architecture](docs/adr/0002-frontend-architecture.md)

The locked baseline is a Go modular monolith, PostgreSQL, and React with TypeScript. Framework, authentication and migration-tool decisions require ADRs before the relevant implementation. AI is optional.

Start with a reviewed tenancy and identity increment, including authorization, database isolation, an OpenAPI contract, generated client types and negative tests. Add reproducible setup instructions and CI alongside executable code. Proposed layouts in the guides do not describe existing packages.
