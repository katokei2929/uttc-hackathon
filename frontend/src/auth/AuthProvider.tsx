import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { api, ApiError, tokenStore, type AuthResponse, type User } from '../api'
import { AuthContext, type AuthContextValue, type AuthState } from './context'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>(() =>
    tokenStore.get() ? { status: 'loading' } : { status: 'signedOut' },
  )

  // 起動時、保存済みのトークンがまだ有効かをサーバーに確かめる
  useEffect(() => {
    if (!tokenStore.get()) return
    const controller = new AbortController()
    api<User>('/api/me', { signal: controller.signal })
      .then((user) => setState({ status: 'signedIn', user }))
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        // 期限切れや無効なトークンは捨てる。通信障害のときは残し、次回の起動で再確認する
        if (err instanceof ApiError && err.status === 401) tokenStore.clear()
        setState({ status: 'signedOut' })
      })
    return () => controller.abort()
  }, [])

  const accept = useCallback((res: AuthResponse) => {
    tokenStore.set(res.token)
    setState({ status: 'signedIn', user: res.user })
  }, [])

  const value = useMemo<AuthContextValue>(
    () => ({
      state,
      login: async (email, password) => {
        accept(await api<AuthResponse>('/api/auth/login', { method: 'POST', body: { email, password } }))
      },
      signup: async (email, password, displayName) => {
        accept(
          await api<AuthResponse>('/api/auth/signup', {
            method: 'POST',
            body: { email, password, displayName },
          }),
        )
      },
      logout: () => {
        tokenStore.clear()
        setState({ status: 'signedOut' })
      },
    }),
    [state, accept],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
