import { Link, Navigate, Route, Routes } from 'react-router-dom'
import { useAuth } from './auth/context'
import { AuthPage } from './pages/AuthPage'
import { HomePage } from './pages/HomePage'

function App() {
  const { state, logout } = useAuth()

  if (state.status === 'loading') return <p className="loading">読み込み中…</p>

  return (
    <>
      <header className="site-header">
        <Link to="/" className="brand">
          UTTC Flea
        </Link>
        {state.status === 'signedIn' && (
          <nav>
            <span>{state.user.displayName}</span>
            <button type="button" className="link" onClick={logout}>
              ログアウト
            </button>
          </nav>
        )}
      </header>
      <Routes>
        {/* key を変えて、画面を切り替えたときに入力内容とエラー表示を持ち越さない */}
        <Route path="/login" element={<AuthPage key="login" mode="login" />} />
        <Route path="/signup" element={<AuthPage key="signup" mode="signup" />} />
        <Route
          path="/"
          element={
            state.status === 'signedIn' ? <HomePage user={state.user} /> : <Navigate to="/login" replace />
          }
        />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </>
  )
}

export default App
