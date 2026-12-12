import { useEffect, useState } from 'react'
import { api } from '../../apiClient'
import type { HistoryStatus as Status } from '../../api'
import styles from './history-status.module.css'

interface HistoryStatusProps {
  // trading days the page needs before its results mean anything
  needDays?: number
  // called when a download pass finishes, to reload what depends on it
  onReady?: () => void
}

// HistoryStatus tells the user how much market history is stored, and shows
// the progress while the background download runs.
export default function HistoryStatus({ needDays = 0, onReady }: HistoryStatusProps) {
  const [status, setStatus] = useState<Status | null>(null)

  useEffect(() => {
    let alive = true
    let timer: ReturnType<typeof setTimeout>
    let wasSyncing = false
    async function poll() {
      try {
        const s = (await api.getHistoryStatus()).data
        if (!alive) return
        setStatus(s)
        if (wasSyncing && !s.syncing) onReady?.()
        wasSyncing = s.syncing
        timer = setTimeout(poll, s.syncing ? 10_000 : 300_000)
      } catch {
        if (alive) timer = setTimeout(poll, 30_000)
      }
    }
    poll()
    return () => {
      alive = false
      clearTimeout(timer)
    }
  }, [onReady])

  if (!status) return null
  const short = status.tradingDays < needDays
  if (!status.syncing && !short && !status.lastError) return null

  const progress = status.total > 0 ? status.done / status.total : 0
  return (
    <div className={`${styles.box} ${short ? styles.warn : ''}`} role="status">
      <div className={styles.text}>
        {status.syncing ? (
          <>
            <b>正在下載歷史收盤資料</b>：{status.done} / {status.total} 天
            （第一次約需 1.5 小時，之後每天收盤後自動更新）。
          </>
        ) : (
          <b>歷史資料</b>
        )}
        {' '}目前有 {status.tradingDays} 個交易日{status.firstDate && `（${status.firstDate} 到 ${status.lastDate}）`}。
        {short && ` 這裡至少需要 ${needDays} 個交易日，結果在下載完成前不準。`}
        {status.lastError && <span className={styles.error}> 最近一次錯誤：{status.lastError}</span>}
      </div>
      {status.syncing && (
        <div className={styles.bar} aria-hidden="true">
          <span style={{ width: `${(progress * 100).toFixed(1)}%` }} />
        </div>
      )}
    </div>
  )
}
