import { useState, useEffect, useCallback } from 'react'
import { useSearchParams, useNavigate } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Mail, CheckCircle, KeyRound } from 'lucide-react'
import { Button } from '@/shared/components/Button'
import { Input } from '@/shared/components/Input'
import { Card, CardHeader, CardContent } from '@/shared/components/Card'
import { Alert } from '@/shared/components/Alert'
import { AuthShell } from '@/shared/components/AuthShell'
import { useVerifyEmail } from '@/shared/lib/api'
import { getApiErrorMessage } from '@/shared/lib/api/hooks'

const tokenSchema = z.object({
  token: z.string().min(1, 'Token is required'),
})

type TokenForm = z.infer<typeof tokenSchema>

export function VerifyEmailPage() {
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const [status, setStatus] = useState<'idle' | 'verifying' | 'success' | 'error'>('idle')
  const [error, setError] = useState('')

  const verifyEmailMutation = useVerifyEmail()
  const verifyEmail = verifyEmailMutation.mutateAsync

  const form = useForm<TokenForm>({
    resolver: zodResolver(tokenSchema),
    defaultValues: { token: searchParams.get('token') ?? '' },
  })

  const handleVerify = useCallback(async (token: string) => {
    setStatus('verifying')
    setError('')
    try {
      await verifyEmail({ token })
      setStatus('success')
    } catch (err) {
      setStatus('error')
      setError(getApiErrorMessage(err))
    }
  }, [verifyEmail])

  useEffect(() => {
    const token = searchParams.get('token')
    if (token) {
      form.setValue('token', token)
      void handleVerify(token)
    }
  }, [searchParams, form, handleVerify])

  const onSubmit = (data: TokenForm) => {
    handleVerify(data.token)
  }

  if (status === 'success') {
    return (
      <AuthShell>
        <Card className="border-border/80 bg-white text-center shadow-xl shadow-slate-900/5">
          <CardHeader className="border-0 px-7 pb-3 pt-9 sm:px-9">
            <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-success/10">
              <CheckCircle className="h-6 w-6 text-success" aria-hidden="true" />
            </div>
            <h1 className="text-2xl font-semibold text-text">Email verified</h1>
            <p className="mt-2 text-text-muted">Your account is ready for sign in.</p>
          </CardHeader>
          <CardContent className="px-6 pb-8 pt-5 sm:px-8">
            <Button onClick={() => navigate('/login')} className="w-full">
              Continue to login
            </Button>
          </CardContent>
        </Card>
      </AuthShell>
    )
  }

  return (
    <AuthShell>
      <Card className="border-border/80 bg-white shadow-xl shadow-slate-900/5">
        <CardHeader className="border-0 px-7 pb-3 pt-9 sm:px-9">
          <div className="mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <Mail className="h-5 w-5" aria-hidden="true" />
          </div>
          <h1 className="text-2xl font-semibold text-text">Verify your email</h1>
          <p className="mt-2 leading-6 text-text-muted">
            {status === 'verifying' ? 'Verifying your account...' : 'Enter the verification token from your email'}
          </p>
        </CardHeader>
        <CardContent className="px-7 pb-9 pt-5 sm:px-9">
          {status === 'error' && <Alert variant="danger" className="mb-4">{error}</Alert>}

          <form
            onSubmit={form.handleSubmit(onSubmit)}
            className="grid gap-5"
            data-submit-error={form.formState.submitCount > 0 && Object.keys(form.formState.errors).length > 0 ? 'true' : undefined}
          >
            <Input
              {...form.register('token')}
              leadingIcon={KeyRound}
              label="Verification token"
              type="text"
              placeholder="Enter token from email"
              autoComplete="one-time-code"
              error={form.formState.errors.token?.message}
              disabled={verifyEmailMutation.isPending || status === 'verifying'}
            />
            <Button type="submit" className="w-full" loading={verifyEmailMutation.isPending || status === 'verifying'}>
              {status === 'verifying' ? 'Verifying...' : 'Verify email'}
            </Button>
          </form>

        </CardContent>
      </Card>
    </AuthShell>
  )
}