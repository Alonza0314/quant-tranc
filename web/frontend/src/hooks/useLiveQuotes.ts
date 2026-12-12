import { useRef, useState } from 'react'
import { api } from '../apiClient'
import type { QuotesResponse } from '../api'
import { usePolling } from './usePolling'

export type Flash = Record<string, 'up' | 'down'>

interface LiveQuoteHandlers {
  onError?: (error: unknown) => void
  onNotFound?: (codes: string[]) => void
}

// useLiveQuotes polls /api/quotes for codes and marks which prices moved
// since the previous poll, so the table can flash them.
export function useLiveQuotes(codes: string[], handlers: LiveQuoteHandlers = {}) {
  const previous = useRef<Record<string, number | null>>({})
  const [flash, setFlash] = useState<Flash>({})

  const polling = usePolling<QuotesResponse>(
    codes.join(','),
    async () => (await api.getQuotes(codes.join(','))).data,
    {
      paused: codes.length === 0,
      nextDelay: (r) => r.refreshSeconds,
      onError: handlers.onError,
      onResult: (r) => {
        const moved: Flash = {}
        for (const q of r.quotes) {
          const before = previous.current[q.code]
          if (before != null && q.price != null && q.price !== before) {
            moved[q.code] = q.price > before ? 'up' : 'down'
          }
          previous.current[q.code] = q.price
        }
        setFlash(moved)
        if (r.notFound.length > 0) handlers.onNotFound?.(r.notFound)
      },
    },
  )

  return { ...polling, flash }
}
