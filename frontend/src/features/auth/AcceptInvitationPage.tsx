import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { ArrowRight, KeyRound, Mail, ShieldCheck } from 'lucide-react'
import { Alert } from '@/shared/components/Alert'
import { Button } from '@/shared/components/Button'
import { Card, CardContent, CardHeader } from '@/shared/components/Card'
import { Input } from '@/shared/components/Input'
import { AuthShell } from '@/shared/components/AuthShell'
import { useAcceptInvitation } from '@/shared/lib/api'
import { getApiErrorMessage } from '@/shared/lib/api/hooks'

const acceptanceSchema = z.object({
  password: z.string().min(8, 'Use at least 8 characters').max(128, 'Password is too long'),
})

type AcceptanceForm = z.infer<typeof acceptanceSchema>

export function AcceptInvitationPage() {
  const capturedToken = useRef(false)
  const [token, setToken] = useState('')
  const [tokenReady, setTokenReady] = useState(false)
  const [accepted, setAccepted] = useState(false)
  const [error, setError] = useState('')
  const acceptance = useAcceptInvitation()
  const form = useForm<AcceptanceForm>({
    resolver: zodResolver(acceptanceSchema),
    defaultValues: { password: '' },
  })

  useEffect(() => {
    if (capturedToken.current) return
    capturedToken.current = true

    const fragment = new URLSearchParams(window.location.hash.slice(1))
    setToken(fragment.get('token') ?? '')
    window.history.replaceState(null, document.title, window.location.pathname)
    setTokenReady(true)
  }, [])

  const onSubmit = async (data: AcceptanceForm) => {
    setError('')
    try {
      await acceptance.mutateAsync({ token, password: data.password })
      setToken('')
      setAccepted(true)
    } catch (err) {
      setError(getApiErrorMessage(err))
    }
  }

  return (
    <AuthShell>
      <Card className="border-border/80 bg-white shadow-xl shadow-slate-900/5">
        <CardHeader className="border-0 px-6 pb-4 pt-8 text-left sm:px-8">
          <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <ShieldCheck className="h-6 w-6" aria-hidden="true" />
          </div>
          <h1 className="text-2xl font-bold text-text">
            {accepted ? 'Invitation accepted' : 'Join your school on SchoolOS'}
          </h1>
          <p className="mt-2 leading-6 text-text-muted">
            {accepted
              ? 'Your school access is set up. Sign in to continue; your role may require authenticator setup before access is granted.'
              : 'Use your current password if you already have a SchoolOS account. If this is your first account, choose a password.'}
          </p>
        </CardHeader>
        <CardContent className="space-y-5 px-7 pb-9 sm:px-9">
          {accepted ? (
            <Link
              to="/login"
              className="inline-flex w-full items-center justify-center gap-2 rounded-md bg-primary px-4 py-2.5 text-sm font-medium text-white transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
            >
                Continue to sign in
                <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          ) : !tokenReady ? (
            <p role="status" className="text-sm text-text-muted">Preparing your invitation…</p>
          ) : !token ? (
            <>
              <Alert variant="danger">This invitation link is missing or invalid. Ask your school administrator for a new invitation.</Alert>
              <Link to="/login" className="link">Back to sign in</Link>
            </>
          ) : (
            <>
              <Alert variant="info">
                Your invitation verifies the invited email and assigns the school role. Do not share this link or your password.
              </Alert>
              {error && <Alert variant="danger" role="alert">{error}</Alert>}
              <form onSubmit={form.handleSubmit(onSubmit)} className="grid gap-5">
                <Input
                  {...form.register('password')}
                  leadingIcon={KeyRound}
                  label="Password"
                  type="password"
                  autoComplete="current-password"
                  helperText="Existing users enter their current password. New users create one here."
                  error={form.formState.errors.password?.message}
                  disabled={acceptance.isPending}
                />
                <Button type="submit" className="w-full" loading={acceptance.isPending}>
                  Accept invitation
                  {!acceptance.isPending && <ArrowRight className="h-4 w-4" aria-hidden="true" />}
                </Button>
              </form>
              <div className="flex items-start gap-3 rounded-lg border border-border bg-surface-muted p-4">
                <Mail className="mt-0.5 h-5 w-5 shrink-0 text-primary" aria-hidden="true" />
                <p className="text-sm leading-6 text-text-muted">
                  If this link has expired or was already used, contact your school administrator for a replacement.
                </p>
              </div>
            </>
          )}
        </CardContent>
      </Card>
    </AuthShell>
  )
}
