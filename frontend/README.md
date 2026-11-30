# SchoolOS Frontend

React + TypeScript frontend for SchoolOS Intelligence.

**Status (2026-10-26): staged implementation, not an accepted vertical slice.**
The identity endpoints currently return 503 while security defects are resolved.
No working production login, MFA, recovery or end-to-end school journey is claimed.
Screens and navigation require contract, cache-isolation, accessibility and real
browser verification. See [the review](../docs/backend/proposals/IDENTITY_IMPLEMENTATION_REVIEW.md).

## Tech Stack

- **Framework**: React 18 + TypeScript + Vite
- **Routing**: React Router v6
- **State Management**: TanStack Query v5
- **Forms**: React Hook Form + Zod
- **Styling**: Tailwind CSS
- **Icons**: Lucide React
- **Testing**: Vitest + React Testing Library

## Project Structure

```
src/
├── features/           # Feature-based modules
│   ├── auth/           # Authentication (login, signup, MFA, recovery)
│   ├── dashboard/      # Dashboard
│   └── schools/        # School selection & profiles
├── shared/
│   ├── components/     # Reusable UI components
│   ├── lib/
│   │   └── api/        # API client & TanStack Query hooks
│   └── hooks/          # Shared hooks
├── types/
│   └── generated/      # OpenAPI-generated types (authoritative)
├── test/               # Test setup & utilities
├── App.tsx             # Root component with routing
├── main.tsx            # Entry point
└── index.css           # Global styles + Tailwind
```

## Getting Started

```bash
# Install dependencies
npm ci

# Start development server (proxies API to http://127.0.0.1:8080)
npm run dev

# Type checking
npm run typecheck

# Linting
npm run lint

# Run tests
npm run test

# Build for production
npm run build
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `VITE_API_BASE` | API base URL | `` (same origin) |

## API Integration

The API client (`src/shared/lib/api/client.ts`) uses the generated OpenAPI types from `src/types/generated/api.d.ts`.

**Never manually edit generated types.** Regenerate after backend OpenAPI changes:

```bash
cd ../backend/api
npm run generate
```

## Authentication Flow

1. **Login** (`/login`) → Email → Challenge → Password → (MFA) → Session cookie
2. **Signup** (`/signup`) → Email + Password → Verification email → `/verify-email`
3. **MFA** → Enroll (`/mfa/enroll`) → Confirm → Settings (`/mfa/settings`)
4. **Recovery** → `/forgot-password` → Recovery code + new password

Session cookie: `__Host-schoolos_session` (HttpOnly, Secure, SameSite=Lax)

## School Context

- User selects school at `/schools` after login
- School ID stored in memory (not localStorage)
- All queries scoped to current school
- Cache cleared on school switch/logout

## Design System

Semantic color tokens defined in `tailwind.config.js`:
- `primary` - Brand actions
- `success` - Positive states
- `warning` - Caution states
- `danger` - Destructive actions
- `surface`/`text`/`border` - Neutral tokens

Components in `src/shared/components/` follow the design system.

## Testing

```bash
# Run tests in watch mode
npm run test

# Run tests once (CI)
npm run test -- --run
```

Test utilities in `src/test/`.
