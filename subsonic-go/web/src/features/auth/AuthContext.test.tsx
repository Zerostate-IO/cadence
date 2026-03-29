import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor, act } from '@testing-library/react'
import * as apiModule from '@/lib/api'
import { AuthProvider, useAuth } from './AuthContext'
import type { User } from './types'

const mockApi = vi.mocked(apiModule.api)

const mockUser: User = {
  id: 1,
  username: 'testuser',
  email: 'test@example.com',
  roles: ['user'],
}

vi.mock('@/lib/api', () => ({
  api: {
    get: vi.fn(),
    post: vi.fn(),
    delete: vi.fn(),
  },
}))

function renderWithAuth(ui: React.ReactNode) {
  return render(<AuthProvider>{ui}</AuthProvider>)
}

 function TestConsumer() {
    const auth = useAuth()
    return (
        <div>
            <span data-testid="loading">{auth.isLoading.toString()}</span>
            <span data-testid="authenticated">{auth.isAuthenticated.toString()}</span>
            <span data-testid="user">{auth.user?.username ?? 'null'}</span>
            <span data-testid="error">{auth.error ?? 'null'}</span>
            <button type="button" onClick={() => auth.login({ username: 'test', password: 'pass' }).catch(() => {})}>Login</button>
            <button type="button" onClick={() => auth.logout()}>Logout</button>
            <button type="button" onClick={() => auth.clearError()}>Clear Error</button>
            <button type="button" onClick={() => auth.invalidateSession()}>Invalidate</button>
        </div>
    )
}

