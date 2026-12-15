import { createContext } from 'react'
import type { User } from '../types'

export type AuthStatus = 'loading' | 'ready' | 'error'

export interface AuthContextValue {
  status: AuthStatus
  user: User | null
  error: string | null
  retry: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)
