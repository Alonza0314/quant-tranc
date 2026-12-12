import { useEffect, useId, useRef, useState, type PointerEvent } from 'react'
import type { PricePoint } from '../../api'
import styles from './intraday-chart.module.css'

interface IntradayChartProps {
  series: PricePoint[]
  prevClose: number | null
  height?: number
}

// the regular session, 09:00 to 13:30, is the x axis whatever the time now
const SESSION_MINUTES = 270
const HOURS = ['09:00', '10:00', '11:00', '12:00', '13:00']
const M = { top: 22, bottom: 22, left: 4 }
// width reserved for the y labels: about 7px a character at 12px, plus a gap
const labelWidth = (text: string) => text.length * 7.2 + 12

const minuteOf = (hhmm: string) => {
  const [h, m] = hhmm.split(':').map(Number)
  return (h - 9) * 60 + m
}
const fmt = (v: number) => v.toLocaleString('zh-TW', { minimumFractionDigits: 2, maximumFractionDigits: 2 })

export default function IntradayChart({ series, prevClose, height = 220 }: IntradayChartProps) {
  const box = useRef<HTMLDivElement>(null)
  const [width, setWidth] = useState(0)
  const [hover, setHover] = useState<number | null>(null)
  const id = useId()

  useEffect(() => {
    const el = box.current
    if (!el) return
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width))
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  if (series.length === 0) {
    // keep the observed box mounted so the chart can size itself once data arrives
    return <div className={styles.wrap} ref={box}><div className={styles.empty} style={{ height }}>開盤後顯示今日走勢</div></div>
  }

  const values = series.map((p) => p.value)
  const base = prevClose ?? values[0]
  let lo = Math.min(base, ...values)
  let hi = Math.max(base, ...values)
  const pad = (hi - lo || hi * 0.01) * 0.08
  lo -= pad
  hi += pad

  const right = Math.max(labelWidth(fmt(hi)), labelWidth(fmt(lo)))
  const plotW = Math.max(width - M.left - right, 1)
  const plotH = height - M.top - M.bottom
  const x = (minute: number) => M.left + (minute / SESSION_MINUTES) * plotW
  const y = (v: number) => M.top + (1 - (v - lo) / (hi - lo)) * plotH
  const xs = series.map((p) => x(minuteOf(p.time)))
  const yBase = y(base)

  const line = series.map((p, i) => `${i ? 'L' : 'M'}${xs[i].toFixed(1)} ${y(p.value).toFixed(1)}`).join('')
  const area = `${line}L${xs[xs.length - 1].toFixed(1)} ${yBase}L${xs[0].toFixed(1)} ${yBase}Z`
  const ticks = [hi - pad, base, lo + pad].filter((v, i, all) => i === 0 || Math.abs(y(v) - y(all[i - 1])) > 16)

  function handleMove(event: PointerEvent<SVGSVGElement>) {
    const rect = event.currentTarget.getBoundingClientRect()
    const px = event.clientX - rect.left
    let best = 0
    xs.forEach((v, i) => {
      if (Math.abs(v - px) < Math.abs(xs[best] - px)) best = i
    })
    setHover(best)
  }

  const shown = series[hover ?? series.length - 1]
  const shownPct = prevClose ? ((shown.value - prevClose) / prevClose) * 100 : null
  const tone = (v: number) => (v > base ? 'var(--up)' : v < base ? 'var(--down)' : 'var(--ink)')

  return (
    <div className={styles.wrap} ref={box}>
      <div className={styles.readout} style={{ color: tone(shown.value) }}>
        {shown.time}{'\u3000'}{fmt(shown.value)}{shownPct != null && `（${shownPct > 0 ? '+' : ''}${shownPct.toFixed(2)}%）`}
      </div>
      {width > 0 && (
        <svg
          width={width}
          height={height}
          role="img"
          aria-label={`今日走勢，最新 ${fmt(values[values.length - 1])}`}
          onPointerMove={handleMove}
          onPointerDown={handleMove}
          onPointerLeave={() => setHover(null)}
        >
          <defs>
            <clipPath id={`${id}-above`}><rect x="0" y="0" width={width} height={yBase} /></clipPath>
            <clipPath id={`${id}-below`}><rect x="0" y={yBase} width={width} height={height - yBase} /></clipPath>
          </defs>

          {HOURS.map((h) => {
            const hx = x(minuteOf(h))
            return (
              <g key={h}>
                <line x1={hx} x2={hx} y1={M.top} y2={M.top + plotH} stroke="var(--rule)" strokeDasharray="2 4" />
                {(width >= 420 || h !== '12:00') && <text x={hx + 3} y={height - 6}>{h}</text>}
              </g>
            )
          })}
          {ticks.map((v) => (
            <text key={v} x={M.left + plotW + 6} y={y(v) + 4}>{fmt(v)}</text>
          ))}

          <path d={area} fill="var(--up-tint)" clipPath={`url(#${id}-above)`} />
          <path d={area} fill="var(--down-tint)" clipPath={`url(#${id}-below)`} />
          <line x1={M.left} x2={M.left + plotW} y1={yBase} y2={yBase} stroke="var(--mute)" strokeDasharray="4 3" />
          <path d={line} fill="none" stroke="var(--up)" strokeWidth="1.8" clipPath={`url(#${id}-above)`} />
          <path d={line} fill="none" stroke="var(--down)" strokeWidth="1.8" clipPath={`url(#${id}-below)`} />

          {hover != null && (
            <>
              <line x1={xs[hover]} x2={xs[hover]} y1={M.top} y2={M.top + plotH} stroke="var(--ink)" strokeOpacity="0.4" />
              <circle cx={xs[hover]} cy={y(series[hover].value)} r="4" fill={tone(series[hover].value)} />
            </>
          )}
        </svg>
      )}
    </div>
  )
}
