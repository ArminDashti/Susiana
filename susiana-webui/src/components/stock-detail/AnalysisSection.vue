<script setup lang="ts">
import { computed } from 'vue'
import {
  atr,
  average,
  bollinger,
  lastOf,
  macd,
  rangeLevels,
  roc,
  rsi,
  sma,
  type StockDetailData,
} from '@/lib/stock-detail'
import { formatCompact, formatNumber, formatPct } from '@/lib/utils'

const props = defineProps<{ detail: StockDetailData }>()

type Verdict = 'Bullish' | 'Bearish' | 'Neutral' | 'Unknown'

const model = computed(() => {
  const d = props.detail
  const closes = d.history.map((p) => p.close)
  const lastClose = closes[closes.length - 1] ?? d.last
  const sma20 = lastOf(sma(closes, 20))
  const sma50 = lastOf(sma(closes, 50))
  const rsi14 = lastOf(rsi(closes))
  const macdSeries = macd(closes)
  const macdValue = lastOf(macdSeries.macd)
  const macdSignal = lastOf(macdSeries.signal)
  const boll = bollinger(closes)
  const bbMid = lastOf(boll.mid)
  const bbUpper = lastOf(boll.upper)
  const bbLower = lastOf(boll.lower)
  const bbPosition =
    bbUpper != null && bbLower != null && bbUpper > bbLower
      ? ((lastClose - bbLower) / (bbUpper - bbLower)) * 100
      : null
  const atrValue = lastOf(atr(d.history))
  const atrPct = atrValue != null && lastClose > 0 ? (atrValue / lastClose) * 100 : null
  const roc10 = lastOf(roc(closes, 10))
  const levels = rangeLevels(d.history, 20)
  const volume20 = average(d.history.slice(-20).map((p) => p.volume))
  const volumeRatio = volume20 > 0 ? d.volume / volume20 : null
  const return5 = closes.length > 5 && closes[closes.length - 6] > 0
    ? ((lastClose - closes[closes.length - 6]) / closes[closes.length - 6]) * 100
    : null
  const return20 = closes.length > 20 && closes[closes.length - 21] > 0
    ? ((lastClose - closes[closes.length - 21]) / closes[closes.length - 21]) * 100
    : null

  return {
    closesCount: closes.length,
    lastClose,
    sma20,
    sma50,
    rsi14,
    macdValue,
    macdSignal,
    macdBullish: macdValue != null && macdSignal != null ? macdValue >= macdSignal : null,
    bbMid,
    bbPosition,
    atrValue,
    atrPct,
    roc10,
    levels,
    volume20,
    volumeRatio,
    return5,
    return20,
  }
})

const trendVerdict = computed<Verdict>(() => {
  const { lastClose, sma20, sma50 } = model.value
  if (sma20 == null || sma50 == null) return 'Unknown'
  if (lastClose > sma20 && sma20 >= sma50) return 'Bullish'
  if (lastClose < sma20 && sma20 <= sma50) return 'Bearish'
  return 'Neutral'
})

const momentumVerdict = computed<Verdict>(() => {
  const { rsi14, macdBullish } = model.value
  if (rsi14 == null || macdBullish == null) return 'Unknown'
  if (rsi14 >= 55 && macdBullish) return 'Bullish'
  if (rsi14 <= 45 && !macdBullish) return 'Bearish'
  return 'Neutral'
})

const cards = computed(() => [
  {
    title: 'Trend',
    verdict: trendVerdict.value,
    rows: [
      { label: 'Close vs SMA 20', value: model.value.sma20 ? pctVs(model.value.lastClose, model.value.sma20) : '—' },
      { label: 'Close vs SMA 50', value: model.value.sma50 ? pctVs(model.value.lastClose, model.value.sma50) : '—' },
      { label: 'SMA 20 / 50', value: `${fmt(model.value.sma20)} / ${fmt(model.value.sma50)}` },
      { label: 'Return 5 sessions', value: pctOrDash(model.value.return5) },
      { label: 'Return 20 sessions', value: pctOrDash(model.value.return20) },
    ],
  },
  {
    title: 'Momentum',
    verdict: momentumVerdict.value,
    rows: [
      { label: 'RSI (14)', value: fmt(model.value.rsi14, 1) },
      {
        label: 'MACD vs signal',
        value:
          model.value.macdValue == null
            ? '—'
            : model.value.macdBullish
              ? 'Above'
              : 'Below',
      },
      { label: 'ROC (10)', value: pctOrDash(model.value.roc10) },
      {
        label: 'Bollinger position',
        value: model.value.bbPosition == null ? '—' : `${formatNumber(model.value.bbPosition, 0)}% of band`,
      },
    ],
  },
  {
    title: 'Volatility & volume',
    verdict: 'Neutral' as Verdict,
    rows: [
      { label: 'ATR (14)', value: fmt(model.value.atrValue) },
      { label: 'ATR % of price', value: pctOrDash(model.value.atrPct) },
      { label: 'Volume today', value: formatCompact(props.detail.volume) },
      { label: 'Volume vs 20-day avg', value: model.value.volumeRatio == null ? '—' : `${formatNumber(model.value.volumeRatio, 2)}×` },
    ],
  },
])

