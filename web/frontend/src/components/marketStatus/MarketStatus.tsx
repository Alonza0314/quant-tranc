import styles from './market-status.module.css'

interface MarketStatusProps {
  loaded: boolean
  failed: boolean
  marketOpen?: boolean
  refreshSeconds?: number
  retrySeconds: number
  // e.g. "2026-12-09 11:48:05"
  quoteTime?: string
}

export default function MarketStatus({ loaded, failed, marketOpen, refreshSeconds, retrySeconds, quoteTime }: MarketStatusProps) {
  let state = <><i className={styles.dot} />載入中…</>
  if (failed) {
    state = <><i className={styles.dot} />連線失敗，{retrySeconds} 秒後重試</>
  } else if (loaded && marketOpen) {
    state = <><i className={`${styles.dot} ${styles.live}`} />盤中即時 · 每 {refreshSeconds} 秒更新</>
  } else if (loaded) {
    state = <><i className={styles.dot} />已收盤 · 顯示最後一個交易時段</>
  }

  return (
    <span className={styles.status} role="status">
      <span className={styles.state}>{state}</span>
      {quoteTime && <span>報價時間 {quoteTime}</span>}
    </span>
  )
}
