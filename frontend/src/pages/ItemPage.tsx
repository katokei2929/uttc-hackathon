import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api, formatPrice, type Conversation, type Item } from '../api'
import { useAuth } from '../auth/context'
import { ItemImage } from '../components/ItemGrid'
import { useFetch } from '../hooks/useFetch'

export function ItemPage() {
  const { id } = useParams()
  const { data: item, error, loading, reload } = useFetch<Item>(`/api/items/${id}`)

  if (loading) return <p className="loading">読み込み中…</p>
  if (error || !item) {
    return (
      <main>
        <p className="error" role="alert">
          {error}
        </p>
        <Link to="/">商品一覧に戻る</Link>
      </main>
    )
  }

  return (
    <main className="item-detail">
      <ItemImage item={item} />
      <div>
        <h1>{item.title}</h1>
        <p className="detail-price">{formatPrice(item.price)}</p>
        <p className="muted">出品者: {item.seller.displayName}</p>
        {/* key で、別の商品へ移ったときにいいねの表示を持ち越さない */}
        <LikeButton key={`like-${item.id}`} item={item} />
        {/* key で、別の商品へ移ったときに購入の途中状態を持ち越さない */}
        <PurchasePanel key={item.id} item={item} onPurchased={reload} />
        <AskSellerButton key={`ask-${item.id}`} item={item} />
        <h2>商品の説明</h2>
        <p className="description">{item.description || '説明はありません。'}</p>
      </div>
    </main>
  )
}

function PurchasePanel({ item, onPurchased }: { item: Item; onPurchased: () => void }) {
  const { state } = useAuth()
  const [step, setStep] = useState<'idle' | 'confirming' | 'submitting' | 'done'>('idle')
  const [error, setError] = useState<string | null>(null)

  async function purchase() {
    setStep('submitting')
    setError(null)
    try {
      await api<Item>(`/api/items/${item.id}/purchase`, { method: 'POST' })
      setStep('done')
    } catch (err) {
      setError(err instanceof Error ? err.message : '購入に失敗しました')
      setStep('idle')
    }
    // 成功しても失敗しても(他の人が先に買った場合など)最新の状態を表示する
    onPurchased()
  }

  if (step === 'done') {
    return (
      <p className="notice" role="status">
        購入しました。<Link to="/mypage">マイページで確認する</Link>
      </p>
    )
  }

  let action
  if (item.status === 'sold') {
    action = <button disabled>売り切れました</button>
  } else if (state.status !== 'signedIn') {
    action = (
      <Link to="/login" className="button">
        ログインして購入する
      </Link>
    )
  } else if (state.user.id === item.seller.id) {
    action = <p className="muted">あなたが出品した商品です。</p>
  } else if (step === 'idle') {
    action = (
      <button type="button" onClick={() => setStep('confirming')}>
        購入手続きへ
      </button>
    )
  } else {
    action = (
      <div className="confirm">
        <p>{formatPrice(item.price)} で購入します。よろしいですか?</p>
        <button type="button" onClick={purchase} disabled={step === 'submitting'}>
          {step === 'submitting' ? '購入中…' : '購入を確定する'}
        </button>
        <button type="button" className="secondary" onClick={() => setStep('idle')} disabled={step === 'submitting'}>
          キャンセル
        </button>
      </div>
    )
  }

  return (
    <div className="purchase">
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      {action}
    </div>
  )
}

/** 出品者との会話を開く。ログイン中で、自分の商品でないときだけ表示する。 */
function AskSellerButton({ item }: { item: Item }) {
  const { state } = useAuth()
  const navigate = useNavigate()
  const [opening, setOpening] = useState(false)
  const [error, setError] = useState<string | null>(null)

  if (state.status !== 'signedIn' || state.user.id === item.seller.id) return null

  async function open() {
    setOpening(true)
    setError(null)
    try {
      const conversation = await api<Conversation>(`/api/items/${item.id}/conversations`, { method: 'POST' })
      navigate(`/messages/${conversation.id}`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '会話を開けませんでした')
      setOpening(false)
    }
  }

  return (
    <div className="purchase">
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      <button type="button" className="secondary" onClick={open} disabled={opening}>
        出品者に質問する
      </button>
    </div>
  )
}

/** いいねの件数と、ログイン中なら切り替えボタンを表示する。 */
function LikeButton({ item }: { item: Item }) {
  const { state } = useAuth()
  // 押した後はサーバーの応答で上書きする
  const [like, setLike] = useState({ liked: item.likedByMe, count: item.likeCount })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  if (state.status !== 'signedIn') {
    return <p className="likes muted">♥ {like.count}</p>
  }

  async function toggle() {
    setBusy(true)
    setError(null)
    try {
      const updated = await api<Item>(`/api/items/${item.id}/like`, { method: like.liked ? 'DELETE' : 'PUT' })
      setLike({ liked: updated.likedByMe, count: updated.likeCount })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'いいねを更新できませんでした')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="likes">
      <button
        type="button"
        className={like.liked ? 'like-button liked' : 'like-button'}
        onClick={toggle}
        disabled={busy}
        aria-pressed={like.liked}
      >
        {like.liked ? '♥ いいね済み' : '♡ いいね'}
      </button>
      <span className="muted">{like.count}件</span>
      {error && (
        <span className="error" role="alert">
          {error}
        </span>
      )}
    </div>
  )
}
