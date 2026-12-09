import type { FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import type { Item } from '../api'
import { ItemGrid } from '../components/ItemGrid'
import { useFetch } from '../hooks/useFetch'

export function HomePage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const query = searchParams.get('q') ?? ''
  const path = query ? `/api/items?q=${encodeURIComponent(query)}` : '/api/items'
  const { data, error, loading } = useFetch<{ items: Item[] }>(path)

  function handleSearch(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const q = String(new FormData(e.currentTarget).get('q') ?? '').trim()
    setSearchParams(q ? { q } : {})
  }

  return (
    <main>
      {/* key で、URL の検索語が変わったときに入力欄を合わせる */}
      <form className="search" role="search" onSubmit={handleSearch} key={query}>
        <input type="search" name="q" defaultValue={query} placeholder="商品を探す" aria-label="商品を探す" />
        <button type="submit">検索</button>
      </form>

      <h1>{query ? `「${query}」の検索結果` : '新着の商品'}</h1>

      {loading && <p className="muted">読み込み中…</p>}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      {data &&
        (data.items.length > 0 ? (
          <ItemGrid items={data.items} />
        ) : query ? (
          <p className="muted">
            該当する商品がありません。<Link to="/">すべての商品を見る</Link>
          </p>
        ) : (
          <p className="muted">
            まだ商品がありません。<Link to="/sell">最初の商品を出品する</Link>
          </p>
        ))}
    </main>
  )
}
