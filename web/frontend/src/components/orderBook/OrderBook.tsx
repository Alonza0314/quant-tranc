import type { OrderLevel } from '../../api'
import styles from './order-book.module.css'

interface OrderBookProps {
  bids: OrderLevel[]
  asks: OrderLevel[]
  prevClose: number | null
}

export default function OrderBook({ bids, asks, prevClose }: OrderBookProps) {
  if (bids.length === 0 && asks.length === 0) {
    return <p className={styles.empty}>目前沒有掛單資料（開盤前或收盤後）。</p>
  }

  const maxVol = Math.max(...bids.map((l) => l.volume), ...asks.map((l) => l.volume), 1)
  const tone = (p: number) => (prevClose == null || p === prevClose ? '' : p > prevClose ? styles.up : styles.down)
  const row = (label: string, level: OrderLevel, bar: string, extra = '') => (
    <tr key={label} className={extra}>
      <td>{label}</td>
      <td className={tone(level.price)}>{level.price.toLocaleString('zh-TW', { minimumFractionDigits: 2 })}</td>
      <td>
        <span className={`${styles.bar} ${bar}`} style={{ width: `${(level.volume / maxVol) * 100}%` }} />
        <span className={styles.num}>{level.volume.toLocaleString('zh-TW')}</span>
      </td>
    </tr>
  )

  return (
    <table className={styles.book}>
      <thead>
        <tr><th>檔位</th><th>價格</th><th>張數</th></tr>
      </thead>
      <tbody>
        {[...asks].reverse().map((l, i) => row(`委賣 ${asks.length - i}`, l, styles.askBar))}
        {bids.map((l, i) => row(`委買 ${i + 1}`, l, styles.bidBar, i === 0 ? styles.split : ''))}
      </tbody>
    </table>
  )
}
