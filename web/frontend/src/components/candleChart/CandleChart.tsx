import { useEffect, useRef, useState, type PointerEvent } from 'react'
import type { DailyBar } from '../../api'
import styles from './candle-chart.module.css'

interface CandleChartProps {
  bars: DailyBar[]
  // index of a bar still forming during today's session
  liveIndex?: number
  height?: number
}

const MAS = [
  { days: 5, color: 'var(--accent)' },
  { days: 20, color: 'var(--teal)' },
]
const M = { top: 8, bottom: 22, left: 4, gap: 10 }
const labelWidth = (text: string) => text.length * 7.2 + 12
const fmt = (v: number) => v.toLocaleString('zh-TW', { maximumFractionDigits: 2 })

function movingAverage(bars: DailyBar[], days: number): (number | null)[] {
  let sum = 0
  return bars.map((b, i) => {
    sum += b.close
    if (i >= days) sum -= bars[i - days].close
    return i >= days - 1 ? sum / days : null
  })
}

export default function CandleChart({ bars, liveIndex, height = 360 }: CandleChartProps) {
  const box = useRef<HTMLDivElement>(null)
  const [width, setWidth] = useState(0)
  const [hover, setHover] = useState<number | null>(null)

  useEffect(() => {
    const el = box.current
    if (!el) return
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width))
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  const mas = MAS.map((m) => ({ ...m, values: movingAverage(bars, m.days) }))

  if (bars.length === 0) {
    return <div className={styles.wrap} ref={box}><div className={styles.empty}>沒有日線資料</div></div>
  }

  const lows = bars.map((b) => b.low)
  const highs = bars.map((b) => b.high)
  const lo = Math.min(...lows)
  const hi = Math.max(...highs)
  const pad = (hi - lo || hi * 0.02) * 0.05
  const yLo = lo - pad
  const yHi = hi + pad
  const maxVol = Math.max(...bars.map((b) => b.volume), 1)

  const right = Math.max(labelWidth(fmt(yHi)), labelWidth(fmt(yLo)))
  const plotW = Math.max(width - M.left - right, 1)
  const inner = height - M.top - M.bottom - M.gap
  const priceH = inner * 0.76
  const volTop = M.top + priceH + M.gap
  const volH = inner - priceH

  const step = plotW / bars.length
  const cx = (i: number) => M.left + step * (i + 0.5)
  const y = (v: number) => M.top + (1 - (v - yLo) / (yHi - yLo)) * priceH
  const bodyW = Math.max(Math.min(step * 0.65, 12), 1)

  const ticks = [yHi - pad, (yHi + yLo) / 2, yLo + pad]
  const months = bars.flatMap((b, i) => (i > 0 && b.date.slice(5, 7) !== bars[i - 1].date.slice(5, 7) ? [i] : []))

  function handleMove(event: PointerEvent<SVGSVGElement>) {
    const rect = event.currentTarget.getBoundingClientRect()
    const i = Math.floor((event.clientX - rect.left - M.left) / step)
    setHover(Math.max(0, Math.min(bars.length - 1, i)))
  }

  const shownIndex = hover ?? bars.length - 1
  const shown = bars[shownIndex]
  const prev = shownIndex > 0 ? bars[shownIndex - 1].close : null
  const pct = prev ? ((shown.close - prev) / prev) * 100 : null
  const tone = pct == null || pct === 0 ? 'var(--ink)' : pct > 0 ? 'var(--up)' : 'var(--down)'

  return (
    <div className={styles.wrap} ref={box}>
      <div className={styles.legend}>
        <span><b>{shown.date}{shownIndex === liveIndex ? '（盤中）' : ''}</b></span>
        <span>開 <b>{fmt(shown.open)}</b></span>
        <span>高 <b>{fmt(shown.high)}</b></span>
        <span>低 <b>{fmt(shown.low)}</b></span>
        <span>收 <b style={{ color: tone }}>{fmt(shown.close)}{pct != null && ` (${pct > 0 ? '+' : ''}${pct.toFixed(2)}%)`}</b></span>
        <span>量 <b>{shown.volume.toLocaleString('zh-TW')} 張</b></span>
        {mas.map((m) => (
          <span key={m.days}>
            <i className={styles.swatch} style={{ borderColor: m.color }} />
            {m.days} 日均 <b>{m.values[shownIndex] == null ? '—' : fmt(m.values[shownIndex]!)}</b>
          </span>
        ))}
      </div>

      {width > 0 && (
        <svg
          width={width}
          height={height}
          role="img"
          aria-label={`日 K 線，${bars[0].date} 至 ${bars[bars.length - 1].date}`}
          onPointerMove={handleMove}
          onPointerDown={handleMove}
          onPointerLeave={() => setHover(null)}
        >
          {ticks.map((v) => (
            <g key={v}>
              <line x1={M.left} x2={M.left + plotW} y1={y(v)} y2={y(v)} stroke="var(--rule)" />
              <text x={M.left + plotW + 6} y={y(v) + 4}>{fmt(v)}</text>
            </g>
          ))}
          {months.map((i) => (
            <g key={i}>
              <line x1={cx(i) - step / 2} x2={cx(i) - step / 2} y1={M.top} y2={volTop + volH} stroke="var(--rule)" strokeDasharray="2 4" />
              <text x={cx(i) - step / 2 + 3} y={height - 6}>{Number(bars[i].date.slice(5, 7))} 月</text>
            </g>
          ))}

          {bars.map((b, i) => {
            const up = b.close >= b.open
            const color = up ? 'var(--up)' : 'var(--down)'
            const top = y(Math.max(b.open, b.close))
            const bodyH = Math.max(Math.abs(y(b.open) - y(b.close)), 1)
            const vh = (b.volume / maxVol) * volH
            return (
              <g key={b.date} opacity={i === liveIndex ? 0.6 : 1}>
                <line x1={cx(i)} x2={cx(i)} y1={y(b.high)} y2={y(b.low)} stroke={color} />
                <rect x={cx(i) - bodyW / 2} y={top} width={bodyW} height={bodyH} fill={color} />
                <rect x={cx(i) - bodyW / 2} y={volTop + volH - vh} width={bodyW} height={vh} fill={color} opacity="0.45" />
              </g>
            )
          })}

          {mas.map((m) => (
            <path
              key={m.days}
              d={m.values.map((v, i) => (v == null ? '' : `${m.values[i - 1] == null ? 'M' : 'L'}${cx(i).toFixed(1)} ${y(v).toFixed(1)}`)).join('')}
              fill="none"
              stroke={m.color}
              strokeWidth="1.5"
            />
          ))}

          {hover != null && (
            <line x1={cx(hover)} x2={cx(hover)} y1={M.top} y2={volTop + volH} stroke="var(--ink)" strokeOpacity="0.35" />
          )}
        </svg>
      )}
    </div>
  )
}
