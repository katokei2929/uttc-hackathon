import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'

type Result<T> = { path: string; data?: T; error?: string }

/**
 * path を GET して結果を返す。path が変わると読み直す。
 * reload() は表示中のデータを残したまま読み直す。
 */
export function useFetch<T>(path: string) {
  const [result, setResult] = useState<Result<T>>({ path })
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    api<T>(path, { signal: controller.signal })
      .then((data) => setResult({ path, data }))
      .catch((err: unknown) => {
        if (controller.signal.aborted) return
        setResult({ path, error: err instanceof Error ? err.message : '読み込みに失敗しました' })
      })
    return () => controller.abort()
  }, [path, reloadKey])

  const reload = useCallback(() => setReloadKey((k) => k + 1), [])

  // 別の path の結果が残っていても見せない
  const current = result.path === path ? result : { path }
  return {
    data: current.data,
    error: current.error,
    loading: current.data === undefined && current.error === undefined,
    reload,
  }
}
