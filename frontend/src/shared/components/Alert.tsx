import React from 'react'
import { X, AlertCircle, CheckCircle, Info, AlertTriangle } from 'lucide-react'

interface AlertProps extends React.HTMLAttributes<HTMLDivElement> {
  variant?: 'success' | 'warning' | 'danger' | 'info'
  title?: string
  onClose?: () => void
}

export const Alert = React.forwardRef<HTMLDivElement, AlertProps>(
  ({ variant = 'info', title, onClose, className = '', children, ...props }, ref) => {
    const variantClasses = {
      success: 'bg-success/10 border-success text-success',
      warning: 'bg-warning/10 border-warning text-warning',
      danger: 'bg-danger/10 border-danger text-danger',
      info: 'bg-info/10 border-info text-info',
    }

    const icons = {
      success: <CheckCircle className="w-5 h-5 flex-shrink-0" aria-hidden="true" />,
      warning: <AlertTriangle className="w-5 h-5 flex-shrink-0" aria-hidden="true" />,
      danger: <AlertCircle className="w-5 h-5 flex-shrink-0" aria-hidden="true" />,
      info: <Info className="w-5 h-5 flex-shrink-0" aria-hidden="true" />,
    }

    return (
      <div
        ref={ref}
        className={`flex gap-3 p-4 rounded-md border ${variantClasses[variant]} ${className}`}
        role="alert"
        {...props}
      >
        {icons[variant]}
        <div className="flex-1 min-w-0">
          {title && <h4 className="font-medium">{title}</h4>}
          <div className="mt-1 text-sm">{children}</div>
        </div>
        {onClose && (
          <button
            type="button"
            onClick={onClose}
            className="flex-shrink-0 p-1 rounded hover:bg-black/5 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
            aria-label="Dismiss"
          >
            <X className="w-4 h-4" aria-hidden="true" />
          </button>
        )}
      </div>
    )
  }
)

Alert.displayName = 'Alert'