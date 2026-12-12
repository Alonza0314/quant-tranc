// Number formatting shared by the pages. Money is NT$, ratios are fractions
// (0.12 is 12%).

const tw = (v: number, digits = 0) =>
  v.toLocaleString('zh-TW', { minimumFractionDigits: digits, maximumFractionDigits: digits })

export function money(v: number | null | undefined): string {
  if (v == null || !Number.isFinite(v)) return '—'
  return `${v < 0 ? '-' : ''}$${tw(Math.abs(Math.round(v)))}`
}

// 萬 (ten thousand) is how people in Taiwan say amounts of money
export function wan(v: number | null | undefined): string {
  if (v == null || !Number.isFinite(v)) return '—'
  return Math.abs(v) >= 1e4 ? `${tw(v / 1e4, v % 1e4 === 0 ? 0 : 1)} 萬` : tw(v)
}

export function price(v: number | null | undefined): string {
  if (v == null || !Number.isFinite(v)) return '—'
  return tw(v, v >= 100 ? 1 : 2)
}

export function pct(v: number | null | undefined, digits = 1): string {
  if (v == null || !Number.isFinite(v)) return '—'
  return `${(v * 100).toFixed(digits)}%`
}

export function signedPct(v: number | null | undefined, digits = 1): string {
  if (v == null || !Number.isFinite(v)) return '—'
  return `${v > 0 ? '+' : ''}${(v * 100).toFixed(digits)}%`
}

export function signedMoney(v: number | null | undefined): string {
  if (v == null || !Number.isFinite(v)) return '—'
  return `${v > 0 ? '+' : ''}${money(v)}`
}

export function shares(v: number): string {
  if (v >= 1000 && v % 1000 === 0) return `${tw(v / 1000)} 張`
  if (v >= 1000) return `${tw(Math.floor(v / 1000))} 張 ${tw(v % 1000)} 股`
  return `${tw(v)} 股`
}

// gains are red and losses green (Taiwan convention): pick the class for v
export function toneOf(v: number | null | undefined): 'up' | 'down' | undefined {
  if (v == null || !Number.isFinite(v) || v === 0) return undefined
  return v > 0 ? 'up' : 'down'
}

// today in Taipei as YYYY-MM-DD
export function taipeiToday(): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Taipei' }).format(new Date())
}
