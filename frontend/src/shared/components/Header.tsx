import { Link } from 'react-router-dom'
import { Menu, Bell, LogOut, School } from 'lucide-react'
import { useAuth } from '@/features/auth'
import { Button } from '@/shared/components/Button'
import { Badge } from '@/shared/components/Badge'

export function Header({ onMenuClick }: { onMenuClick: () => void }) {
  const { me, currentSchool, isAuthenticated, logout } = useAuth()

  if (!isAuthenticated) return null

  return (
    <header className="sticky top-0 z-30 h-16 bg-surface border-b border-border flex items-center px-4 gap-4">
      <Button variant="ghost" size="sm" onClick={onMenuClick} aria-label="Toggle menu" className="lg:hidden">
        <Menu className="w-5 h-5" aria-hidden="true" />
      </Button>

      <div className="flex-1 flex items-center justify-between">
        <div className="flex items-center gap-4">
          {currentSchool && (
            <Link to="/dashboard" className="flex items-center gap-2 text-text hover:text-primary transition-colors">
              <School className="w-5 h-5" aria-hidden="true" />
              <span className="font-medium truncate max-w-[200px]">{currentSchool.displayName}</span>
              <Badge variant="info">{currentSchool.timezone}</Badge>
            </Link>
          )}
        </div>

        <div className="flex items-center gap-3">
          <Link
            to="/notifications"
            className="inline-flex h-9 w-9 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-surface-muted hover:text-text focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2"
            aria-label="Notifications"
            title="Notifications"
          >
            <Bell className="w-5 h-5" aria-hidden="true" />
          </Link>

          <div className="flex items-center gap-2 pl-3 border-l border-border lg:hidden">
            <span className="text-sm text-text-muted">{me?.id.slice(0, 8)}...</span>
          </div>

          <div className="hidden lg:flex items-center gap-3">
            <span className="text-sm text-text-muted">{me?.id.slice(0, 8)}...</span>
            <Button variant="ghost" size="sm" onClick={logout}>
              <LogOut className="w-4 h-4" aria-hidden="true" />
              <span>Logout</span>
            </Button>
          </div>
        </div>
      </div>
    </header>
  )
}
