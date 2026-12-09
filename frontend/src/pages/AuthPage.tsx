import { useState, type FormEvent } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { useAuth } from '../auth/context'

type Mode = 'login' | 'signup'

const copy = {
  login: { title: 'ログイン', submit: 'ログイン', busy: 'ログイン中…' },
  signup: { title: '新規登録', submit: '登録する', busy: '登録中…' },
} as const

/** ログインと新規登録の画面。項目が1つ違うだけなので1つのコンポーネントにしている。 */
export function AuthPage({ mode }: { mode: Mode }) {
  const { state, login, signup } = useAuth()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  if (state.status === 'signedIn') return <Navigate to="/" replace />

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)
    try {
      if (mode === 'login') await login(email, password)
      else await signup(email, password, displayName)
    } catch (err) {
      setError(err instanceof Error ? err.message : '予期しないエラーが発生しました')
      setSubmitting(false)
    }
  }

  const text = copy[mode]

  return (
    <main className="auth">
      <h1>{text.title}</h1>
      <form onSubmit={handleSubmit}>
        {mode === 'signup' && (
          <label>
            表示名
            <input
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              autoComplete="nickname"
              maxLength={50}
              required
            />
          </label>
        )}
        <label>
          メールアドレス
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            autoComplete="email"
            required
          />
        </label>
        <label>
          パスワード
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            minLength={mode === 'signup' ? 8 : undefined}
            required
          />
          {mode === 'signup' && <small>8文字以上</small>}
        </label>
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
        <button type="submit" disabled={submitting}>
          {submitting ? text.busy : text.submit}
        </button>
      </form>
      <p className="switch">
        {mode === 'login' ? (
          <>
            アカウントをお持ちでない方は <Link to="/signup">新規登録</Link>
          </>
        ) : (
          <>
            登録済みの方は <Link to="/login">ログイン</Link>
          </>
        )}
      </p>
    </main>
  )
}
