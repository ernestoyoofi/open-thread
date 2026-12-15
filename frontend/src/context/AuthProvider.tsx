import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { ensureSession, errorMessage } from '../lib/api'
import type { User } from '../types'
import { AuthContext, type AuthStatus } from './auth-context'

interface AuthState {
  status: AuthStatus
  user: User | null
  error: string | null
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [attempt, setAttempt] = useState(0)
  const [state, setState] = useState<AuthState>({ status: 'loading', user: null, error: null })

  useEffect(() => {
    let active = true
    ensureSession()
      .then((session) => {
        if (active) setState({ status: 'ready', user: session.user, error: null })
      })
      .catch((error: unknown) => {
        if (active) setState({ status: 'error', user: null, error: errorMessage(error) })
      })
    return () => {
      active = false
    }
  }, [attempt])

  const retry = useCallback(() => {
    setState({ status: 'loading', user: null, error: null })
    setAttempt((value) => value + 1)
  }, [])
  const value = useMemo(() => ({ ...state, retry }), [state, retry])
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
