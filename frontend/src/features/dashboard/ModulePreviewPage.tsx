import { Link } from 'react-router-dom'
import { ArrowLeft, ArrowRight, BookOpen, Bell, GraduationCap, Settings, Users } from 'lucide-react'
import { Card, CardContent } from '@/shared/components/Card'
import { Badge } from '@/shared/components/Badge'

const modules = {
  students: {
    title: 'Student records',
    description: 'A focused workspace for authorized teams to manage student profiles, enrolment, and school relationships.',
    icon: Users,
    items: ['Student profiles and enrolment history', 'Guardian relationships', 'Class allocation and student lifecycle'],
  },
  academics: {
    title: 'Academics',
    description: 'A workspace for the academic structure behind classes, subjects, school terms, and teaching.',
    icon: GraduationCap,
    items: ['Classes, grades, and arms', 'Subjects and teacher assignments', 'Sessions, terms, and timetables'],
  },
  examinations: {
    title: 'Examinations',
    description: 'A secure home for assessment setup, computer-based tests, grading, and controlled result publication.',
    icon: BookOpen,
    items: ['Assessment and question management', 'Scheduled tests and attempts', 'Reviewed grading and result publication'],
  },
  notifications: {
    title: 'Notifications',
    description: 'A place to review school communications and delivery status when those workflows are available.',
    icon: Bell,
    items: ['School announcements', 'Guardian communication preferences', 'Delivery and follow-up status'],
  },
  settings: {
    title: 'School settings',
    description: 'Manage school-wide configuration and access policies from a dedicated administrative workspace.',
    icon: Settings,
    items: ['School profile and academic setup', 'Staff access and permissions', 'Security and privacy controls'],
  },
} as const

type ModuleKey = keyof typeof modules

export function ModulePreviewPage({ module }: { module: ModuleKey }) {
  const { title, description, icon: Icon, items } = modules[module]

  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <Link to="/dashboard" className="inline-flex items-center gap-2 text-sm font-medium text-text-muted hover:text-primary">
        <ArrowLeft className="h-4 w-4" aria-hidden="true" />
        Back to overview
      </Link>

      <Card className="overflow-hidden">
        <div className="grid lg:grid-cols-[1fr_0.8fr]">
          <CardContent className="flex flex-col justify-center p-6 sm:p-10">
            <Badge variant="info" className="mb-5 w-fit">In development</Badge>
            <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-primary/10 text-primary">
              <Icon className="h-6 w-6" aria-hidden="true" />
            </div>
            <h1 className="text-3xl font-semibold tracking-tight text-text">{title}</h1>
            <p className="mt-3 max-w-xl leading-7 text-text-muted">{description}</p>
            <p className="mt-5 text-sm text-text-muted">
              This area is not available in the current build. No school records are shown or changed here.
            </p>
            <Link
              to="/dashboard"
              className="mt-7 inline-flex w-fit items-center justify-center gap-2 rounded-md bg-primary px-4 py-2.5 text-sm font-medium text-white transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
            >
              Return to overview
              <ArrowRight className="h-4 w-4" aria-hidden="true" />
            </Link>
          </CardContent>

          <div className="relative min-h-64 overflow-hidden bg-slate-900 p-6 sm:p-10">
            <div
              className="absolute inset-0 bg-cover bg-center opacity-55"
              style={{
                backgroundImage:
                  'linear-gradient(135deg, rgba(15, 23, 42, .25), rgba(15, 23, 42, .85)), url("https://images.unsplash.com/photo-1509062522246-3755977927d7?auto=format&fit=crop&w=1200&q=80")',
              }}
              aria-hidden="true"
            />
            <div className="relative flex h-full flex-col justify-end">
              <p className="text-sm font-semibold uppercase tracking-[0.16em] text-sky-100">Planned capabilities</p>
              <ul className="mt-4 space-y-3">
                {items.map((item) => (
                  <li key={item} className="flex items-start gap-3 text-sm leading-6 text-white">
                    <span className="mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-sky-300" aria-hidden="true" />
                    {item}
                  </li>
                ))}
              </ul>
            </div>
          </div>
        </div>
      </Card>
    </div>
  )
}
