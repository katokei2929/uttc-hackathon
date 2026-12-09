import { useEffect, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, type Item } from '../api'

const MAX_IMAGE_BYTES = 5 * 1024 * 1024

export function SellPage() {
  const navigate = useNavigate()
  const [image, setImage] = useState<File | null>(null)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [submitting, setSubmitting] = useState(false)

  // プレビュー用の URL は、差し替えたときと画面を離れるときに解放する
  useEffect(() => {
    if (!previewUrl) return
    return () => URL.revokeObjectURL(previewUrl)
  }, [previewUrl])

  function handleImageChange(file: File | null) {
    if (file && file.size > MAX_IMAGE_BYTES) {
      setError('画像は5MB以内にしてください')
      file = null
    } else {
      setError(null)
    }
    setImage(file)
    setPreviewUrl(file ? URL.createObjectURL(file) : null)
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    setSubmitting(true)

    const form = new FormData(e.currentTarget)
    // 入力欄の値ではなく、検証済みの画像を送る
    form.delete('image')
    if (image) form.set('image', image)

    try {
      const item = await api<Item>('/api/items', { method: 'POST', body: form })
      navigate(`/items/${item.id}`)
    } catch (err) {
      setError(err instanceof Error ? err.message : '出品に失敗しました')
      setSubmitting(false)
    }
  }

  return (
    <main className="narrow">
      <h1>商品を出品する</h1>
      <form className="stack" onSubmit={handleSubmit}>
        <label>
          商品の画像(任意)
          <input
            type="file"
            name="image"
            accept="image/jpeg,image/png,image/webp"
            onChange={(e) => handleImageChange(e.target.files?.[0] ?? null)}
          />
          <small>JPEG・PNG・WebP、5MBまで</small>
        </label>
        {previewUrl && <img className="preview" src={previewUrl} alt="選択した画像のプレビュー" />}
        <label>
          商品名
          <input name="title" maxLength={100} required />
        </label>
        <label>
          商品の説明
          <textarea name="description" rows={6} maxLength={2000} />
        </label>
        <label>
          価格(円)
          <input name="price" type="number" inputMode="numeric" min={300} max={9999999} step={1} required />
          <small>300円〜9,999,999円</small>
        </label>
        {error && (
          <p className="error" role="alert">
            {error}
          </p>
        )}
        <button type="submit" disabled={submitting}>
          {submitting ? '出品中…' : '出品する'}
        </button>
      </form>
    </main>
  )
}
