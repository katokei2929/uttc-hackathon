import { Link } from 'react-router-dom'
import type { Item, Purchase, User } from '../api'
import { ItemGrid } from '../components/ItemGrid'
import { useFetch } from '../hooks/useFetch'

export function MyPage({ user }: { user: User }) {
  const listings = useFetch<{ items: Item[] }>('/api/me/items')
  const purchases = useFetch<{ purchases: Purchase[] }>('/api/me/purchases')
  const likes = useFetch<{ items: Item[] }>('/api/me/likes')

  return (
    <main>
      <h1>{user.displayName} さんのマイページ</h1>

      <section>
        <h2>出品した商品</h2>
        <Section loading={listings.loading} error={listings.error}>
          {listings.data &&
            (listings.data.items.length > 0 ? (
              <ItemGrid items={listings.data.items} />
            ) : (
              <p className="muted">
                まだ出品していません。<Link to="/sell">商品を出品する</Link>
              </p>
            ))}
        </Section>
      </section>

      <section>
        <h2>購入した商品</h2>
        <Section loading={purchases.loading} error={purchases.error}>
          {purchases.data &&
            (purchases.data.purchases.length > 0 ? (
              <ItemGrid items={purchases.data.purchases.map((p) => p.item)} />
            ) : (
              <p className="muted">
                まだ購入していません。<Link to="/">商品を探す</Link>
              </p>
            ))}
        </Section>
      </section>

      <section>
        <h2>いいねした商品</h2>
        <Section loading={likes.loading} error={likes.error}>
          {likes.data &&
            (likes.data.items.length > 0 ? (
              <ItemGrid items={likes.data.items} />
            ) : (
              <p className="muted">
                まだいいねした商品がありません。<Link to="/">商品を探す</Link>
              </p>
            ))}
        </Section>
      </section>
    </main>
  )
}

function Section({ loading, error, children }: { loading: boolean; error?: string; children: React.ReactNode }) {
  if (loading) return <p className="muted">読み込み中…</p>
  if (error) {
    return (
      <p className="error" role="alert">
        {error}
      </p>
    )
  }
  return children
}
