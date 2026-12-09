import { Link } from 'react-router-dom'
import { formatPrice, itemImageUrl, type Item } from '../api'

export function ItemImage({ item }: { item: Item }) {
  const url = itemImageUrl(item)
  return (
    <div className="item-image">
      {url ? <img src={url} alt="" loading="lazy" /> : <span>画像なし</span>}
      {item.status === 'sold' && <span className="sold-badge">SOLD</span>}
    </div>
  )
}

export function ItemGrid({ items }: { items: Item[] }) {
  return (
    <ul className="item-grid">
      {items.map((item) => (
        <li key={item.id}>
          <Link to={`/items/${item.id}`} className="item-card">
            <ItemImage item={item} />
            <span className="item-title">{item.title}</span>
            <span className="item-price">{formatPrice(item.price)}</span>
          </Link>
        </li>
      ))}
    </ul>
  )
}
