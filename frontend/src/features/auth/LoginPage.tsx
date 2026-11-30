import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { ArrowLeft, KeyRound, LockKeyhole, Mail, ShieldCheck } from 'lucide-react'
import { Button } from '@/shared/components/Button'
import { Input } from '@/shared/components/Input'
import { Card, CardHeader, CardContent } from '@/shared/components/Card'
import { Alert } from '@/shared/components/Alert'
import { AuthShell } from '@/shared/components/AuthShell'
import {
  useLoginChallenge,
  useVerifyPassword,
  useVerifyTOTP,
  useBeginRequiredMFAEnrollment,
  useCompleteRequiredMFAEnrollment,
} from '@/shared/lib/api'
import { getApiErrorMessage } from '@/shared/lib/api/hooks'

const loginSchema = z.object({
  email: z.string().email('Invalid email address'),
  password: z.string().min(8, 'Password must be at least 8 characters'),
})

type LoginForm = z.infer<typeof loginSchema>

const totpSchema = z.object({
  code: z.string().length(6, 'Enter 6-digit code').regex(/^\d+$/, 'Numbers only'),
})

type TOTPForm = z.infer<typeof totpSchema>

export function LoginPage() {
  const navigate = useNavigate()
  const [step, setStep] = useState<'email' | 'password' | 'totp' | 'enrollment'>('email')
  const [email, setEmail] = useState('')
  const [challengeToken, setChallengeToken] = useState('')
  const [mfaChallengeToken, setMfaChallengeToken] = useState('')
  const [error, setError] = useState('')
  const [totpError, setTotpError] = useState('')
  const [enrollmentSecret, setEnrollmentSecret] = useState('')

  const loginChallenge = useLoginChallenge()
  const verifyPassword = useVerifyPassword()
  const verifyTOTP = useVerifyTOTP()
  const beginEnrollment = useBeginRequiredMFAEnrollment()
  const completeEnrollment = useCompleteRequiredMFAEnrollment()

  const emailForm = useForm<{ email: string }>({
    resolver: zodResolver(z.object({ email: z.string().email('Invalid email') })),
    defaultValues: { email: '' },
  })

  const passwordForm = useForm<LoginForm>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: '', password: '' },
  })

  const totpForm = useForm<TOTPForm>({
    resolver: zodResolver(totpSchema),
    defaultValues: { code: '' },
  })

  const handleEmailSubmit = async (data: { email: string }) => {
    setError('')
    try {
      const result = await loginChallenge.mutateAsync({ email: data.email })
      setChallengeToken(result.challengeToken)
      setEmail(data.email)
      setStep('password')
      passwordForm.reset({ email: data.email, password: '' })
    } catch (err) {
      setError(getApiErrorMessage(err))
    }
  }

  const handlePasswordSubmit = async (data: LoginForm) => {
    setError('')
    try {
      const result = await verifyPassword.mutateAsync({
        challengeToken,
        password: data.password,
      })
      if (result.mfaRequired) {
        if (!result.mfaChallengeToken) {
          setError('Sign-in could not be completed. Please start again.')
          return
        }
        setMfaChallengeToken(result.mfaChallengeToken)
        setStep(result.mfaEnrollmentRequired ? 'enrollment' : 'totp')
        totpForm.reset({ code: '' })
      } else {
        navigate('/dashboard')
      }
    } catch (err) {
      setError(getApiErrorMessage(err))
    }
  }

  const handleBeginEnrollment = async () => {
    setTotpError('')
    try {
      const result = await beginEnrollment.mutateAsync({ challengeToken: mfaChallengeToken })
      setEnrollmentSecret(result.secret)
    } catch (err) {
      setTotpError(getApiErrorMessage(err))
    }
  }

  const handleFirstFactorSubmit = async (data: TOTPForm) => {
    setTotpError('')
    try {
      await completeEnrollment.mutateAsync({ challengeToken: mfaChallengeToken, code: data.code })
      navigate('/dashboard')
    } catch (err) {
      setTotpError(getApiErrorMessage(err))
    }
  }

  const handleTOTPSubmit = async (data: TOTPForm) => {
    setTotpError('')
    try {
      await verifyTOTP.mutateAsync({ challengeToken: mfaChallengeToken, code: data.code })
      navigate('/dashboard')
    } catch (err) {
      setTotpError(getApiErrorMessage(err))
    }
  }

  const goBack = () => {
    setError('')
    setTotpError('')
    if (step === 'password') {
      setStep('email')
    } else if (step === 'totp' || step === 'enrollment') {
      setEnrollmentSecret('')
      setMfaChallengeToken('')
      setChallengeToken('')
      setStep('email')
    }
  }

  return (
    <AuthShell>
      <Card className="border-border/80 bg-white shadow-xl shadow-slate-900/5">
            <CardHeader className="border-0 px-6 pb-4 pt-8 text-left sm:px-8">
              <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10 text-primary">
                <ShieldCheck className="h-6 w-6" aria-hidden="true" />
              </div>
              <h2 className="text-2xl font-bold text-text">Welcome back</h2>
              <p className="mt-1 text-text-muted">Sign in to your SchoolOS account</p>
            </CardHeader>
            <CardContent className="px-7 pb-9 sm:px-9">
              {error && <Alert variant="danger" className="mb-4">{error}</Alert>}
              {totpError && <Alert variant="danger" className="mb-4">{totpError}</Alert>}

              {step === 'email' && (
                <form
                  onSubmit={emailForm.handleSubmit(handleEmailSubmit)}
                  className="grid gap-5"
                  data-submit-error={emailForm.formState.submitCount > 0 && Object.keys(emailForm.formState.errors).length > 0 ? 'true' : undefined}
                >
                  <Input
                    {...emailForm.register('email')}
                    leadingIcon={Mail}
                    label="Email address"
                    type="email"
                    placeholder="you@school.edu"
                    autoComplete="email"
                    error={emailForm.formState.errors.email?.message}
                    disabled={loginChallenge.isPending}
                  />
                  <Button type="submit" className="w-full" loading={loginChallenge.isPending}>
                    Continue
                  </Button>
                </form>
              )}

              {step === 'password' && (
                <form
                  onSubmit={passwordForm.handleSubmit(handlePasswordSubmit)}
                  className="grid gap-5"
                  data-submit-error={passwordForm.formState.submitCount > 0 && Object.keys(passwordForm.formState.errors).length > 0 ? 'true' : undefined}
                >
                  <div className="rounded-md border border-border bg-surface-muted px-3 py-2 text-sm text-text-muted">
                    Signing in as <span className="font-semibold text-text">{email}</span>
                  </div>
                  <Input
                    {...passwordForm.register('password')}
                    leadingIcon={LockKeyhole}
                    label="Password"
                    type="password"
                    placeholder="Enter your password"
                    autoComplete="current-password"
                    error={passwordForm.formState.errors.password?.message}
                    disabled={verifyPassword.isPending}
                  />
                  <Button type="submit" className="w-full" loading={verifyPassword.isPending}>
                    Sign in
                  </Button>
                </form>
              )}

              {step === 'totp' && (
                <form
                  onSubmit={totpForm.handleSubmit(handleTOTPSubmit)}
                  className="grid gap-5"
                  data-submit-error={totpForm.formState.submitCount > 0 && Object.keys(totpForm.formState.errors).length > 0 ? 'true' : undefined}
                >
                  <Alert variant="info" className="mb-2">
                    Enter the 6-digit code from your authenticator app
                  </Alert>
                  <Input
                    {...totpForm.register('code')}
                    leadingIcon={KeyRound}
                    label="Verification code"
                    type="text"
                    placeholder="123456"
                    autoComplete="one-time-code"
                    inputMode="numeric"
                    maxLength={6}
                    error={totpForm.formState.errors.code?.message || totpError}
                    disabled={verifyTOTP.isPending}
                  />
                  <Button type="submit" className="w-full" loading={verifyTOTP.isPending}>
                    Verify
                  </Button>
                </form>
              )}

              {step === 'enrollment' && (
                <div className="grid gap-5">
                  <Alert variant="info">
                    Your school role requires an authenticator before you can access SchoolOS. Keep the setup key private.
                  </Alert>
                  {!enrollmentSecret ? (
                    <Button
                      type="button"
                      className="w-full"
                      loading={beginEnrollment.isPending}
                      onClick={handleBeginEnrollment}
                    >
                      Generate setup key
                    </Button>
                  ) : (
                    <>
                      <div className="rounded-md border border-border bg-surface-muted p-4">
                        <p className="mb-2 text-sm font-medium text-text">Enter this key in your authenticator app</p>
                        <code className="break-all font-mono text-sm text-text" aria-label="Authenticator setup key">
                          {enrollmentSecret}
                        </code>
                      </div>
                      <form onSubmit={totpForm.handleSubmit(handleFirstFactorSubmit)} className="grid gap-5">
                        <Input
                          {...totpForm.register('code')}
                          leadingIcon={KeyRound}
                          label="Authenticator code"
                          type="text"
                          autoComplete="one-time-code"
                          inputMode="numeric"
                          maxLength={6}
                          error={totpForm.formState.errors.code?.message || totpError}
                          disabled={completeEnrollment.isPending}
                        />
                        <Button type="submit" className="w-full" loading={completeEnrollment.isPending}>
                          Confirm and sign in
                        </Button>
                      </form>
                    </>
                  )}
                </div>
              )}

              <div className="mt-6 space-y-3">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={goBack}
                  disabled={step === 'email' || loginChallenge.isPending || verifyPassword.isPending || verifyTOTP.isPending || beginEnrollment.isPending || completeEnrollment.isPending}
                  className="gap-2"
                >
                  <ArrowLeft className="h-4 w-4" aria-hidden="true" />
                  Back
                </Button>
                <div className="text-center text-sm text-text-muted">
                  <Link to="/signup" className="link">How to get school access</Link>
                  {' · '}
                  <Link to="/forgot-password" className="link">Forgot password?</Link>
                </div>
              </div>
            </CardContent>
      </Card>
    </AuthShell>
  )
}
