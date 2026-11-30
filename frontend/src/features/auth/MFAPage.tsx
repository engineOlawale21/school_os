import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Shield, KeyRound } from 'lucide-react'
import { Button } from '@/shared/components/Button'
import { Input } from '@/shared/components/Input'
import { Card, CardHeader, CardContent } from '@/shared/components/Card'
import { Alert } from '@/shared/components/Alert'
import { Badge } from '@/shared/components/Badge'
import { AuthShell } from '@/shared/components/AuthShell'
import { useEnrollMFA, useConfirmMFA, useDisableMFA, useGenerateRecoveryCodes } from '@/shared/lib/api'
import { getApiErrorMessage } from '@/shared/lib/api/hooks'

const totpSchema = z.object({
  code: z.string().length(6, 'Enter 6-digit code').regex(/^\d+$/, 'Numbers only'),
})

type TOTPForm = z.infer<typeof totpSchema>

interface MFAEnrollPageProps {
  onComplete?: () => void
}

export function MFAEnrollPage({ onComplete }: MFAEnrollPageProps) {
  const navigate = useNavigate()
  const [secret, setSecret] = useState('')
  const [error, setError] = useState('')

  const enrollMutation = useEnrollMFA()
  const confirmMutation = useConfirmMFA()

  const form = useForm<TOTPForm>({
    resolver: zodResolver(totpSchema),
    defaultValues: { code: '' },
  })

  const handleEnroll = async () => {
    setError('')
    try {
      const result = await enrollMutation.mutateAsync()
      setSecret(result.secret)
    } catch (err) {
      setError(getApiErrorMessage(err))
    }
  }

  const onSubmit = async (data: TOTPForm) => {
    setError('')
    try {
      await confirmMutation.mutateAsync({ code: data.code })
      if (onComplete) {
        onComplete()
      } else {
        navigate('/dashboard')
      }
    } catch (err) {
      setError(getApiErrorMessage(err))
    }
  }

  return (
    <AuthShell>
      <Card className="border-border/80 bg-white shadow-xl shadow-slate-900/5">
        <CardHeader className="border-0 px-7 pb-3 pt-9 sm:px-9">
          <div className="mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <Shield className="h-5 w-5" aria-hidden="true" />
          </div>
          <h1 className="text-2xl font-semibold text-text">Set up two-factor authentication</h1>
          <p className="mt-2 leading-6 text-text-muted">
            Add an extra layer of security to your account
          </p>
        </CardHeader>
        <CardContent className="px-7 pb-9 pt-5 sm:px-9">
          {error && <Alert variant="danger" className="mb-4">{error}</Alert>}

          {!secret ? (
            <div className="space-y-4 text-center">
              <Alert variant="info">
                Scan the QR code with your authenticator app (Google Authenticator, Authy, 1Password, etc.)
              </Alert>
              <Button variant="primary" onClick={handleEnroll} loading={enrollMutation.isPending} className="w-full">
                Generate QR code
              </Button>
            </div>
          ) : (
            <div className="space-y-6">
              <div>
                <h3 className="text-sm font-medium text-text mb-2">Manual authenticator setup</h3>
                <p className="text-sm text-text-muted">Choose “enter setup key” in your authenticator app.</p>
              </div>

              <div className="p-3 bg-surface-muted rounded-md">
                <p className="text-sm text-text-muted mb-1">Or enter manually</p>
                <code className="text-sm font-mono text-text break-all">{secret}</code>
              </div>

              <form
                onSubmit={form.handleSubmit(onSubmit)}
                className="grid gap-5"
                data-submit-error={form.formState.submitCount > 0 && Object.keys(form.formState.errors).length > 0 ? 'true' : undefined}
              >
                <Input
                  {...form.register('code')}
                  leadingIcon={KeyRound}
                  label="Verification code"
                  type="text"
                  placeholder="123456"
                  autoComplete="one-time-code"
                  inputMode="numeric"
                  maxLength={6}
                  error={form.formState.errors.code?.message}
                  disabled={confirmMutation.isPending}
                />
                <Button type="submit" className="w-full" loading={confirmMutation.isPending}>
                  Verify & enable
                </Button>
              </form>

              <Alert variant="info" className="text-sm">
                <strong>Important:</strong> Save your recovery codes after enabling MFA.
                They're the only way to regain access if you lose your device.
              </Alert>
            </div>
          )}
        </CardContent>
      </Card>
    </AuthShell>
  )
}

export function MFASettingsPage() {
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([])
  const [showCodes, setShowCodes] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const disableMutation = useDisableMFA()
  const generateCodesMutation = useGenerateRecoveryCodes()

  const handleGenerateCodes = async () => {
    setError('')
    setSuccess('')
    try {
      const result = await generateCodesMutation.mutateAsync()
      setRecoveryCodes(result.codes)
      setShowCodes(true)
      setSuccess('New recovery codes generated. Save them securely.')
    } catch (err) {
      setError(getApiErrorMessage(err))
    }
  }

  const handleDisable = async () => {
    if (!window.confirm('Disable two-factor authentication? This reduces your account security.')) return
    setError('')
    setSuccess('')
    try {
      await disableMutation.mutateAsync()
      setRecoveryCodes([])
      setShowCodes(false)
      setSuccess('Two-factor authentication disabled')
    } catch (err) {
      setError(getApiErrorMessage(err))
    }
  }

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-text">Two-factor authentication</h1>
        <p className="text-text-muted">Manage your MFA settings and recovery codes</p>
      </div>

      {error && <Alert variant="danger">{error}</Alert>}
      {success && <Alert variant="success">{success}</Alert>}

      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-lg font-semibold text-text">Authenticator app</h2>
              <p className="text-text-muted">Manage two-factor authentication for this account.</p>
            </div>
            <Badge variant="info">Security</Badge>
          </div>
        </CardHeader>
        <CardContent className="space-y-4">
          <Button variant="secondary" onClick={handleDisable} loading={disableMutation.isPending}>
            Disable MFA
          </Button>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <h2 className="text-lg font-semibold text-text">Recovery codes</h2>
          <p className="text-text-muted">
            Single-use codes to regain access if you lose your authenticator device
          </p>
        </CardHeader>
        <CardContent className="space-y-4">
          <Button variant="primary" onClick={handleGenerateCodes} loading={generateCodesMutation.isPending}>
            {recoveryCodes.length === 0 ? 'Generate recovery codes' : 'Regenerate recovery codes'}
          </Button>

          {showCodes && recoveryCodes.length > 0 && (
            <div className="space-y-3 p-4 bg-surface-muted rounded-md border border-border">
              <div className="flex items-center justify-between">
                <span className="font-medium text-text">Your recovery codes</span>
                <Button variant="ghost" size="sm" onClick={() => setShowCodes(false)}>
                  Hide
                </Button>
              </div>
              <Alert variant="warning" className="text-sm">
                <strong>Save these codes now.</strong> They won't be shown again.
                Each code can only be used once.
              </Alert>
              <div className="grid grid-cols-2 gap-2 font-mono text-sm">
                {recoveryCodes.map((code, i) => (
                  <div key={i} className="p-2 bg-surface border border-border rounded">
                    {code}
                  </div>
                ))}
              </div>
              <Button variant="ghost" size="sm" onClick={() => {
                navigator.clipboard.writeText(recoveryCodes.join('\n'))
                setSuccess('Codes copied to clipboard')
              }}>
                Copy all codes
              </Button>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
