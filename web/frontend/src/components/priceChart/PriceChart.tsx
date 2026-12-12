import { useEffect, useRef, useState } from 'react'
import type { SignalLevel, SignalPoint } from '../../api'
import { price } from '../../format'
import styles from './price-chart.module.css'

export interface PriceMarker {
  date: string
  kind: 'buy' | 'sell'
  price: number
}

interface PriceChartProps {
  points: SignalPoint[]
  // horizontal lines: entry, stop loss, take profit
  levels?: SignalLevel[]
  // past buys and sells of the strategy in this stock
  markers?: PriceMarker[]
  height?: number
}

const PAD = { top: 12, right: 64, bottom: 26, left: 8 }

function niceTicks(lo: number, hi: number, count: number): number[] {
  const span = hi - lo || Math.abs(hi) || 1
  const raw = span / count
  const mag = 10 ** Math.floor(Math.log10(raw))
  const step = [1, 2, 2.5, 5, 10].map((m) => m * mag).find((s) => s >= raw) ?? raw
  const out: number[] = []
  for (let v = Math.ceil(lo / step) * step; v <= hi + 1e-9; v += step) out.push(v)
  return out
}

// PriceChart draws daily closes with their 20 and 60 day averages, the exit
// levels of a plan and where a strategy bought and sold in the past.
export default function PriceChart({ points, levels = [], markers = [], height = 300 }: PriceChartProps) {
  const wrap = useRef<HTMLDivElement>(null)
  const [width, setWidth] = useState(0)
  const [hover, setHover] = useState<number | null>(null)

  useEffect(() => {
    const el = wrap.current
    if (!el) return
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width))
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  const n = points.length
  if (n < 2) {
    return <div ref={wrap} className={styles.empty}>沒有足夠的資料可以畫圖</div>
  }

  const values = points.flatMap((p) => [p.close, p.ma20, p.ma60]).filter((v): v is number => v != null)
    .concat(levels.map((l) => l.price))
  const lo = Math.min(...values)
  const hi = Math.max(...values)
  const pad = (hi - lo || hi * 0.02) * 0.04
  const ticks = niceTicks(lo - pad, hi + pad, 4)
  const yMin = Math.min(lo - pad, ticks[0])
  const yMax = Math.max(hi + pad, ticks[ticks.length - 1])
  const innerW = Math.max(width - PAD.left - PAD.right, 10)
  const innerH = height - PAD.top - PAD.bottom
  const x = (i: number) => PAD.left + (i / (n - 1)) * innerW
  const y = (v: number) => PAD.top + (1 - (v - yMin) / (yMax - yMin || 1)) * innerH

  const line = (get: (p: SignalPoint) => number | null) => {
    let d = ''
    let pen = false
    points.forEach((p, i) => {
      const v = get(p)
      if (v == null) {
        pen = false
        return
      }
      d += `${pen ? 'L' : 'M'}${x(i).toFixed(1)},${y(v).toFixed(1)}`
      pen = true
    })
    return d
  }

  const index = new Map(points.map((p, i) => [p.date, i]))
  const shown = markers.filter((m) => index.has(m.date))

  const labelCount = Math.max(2, Math.min(6, Math.floor(innerW / 90)))
  const dateLabels = Array.from({ length: labelCount }, (_, k) => Math.round((k / (labelCount - 1)) * (n - 1)))

  function onMove(e: React.PointerEvent<SVGSVGElement>) {
    const rect = e.currentTarget.getBoundingClientRect()
    const i = Math.round(((e.clientX - rect.left - PAD.left) / innerW) * (n - 1))
    setHover(Math.max(0, Math.min(n - 1, i)))
  }

  const hp = hover == null ? null : points[hover]
  const hoverMarks = hp ? shown.filter((m) => m.date === hp.date) : []

  return (
    <div ref={wrap} className={styles.wrap}>
      <ul className={styles.legend}>
        <li className={styles.legendClose}>收盤價</li>
        <li className={styles.legendMa20}>20 日均線</li>
        <li className={styles.legendMa60}>60 日均線</li>
        {shown.length > 0 && <li className={styles.legendMarks}><span className={styles.buyDot} />過去買進 <span className={styles.sellDot} />賣出</li>}
      </ul>
      {width > 0 && (
        <svg
          width={width}
          height={height}
          className={styles.svg}
          onPointerMove={onMove}
          onPointerLeave={() => setHover(null)}
          role="img"
          aria-label={`股價走勢，${points[0].date} 到 ${points[n - 1].date}`}
        >
          {ticks.map((t) => (
            <g key={t}>
              <line x1={PAD.left} x2={PAD.left + innerW} y1={y(t)} y2={y(t)} className={styles.grid} />
              <text x={PAD.left + innerW + 6} y={y(t)} className={styles.yLabel}>{price(t)}</text>
            </g>
          ))}
          {dateLabels.map((i, k) => (
            <text
              key={i}
              x={x(i)}
              y={height - 6}
              className={styles.xLabel}
              textAnchor={k === 0 ? 'start' : k === dateLabels.length - 1 ? 'end' : 'middle'}
            >
              {points[i].date}
            </text>
          ))}
          {levels.map((l) => (
            <g key={l.kind}>
              <line x1={PAD.left} x2={PAD.left + innerW} y1={y(l.price)} y2={y(l.price)} className={styles[`level_${l.kind}`]} />
              <text x={PAD.left + 4} y={y(l.price) - 4} className={`${styles.levelLabel} ${styles[`levelText_${l.kind}`]}`}>
                {l.label} {price(l.price)}
              </text>
            </g>
          ))}
          <path d={line((p) => p.ma60)} className={styles.ma60} />
          <path d={line((p) => p.ma20)} className={styles.ma20} />
          <path d={line((p) => p.close)} className={styles.close} />
          {shown.map((m) => {
            const i = index.get(m.date)!
            const cx = x(i)
            const cy = y(points[i].close)
            return m.kind === 'buy'
              ? <path key={`b${m.date}`} d={`M${cx},${cy + 4}l-5,9h10z`} className={styles.buy} />
              : <path key={`s${m.date}`} d={`M${cx},${cy - 4}l-5,-9h10z`} className={styles.sell} />
          })}
          {hover != null && <line x1={x(hover)} x2={x(hover)} y1={PAD.top} y2={PAD.top + innerH} className={styles.cursor} />}
        </svg>
      )}
      {hp && (
        <div className={styles.tip} style={{ left: Math.min(Math.max(x(hover!) - 80, 0), width - 160) }}>
          <b>{hp.date}</b>
          <span>收盤 {price(hp.close)}</span>
          {hp.ma20 != null && <span>20 日均線 {price(hp.ma20)}</span>}
          {hp.ma60 != null && <span>60 日均線 {price(hp.ma60)}</span>}
          {hoverMarks.map((m) => <span key={m.kind}>{m.kind === 'buy' ? '策略買進' : '策略賣出'} {price(m.price)}</span>)}
        </div>
      )}
    </div>
  )
}
