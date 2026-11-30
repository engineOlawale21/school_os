import type { ReactNode } from 'react'
import { BookOpen, School, ShieldCheck, Users } from 'lucide-react'
import { Link } from 'react-router-dom'

interface AuthShellProps {
  children: ReactNode
}

const highlights = [
  { icon: Users, text: 'Purpose-built for school communities' },
  { icon: BookOpen, text: 'One place for the work that matters' },
  { icon: ShieldCheck, text: 'Designed with privacy in mind' },
]

export function AuthShell({ children }: AuthShellProps) {
  return (
    <main className="h-screen h-[100svh] overflow-hidden bg-[#f4f6f8]">
      <div className="mx-auto grid h-full max-w-[1440px] lg:grid-cols-[1.05fr_0.95fr]">
        <section
          aria-label="SchoolOS introduction"
          className="relative hidden h-full overflow-hidden bg-slate-900 bg-cover bg-center lg:block"
          style={{
            backgroundImage:
              'linear-gradient(180deg, rgba(10, 25, 46, 0.18) 0%, rgba(10, 25, 46, 0.90) 100%), url("https://images.unsplash.com/photo-1509062522246-3755977927d7?auto=format&fit=crop&w=1800&q=85")',
          }}
        >
          <div className="absolute inset-0 bg-gradient-to-br from-slate-950/15 via-transparent to-slate-950/35" />
          <div className="relative flex h-full flex-col justify-between p-8 text-white xl:p-12">
            <Link to="/login" className="inline-flex w-fit items-center gap-3 rounded-lg text-white focus-visible:ring-white">
              <span className="flex h-11 w-11 items-center justify-center rounded-xl bg-white/15 backdrop-blur-sm">
                <School className="h-6 w-6" aria-hidden="true" />
              </span>
              <span className="text-lg font-semibold tracking-tight">SchoolOS</span>
            </Link>

            <div className="max-w-xl pb-4">
              <p className="mb-3 text-xs font-semibold uppercase tracking-[0.14em] text-sky-100 xl:text-sm">
                A clearer school day starts here
              </p>
              <h1 className="text-3xl font-semibold leading-tight tracking-tight xl:text-4xl">
                Bring your school community into focus.
              </h1>
              <p className="mt-4 max-w-lg text-sm leading-6 text-slate-100/90 xl:text-base xl:leading-7">
                SchoolOS helps school teams coordinate the everyday work of learning, operations, and family communication.
              </p>
              <ul className="mt-6 space-y-2.5">
                {highlights.map(({ icon: Icon, text }) => (
                  <li key={text} className="flex items-center gap-3 text-sm text-white/95">
                    <span className="flex h-8 w-8 items-center justify-center rounded-full bg-white/15">
                      <Icon className="h-4 w-4" aria-hidden="true" />
                    </span>
                    {text}
                  </li>
                ))}
              </ul>
              <p className="mt-6 text-xs text-white/70">
                Tools for school leaders, staff, learners, and guardians.
              </p>
            </div>
          </div>
        </section>

        <section className="flex h-full min-h-0 flex-col items-center justify-center overflow-hidden px-5 py-5 sm:px-8 sm:py-6">
          <Link to="/login" className="mb-4 inline-flex items-center gap-2 text-lg font-semibold text-text lg:hidden">
            <School className="h-6 w-6 text-primary" aria-hidden="true" />
            SchoolOS
          </Link>
          <div className="w-full max-w-[440px]">{children}</div>
          <p className="mt-4 max-w-[440px] text-center text-xs leading-5 text-text-muted">
            Protect student and school information. Share only what your role permits.
          </p>
        </section>
      </div>
    </main>
  )
}
