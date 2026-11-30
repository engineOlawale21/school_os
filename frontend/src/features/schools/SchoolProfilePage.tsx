import { Link, useParams } from 'react-router-dom'
import { ArrowLeft, BookOpen, Building2, CheckCircle2, ChevronRight, GraduationCap, MapPin, ShieldCheck, Users } from 'lucide-react'
import { Card, CardHeader, CardContent } from '@/shared/components/Card'
import { Badge } from '@/shared/components/Badge'
import { Button } from '@/shared/components/Button'
import { useAuth } from '@/features/auth'
import { useSchool } from '@/shared/lib/api'

const quickActions = [
  { title: 'Dashboard', detail: 'Open your school workspace', href: '/dashboard', icon: Building2, tone: 'primary' },
  { title: 'Students', detail: 'Student records and enrolment', href: '/students', icon: Users, tone: 'success' },
  { title: 'Academics', detail: 'Classes, subjects, and terms', href: '/academics', icon: BookOpen, tone: 'warning' },
  { title: 'Examinations', detail: 'Assessments and results', href: '/examinations', icon: GraduationCap, tone: 'info' },
] as const

const toneClasses = {
  primary: 'bg-primary/10 text-primary',
  success: 'bg-success/10 text-success',
  warning: 'bg-warning/10 text-warning',
  info: 'bg-info/10 text-info',
} as const

export function SchoolProfilePage() {
  const { schoolId } = useParams<{ schoolId: string }>()
  const { me, currentSchool, schools, setCurrentSchool } = useAuth()
  const { data: school, isLoading, error } = useSchool(me?.id, schoolId ?? '')

  if (!schoolId) {
    return (
      <div className="mx-auto max-w-2xl py-12 text-center">
        <ShieldCheck className="mx-auto mb-4 h-12 w-12 text-danger" aria-hidden="true" />
        <h1 className="text-2xl font-bold text-text">School not found</h1>
        <p className="mt-2 text-text-muted">Missing school identifier in the route.</p>
        <Link to="/schools" className="mt-4 inline-flex items-center gap-2 text-primary hover:underline">
          <ArrowLeft className="h-4 w-4" aria-hidden="true" />
          Back to schools
        </Link>
      </div>
    )
  }

  const isCurrentSchool = currentSchool?.id === schoolId

  if (isLoading) {
    return (
      <div className="mx-auto max-w-4xl space-y-6">
        <div className="animate-pulse space-y-6">
          <div className="h-8 w-3/4 rounded bg-surface-muted" />
          <div className="grid gap-4 md:grid-cols-3">
            {[1, 2, 3].map((index) => (
              <div key={index} className="h-32 rounded bg-surface-muted" />
            ))}
          </div>
        </div>
      </div>
    )
  }

  if (error || !school) {
    return (
      <div className="mx-auto max-w-2xl py-12 text-center">
        <ShieldCheck className="mx-auto mb-4 h-12 w-12 text-danger" aria-hidden="true" />
        <h1 className="text-2xl font-bold text-text">School not found</h1>
        <p className="mt-2 text-text-muted">You don’t have access to this school or it doesn’t exist.</p>
        <Link to="/schools" className="mt-4 inline-flex items-center gap-2 text-primary hover:underline">
          <ArrowLeft className="h-4 w-4" aria-hidden="true" />
          Back to schools
        </Link>
      </div>
    )
  }

  const currentSchoolData = schools.find((item) => item.id === schoolId) ?? school

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div className="flex flex-col gap-4 rounded-2xl border border-border bg-surface p-5 shadow-sm md:flex-row md:items-center md:justify-between">
        <div>
          <div className="mb-2 flex items-center gap-2 text-sm text-text-muted">
            <Building2 className="h-4 w-4 text-primary" aria-hidden="true" />
            <span>Campus profile</span>
          </div>
          <h1 className="text-2xl font-bold text-text md:text-3xl">{school.displayName}</h1>
          <p className="mt-1 text-text-muted">School profile, configuration, and operational readiness</p>
        </div>

        <div className="flex items-center gap-2">
          {isCurrentSchool ? (
            <Badge variant="success">Active school</Badge>
          ) : (
            <Button variant="secondary" onClick={() => setCurrentSchool(currentSchoolData)}>
              Switch to this school
            </Button>
          )}
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        <Card>
          <CardHeader className="pb-2">
            <div className="flex items-center gap-2">
              <MapPin className="h-5 w-5 text-primary" aria-hidden="true" />
              <h3 className="text-sm font-medium text-text-muted">Timezone</h3>
            </div>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold text-text">{school.timezone}</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <div className="flex items-center gap-2">
              <ShieldCheck className="h-5 w-5 text-primary" aria-hidden="true" />
              <h3 className="text-sm font-medium text-text-muted">School access</h3>
            </div>
          </CardHeader>
          <CardContent>
            <Badge variant="success">Available to your account</Badge>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <div className="flex items-center gap-2">
              <Users className="h-5 w-5 text-primary" aria-hidden="true" />
              <h3 className="text-sm font-medium text-text-muted">School ID</h3>
            </div>
          </CardHeader>
          <CardContent>
            <code className="text-sm font-mono text-text-muted">{school.id}</code>
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-6 xl:grid-cols-[1.2fr_0.8fr]">
        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <GraduationCap className="h-5 w-5 text-primary" aria-hidden="true" />
              <h2 className="text-lg font-semibold text-text">Quick actions</h2>
            </div>
          </CardHeader>
          <CardContent className="space-y-3">
            {quickActions.map(({ title, detail, href, icon: Icon, tone }) => (
              <Link key={title} to={href} className="group flex items-center gap-3 rounded-lg bg-surface-muted p-3 transition-colors hover:bg-surface">
                <div className={`flex h-10 w-10 items-center justify-center rounded-lg ${toneClasses[tone]}`}>
                  <Icon className="h-5 w-5" aria-hidden="true" />
                </div>
                <div className="min-w-0 flex-1">
                  <p className="font-medium text-text">{title}</p>
                  <p className="text-sm text-text-muted">{detail}</p>
                </div>
                <ChevronRight className="h-4 w-4 text-text-muted transition-colors group-hover:text-primary" aria-hidden="true" />
              </Link>
            ))}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <div className="flex items-center gap-2">
              <CheckCircle2 className="h-5 w-5 text-primary" aria-hidden="true" />
              <h2 className="text-lg font-semibold text-text">About this workspace</h2>
            </div>
          </CardHeader>
          <CardContent>
            <p className="leading-7 text-text-muted">
              SchoolOS keeps school information within the school context selected for your account.
              Operational settings and safeguarding indicators will appear here when their verified
              configuration is available.
            </p>
            <Link to="/dashboard" className="mt-5 inline-flex items-center gap-2 text-sm font-semibold text-primary hover:underline">
              Go to workspace
              <ChevronRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
