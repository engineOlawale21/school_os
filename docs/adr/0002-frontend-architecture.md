# ADR 0002: Browser application architecture

Status: Proposed for the next frontend milestone; not yet implemented.
Date: 2026-10-24

## Context and recommendation

SchoolOS is an authenticated operational application with a Go API and same-origin
server-managed cookies. The current API provides identity, school discovery,
school profile and logout; no production login or role capability API exists.

Recommend React + strict TypeScript, React Router in SPA mode and Vite, with
TanStack Query. Keep Go as the session and authorization authority behind one HTTPS
origin. The application does not currently need public-page SEO, server rendering
or a second application server. Next.js remains a viable alternative if those
requirements arise; adding a BFF now would duplicate session/transport work.

Use feature folders for identity and schools first. A centralized typed API client
uses the generated OpenAPI contracts, same-origin credentials, AbortSignal and
problem responses. Do not generate empty domain modules or navigation for absent
APIs. A future typed capability response must drive authorized navigation; the
browser cannot infer permissions solely from a role string.

## Cache and navigation rules

Use keys beginning with user/session scope and school ID for school resources.
On school switch, cancel requests, clear previous-school sensitive state and wait
for authorized new-school data before rendering it. On logout/401, synchronously
remove sensitive UI, cancel requests, clear the cache and notify other tabs through
a token-free BroadcastChannel message. Test late responses after switching/logout.

No token in localStorage, URL, telemetry or query logs. Keep CSRF in memory; fetch
it through authenticated `/me`. Route guards improve UX but never replace backend
checks. Do not persist school data offline in this milestone.

## First vertical slice and design review

After production session issuance is implemented, build the school chooser ->
authorized school profile -> switch school/logout journey. Before that, fixtures
can exercise integration tests but cannot become a user-facing fake login.

Use compact unframed content, a clear page heading, school list rows, explicit
loading/empty/error/expired states, visible keyboard focus and meaningful status
messages. Do not show learner metrics or unavailable navigation. Propose semantic
light-theme tokens for review; respect the design system's spacing, <=8px radii,
zero default letter spacing and prohibition on decorative dashboard heroes.

Design deliverables before UI implementation: role-appropriate flow, 360px/768px/
1280px wireframes, state/interaction specifications, token choices and acceptance
criteria. Verify keyboard, contrast, 200% zoom, overflow, real API integration,
cache clearing and Playwright mobile/desktop screenshots. No visual review has
occurred merely by accepting this architecture.
