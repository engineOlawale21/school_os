import { useEffect } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { GraduationCap, MapPin, Clock } from 'lucide-react'
import { Card, CardContent } from '@/shared/components/Card'
import { Badge } from '@/shared/components/Badge'
import { Button } from '@/shared/components/Button'
import { useAuth } from '@/features/auth'
import { getApiErrorMessage } from '@/shared/lib/api'

export function SchoolChooserPage() {
  const { schools, me, logout, refreshMe, schoolLoadError, setCurrentSchool } = useAuth()
  const navigate = useNavigate()

  useEffect(() => {
    if (schools.length === 1) {
      navigate(`/schools/${schools[0].id}`)
    }
  }, [navigate, schools])

  if (!me) {
    return (
      <div className="min-h-screen flex items-center justify-center p-4">
        <div className="text-center">
          <div className="animate-spin w-8 h-8 border-2 border-primary border-t-transparent rounded-full mx-auto" aria-hidden="true" />
          <p className="mt-4 text-text-muted">Loading...</p>
        </div>
      </div>
    )
  }

  if (schools.length === 0) {
    if (schoolLoadError) {
      return (
        <div className="min-h-screen flex items-center justify-center p-4">
          <Card className="w-full max-w-md text-center" role="alert">
            <CardContent className="py-12">
              <h1 className="text-xl font-semibold text-text">Could not load your schools</h1>
              <p className="text-text-muted mt-2">{getApiErrorMessage(schoolLoadError)}</p>
              <Button onClick={() => void refreshMe()} className="mt-6">Try again</Button>
            </CardContent>
          </Card>
        </div>
      )
    }

    return (
      <div className="min-h-screen flex items-center justify-center p-4">
        <Card className="w-full max-w-md text-center">
          <CardContent className="py-12">
            <GraduationCap className="mx-auto w-12 h-12 text-text-muted" aria-hidden="true" />
            <h1 className="text-xl font-semibold text-text mt-4">No schools available</h1>
            <p className="text-text-muted mt-2">
              You don't have access to any schools yet. Contact your administrator.
            </p>
            <Button variant="ghost" onClick={logout} className="mt-6">
              Logout
            </Button>
          </CardContent>
        </Card>
      </div>
    )
  }

  if (schools.length === 1) {
    return (
      <div className="min-h-screen flex items-center justify-center p-4">
        <div className="text-center">
          <div className="animate-spin w-8 h-8 border-2 border-primary border-t-transparent rounded-full mx-auto" aria-hidden="true" />
          <p className="mt-4 text-text-muted">Redirecting to {schools[0].displayName}...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="min-h-screen flex items-center justify-center p-4 bg-surface-muted">
      <div className="w-full max-w-4xl">
        <div className="text-center mb-8">
          <h1 className="text-3xl font-bold text-text">Select your school</h1>
          <p className="text-text-muted mt-2">You have access to {schools.length} schools</p>
        </div>

        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {schools.map((school) => (
            <Link
              key={school.id}
              to={`/schools/${school.id}`}
              onClick={() => setCurrentSchool(school)}
              className="card p-6 hover:border-primary/50 hover:shadow-elevated transition-all duration-200 group"
            >
              <div className="flex items-start gap-4">
                <div className="w-14 h-14 bg-primary/10 rounded-xl flex items-center justify-center group-hover:scale-105 transition-transform">
                  <GraduationCap className="w-7 h-7 text-primary" aria-hidden="true" />
                </div>
                <div className="flex-1 min-w-0">
                  <h3 className="text-lg font-semibold text-text truncate">{school.displayName}</h3>
                  <div className="flex items-center gap-3 mt-2 text-sm text-text-muted">
                    <span className="flex items-center gap-1">
                      <MapPin className="w-3.5 h-3.5" aria-hidden="true" />
                      School
                    </span>
                    <span className="flex items-center gap-1">
                      <Clock className="w-3.5 h-3.5" aria-hidden="true" />
                      {school.timezone}
                    </span>
                  </div>
                </div>
              </div>
              <div className="mt-4 pt-4 border-t border-border flex items-center justify-between">
                <Badge variant="info">{school.id.slice(0, 8)}...</Badge>
                <span className="text-sm text-text-muted group-hover:text-primary transition-colors">
                  Enter →
                </span>
              </div>
            </Link>
          ))}
        </div>

        <div className="mt-8 text-center">
          <Button variant="ghost" onClick={logout}>
            Logout
          </Button>
        </div>
      </div>
    </div>
  )
}
