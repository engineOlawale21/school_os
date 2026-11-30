import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { ArrowLeft, KeyRound, LockKeyhole, Mail } from 'lucide-react'
import { Button } from '@/shared/components/Button'
import { Input } from '@/shared/components/Input'
import { Card, CardHeader, CardContent } from '@/shared/components/Card'
import { Alert } from '@/shared/components/Alert'
import { AuthShell } from '@/shared/components/AuthShell'
import { useRecoverAccount } from '@/shared/lib/api'
import { getApiErrorMessage } from '@/shared/lib/api/hooks'

const emailSchema = z.object({
  email: z.string().email('Invalid email address'),
})

type EmailForm = z.infer<typeof emailSchema>

const recoverSchema = z.object({
  email: z.string().email('Invalid email address'),
  recoveryCode: z.string().min(1, 'Recovery code is required'),
  newPassword: z.string().min(8, 'Password must be at least 8 characters'),
  confirmPassword: z.string(),
}).refine((data) => data.newPassword === data.confirmPassword, {
  message: 'Passwords do not match',
  path: ['confirmPassword'],
})

type RecoverForm = z.infer<typeof recoverSchema>

export function ForgotPasswordPage() {
  const navigate = useNavigate()
  const [step, setStep] = useState<'email' | 'recover'>('email')
  const [email, setEmail] = useState('')
  const [error, setError] = useState('')

  const recoverMutation = useRecoverAccount()

  const emailForm = useForm<EmailForm>({
    resolver: zodResolver(emailSchema),
    defaultValues: { email: '' },
  })

  const recoverForm = useForm<RecoverForm>({
    resolver: zodResolver(recoverSchema),
    defaultValues: { email: '', recoveryCode: '', newPassword: '', confirmPassword: '' },
  })

  const handleEmailSubmit = async (data: EmailForm) => {
    setError('')
    setEmail(data.email)
    setStep('recover')
    recoverForm.reset({ email: data.email, recoveryCode: '', newPassword: '', confirmPassword: '' })
  }

  const handleRecoverSubmit = async (data: RecoverForm) => {
    setError('')
    try {
      await recoverMutation.mutateAsync({
        email: data.email,
        recoveryCode: data.recoveryCode,
        newPassword: data.newPassword,
      })
      navigate('/login', { state: { recovered: true } })
    } catch (err) {
      setError(getApiErrorMessage(err))
    }
  }

  const goBack = () => {
    setError('')
    setStep('email')
  }

  return (
    <AuthShell>
      <Card className="border-border/80 bg-white shadow-xl shadow-slate-900/5">
        <CardHeader className="border-0 px-7 pb-3 pt-9 sm:px-9">
          <div className="mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <KeyRound className="h-5 w-5" aria-hidden="true" />
          </div>
          <h1 className="text-2xl font-semibold tracking-tight text-text">
            {step === 'email' ? 'Forgot password?' : 'Recover account'}
          </h1>
          <p className="mt-2 leading-6 text-text-muted">
            {step === 'email'
              ? 'Use one of your saved recovery codes to regain access to your account.'
              : `Enter a recovery code for ${email} and choose a new password.`}
          </p>
        </CardHeader>
        <CardContent className="px-7 pb-9 pt-5 sm:px-9">
          {error && <Alert variant="danger" className="mb-4">{error}</Alert>}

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
                disabled={recoverMutation.isPending}
              />
              <Alert variant="info" className="mb-2">
                Recovery codes are created when you set up two-factor authentication. This step does not send an email.
              </Alert>
              <Button type="submit" className="w-full" loading={recoverMutation.isPending}>
                Continue
              </Button>
            </form>
          )}

          {step === 'recover' && (
            <form
              onSubmit={recoverForm.handleSubmit(handleRecoverSubmit)}
              className="grid gap-5"
              data-submit-error={recoverForm.formState.submitCount > 0 && Object.keys(recoverForm.formState.errors).length > 0 ? 'true' : undefined}
            >
              <Input
                {...recoverForm.register('email')}
                leadingIcon={Mail}
                label="Email address"
                type="email"
                value={email}
                readOnly
                className="bg-surface-muted"
              />
              <Input
                {...recoverForm.register('recoveryCode')}
                leadingIcon={KeyRound}
                label="Recovery code"
                type="text"
                placeholder="Enter recovery code"
                autoComplete="one-time-code"
                error={recoverForm.formState.errors.recoveryCode?.message}
                disabled={recoverMutation.isPending}
              />
              <Input
                {...recoverForm.register('newPassword')}
                leadingIcon={LockKeyhole}
                label="New password"
                type="password"
                placeholder="At least 8 characters"
                autoComplete="new-password"
                error={recoverForm.formState.errors.newPassword?.message}
                disabled={recoverMutation.isPending}
              />
              <Input
                {...recoverForm.register('confirmPassword')}
                leadingIcon={LockKeyhole}
                label="Confirm new password"
                type="password"
                placeholder="Confirm your new password"
                autoComplete="new-password"
                error={recoverForm.formState.errors.confirmPassword?.message}
                disabled={recoverMutation.isPending}
              />
              <Button type="submit" className="w-full" loading={recoverMutation.isPending}>
                Reset password
              </Button>
            </form>
          )}

          <div className="mt-6 space-y-3">
            <Button variant="ghost" size="sm" onClick={goBack} disabled={step === 'email' || recoverMutation.isPending}>
              <ArrowLeft className="h-4 w-4" aria-hidden="true" />
              Back
            </Button>
            <div className="text-center text-sm text-text-muted">
              <Link to="/login" className="link">Back to login</Link>
            </div>
          </div>
        </CardContent>
      </Card>
    </AuthShell>
  )
}