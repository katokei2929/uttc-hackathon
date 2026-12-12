// バックエンドの URL。Vercel では環境変数 VITE_API_BASE_URL に Cloud Run の URL を設定する。
export const API_BASE_URL: string = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'

const TOKEN_KEY = 'token'

export const tokenStore = {
  get: () => localStorage.getItem(TOKEN_KEY),
  set: (token: string) => localStorage.setItem(TOKEN_KEY, token),
  clear: () => localStorage.removeItem(TOKEN_KEY),
}

/** API が返したエラー。message は利用者にそのまま見せられる文言。 */
export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

type RequestOptions = {
  method?: string
  body?: unknown
  signal?: AbortSignal
}

/** JSON API を呼ぶ。ログイン中ならトークンを付ける。2xx 以外は ApiError を投げる。 */
export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = {}
  // FormData のときは、ブラウザが boundary 付きの Content-Type を付けるので指定しない
  const isForm = options.body instanceof FormData
  if (options.body !== undefined && !isForm) headers['Content-Type'] = 'application/json'
  const token = tokenStore.get()
  if (token) headers['Authorization'] = `Bearer ${token}`

  let res: Response
  try {
    res = await fetch(`${API_BASE_URL}${path}`, {
      method: options.method ?? 'GET',
      headers,
      body: isForm
        ? (options.body as FormData)
        : options.body === undefined
          ? undefined
          : JSON.stringify(options.body),
      signal: options.signal,
    })
  } catch (err) {
    if (options.signal?.aborted) throw err
    throw new ApiError(0, 'サーバーに接続できません。通信環境を確認してください')
  }

  if (!res.ok) {
    const data: { error?: string } | null = await res.json().catch(() => null)
    throw new ApiError(res.status, data?.error ?? `エラーが発生しました (${res.status})`)
  }
  if (res.status === 204) return undefined as T
  return res.json()
}

export type User = {
  id: number
  email: string
  displayName: string
  createdAt: string
}

export type AuthResponse = {
  token: string
  user: User
}

export type Item = {
  id: number
  title: string
  description: string
  price: number
  status: 'on_sale' | 'sold'
  hasImage: boolean
  likeCount: number
  likedByMe: boolean // 商品の詳細といいねの応答でだけ設定される
  seller: { id: number; displayName: string }
  createdAt: string
}

export type Purchase = {
  id: number
  item: Item
  price: number
  purchasedAt: string
}

export function itemImageUrl(item: Item): string | null {
  return item.hasImage ? `${API_BASE_URL}/api/items/${item.id}/image` : null
}

export function formatPrice(price: number): string {
  return `¥${price.toLocaleString('ja-JP')}`
}

export type Conversation = {
  id: number
  item: Item
  buyer: { id: number; displayName: string } // 問い合わせた人。相手は item.seller
  lastMessage: string
  updatedAt: string
}

export type Message = {
  id: number
  senderId: number
  body: string
  createdAt: string
}

/** 会話の相手(自分ではない方)を返す。 */
export function counterpartOf(c: Conversation, me: User): { id: number; displayName: string } {
  return c.buyer.id === me.id ? c.item.seller : c.buyer
}

/** AI が提案する出品内容。 */
export type ListingDraft = {
  title: string
  description: string
  suggestedPrice: number
  priceReason: string
}
