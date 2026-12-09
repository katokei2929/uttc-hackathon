import { useEffect, useState } from 'react'
import { API_BASE_URL } from './api'

type Health = { status: string; db: string }

type State =
  | { kind: 'loading' }
  | { kind: 'ok'; health: Health }
  | { kind: 'error'; message: string }

function App() {
  const [state, setState] = useState<State>({ kind: 'loading' })

  useEffect(() => {
    const controller = new AbortController()
    fetch(`${API_BASE_URL}/health`, { signal: controller.signal })
      .then(async (res) => {
        // DB に届かないとき API は 503 を返すが、本文は同じ形なのでそのまま表示する
        const health: Health = await res.json()
        setState({ kind: 'ok', health })
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setState({ kind: 'error', message: err instanceof Error ? err.message : String(err) })
      })
    return () => controller.abort()
  }, [])

  return (
    <main>
      <h1>UTTC Hackathon</h1>
      <p>次世代フリマアプリ(雛形)</p>
      <h2>疎通確認</h2>
      {state.kind === 'loading' && <p>確認中…</p>}
      {state.kind === 'ok' && (
        <ul>
          <li>API: {state.health.status}</li>
          <li>DB: {state.health.db}</li>
        </ul>
      )}
      {state.kind === 'error' && <p role="alert">API に接続できません: {state.message}</p>}
    </main>
  )
}

export default App
