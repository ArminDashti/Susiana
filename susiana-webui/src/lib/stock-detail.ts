export type HistoryPoint = {
  date: string
  open: number
  high: number
  low: number
  close: number
  last: number
  volume: number
  turnover: number
  trades: number
}

export type OrderLevel = { count: number; volume: number; price: number }

export type Announcement = { date: string; title: string }

export type PeerRow = { symbol: string; last: number; volume: number }

export type StockSectionId = 'today' | 'analysis' | 'history' | 'technical' | 'fundamental' | 'news' | 'info'

export const STOCK_SECTIONS: { id: StockSectionId; label: string }[] = [
  { id: 'today', label: 'Today' },
  { id: 'analysis', label: 'Analysis' },
  { id: 'history', label: 'History' },
  { id: 'technical', label: 'Technical' },
  { id: 'fundamental', label: 'Fundamental' },
  { id: 'news', label: 'News' },
  { id: 'info', label: 'Info' },
]

export function isStockSection(value: string | null | undefined): value is StockSectionId {
  return STOCK_SECTIONS.some((section) => section.id === value)
}

export type DataSource = 'tse' | 'api' | 'mock'

export type StockDetailData = {
  source: DataSource
  historySource: 'tse' | 'mock'
  /** Route param as visited (ticker or ISIN). */
  symbolParam: string
  ticker: string
  localTicker: string
  isin: string
  insCode: string
  companyNameFa: string
  companyNameEn: string
  sector: string
  sectorCode: string
  industryCode: string
  board: string
  boardCode: string
  marketSegment: string
  tradingStatus: string
  exchangeCode: string
  companyCode: string
  issuerIsin: string
  localSymbolLong: string
  address: string
  website: string
  fiscalYearEnd: string
  asOf: string
  last: number
  close: number
  open: number
  prevClose: number
  change: number
  changePct: number
  dayLow: number
  dayHigh: number
  lowerLimit: number
  upperLimit: number
  weekLow: number
  weekHigh: number
  yearLow: number
  yearHigh: number
  volume: number
  turnover: number
  trades: number
  sharesOutstanding: number
  baseVolume: number
  freeFloat: number
  avgMonthlyVolume: number
  eps: number
  peRatio: number
  groupPe: number
  psRatio: number
  retailBuyVolume: number
  institutionalBuyVolume: number
  retailBuyCount: number
  institutionalBuyCount: number
  retailSellVolume: number
  institutionalSellVolume: number
  retailSellCount: number
  institutionalSellCount: number
  /** Daily bars, ascending by date. */
  history: HistoryPoint[]
  bids: OrderLevel[]
  asks: OrderLevel[]
  announcements: Announcement[]
  peers: PeerRow[]
}

// ---------------------------------------------------------------- indicators

type Series = (number | null)[]

export function sma(values: number[], period: number): Series {
  const out: Series = values.map(() => null)
  let sum = 0
  for (let i = 0; i < values.length; i++) {
    sum += values[i]
    if (i >= period) sum -= values[i - period]
    if (i >= period - 1) out[i] = sum / period
  }
  return out
}

export function ema(values: number[], period: number): Series {
  const out: Series = values.map(() => null)
  if (!values.length) return out
  const k = 2 / (period + 1)
  let prev = values[0]
  for (let i = 0; i < values.length; i++) {
    prev = i === 0 ? values[0] : values[i] * k + prev * (1 - k)
    if (i >= period - 1) out[i] = prev
  }
  return out
}

export function rsi(closes: number[], period = 14): Series {
  const out: Series = closes.map(() => null)
  if (closes.length <= period) return out
  let gain = 0
  let loss = 0
  for (let i = 1; i <= period; i++) {
    const diff = closes[i] - closes[i - 1]
    if (diff >= 0) gain += diff
    else loss -= diff
  }
  gain /= period
  loss /= period
  out[period] = loss === 0 ? 100 : 100 - 100 / (1 + gain / loss)
  for (let i = period + 1; i < closes.length; i++) {
    const diff = closes[i] - closes[i - 1]
    const up = diff > 0 ? diff : 0
    const down = diff < 0 ? -diff : 0
    gain = (gain * (period - 1) + up) / period
    loss = (loss * (period - 1) + down) / period
    out[i] = loss === 0 ? 100 : 100 - 100 / (1 + gain / loss)
  }
  return out
}

export type MacdSeries = { macd: Series; signal: Series; hist: Series }

export function macd(closes: number[], fast = 12, slow = 26, signalPeriod = 9): MacdSeries {
  const fastEma = ema(closes, fast)
  const slowEma = ema(closes, slow)
  const line: Series = closes.map((_, i) =>
    fastEma[i] != null && slowEma[i] != null ? (fastEma[i] as number) - (slowEma[i] as number) : null,
  )
  const diffs = line.map((v) => v ?? 0)
  const signalRaw = ema(diffs, signalPeriod)
  const signal: Series = line.map((v, i) => (v != null && signalRaw[i] != null ? signalRaw[i] : null))
  const hist: Series = line.map((v, i) => (v != null && signal[i] != null ? v - (signal[i] as number) : null))
  return { macd: line, signal, hist }
}

export type BollingerSeries = { mid: Series; upper: Series; lower: Series }

