import { createContext, useContext, useState, useEffect, useCallback, type ReactNode } from 'react'
import { api } from '@/lib/api'
import type { AuthContextValue, AuthState, LoginCredentials, User } from './types'

const AuthContext = createContext<AuthContextValue | null>(null)

const initialState: AuthState = {
  user: null,
  isAuthenticated: false,
  isLoading: true,
  error: null,
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>(initialState)

  useEffect(() => {
    const checkSession = async () => {
      try {
        const user = await api.get<User>('/api/session')
        if (user) {
          setState({
            user,
            isAuthenticated: true,
            isLoading: false,
            error: null,
          })
        } else {
          setState({
            user: null,
            isAuthenticated: false,
            isLoading: false,
            error: null,
          })
        }
      } catch {
        setState({
          user: null,
          isAuthenticated: false,
          isLoading: false,
          error: null,
        })
      }
    }

    checkSession()
  }, [])

  const login = useCallback(async (credentials: LoginCredentials) => {
    setState(prev => ({ ...prev, isLoading: true, error: null }))

    try {
      const user = await api.post<User>('/api/session', credentials)
      setState({
        user,
        isAuthenticated: true,
        isLoading: false,
        error: null,
      })
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Login failed'
      setState(prev => ({
        ...prev,
        isLoading: false,
        error: message,
      }))
      throw err
    }
  }, [])

  const logout = useCallback(async () => {
    try {
      await api.delete('/api/session')
    } catch {
      // Ignore logout errors
    } finally {
      setState({
        user: null,
        isAuthenticated: false,
        isLoading: false,
        error: null,
      })
    }
  }, [])

  const invalidateSession = useCallback(() => {
    setState(prev => {
      if (!prev.isAuthenticated) return prev
      return {
        user: null,
        isAuthenticated: false,
        isLoading: false,
        error: 'Session expired. Please log in again.',
      }
    })
  }, [])

  useEffect(() => {
    const handleApiError = (event: CustomEvent<{ error: { status: number } }>) => {
      if (event.detail.error.status === 401) {
        invalidateSession()
      }
    }

    window.addEventListener('subsonic:api-error', handleApiError as EventListener)
    return () => {
      window.removeEventListener('subsonic:api-error', handleApiError as EventListener)
    }
  }, [invalidateSession])

  const clearError = useCallback(() => {
    setState(prev => ({ ...prev, error: null }))
  }, [])

  return (
    <AuthContext.Provider value={{ ...state, login, logout, clearError, invalidateSession }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider')
  }
  return context
}
