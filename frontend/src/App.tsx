import type { ReactNode } from 'react'
import { Link, Navigate, Route, Routes } from 'react-router-dom'
import type { User } from './api'
import { useAuth } from './auth/context'
import { AuthPage } from './pages/AuthPage'
import { ConversationPage } from './pages/ConversationPage'
import { ConversationsPage } from './pages/ConversationsPage'
import { HomePage } from './pages/HomePage'
import { ItemPage } from './pages/ItemPage'
import { MyPage } from './pages/MyPage'
import { SellPage } from './pages/SellPage'

function App() {
  const { state, logout } = useAuth()

  if (state.status === 'loading') return <p className="loading">読み込み中…</p>

  // ログインが必要な画面。未ログインならログイン画面へ送る
  const signedIn = (render: (user: User) => ReactNode) =>
    state.status === 'signedIn' ? render(state.user) : <Navigate to="/login" replace />

  return (
    <>
      <header className="site-header">
        <Link to="/" className="brand">
          UTTC Flea
        </Link>
        <nav>
          {state.status === 'signedIn' ? (
            <>
              <Link to="/messages">メッセージ</Link>
              <Link to="/mypage">{state.user.displayName}</Link>
              <button type="button" className="link" onClick={logout}>
                ログアウト
              </button>
              <Link to="/sell" className="button">
                出品する
              </Link>
            </>
          ) : (
            <>
              <Link to="/login">ログイン</Link>
              <Link to="/signup" className="button">
                新規登録
              </Link>
            </>
          )}
        </nav>
      </header>
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/items/:id" element={<ItemPage />} />
        <Route path="/sell" element={signedIn(() => <SellPage />)} />
        <Route path="/mypage" element={signedIn((user) => <MyPage user={user} />)} />
        <Route path="/messages" element={signedIn((user) => <ConversationsPage user={user} />)} />
        <Route path="/messages/:id" element={signedIn((user) => <ConversationPage user={user} />)} />
        {/* key を変えて、画面を切り替えたときに入力内容とエラー表示を持ち越さない */}
        <Route path="/login" element={<AuthPage key="login" mode="login" />} />
        <Route path="/signup" element={<AuthPage key="signup" mode="signup" />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </>
  )
}

export default App
