import { Suspense } from 'react'
import { Routes, Route, Navigate, Outlet } from 'react-router-dom'
import { AuthProvider, useAuth } from '@/features/auth'
import { AppLayout } from '@/shared/components'
import { LoginPage } from '@/features/auth/LoginPage'
import { SignupPage } from '@/features/auth/SignupPage'
import { AcceptInvitationPage } from '@/features/auth/AcceptInvitationPage'
import { VerifyEmailPage } from '@/features/auth/VerifyEmailPage'
import { ForgotPasswordPage } from '@/features/auth/ForgotPasswordPage'
import { MFAEnrollPage, MFASettingsPage } from '@/features/auth/MFAPage'
import { DashboardPage } from '@/features/dashboard/DashboardPage'
import { SchoolChooserPage } from '@/features/schools/SchoolChooserPage'
import { SchoolProfilePage } from '@/features/schools/SchoolProfilePage'
import { ModulePreviewPage } from '@/features/dashboard/ModulePreviewPage'
import { Card, CardContent } from '@/shared/components/Card'
import { Loader2 } from 'lucide-react'

function LoadingFallback() {
  return (
    <div className="min-h-screen flex items-center justify-center">
      <Loader2 className="w-8 h-8 animate-spin text-primary" aria-hidden="true" />
    </div>
  )
}

function PublicRoute() {
  const { isAuthenticated, isLoading } = useAuth()

  if (isLoading) {
    return <LoadingFallback />
  }

  if (isAuthenticated) {
    return <Navigate to="/schools" replace />
  }

  return <Outlet />
}

function ProtectedRoute() {
  const { isAuthenticated, isLoading } = useAuth()

  if (isLoading) {
    return <LoadingFallback />
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />
  }

  return <Outlet />
}

function SchoolRequiredRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, currentSchool, schools, isLoading } = useAuth()

  if (isLoading) {
    return <LoadingFallback />
  }

  if (!isAuthenticated) {
    return <Navigate to="/login" replace />
  }

  if (schools.length === 0) {
    return (
      <div className="min-h-screen flex items-center justify-center p-4">
        <Card className="w-full max-w-md text-center">
          <CardContent className="py-12">
            <h2 className="text-xl font-semibold text-text">No schools available</h2>
            <p className="text-text-muted mt-2">Contact your administrator for access.</p>
          </CardContent>
        </Card>
      </div>
    )
  }

  if (!currentSchool && schools.length > 1) {
    return <Navigate to="/schools" replace />
  }

  return <>{children}</>
}

function AppRoutes() {
  return (
    <Routes>
      {/* Public routes */}
      <Route element={<PublicRoute />}>
        <Route path="/login" element={<LoginPage />} />
        <Route path="/signup" element={<SignupPage />} />
        <Route path="/accept-invitation" element={<AcceptInvitationPage />} />
        <Route path="/verify-email" element={<VerifyEmailPage />} />
        <Route path="/forgot-password" element={<ForgotPasswordPage />} />
      </Route>

      {/* Protected routes - require auth */}
      <Route element={<ProtectedRoute />}>
        <Route path="/mfa/enroll" element={<MFAEnrollPage />} />
        <Route path="/mfa/settings" element={<MFASettingsPage />} />
      </Route>

      {/* School selection */}
      <Route path="/schools" element={<ProtectedRoute />}>
        <Route index element={<SchoolChooserPage />} />
      </Route>

      {/* School-scoped routes - require school context */}
      <Route element={<SchoolRequiredRoute><AppLayout /></SchoolRequiredRoute>}>
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/schools/:schoolId" element={<SchoolProfilePage />} />
        <Route path="/students" element={<ModulePreviewPage module="students" />} />
        <Route path="/academics" element={<ModulePreviewPage module="academics" />} />
        <Route path="/examinations" element={<ModulePreviewPage module="examinations" />} />
        <Route path="/notifications" element={<ModulePreviewPage module="notifications" />} />
        <Route path="/settings" element={<ModulePreviewPage module="settings" />} />
      </Route>

      {/* Root redirect */}
      <Route path="/" element={<Navigate to="/dashboard" replace />} />
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  )
}

export function App() {
  return (
    <AuthProvider>
      <Suspense fallback={<LoadingFallback />}>
        <AppRoutes />
      </Suspense>
    </AuthProvider>
  )
}
