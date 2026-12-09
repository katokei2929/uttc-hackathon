import { Link } from 'react-router-dom'
import { counterpartOf, type Conversation, type User } from '../api'
import { useFetch } from '../hooks/useFetch'

export function ConversationsPage({ user }: { user: User }) {
  const { data, error, loading } = useFetch<{ conversations: Conversation[] }>('/api/conversations')

  return (
    <main className="narrow">
      <h1>メッセージ</h1>
      {loading && <p className="muted">読み込み中…</p>}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      {data &&
        (data.conversations.length > 0 ? (
          <ul className="conversation-list">
            {data.conversations.map((c) => (
              <li key={c.id}>
                <Link to={`/messages/${c.id}`}>
                  <span className="conversation-name">{counterpartOf(c, user).displayName}</span>
                  <span className="conversation-item">{c.item.title}</span>
                  <span className="conversation-last">{c.lastMessage}</span>
                </Link>
              </li>
            ))}
          </ul>
        ) : (
          <p className="muted">
            まだメッセージがありません。商品のページから出品者に質問できます。<Link to="/">商品を探す</Link>
          </p>
        ))}
    </main>
  )
}
