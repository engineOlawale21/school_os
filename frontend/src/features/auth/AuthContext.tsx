import { useEffect, useState, useCallback, useMemo } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { queryKeys, useMe, useLogout, useSchools } from '@/shared/lib/api'
import type { components } from '@/types/generated/api'
import { AuthContext } from './auth-context'

type School = components['schemas']['School']

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const queryClient = useQueryClient()
  const [currentSchoolId, setCurrentSchoolId] = useState<string | null>(null)
  const meQuery = useMe()
  const me = meQuery.data
  const schoolsQuery = useSchools(me?.id)
  const schools = useMemo(() => schoolsQuery.data?.items ?? [], [schoolsQuery.data])
  const currentSchool = schools.find((school) => school.id === currentSchoolId) ?? null
  const logoutMutation = useLogout()
  const refetchMe = meQuery.refetch
  const refetchSchools = schoolsQuery.refetch

  useEffect(() => {
    if (!me) {
      setCurrentSchoolId(null)
      return
    }

    if (schoolsQuery.isSuccess) {
      if (currentSchoolId && !schools.some((school) => school.id === currentSchoolId)) {
        setCurrentSchoolId(null)
      } else if (!currentSchoolId && schools.length === 1) {
        setCurrentSchoolId(schools[0].id)
      }
    }
  }, [currentSchoolId, me, schools, schoolsQuery.isSuccess])

  const setCurrentSchool = useCallback((school: School | null) => {
    const nextSchoolId = school?.id ?? null
    if (currentSchoolId && currentSchoolId !== nextSchoolId && me?.id) {
      const oldSchoolQueries = queryKeys.schoolRoot(me.id)
      void queryClient.cancelQueries({ queryKey: oldSchoolQueries })
      queryClient.removeQueries({ queryKey: oldSchoolQueries })
    }
    setCurrentSchoolId(nextSchoolId)
  }, [currentSchoolId, me?.id, queryClient])

  const logout = useCallback(async () => {
    if (me?.csrfToken) {
      await logoutMutation.mutateAsync(me.csrfToken)
    }
    setCurrentSchoolId(null)
  }, [me?.csrfToken, logoutMutation])

  const refreshMe = useCallback(async () => {
    const result = await refetchMe()
    if (result.data) {
      await refetchSchools()
    }
  }, [refetchMe, refetchSchools])

  return (
    <AuthContext.Provider
      value={{
        me: me ?? null,
        csrfToken: me?.csrfToken ?? null,
        schools,
        schoolLoadError: schoolsQuery.error,
        currentSchool,
        isLoading: meQuery.isLoading || (!!me && schoolsQuery.isLoading),
        isAuthenticated: !!me,
        setCurrentSchool,
        logout,
        refreshMe,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}
