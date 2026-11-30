import { Link } from 'react-router-dom'
import { ArrowRight, Bell, BookOpen, Building2, GraduationCap, MapPin, Settings, Users } from 'lucide-react'
import { Badge } from '@/shared/components/Badge'
import { Card, CardContent } from '@/shared/components/Card'
import { useAuth } from '@/features/auth'

const modules = [
  { title: 'Students', description: 'Student profiles and enrolment', href: '/students', icon: Users },
  { title: 'Academics', description: 'Classes, subjects, and terms', href: '/academics', icon: GraduationCap },
  { title: 'Examinations', description: 'Assessments and results', href: '/examinations', icon: BookOpen },
  { title: 'Notifications', description: 'School and family updates', href: '/notifications', icon: Bell },
  { title: 'Settings', description: 'School configuration and access', href: '/settings', icon: Settings },
] as const

export function DashboardPage() {
  const { currentSchool } = useAuth()

  return (
    <div className="mx-auto max-w-7xl space-y-8">
      <header className="relative overflow-hidden rounded-2xl bg-slate-900">
        <div
          className="absolute inset-0 bg-cover bg-center opacity-45"
          style={{
            backgroundImage:
              'linear-gradient(90deg, rgba(15, 23, 42, .94) 0%, rgba(15, 23, 42, .68) 58%, rgba(15, 23, 42, .35) 100%), url("https://images.unsplash.com/photo-1509062522246-3755977927d7?auto=format&fit=crop&w=1600&q=80")',
          }}
          aria-hidden="true"
        />
        <div className="relative max-w-3xl px-6 py-10 sm:px-10 sm:py-14">
          <div className="mb-4 flex items-center gap-2 text-sm font-medium text-sky-100">
            <Building2 className="h-4 w-4" aria-hidden="true" />
            <span>School workspace</span>
          </div>
          <h1 className="text-3xl font-semibold tracking-tight text-white sm:text-4xl">
            {currentSchool?.displayName ?? 'Welcome to SchoolOS'}
          </h1>
          <p className="mt-3 max-w-2xl leading-7 text-slate-100/90">
            A connected workspace for your school’s operations, academics, and community.
          </p>
        </div>
      </header>

      <section aria-labelledby="workspace-heading">
        <div className="mb-4 flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h2 id="workspace-heading" className="text-xl font-semibold text-text">Your workspace</h2>
            <p className="mt-1 text-sm text-text-muted">
              Choose an area to explore. Modules still in development are clearly marked.
            </p>
          </div>
          <Badge variant="info">School context active</Badge>
        </div>
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {modules.map(({ title, description, href, icon: Icon }) => (
            <Link
              key={title}
              to={href}
              className="group rounded-xl border border-border bg-surface p-5 transition-all hover:-translate-y-0.5 hover:border-primary/40 hover:shadow-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
            >
              <div className="flex items-start justify-between gap-3">
                <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-primary/10 text-primary">
                  <Icon className="h-5 w-5" aria-hidden="true" />
                </span>
                <ArrowRight className="h-4 w-4 text-text-muted transition-transform group-hover:translate-x-1 group-hover:text-primary" aria-hidden="true" />
              </div>
              <h3 className="mt-4 font-semibold text-text">{title}</h3>
              <p className="mt-1 text-sm text-text-muted">{description}</p>
              <p className="mt-4 text-xs font-medium text-text-muted">In development</p>
            </Link>
          ))}
        </div>
      </section>

      <Card>
        <CardContent className="flex flex-col gap-5 p-5 sm:flex-row sm:items-center sm:justify-between sm:p-6">
          <div className="flex items-start gap-4">
            <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-slate-700">
              <MapPin className="h-5 w-5" aria-hidden="true" />
            </span>
            <div>
              <h2 className="font-semibold text-text">School details</h2>
              <p className="mt-1 text-sm text-text-muted">
                {currentSchool?.displayName ?? 'No school selected'}
                {currentSchool?.timezone ? ` · ${currentSchool.timezone}` : ''}
              </p>
              <p className="mt-2 text-sm leading-6 text-text-muted">
                Operational metrics will appear here when the corresponding school data is connected.
              </p>
            </div>
          </div>
          {currentSchool && (
            <Link
              to={`/schools/${currentSchool.id}`}
              className="inline-flex items-center gap-2 text-sm font-semibold text-primary hover:underline"
            >
              View school profile
              <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
