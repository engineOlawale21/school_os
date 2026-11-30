import { createContext, useContext } from 'react'
import type { components } from '@/types/generated/api'

type Me = components['schemas']['Me']
type School = components['schemas']['School']

interface AuthContextValue {
  me: Me | null
  csrfToken: string | null
  schools: School[]
  schoolLoadError: unknown
  currentSchool: School | null
  isLoading: boolean
  isAuthenticated: boolean
  setCurrentSchool: (school: School | null) => void
  logout: () => Promise<void>
  refreshMe: () => Promise<void>
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuthContext() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}
