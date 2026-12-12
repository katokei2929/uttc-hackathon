import { useEffect, useState, type ChangeEvent, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, type Item, type ListingDraft } from '../api'
import { useAiEnabled } from '../hooks/useAiEnabled'
import { prepareImage } from '../image'

export function SellPage() {
  const navigate = useNavigate()
  const aiEnabled = useAiEnabled()
  const [image, setImage] = useState<File | null>(null)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [price, setPrice] = useState('')
  const [priceReason, setPriceReason] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)
  const [drafting, setDrafting] = useState(false)
  const [preparingImage, setPreparingImage] = useState(false)

  // プレビュー用の URL は、差し替えたときと画面を離れるときに解放する
  useEffect(() => {
    if (!previewUrl) return
    return () => URL.revokeObjectURL(previewUrl)
  }, [previewUrl])

  // 選ばれた画像を、送信できる大きさに整えてから保持する。大きい写真は自動で縮小する
  async function handleImageChange(e: ChangeEvent<HTMLInputElement>) {
    const input = e.currentTarget
    const file = input.files?.[0] ?? null
    setError(null)
    setImage(null)
    setPreviewUrl(null)
    if (!file) return

    setPreparingImage(true)
    try {
      const prepared = await prepareImage(file)
      setImage(prepared)
      setPreviewUrl(URL.createObjectURL(prepared))
    } catch (err) {
      // 使えない画像のときは選択欄も空に戻す。ファイル名が残ると、画像が付いたように見えてしまう
      input.value = ''
      setError(err instanceof Error ? err.message : '画像を読み込めませんでした')
    } finally {
      setPreparingImage(false)
    }
  }

  // 入力済みの商品名・説明(メモとして)・画像から、AI に出品内容の案を作ってもらう
  async function draftWithAi() {
    setError(null)
    setDrafting(true)
    const form = new FormData()
    form.set('title', title)
    form.set('notes', description)
    if (image) form.set('image', image)
    try {
      const draft = await api<ListingDraft>('/api/ai/listing-draft', { method: 'POST', body: form })
      setTitle(draft.title)
      setDescription(draft.description)
      setPrice(String(draft.suggestedPrice))
      setPriceReason(draft.priceReason)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'AIの提案を取得できませんでした')
    } finally {
      setDrafting(false)
    }
  }

  async function handleSubmit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)

    const form = new FormData()
    form.set('title', title)
    form.set('description', description)
    form.set('price', price)
    if (image) form.set('image', image)

    try {
      const item = await api<Item>('/api/items', { method: 'POST', body: form })
      navigate(`/items/${item.id}`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '出品に失敗しました')
      setSubmitting(false)
    }
  }

  const busy = submitting || drafting || preparingImage
  const canDraft = title.trim() !== '' || image !== null

  return (
    <main className="narrow">
      <h1>商品を出品する</h1>
      <form className="stack" onSubmit={handleSubmit}>
        <label>
          商品の画像(任意)
          <input
            type="file"
            accept="image/jpeg,image/png,image/webp"
            onChange={handleImageChange}
          />
          <small>JPEG・PNG・WebP。大きい写真は自動で縮小します</small>
        </label>
        {preparingImage && (
          <p className="muted" role="status">
            画像を準備しています…
          </p>
        )}
        {previewUrl && <img className="preview" src={previewUrl} alt="選択した画像のプレビュー" />}
        <label>
          商品名
          <input value={title} onChange={(e) => setTitle(e.target.value)} maxLength={100} required />
        </label>
        {aiEnabled && (
          <div className="ai-assist">
            <button type="button" className="secondary" onClick={draftWithAi} disabled={busy || !canDraft}>
              {drafting ? 'AIが考えています…' : '✨ AIに説明文と価格を提案してもらう'}
            </button>
            <small>
              商品名か画像を入れると使えます。説明欄にメモ(状態や付属品など)を書いておくと、それを踏まえて提案します。
            </small>
          </div>
        )}
        <label>
          商品の説明
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            rows={8}
            maxLength={2000}
          />
        </label>
        <label>
          価格(円)
          <input
            value={price}
            onChange={(e) => {
              setPrice(e.target.value)
              setPriceReason(null)
            }}
            type="number"
            inputMode="numeric"
            min={300}
            max={9999999}
            step={1}
            required
          />
          <small>300円〜9,999,999円</small>
        </label>
        {priceReason && (
          <p className="notice" role="status">
            AIの提案理由: {priceReason}
          </p>
        )}
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
        <button type="submit" disabled={busy}>
          {submitting ? '出品中…' : '出品する'}
        </button>
      </form>
    </main>
  )
}
