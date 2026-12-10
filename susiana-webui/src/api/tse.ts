import { apiFetch } from './client'

export type TseOrderLevel = {
  price: number
  volume: number
  count: number
}

export type TseHistoryRow = {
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

export type TseInstrument = {
  ins_code: string
  isin: string
  name_fa: string
  name_en: string
  ticker: string
  sector: string
  board: string
  market_segment: string
  trading_status: string
  shares_outstanding: number
  base_volume: number
  eps: number
  pe_ratio: number
  ps_ratio: number
  price_min: number
  price_max: number
  week_low: number
  week_high: number
  year_low: number
  year_high: number
  avg_monthly_volume: number
  last: number
  close: number
  open: number
  prev_close: number
  day_low: number
  day_high: number
  change: number
  change_pct: number
  volume: number
  turnover: number
  trades: number
  as_of: string
  history: TseHistoryRow[]
  bids: TseOrderLevel[]
  asks: TseOrderLevel[]
}

export const TSE_INS_CODES: Record<string, string> = {
  shabandar: '35366681030756042',
  iro1bndr0001: '35366681030756042',
}

export async function getTseInstrument(insCode: string): Promise<TseInstrument> {
  return apiFetch<TseInstrument>(`/api/v1/tse/instruments/${encodeURIComponent(insCode)}`)
}

export type TseScreenerRow = {
  ins_code: string
  isin: string
  ticker: string
  company: string
  board: string
  market_segment: string
  sector_code: string
  prev_close: number
  last: number
  open: number
  low: number
  high: number
  close: number
  volume: number
  value: number
  trades: number
  change: number
  change_pct: number
  eps: number
  pe: number
}

export type TseScreenerResponse = {
  data: TseScreenerRow[]
  count: number
  updated_at: string
}

export async function getTseScreener(): Promise<TseScreenerResponse> {
  return apiFetch<TseScreenerResponse>('/api/v1/tse/screener')
}