describe('AuthContext', () => {
    beforeEach(() => {
        vi.clearAllMocks()
    })

    afterEach(() => {
        vi.clearAllMocks()
    })

    describe('initial session check', () => {
        it('sets authenticated state when session exists', async () => {
            mockApi.get.mockResolvedValueOnce(mockUser)

            renderWithAuth(<TestConsumer />)

            expect(screen.getByTestId('loading').textContent).toBe('true')

            await waitFor(() => {
                expect(screen.getByTestId('loading').textContent).toBe('false')
            })

            expect(screen.getByTestId('authenticated').textContent).toBe('true')
            expect(screen.getByTestId('user').textContent).toBe('testuser')
            expect(screen.getByTestId('error').textContent).toBe('null')
            expect(mockApi.get).toHaveBeenCalledWith('/api/session')
        })

        it('sets unauthenticated state when session check returns null', async () => {
            mockApi.get.mockResolvedValueOnce(null)

            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('loading').textContent).toBe('false')
            })

            expect(screen.getByTestId('authenticated').textContent).toBe('false')
            expect(screen.getByTestId('user').textContent).toBe('null')
            expect(screen.getByTestId('error').textContent).toBe('null')
        })

        it('sets unauthenticated state when session check fails', async () => {
            mockApi.get.mockRejectedValueOnce(new Error('Network error'))

            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('loading').textContent).toBe('false')
            })

            expect(screen.getByTestId('authenticated').textContent).toBe('false')
            expect(screen.getByTestId('user').textContent).toBe('null')
            expect(screen.getByTestId('error').textContent).toBe('null')
        })
    })

    describe('login', () => {
        it('authenticates user on successful login', async () => {
            mockApi.get.mockResolvedValueOnce(null)
            mockApi.post.mockResolvedValueOnce(mockUser)

            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('loading').textContent).toBe('false')
            })

            await act(async () => {
                screen.getByText('Login').click()
            })

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('true')
            })

            expect(screen.getByTestId('user').textContent).toBe('testuser')
            expect(screen.getByTestId('error').textContent).toBe('null')
            expect(mockApi.post).toHaveBeenCalledWith('/api/session', {
                username: 'test',
                password: 'pass',
            })
        })

        it('surfaces error on login failure', async () => {
            mockApi.get.mockResolvedValueOnce(null)
            // Create a deferred promise that won't reject until triggered
            let rejectLogin: (reason: unknown) => void
            const loginPromise = new Promise<never>((_, reject) => {
                rejectLogin = reject
            })
            mockApi.post.mockReturnValueOnce(loginPromise)

            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('loading').textContent).toBe('false')
            })

            await act(async () => {
                screen.getByText('Login').click()
                // Defer the rejection to next microtask to ensure it's handled after click
                await Promise.resolve().then(() => {
                    rejectLogin!(new Error('Invalid credentials'))
                })
                await loginPromise.catch(() => {})
            })

            await waitFor(() => {
                expect(screen.getByTestId('error').textContent).toBe('Invalid credentials')
            })

            expect(screen.getByTestId('authenticated').textContent).toBe('false')
            expect(screen.getByTestId('user').textContent).toBe('null')
        })

        it('clears auth state on logout', async () => {
            mockApi.get.mockResolvedValueOnce(mockUser)
            mockApi.delete.mockResolvedValueOnce(undefined)

            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('true')
            })

            await act(async () => {
                screen.getByText('Logout').click()
            })

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('false')
            })

            expect(screen.getByTestId('user').textContent).toBe('null')
            expect(screen.getByTestId('error').textContent).toBe('null')
            expect(mockApi.delete).toHaveBeenCalledWith('/api/session')
        })

        it('clears auth state even when logout API fails', async () => {
            mockApi.get.mockResolvedValueOnce(mockUser)
            mockApi.delete.mockRejectedValueOnce(new Error('Logout failed'))

            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('true')
            })

            await act(async () => {
                screen.getByText('Logout').click()
            })

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('false')
            })

            expect(screen.getByTestId('user').textContent).toBe('null')
        })
    })

    describe('401 event handling', () => {
        it('invalidates session on 401 API error event', async () => {
            mockApi.get.mockResolvedValueOnce(mockUser)

            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('true')
            })

            act(() => {
                window.dispatchEvent(
                    new CustomEvent('subsonic:api-error', {
                        detail: { error: { status: 401 } },
                    })
                )
            })

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('false')
            })

            expect(screen.getByTestId('user').textContent).toBe('null')
            expect(screen.getByTestId('error').textContent).toBe('Session expired. Please log in again.')
        })
    })

    describe('session invalidation', () => {
        it('invalidates session on 401 error event', async () => {
            mockApi.get.mockResolvedValueOnce(mockUser)
            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('true')
            })

            act(() => {
                window.dispatchEvent(
                    new CustomEvent('subsonic:api-error', {
                        detail: { error: { status: 401 } },
                    })
                )
            })

            await new Promise(resolve => setTimeout(resolve, 50))

            expect(screen.getByTestId('authenticated').textContent).toBe('false')
            expect(screen.getByTestId('user').textContent).toBe('null')
            expect(screen.getByTestId('error').textContent).toBe('Session expired. Please log in again.')
        })

        it('ignores non-401 error events', async () => {
            mockApi.get.mockResolvedValueOnce(mockUser)
            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('authenticated').textContent).toBe('true')
            })

            act(() => {
                window.dispatchEvent(
                    new CustomEvent('subsonic:api-error', {
                        detail: { error: { status: 500 } },
                    })
                )
            })

            await new Promise(resolve => setTimeout(resolve, 50))

            expect(screen.getByTestId('authenticated').textContent).toBe('true')
        })
    })

    describe('clearError', () => {
        it('clears error state', async () => {
            mockApi.get.mockResolvedValueOnce(null)
            let rejectLogin: (reason: unknown) => void
            const loginPromise = new Promise<never>((_, reject) => {
                rejectLogin = reject
            })
            mockApi.post.mockReturnValueOnce(loginPromise)

            renderWithAuth(<TestConsumer />)

            await waitFor(() => {
                expect(screen.getByTestId('loading').textContent).toBe('false')
            })

            await act(async () => {
                screen.getByText('Login').click()
                rejectLogin!(new Error('Login failed'))
                await loginPromise.catch(() => {})
            })

            await waitFor(() => {
                expect(screen.getByTestId('error').textContent).toBe('Login failed')
            })

            await act(async () => {
                screen.getByText('Clear Error').click()
            })

            await waitFor(() => {
                expect(screen.getByTestId('error').textContent).toBe('null')
            })
        })
    })
})