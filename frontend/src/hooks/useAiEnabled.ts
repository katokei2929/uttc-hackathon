import { useFetch } from './useFetch'

/** サーバーで AI 機能が使えるか。確認中や確認に失敗したときは false。 */
export function useAiEnabled(): boolean {
  const { data } = useFetch<{ enabled: boolean }>('/api/ai/status')
  return data?.enabled ?? false
}
