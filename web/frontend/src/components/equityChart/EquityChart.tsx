import { useEffect, useRef, useState } from 'react'
import type { EquityPoint } from '../../api'
import { money, signedPct, wan } from '../../format'
import styles from './equity-chart.module.css'

export interface EquitySeries {
  label: string
  points: EquityPoint[]
  // the main series is drawn solid in the brand colour, others dashed and grey
  main?: boolean
}

interface EquityChartProps {
  series: EquitySeries[]
  // the money the simulation started with, drawn as a baseline
  base: number
  height?: number
}

const PAD = { top: 12, right: 12, bottom: 26, left: 64 }

function niceTicks(lo: number, hi: number, count: number): number[] {
  const span = hi - lo || Math.abs(hi) || 1
  const raw = span / count
  const mag = 10 ** Math.floor(Math.log10(raw))
  const step = [1, 2, 2.5, 5, 10].map((m) => m * mag).find((s) => s >= raw) ?? raw
  const out: number[] = []
  for (let v = Math.ceil(lo / step) * step; v <= hi + 1e-9; v += step) out.push(v)
  return out
}

// EquityChart draws how the money grew over a simulation, against a benchmark.
export default function EquityChart({ series, base, height = 280 }: EquityChartProps) {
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

  const main = series.find((s) => s.main) ?? series[0]
  const n = main?.points.length ?? 0
  if (n < 2) {
    return <div ref={wrap} className={styles.empty}>沒有足夠的資料可以畫圖</div>
  }

  const values = series.flatMap((s) => s.points.map((p) => p.value)).concat(base)
  const lo = Math.min(...values)
  const hi = Math.max(...values)
  const ticks = niceTicks(lo, hi, 4)
  const yMin = Math.min(lo, ticks[0])
  const yMax = Math.max(hi, ticks[ticks.length - 1])
  const innerW = Math.max(width - PAD.left - PAD.right, 10)
  const innerH = height - PAD.top - PAD.bottom
  const x = (i: number) => PAD.left + (i / (n - 1)) * innerW
  const y = (v: number) => PAD.top + (1 - (v - yMin) / (yMax - yMin || 1)) * innerH

  // series are aligned by date with the main one
  const index = new Map(main.points.map((p, i) => [p.date, i]))
  const path = (pts: EquityPoint[]) =>
    pts
      .map((p) => index.get(p.date))
      .map((i, k) => (i == null ? '' : `${k === 0 ? 'M' : 'L'}${x(i).toFixed(1)},${y(pts[k].value).toFixed(1)}`))
      .join('')

  const labelCount = Math.max(2, Math.min(6, Math.floor(innerW / 90)))
  const dateLabels = Array.from({ length: labelCount }, (_, k) => Math.round((k / (labelCount - 1)) * (n - 1)))

  function onMove(e: React.PointerEvent<SVGSVGElement>) {
    const rect = e.currentTarget.getBoundingClientRect()
    const i = Math.round(((e.clientX - rect.left - PAD.left) / innerW) * (n - 1))
    setHover(Math.max(0, Math.min(n - 1, i)))
  }

  const hoverDate = hover == null ? null : main.points[hover].date

  return (
    <div ref={wrap} className={styles.wrap}>
      <ul className={styles.legend}>
        {series.map((s) => (
          <li key={s.label} className={s.main ? styles.legendMain : styles.legendOther}>{s.label}</li>
        ))}
      </ul>
      {width > 0 && (
        <svg
          width={width}
          height={height}
          className={styles.svg}
          onPointerMove={onMove}
          onPointerLeave={() => setHover(null)}
          role="img"
          aria-label={`資金曲線，${main.points[0].date} 到 ${main.points[n - 1].date}`}
        >
          {ticks.map((t) => (
            <g key={t}>
              <line x1={PAD.left} x2={PAD.left + innerW} y1={y(t)} y2={y(t)} className={styles.grid} />
              <text x={PAD.left - 8} y={y(t)} className={styles.yLabel}>{wan(t)}</text>
            </g>
          ))}
          <line x1={PAD.left} x2={PAD.left + innerW} y1={y(base)} y2={y(base)} className={styles.base} />
          {dateLabels.map((i, k) => (
            <text
              key={i}
              x={x(i)}
              y={height - 6}
              className={styles.xLabel}
              textAnchor={k === 0 ? 'start' : k === dateLabels.length - 1 ? 'end' : 'middle'}
            >
              {main.points[i].date}
            </text>
          ))}
          {series.filter((s) => !s.main).map((s) => (
            <path key={s.label} d={path(s.points)} className={styles.other} />
          ))}
          <path d={path(main.points)} className={styles.main} />
          {hover != null && <line x1={x(hover)} x2={x(hover)} y1={PAD.top} y2={PAD.top + innerH} className={styles.cursor} />}
        </svg>
      )}
      {hoverDate && (
        <div className={styles.tip} style={{ left: Math.min(Math.max(x(hover!) - 90, 0), width - 180) }}>
          <b>{hoverDate}</b>
          {series.map((s) => {
            const p = s.points.find((pt) => pt.date === hoverDate)
            return p ? (
              <span key={s.label}>
                {s.label}：{money(p.value)}（{signedPct(p.value / base - 1)}）
              </span>
            ) : null
          })}
        </div>
      )}
    </div>
  )
}
