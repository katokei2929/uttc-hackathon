import { createContext, useContext } from 'react'
import type { User } from '../api'

export type AuthState =
  | { status: 'loading' } // 保存済みトークンを確認中
  | { status: 'signedOut' }
  | { status: 'signedIn'; user: User }

export type AuthContextValue = {
  state: AuthState
  login: (email: string, password: string) => Promise<void>
  signup: (email: string, password: string, displayName: string) => Promise<void>
  logout: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext)
  if (!value) throw new Error('useAuth must be used inside <AuthProvider>')
  return value
}