const levels = computed(() => {
  const rows: { label: string; value: string; note: string }[] = []
  const { support, resistance } = model.value.levels ?? { support: 0, resistance: 0 }
  if (support > 0) rows.push({ label: 'Support (20-day low)', value: formatNumber(support), note: pctVs(props.detail.last, support) })
  if (resistance > 0) rows.push({ label: 'Resistance (20-day high)', value: formatNumber(resistance), note: pctVs(props.detail.last, resistance) })
  if (props.detail.yearLow > 0) rows.push({ label: '52-week low', value: formatNumber(props.detail.yearLow), note: pctVs(props.detail.last, props.detail.yearLow) })
  if (props.detail.yearHigh > 0) rows.push({ label: '52-week high', value: formatNumber(props.detail.yearHigh), note: pctVs(props.detail.last, props.detail.yearHigh) })
  if (props.detail.lowerLimit > 0) rows.push({ label: 'Daily lower limit', value: formatNumber(props.detail.lowerLimit), note: pctVs(props.detail.last, props.detail.lowerLimit) })
  if (props.detail.upperLimit > 0) rows.push({ label: 'Daily upper limit', value: formatNumber(props.detail.upperLimit), note: pctVs(props.detail.last, props.detail.upperLimit) })
  return rows
})

const flags = computed(() => {
  const d = props.detail
  const out: string[] = []
  const m = model.value
  if (d.upperLimit > 0 && d.last >= d.upperLimit) out.push('Trading at the daily upper limit — upside is capped for this session.')
  if (d.lowerLimit > 0 && d.last <= d.lowerLimit) out.push('Trading at the daily lower limit — downside is capped for this session.')
  if (m.rsi14 != null && m.rsi14 >= 70) out.push(`RSI is ${formatNumber(m.rsi14, 0)} — momentum is stretched to the upside.`)
  if (m.rsi14 != null && m.rsi14 <= 30) out.push(`RSI is ${formatNumber(m.rsi14, 0)} — momentum is washed out to the downside.`)
  if (m.volumeRatio != null && m.volumeRatio >= 2) out.push(`Volume is ${formatNumber(m.volumeRatio, 1)}× its 20-day average — today is an unusually active session.`)
  if (m.volumeRatio != null && m.volumeRatio <= 0.4 && m.volume20 > 0) out.push('Volume is well below the 20-day average — price moves carry less conviction.')
  if (d.peRatio > 0 && d.groupPe > 0 && d.peRatio > d.groupPe * 1.5) out.push('P/E trades at a wide premium to the group P/E — expectations are priced in.')
  if (d.peRatio > 0 && d.groupPe > 0 && d.peRatio < d.groupPe * 0.6) out.push('P/E trades at a discount to the group P/E.')
  if (d.avgMonthlyVolume > 0 && d.volume > 0 && d.volume < d.avgMonthlyVolume * 0.02) out.push('Today’s volume is a small fraction of the monthly average — liquidity is thin right now.')
  if (!out.length) out.push('No extreme readings against the current data — nothing is flagged as stretched or limit-locked.')
  return out
})

function fmt(value: number | null, digits = 0): string {
  return value == null ? '—' : formatNumber(value, digits)
}

function pctVs(value: number, base: number): string {
  if (!base) return '—'
  return formatPct(((value - base) / base) * 100)
}

function pctOrDash(value: number | null): string {
  return value == null ? '—' : formatPct(value)
}

function verdictClass(verdict: Verdict): string {
  if (verdict === 'Bullish') return 'text-bid'
  if (verdict === 'Bearish') return 'text-ask'
  return 'text-muted-foreground'
}
</script>

<template>
  <section class="space-y-6">
    <div>
      <h2 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Analysis</h2>
      <p class="mt-2 max-w-2xl text-sm leading-relaxed text-muted-foreground">
        Computed from {{ model.closesCount }} daily sessions on this page. Signals describe the series itself —
        they are not investment advice.
      </p>
    </div>

    <div class="grid gap-4 lg:grid-cols-3">
      <article v-for="card in cards" :key="card.title" class="s-panel p-4">
        <div class="flex items-baseline justify-between gap-3">
          <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">{{ card.title }}</h3>
          <span class="font-mono text-xs font-medium" :class="verdictClass(card.verdict)">{{ card.verdict }}</span>
        </div>
        <dl class="mt-3 divide-y divide-border/40 text-sm">
          <div v-for="row in card.rows" :key="row.label" class="flex items-baseline justify-between gap-4 py-2">
            <dt class="text-muted-foreground">{{ row.label }}</dt>
            <dd class="font-mono tabular-nums">{{ row.value }}</dd>
          </div>
        </dl>
      </article>
    </div>

    <div class="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <article class="s-panel p-4">
        <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Key levels</h3>
        <dl class="mt-3 divide-y divide-border/40 text-sm">
          <div v-for="row in levels" :key="row.label" class="flex items-baseline justify-between gap-4 py-2">
            <dt class="text-muted-foreground">{{ row.label }}</dt>
            <dd class="font-mono tabular-nums">
              {{ row.value }}
              <span class="ml-2 text-xs text-muted-foreground">{{ row.note }}</span>
            </dd>
          </div>
          <p v-if="!levels.length" class="py-3 text-sm text-muted-foreground">No level data for this instrument.</p>
        </dl>
      </article>

      <article class="s-panel p-4">
        <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Flags</h3>
        <ul class="mt-3 space-y-2.5 text-sm leading-relaxed text-foreground/85">
          <li v-for="flag in flags" :key="flag" class="flex gap-2">
            <span class="mt-[7px] h-1 w-1 shrink-0 rounded-full bg-primary" aria-hidden="true" />
            <span>{{ flag }}</span>
          </li>
        </ul>
      </article>
    </div>
  </section>
</template>
