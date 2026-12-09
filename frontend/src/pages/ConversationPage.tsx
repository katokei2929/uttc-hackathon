import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api, counterpartOf, formatPrice, type Conversation, type Message, type User } from '../api'
import { useAiEnabled } from '../hooks/useAiEnabled'
import { useFetch } from '../hooks/useFetch'

const POLL_INTERVAL_MS = 3000

export function ConversationPage({ user }: { user: User }) {
  const { id } = useParams()
  const { data: conversation, error, loading } = useFetch<Conversation>(`/api/conversations/${id}`)

  if (loading) return <p className="loading">読み込み中…</p>
  if (error || !conversation) {
    return (
      <main className="narrow">
        <p className="error" role="alert">
          {error}
        </p>
        <Link to="/messages">メッセージ一覧に戻る</Link>
      </main>
    )
  }

  return (
    <main className="narrow chat">
      <p>
        <Link to="/messages">← メッセージ一覧</Link>
      </p>
      <h1>{counterpartOf(conversation, user).displayName} さん</h1>
      <Link to={`/items/${conversation.item.id}`} className="chat-item">
        <span>{conversation.item.title}</span>
        <strong>{formatPrice(conversation.item.price)}</strong>
        {conversation.item.status === 'sold' && <span className="sold-badge inline">SOLD</span>}
      </Link>
      {/* key で、別の会話へ移ったときにメッセージと入力内容を持ち越さない */}
      <Thread key={conversation.id} conversationId={conversation.id} user={user} />
    </main>
  )
}

/** incoming のうちまだ無いものを足し、ID 順(=送信順)に並べる。 */
function mergeMessages(current: Message[], incoming: Message[]): Message[] {
  const known = new Set(current.map((m) => m.id))
  const fresh = incoming.filter((m) => !known.has(m.id))
  if (fresh.length === 0) return current
  return [...current, ...fresh].sort((x, y) => x.id - y.id)
}

function Thread({ conversationId, user }: { conversationId: number; user: User }) {
  const [messages, setMessages] = useState<Message[] | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [draft, setDraft] = useState('')
  const [sending, setSending] = useState(false)
  const [sendError, setSendError] = useState<string | null>(null)
  const [suggesting, setSuggesting] = useState(false)
  const aiEnabled = useAiEnabled()
  const bottomRef = useRef<HTMLDivElement>(null)
  // 定期取得で受け取った最後のメッセージ ID。次の取得で「これより後」を頼む。
  // 自分が送った分では進めない。進めると、その直前に相手が送ったメッセージを取りこぼす
  const lastIdRef = useRef(0)

  // 最初に全件を読み、その後は定期的に新着だけを取りに行く
  useEffect(() => {
    const controller = new AbortController()
    let timer: number | undefined

    async function poll() {
      try {
        const res = await api<{ messages: Message[] }>(
          `/api/conversations/${conversationId}/messages?after=${lastIdRef.current}`,
          { signal: controller.signal },
        )
        lastIdRef.current = res.messages.at(-1)?.id ?? lastIdRef.current
        setMessages((current) => mergeMessages(current ?? [], res.messages))
        setLoadError(null)
      } catch (err) {
        if (controller.signal.aborted) return
        setLoadError(err instanceof Error ? err.message : '読み込みに失敗しました')
      }
      // 前の取得が終わってから次を予約し、遅い回線で取得が重ならないようにする
      if (!controller.signal.aborted) timer = window.setTimeout(poll, POLL_INTERVAL_MS)
    }
    void poll()

    return () => {
      controller.abort()
      window.clearTimeout(timer)
    }
  }, [conversationId])

  // メッセージが増えたら最新の位置まで送る
  const count = messages?.length ?? 0
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ block: 'nearest' })
  }, [count])

  async function send() {
    const body = draft.trim()
    if (!body || sending) return
    setSending(true)
    setSendError(null)
    try {
      const message = await api<Message>(`/api/conversations/${conversationId}/messages`, {
        method: 'POST',
        body: { body },
      })
      setMessages((current) => mergeMessages(current ?? [], [message]))
      setDraft('')
    } catch (err) {
      setSendError(err instanceof Error ? err.message : '送信に失敗しました')
    } finally {
      setSending(false)
    }
  }

  // 会話の流れから、AI に返信の案を作ってもらって入力欄に入れる。送信は利用者が行う
  async function suggestReply() {
    setSuggesting(true)
    setSendError(null)
    try {
      const res = await api<{ reply: string }>(`/api/conversations/${conversationId}/reply-suggestion`, {
        method: 'POST',
      })
      setDraft(res.reply)
    } catch (err) {
      setSendError(err instanceof Error ? err.message : 'AIの提案を取得できませんでした')
    } finally {
      setSuggesting(false)
    }
  }

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    void send()
  }

  // Enter で送信、Shift+Enter で改行。日本語入力の変換確定の Enter では送らない
  function handleKeyDown(e: KeyboardEvent<HTMLTextAreaElement>) {
    if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) {
      e.preventDefault()
      void send()
    }
  }

  return (
    <>
      <div className="messages" role="log" aria-label="メッセージ">
        {messages === null && !loadError && <p className="muted">読み込み中…</p>}
        {messages?.length === 0 && <p className="muted">最初のメッセージを送ってみましょう。</p>}
        {messages?.map((m) => (
          <div key={m.id} className={m.senderId === user.id ? 'message mine' : 'message'}>
            <p>{m.body}</p>
            <time dateTime={m.createdAt}>{formatTime(m.createdAt)}</time>
          </div>
        ))}
        <div ref={bottomRef} />
      </div>
      {loadError && (
        <p className="error" role="alert">
          {loadError}
        </p>
      )}
      {sendError && (
        <p className="error" role="alert">
          {sendError}
        </p>
      )}
      {aiEnabled && (
        <div className="ai-assist">
          <button type="button" className="secondary" onClick={suggestReply} disabled={suggesting || sending}>
            {suggesting ? 'AIが考えています…' : '✨ AIに返信案を作ってもらう'}
          </button>
        </div>
      )}
      <form className="composer" onSubmit={handleSubmit}>
        <textarea
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={handleKeyDown}
          rows={2}
          maxLength={1000}
          placeholder="メッセージを入力(Enterで送信、Shift+Enterで改行)"
          aria-label="メッセージ"
        />
        <button type="submit" disabled={sending || draft.trim() === ''}>
          送信
        </button>
      </form>
    </>
  )
}

function formatTime(iso: string): string {
  return new Date(iso).toLocaleString('ja-JP', {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}
