// サーバーが受け付ける上限(5MB)。backend の service.MaxImageBytes と揃える。
const MAX_UPLOAD_BYTES = 5 * 1024 * 1024
// これより大きい画像は縮小する。スマートフォンの写真はここを超えることが多い
const RESIZE_OVER_BYTES = 1.5 * 1024 * 1024
// 縮小後の長辺(px)。商品画像の表示には十分な大きさ
const MAX_EDGE = 1600
const JPEG_QUALITY = 0.85

/**
 * 出品用の画像を、サーバーが受け付ける大きさにして返す。
 *
 * 小さい画像はそのまま返し、大きい画像は長辺 1600px の JPEG に縮小する。
 * 画像として読めない、または縮小しても上限を超える場合は、利用者に見せられる文言の Error を投げる。
 */
export async function prepareImage(file: File): Promise<File> {
  if (file.size <= RESIZE_OVER_BYTES) return file

  let bitmap: ImageBitmap
  try {
    // from-image で、写真に記録された向き(縦持ち・横持ち)どおりに読み込む
    bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
  } catch {
    throw new Error('この画像は読み込めませんでした。JPEG・PNG・WebP の画像を選んでください')
  }

  try {
    const scale = Math.min(1, MAX_EDGE / Math.max(bitmap.width, bitmap.height))
    const canvas = document.createElement('canvas')
    canvas.width = Math.round(bitmap.width * scale)
    canvas.height = Math.round(bitmap.height * scale)

    const ctx = canvas.getContext('2d')
    if (!ctx) throw new Error('画像を縮小できませんでした')
    // JPEG は透過を持てないので、透過部分は白で埋める
    ctx.fillStyle = '#ffffff'
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)

    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', JPEG_QUALITY))
    if (!blob) throw new Error('画像を縮小できませんでした')
    if (blob.size > MAX_UPLOAD_BYTES) throw new Error('画像が大きすぎます。別の画像を選んでください')

    const name = file.name.replace(/\.[^.]+$/, '') + '.jpg'
    return new File([blob], name, { type: 'image/jpeg' })
  } finally {
    bitmap.close()
  }
}
