import { useEffect, useState } from 'react'
import { api } from '../apiClient'
import type { StrategyInfo } from '../api'

// the library is fixed while the server runs: fetch it once per page load
let cached: Promise<StrategyInfo[]> | null = null

function load(): Promise<StrategyInfo[]> {
  cached ??= api.getStrategies().then((r) => r.data.strategies).catch((error) => {
    cached = null
    throw error
  })
  return cached
}

export function useStrategies(onError?: (error: unknown) => void) {
  const [strategies, setStrategies] = useState<StrategyInfo[]>([])

  useEffect(() => {
    let alive = true
    load().then((s) => alive && setStrategies(s)).catch((e) => alive && onError?.(e))
    return () => {
      alive = false
    }
  }, [onError])

  return strategies
}
