import { Link } from 'react-router-dom'
import { ArrowLeft, Mail, ShieldCheck } from 'lucide-react'
import { Alert } from '@/shared/components/Alert'
import { Card, CardContent, CardHeader } from '@/shared/components/Card'
import { AuthShell } from '@/shared/components/AuthShell'

export function SignupPage() {
  return (
    <AuthShell>
      <Card className="border-border/80 bg-white shadow-xl shadow-slate-900/5">
        <CardHeader className="border-0 px-6 pb-4 pt-8 text-left sm:px-8">
          <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10 text-primary">
            <ShieldCheck className="h-6 w-6" aria-hidden="true" />
          </div>
          <h1 className="text-2xl font-bold text-text">School access is invitation-only</h1>
          <p className="mt-2 leading-6 text-text-muted">
            Accounts are provisioned by an authorized school administrator. Public account creation is unavailable.
          </p>
        </CardHeader>
        <CardContent className="space-y-5 px-7 pb-9 sm:px-9">
          <Alert variant="info">
            Invitation acceptance is not available yet. Contact your school administrator to confirm when access setup is ready.
          </Alert>
          <div className="flex items-start gap-3 rounded-lg border border-border bg-surface-muted p-4">
            <Mail className="mt-0.5 h-5 w-5 shrink-0 text-primary" aria-hidden="true" />
            <p className="text-sm leading-6 text-text-muted">
              Do not send passwords or authenticator setup keys by email. Your administrator will never need them.
            </p>
          </div>
          <Link
            to="/login"
            className="inline-flex w-full items-center justify-center gap-2 rounded-md border border-border px-4 py-2.5 text-sm font-medium text-text transition-colors hover:bg-surface-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
          >
            <ArrowLeft className="h-4 w-4" aria-hidden="true" />
            Back to sign in
          </Link>
        </CardContent>
      </Card>
    </AuthShell>
  )
}
