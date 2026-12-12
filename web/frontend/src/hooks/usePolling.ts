import { useEffect, useRef, useState } from 'react'

const RETRY_SECONDS = 15

interface PollingOptions<T> {
  // seconds until the next fetch, read from each result (e.g. refreshSeconds)
  nextDelay: (result: T) => number
  onResult?: (result: T) => void
  onError?: (error: unknown) => void
  // skip fetching, e.g. while there is nothing to ask for
  paused?: boolean
}

// usePolling calls fetcher now and again after each result's delay, retrying
// every 15 seconds after a failure. A change in key restarts it.
export function usePolling<T>(key: string, fetcher: () => Promise<T>, options: PollingOptions<T>) {
  const [data, setData] = useState<T | null>(null)
  const [failed, setFailed] = useState(false)
  const latest = useRef({ fetcher, options })

  useEffect(() => {
    latest.current = { fetcher, options }
  })

  const paused = options.paused ?? false

  useEffect(() => {
    if (paused) return
    let cancelled = false
    let timer: ReturnType<typeof setTimeout> | undefined

    async function tick() {
      const { fetcher: fetchNow, options: opts } = latest.current
      let delay = RETRY_SECONDS
      try {
        const result = await fetchNow()
        if (cancelled) return
        setData(result)
        setFailed(false)
        opts.onResult?.(result)
        delay = opts.nextDelay(result)
      } catch (error: unknown) {
        if (cancelled) return
        setFailed(true)
        opts.onError?.(error)
      }
      timer = setTimeout(tick, delay * 1000)
    }

    tick()
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [key, paused])

  return { data, failed, retrySeconds: RETRY_SECONDS }
}