export function bollinger(closes: number[], period = 20, multiplier = 2): BollingerSeries {
  const mid = sma(closes, period)
  const upper: Series = closes.map(() => null)
  const lower: Series = closes.map(() => null)
  for (let i = period - 1; i < closes.length; i++) {
    const slice = closes.slice(i - period + 1, i + 1)
    const mean = mid[i] as number
    const variance = slice.reduce((acc, v) => acc + (v - mean) ** 2, 0) / period
    const sd = Math.sqrt(variance)
    upper[i] = mean + multiplier * sd
    lower[i] = mean - multiplier * sd
  }
  return { mid, upper, lower }
}

export function atr(points: HistoryPoint[], period = 14): Series {
  const out: Series = points.map(() => null)
  if (points.length < 2) return out
  const tr = (i: number) => {
    const p = points[i]
    const prevClose = points[i - 1].close
    return Math.max(p.high - p.low, Math.abs(p.high - prevClose), Math.abs(p.low - prevClose))
  }
  if (points.length <= period) return out
  let sum = 0
  for (let i = 1; i <= period; i++) sum += tr(i)
  let value = sum / period
  out[period] = value
  for (let i = period + 1; i < points.length; i++) {
    value = (value * (period - 1) + tr(i)) / period
    out[i] = value
  }
  return out
}

export function stochastic(points: HistoryPoint[], period = 14, smooth = 3): { k: Series; d: Series } {
  const raw: Series = points.map(() => null)
  for (let i = period - 1; i < points.length; i++) {
    const slice = points.slice(i - period + 1, i + 1)
    const hi = Math.max(...slice.map((p) => p.high))
    const lo = Math.min(...slice.map((p) => p.low))
    raw[i] = hi === lo ? 50 : ((points[i].close - lo) / (hi - lo)) * 100
  }
  const k = sma(raw.map((v) => v ?? 0), smooth).map((v, i) => (raw[i] == null ? null : v))
  const d = sma(k.map((v) => v ?? 0), smooth).map((v, i) => (k[i] == null ? null : v))
  return { k, d }
}

export function roc(closes: number[], period = 10): Series {
  return closes.map((v, i) => {
    if (i < period || !closes[i - period]) return null
    return ((v - closes[i - period]) / closes[i - period]) * 100
  })
}

export function lastOf(series: Series): number | null {
  for (let i = series.length - 1; i >= 0; i--) {
    if (series[i] != null) return series[i]
  }
  return null
}

/** Recent range extremes excluding the latest bar, for support/resistance. */
export function rangeLevels(points: HistoryPoint[], lookback = 20): { support: number; resistance: number } | null {
  if (points.length < 3) return null
  const slice = points.slice(-(lookback + 1), -1)
  if (!slice.length) return null
  return {
    support: Math.min(...slice.map((p) => p.low)),
    resistance: Math.max(...slice.map((p) => p.high)),
  }
}

export function average(values: number[]): number {
  if (!values.length) return 0
  return values.reduce((a, b) => a + b, 0) / values.length
}

// ---------------------------------------------------------------- mock series

function hashSeed(text: string): number {
  let hash = 2166136261
  for (let i = 0; i < text.length; i++) {
    hash ^= text.charCodeAt(i)
    hash = Math.imul(hash, 16777619)
  }
  return hash >>> 0
}

function mulberry32(seed: number): () => number {
  let state = seed
  return () => {
    state |= 0
    state = (state + 0x6d2b79f5) | 0
    let t = Math.imul(state ^ (state >>> 15), 1 | state)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

function toISODate(date: Date): string {
  const y = date.getFullYear()
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

/**
 * Deterministic daily series ending at `last`, used only when neither the
 * TSE feed nor the API has history for this instrument (sample fallback).
 */
export function mockDailyHistory(symbol: string, last: number, sessions = 90): HistoryPoint[] {
  const rand = mulberry32(hashSeed(symbol.toLowerCase() || 'mock'))
  const closes: number[] = []
  let price = Math.max(last * 0.72, 1)
  for (let i = 0; i < sessions; i++) {
    const drift = 0.004
    const shock = (rand() - 0.48) * 0.03
    price = Math.max(price * (1 + drift + shock), 1)
    closes.push(price)
  }
  const scale = last / (closes[closes.length - 1] || last)
  const scaled = closes.map((c) => c * scale)

  const cursor = new Date()
  cursor.setHours(0, 0, 0, 0)
  const dates: string[] = []
  while (dates.length < sessions) {
    if (cursor.getDay() !== 5) dates.unshift(toISODate(cursor))
    cursor.setDate(cursor.getDate() - 1)
  }

  return scaled.map((close, i) => {
    const wave = (rand() - 0.5) * 0.012
    const open = close * (1 - wave)
    const high = Math.max(open, close) * (1 + rand() * 0.012)
    const low = Math.min(open, close) * (1 - rand() * 0.012)
    const volume = Math.round(40_000_000 * (0.5 + rand()) * (1 + Math.abs(wave) * 8))
    return {
      date: dates[i],
      open: Math.round(open),
      high: Math.round(high),
      low: Math.round(low),
      close: Math.round(close),
      last: Math.round(close),
      volume,
      turnover: Math.round(close * volume),
      trades: Math.round(800 + rand() * 3200),
    }
  })
}
