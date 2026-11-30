// SchoolOS API Client - Centralized typed API layer
// Generated from backend/api/openapi.yaml

import type { components } from '@/types/generated/api'

const API_BASE = (import.meta as ImportMeta & { env?: { VITE_API_BASE?: string } }).env?.VITE_API_BASE ?? ''

type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'

interface RequestOptions<TBody = unknown> {
  method: HttpMethod
  path: string
  body?: TBody
  query?: Record<string, string | number | boolean | undefined>
  headers?: Record<string, string>
  signal?: AbortSignal
}

interface ApiErrorResponse {
  type: string
  title: string
  status: number
  detail: string
  instance: string
  requestId: string
  errors?: Array<{ field: string; code: string }>
}

class ApiError extends Error {
  constructor(
    public status: number,
    public response: ApiErrorResponse,
    public requestId: string,
  ) {
    super(response.detail ?? response.title ?? 'API Error')
    this.name = 'ApiError'
  }
}

// Type aliases for cleaner code
type Schemas = components['schemas']

function buildUrl(path: string, query?: Record<string, string | number | boolean | undefined>): string {
  const url = new URL(path, API_BASE || window.location.origin)
  if (query) {
    Object.entries(query).forEach(([key, value]) => {
      if (value !== undefined && value !== null) {
        url.searchParams.set(key, String(value))
      }
    })
  }
  return url.toString()
}

async function request<T>(options: RequestOptions): Promise<T> {
  const { method, path, body, query, headers = {}, signal } = options

  const url = buildUrl(path, query)

  const requestHeaders: HeadersInit = {
    'Content-Type': 'application/json',
    Accept: 'application/json',
    ...headers,
  }

  // Include credentials for session cookie
  const response = await fetch(url, {
    method,
    headers: requestHeaders,
    body: body ? JSON.stringify(body) : undefined,
    credentials: 'include',
    signal,
  })

  const requestId = response.headers.get('X-Request-ID') ?? ''

  if (!response.ok) {
    let errorResponse: ApiErrorResponse
    try {
      errorResponse = await response.json()
    } catch {
      errorResponse = {
        type: 'about:blank',
        title: response.statusText,
        status: response.status,
        detail: response.statusText,
        instance: `urn:request:${requestId}`,
        requestId,
      }
    }
    throw new ApiError(response.status, errorResponse, requestId)
  }

  // Handle 204 No Content
  if (response.status === 204) {
    return undefined as T
  }

  return response.json()
}

// Type-safe API methods
export const api = {
  // Auth
  signup: (data: Schemas['SignupRequest']) =>
    request<Schemas['SignupResponse']>({
      method: 'POST',
      path: '/api/v1/auth/signup',
      body: data,
    }),

  verifyEmail: (data: Schemas['VerifyEmailRequest']) =>
    request<void>({
      method: 'POST',
      path: '/api/v1/auth/verify-email',
      body: data,
    }),

  acceptInvitation: (data: Schemas['InvitationAcceptanceRequest']) =>
    request<Schemas['InvitationAcceptanceResponse']>({
      method: 'POST',
      path: '/api/v1/auth/invitations/accept',
      body: data,
    }),

  loginChallenge: (data: Schemas['LoginRequest']) =>
    request<Schemas['LoginChallengeResponse']>({
      method: 'POST',
      path: '/api/v1/auth/login/challenge',
      body: data,
    }),

  verifyPassword: (data: Schemas['LoginVerifyRequest']) =>
    request<Schemas['LoginVerifyResponse']>({
      method: 'POST',
      path: '/api/v1/auth/login/verify',
      body: data,
    }),

  verifyTOTP: (data: Schemas['TOTPVerifyRequest']) =>
    request<Schemas['LoginVerifyResponse']>({
      method: 'POST',
      path: '/api/v1/auth/mfa/verify',
      body: data,
    }),

  beginRequiredMFAEnrollment: (data: Schemas['MFAEnrollmentRequest']) =>
    request<Schemas['EnrollMFAResponse']>({
      method: 'POST',
      path: '/api/v1/auth/mfa/enrollment',
      body: data,
    }),

  completeRequiredMFAEnrollment: (data: Schemas['MFAEnrollmentConfirmRequest']) =>
    request<Schemas['LoginVerifyResponse']>({
      method: 'POST',
      path: '/api/v1/auth/mfa/enrollment/confirm',
      body: data,
    }),

  enrollMFA: () =>
    request<Schemas['EnrollMFAResponse']>({
      method: 'POST',
      path: '/api/v1/auth/mfa/enroll',
    }),

  confirmMFA: (data: Schemas['TOTPConfirmRequest']) =>
    request<void>({
      method: 'POST',
      path: '/api/v1/auth/mfa/confirm',
      body: data,
    }),

  disableMFA: () =>
    request<void>({
      method: 'DELETE',
      path: '/api/v1/auth/mfa',
    }),

  generateRecoveryCodes: () =>
    request<Schemas['RecoveryCodesResponse']>({
      method: 'POST',
      path: '/api/v1/auth/recovery-codes',
    }),

  recoverAccount: (data: Schemas['RecoverRequest']) =>
    request<void>({
      method: 'POST',
      path: '/api/v1/auth/recover',
      body: data,
    }),

  bootstrapOperator: (data: Schemas['BootstrapRequest']) =>
    request<Schemas['BootstrapResponse']>({
      method: 'POST',
      path: '/api/v1/bootstrap/operator',
      body: data,
    }),

  // Session
  logout: (csrfToken: string) =>
    request<void>({
      method: 'DELETE',
      path: '/api/v1/session',
      headers: {
        'X-CSRF-Token': csrfToken,
        Origin: window.location.origin,
      },
    }),

  // Me / Schools
  getMe: () =>
    request<Schemas['Me']>({
      method: 'GET',
      path: '/api/v1/me',
    }),

  getSchools: (params?: { limit?: number; cursor?: string }) =>
    request<Schemas['SchoolPage']>({
      method: 'GET',
      path: '/api/v1/me/schools',
      query: params,
    }),

  getSchool: (schoolId: string) =>
    request<Schemas['School']>({
      method: 'GET',
      path: `/api/v1/schools/${schoolId}`,
    }),

  // Health
  healthLive: () =>
    request<{ status: 'ok' }>({
      method: 'GET',
      path: '/health/live',
    }),

  healthReady: () =>
    request<{ status: 'ok' }>({
      method: 'GET',
      path: '/health/ready',
    }),
}

export { ApiError }
export type { ApiErrorResponse }
