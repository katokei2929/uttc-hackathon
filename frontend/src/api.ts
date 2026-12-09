// バックエンドの URL。Vercel では環境変数 VITE_API_BASE_URL に Cloud Run の URL を設定する。
export const API_BASE_URL: string = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080'
