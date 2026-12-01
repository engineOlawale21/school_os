import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { AcceptInvitationPage } from './AcceptInvitationPage'

const invitation = vi.hoisted(() => ({
  mutateAsync: vi.fn(),
}))

vi.mock('@/shared/lib/api', () => ({
  useAcceptInvitation: () => ({
    mutateAsync: invitation.mutateAsync,
    isPending: false,
  }),
}))

function renderPage() {
  return render(
    <MemoryRouter initialEntries={['/accept-invitation']}>
      <AcceptInvitationPage />
    </MemoryRouter>,
  )
}

describe('AcceptInvitationPage', () => {
  beforeEach(() => {
    invitation.mutateAsync.mockReset()
    window.history.replaceState(null, '', '/accept-invitation')
  })

  it('clears the fragment before submitting the invitation token and password', async () => {
    const token = 'one-time-invitation-token'
    window.history.replaceState(null, '', `/accept-invitation#token=${token}`)
    invitation.mutateAsync.mockResolvedValue({ accepted: true })

    renderPage()

    expect(await screen.findByRole('button', { name: /accept invitation/i })).toBeInTheDocument()
    expect(window.location.hash).toBe('')

    fireEvent.change(screen.getByLabelText('Password'), {
      target: { value: 'a secure password' },
    })
    fireEvent.click(screen.getByRole('button', { name: /accept invitation/i }))

    await waitFor(() => {
      expect(invitation.mutateAsync).toHaveBeenCalledWith({
        token,
        password: 'a secure password',
      })
    })
    expect(await screen.findByRole('heading', { name: 'Invitation accepted' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /continue to sign in/i })).toHaveAttribute('href', '/login')
    expect(window.location.hash).toBe('')
  })

  it('shows an actionable message when the link has no token', async () => {
    window.history.replaceState(null, '', '/accept-invitation?token=must-not-be-read')

    renderPage()

    expect(await screen.findByText(/invitation link is missing or invalid/i)).toBeInTheDocument()
    expect(screen.queryByLabelText('Password')).not.toBeInTheDocument()
    expect(window.location.search).toBe('')
    expect(invitation.mutateAsync).not.toHaveBeenCalled()
  })

  it('keeps the token only in component memory after an API failure and allows retry', async () => {
    const token = 'retryable-invitation-token'
    window.history.replaceState(null, '', `/accept-invitation#token=${token}`)
    invitation.mutateAsync.mockRejectedValueOnce(new Error('Invitation has expired'))
      .mockResolvedValueOnce({ accepted: true })

    renderPage()
    fireEvent.change(await screen.findByLabelText('Password'), {
      target: { value: 'a secure password' },
    })

    fireEvent.click(screen.getByRole('button', { name: /accept invitation/i }))
    expect(await screen.findByText('Invitation has expired')).toBeInTheDocument()
    expect(window.location.hash).toBe('')

    fireEvent.click(screen.getByRole('button', { name: /accept invitation/i }))
    await waitFor(() => expect(invitation.mutateAsync).toHaveBeenCalledTimes(2))
    expect(invitation.mutateAsync).toHaveBeenLastCalledWith({
      token,
      password: 'a secure password',
    })
  })
})
