import React from 'react'
import { Eye, EyeOff } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'

interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string
  error?: string
  helperText?: string
  leadingIcon?: LucideIcon
}

export const Input = React.forwardRef<HTMLInputElement, InputProps>(
  ({ label, error, helperText, leadingIcon: LeadingIcon, className = '', id, type, ...props }, ref) => {
    const [passwordVisible, setPasswordVisible] = React.useState(false)
    const inputId = id || label?.toLowerCase().replace(/\s+/g, '-')
    const isPassword = type === 'password'

    return (
      <div className="w-full">
        {label && (
          <div className="mb-1.5 flex items-center justify-between gap-3">
            <label htmlFor={inputId} className="m-0 text-sm font-medium text-text">
              {label}
            </label>
          </div>
        )}
        <div className="group relative">
          {LeadingIcon && (
            <LeadingIcon
              className={`pointer-events-none absolute left-3.5 top-1/2 z-10 h-[18px] w-[18px] -translate-y-1/2 transition-colors ${error ? 'text-danger' : 'text-slate-400 group-focus-within:text-primary'}`}
              aria-hidden="true"
            />
          )}
          <input
            ref={ref}
            id={inputId}
            type={isPassword && passwordVisible ? 'text' : type}
            className={`input h-[48px] ${LeadingIcon ? 'pl-11' : ''} ${isPassword ? 'pr-12' : ''} ${error ? 'animate-field-error border-danger bg-danger/5 focus:border-danger focus:ring-danger/20' : ''} ${className}`}
            aria-invalid={error ? 'true' : 'false'}
            aria-describedby={error ? `${inputId}-error` : helperText ? `${inputId}-helper` : undefined}
            {...props}
          />
          {isPassword && (
            <button
              type="button"
              onClick={() => setPasswordVisible((visible) => !visible)}
              className="absolute right-1.5 top-1/2 z-10 inline-flex h-9 w-9 -translate-y-1/2 items-center justify-center rounded text-slate-500 transition-colors hover:bg-slate-100 hover:text-text focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-1"
              aria-label={passwordVisible ? 'Hide password' : 'Show password'}
              aria-pressed={passwordVisible}
              aria-controls={inputId}
              title={passwordVisible ? 'Hide password' : 'Show password'}
            >
              {passwordVisible ? (
                <EyeOff className="h-[18px] w-[18px]" aria-hidden="true" />
              ) : (
                <Eye className="h-[18px] w-[18px]" aria-hidden="true" />
              )}
            </button>
          )}
        </div>
        {error && (
          <p id={`${inputId}-error`} className="mt-1 text-sm text-danger" role="alert">
            {error}
          </p>
        )}
        {helperText && !error && (
          <p id={`${inputId}-helper`} className="mt-1 text-sm text-text-muted">
            {helperText}
          </p>
        )}
      </div>
    )
  }
)

Input.displayName = 'Input'