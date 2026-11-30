import { Link, NavLink, useLocation, useNavigate } from 'react-router-dom'
import { LayoutDashboard, Users, GraduationCap, BookOpen, Bell, Settings, LogOut, ChevronLeft, ChevronRight, School, Shield } from 'lucide-react'
import { useAuth } from '@/features/auth'
import { Button } from '@/shared/components/Button'

const navigation = [
  { name: 'Dashboard', href: '/dashboard', icon: LayoutDashboard },
  { name: 'Students', href: '/students', icon: Users },
  { name: 'Academics', href: '/academics', icon: GraduationCap },
  { name: 'Examinations', href: '/examinations', icon: BookOpen },
  { name: 'Notifications', href: '/notifications', icon: Bell },
  { name: 'Settings', href: '/settings', icon: Settings },
]

export function Sidebar({ isCollapsed, onToggle }: { isCollapsed: boolean; onToggle: () => void }) {
  const location = useLocation()
  const navigate = useNavigate()
  const { currentSchool, schools, logout, isAuthenticated, setCurrentSchool } = useAuth()

  if (!isAuthenticated) return null

  const handleSchoolSwitch = (schoolId: string) => {
    const selectedSchool = schools.find((school) => school.id === schoolId)
    if (!selectedSchool) return

    setCurrentSchool(selectedSchool)
    navigate(`/schools/${selectedSchool.id}`)
  }

  return (
    <aside
      className={`fixed inset-y-0 left-0 z-40 flex flex-col border-r border-border bg-surface transition-all duration-200 ${isCollapsed ? 'w-16' : 'w-64'}`}
      aria-label="Main navigation"
    >
      <div className="flex h-16 items-center justify-between border-b border-border px-4">
        {!isCollapsed && (
          <Link to="/dashboard" className="flex items-center gap-2" aria-label="SchoolOS Home">
            <School className="h-6 w-6 text-primary" aria-hidden="true" />
            <span className="font-semibold text-text">SchoolOS</span>
          </Link>
        )}
        <Button
          variant="ghost"
          size="sm"
          onClick={onToggle}
          aria-label={isCollapsed ? 'Expand sidebar' : 'Collapse sidebar'}
          className={isCollapsed ? 'ml-auto' : ''}
        >
          {isCollapsed ? <ChevronRight className="h-5 w-5" /> : <ChevronLeft className="h-5 w-5" />}
        </Button>
      </div>

      <nav className="flex-1 space-y-1 overflow-y-auto p-3" role="navigation" aria-label="Main">
        {navigation.map((item) => {
          const isActive = location.pathname === item.href || location.pathname.startsWith(item.href + '/')
          return (
            <NavLink
              key={item.name}
              to={item.href}
              className={({ isActive: active }) =>
                `flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors ${
                  active ? 'bg-primary/10 text-primary' : 'text-text-muted hover:bg-surface-muted hover:text-text'
                } ${isCollapsed ? 'justify-center' : ''}`
              }
              aria-current={isActive ? 'page' : undefined}
              title={isCollapsed ? item.name : undefined}
            >
              <item.icon className="h-5 w-5 shrink-0" aria-hidden="true" />
              {!isCollapsed && <span>{item.name}</span>}
            </NavLink>
          )
        })}
      </nav>

      <div className="space-y-3 border-t border-border p-3">
        {!isCollapsed && currentSchool && (
          <div className="rounded-md border border-border bg-surface-muted p-2">
            <div className="mb-2 flex items-center gap-2 text-xs font-medium uppercase tracking-[0.08em] text-text-muted">
              <Shield className="h-3.5 w-3.5 text-primary" aria-hidden="true" />
              Active campus
            </div>
            <p className="truncate text-sm font-medium text-text">{currentSchool.displayName}</p>
            <p className="truncate text-xs text-text-muted">{currentSchool.timezone}</p>
          </div>
        )}

        {!isCollapsed && schools.length > 1 && (
          <div>
            <label htmlFor="school-switcher" className="label mb-2">
              Switch school
            </label>
            <select
              id="school-switcher"
              value={currentSchool?.id ?? ''}
              onChange={(event) => handleSchoolSwitch(event.target.value)}
              className="input"
              aria-label="Switch current school"
            >
              {schools.map((school) => (
                <option key={school.id} value={school.id}>
                  {school.displayName}
                </option>
              ))}
            </select>
          </div>
        )}

        <Button variant="ghost" size="sm" onClick={logout} className="w-full justify-start" disabled={!isAuthenticated}>
          <LogOut className="h-4 w-4" aria-hidden="true" />
          {!isCollapsed && <span>Logout</span>}
        </Button>
      </div>
    </aside>
  )
}
