// TanStack Query hooks for SchoolOS API

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api, ApiError } from './client'

// Query keys
export const queryKeys = {
  me: ['session', 'me'] as const,
  schools: (userId: string) => ['user', userId, 'schools'] as const,
  schoolRoot: (userId: string) => ['user', userId, 'school'] as const,
  school: (userId: string, schoolId: string) => ['user', userId, 'school', schoolId] as const,
}

function retryUnlessUnauthorized(failureCount: number, error: unknown) {
  if (error instanceof ApiError && (error.status === 401 || error.status === 403)) {
    return false
  }
  return failureCount < 2
}

// Auth mutations
export function useSignup() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: api.signup,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.me })
    },
  })
}

export function useVerifyEmail() {
  return useMutation({
    mutationFn: api.verifyEmail,
  })
}

export function useAcceptInvitation() {
  return useMutation({ mutationFn: api.acceptInvitation })
}

export function useLoginChallenge() {
  return useMutation({
    mutationFn: api.loginChallenge,
  })
}

export function useVerifyPassword() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: api.verifyPassword,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.me })
      queryClient.invalidateQueries({ queryKey: ['user'] })
    },
  })
}

export function useVerifyTOTP() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: api.verifyTOTP,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.me })
      queryClient.invalidateQueries({ queryKey: ['user'] })
    },
  })
}

export function useBeginRequiredMFAEnrollment() {
  return useMutation({ mutationFn: api.beginRequiredMFAEnrollment })
}

export function useCompleteRequiredMFAEnrollment() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: api.completeRequiredMFAEnrollment,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.me })
      queryClient.invalidateQueries({ queryKey: ['user'] })
    },
  })
}

export function useEnrollMFA() {
  return useMutation({
    mutationFn: api.enrollMFA,
  })
}

export function useConfirmMFA() {
  return useMutation({
    mutationFn: api.confirmMFA,
  })
}

export function useDisableMFA() {
  return useMutation({
    mutationFn: api.disableMFA,
  })
}

export function useGenerateRecoveryCodes() {
  return useMutation({
    mutationFn: api.generateRecoveryCodes,
  })
}

export function useRecoverAccount() {
  return useMutation({
    mutationFn: api.recoverAccount,
  })
}

export function useBootstrapOperator() {
  return useMutation({
    mutationFn: api.bootstrapOperator,
  })
}

export function useLogout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (csrfToken: string) => api.logout(csrfToken),
    onSuccess: () => {
      queryClient.clear()
    },
  })
}

// Queries
export function useMe() {
  return useQuery({
    queryKey: queryKeys.me,
    queryFn: api.getMe,
    retry: false,
  })
}

export function useSchools(userId: string | undefined) {
  return useQuery({
    queryKey: queryKeys.schools(userId ?? ''),
    queryFn: () => api.getSchools(),
    enabled: !!userId,
    retry: retryUnlessUnauthorized,
  })
}

export function useSchool(userId: string | undefined, schoolId: string) {
  return useQuery({
    queryKey: queryKeys.school(userId ?? '', schoolId),
    queryFn: () => api.getSchool(schoolId),
    enabled: !!userId && !!schoolId,
    retry: retryUnlessUnauthorized,
  })
}

// Health checks
export function useHealthLive() {
  return useQuery({
    queryKey: ['health', 'live'],
    queryFn: api.healthLive,
    refetchInterval: 30000,
    retry: 3,
  })
}

export function useHealthReady() {
  return useQuery({
    queryKey: ['health', 'ready'],
    queryFn: api.healthReady,
    refetchInterval: 30000,
    retry: 3,
  })
}

// Error helpers
export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError
}

export function getApiErrorMessage(error: unknown): string {
  if (isApiError(error)) {
    if (error.response.errors && error.response.errors.length > 0) {
      return error.response.errors.map(e => `${e.field}: ${e.code}`).join(', ')
    }
    return error.response.detail ?? error.message
  }
  if (error instanceof Error) {
    return error.message
  }
  return 'An unexpected error occurred'
}
