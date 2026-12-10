<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  atr,
  bollinger,
  lastOf,
  macd,
  roc,
  rsi,
  sma,
  stochastic,
  type HistoryPoint,
  type StockDetailData,
} from '@/lib/stock-detail'
import { formatCompact, formatNumber, formatPct } from '@/lib/utils'

const props = defineProps<{ detail: StockDetailData }>()

type RangeId = '1M' | '3M' | '6M' | 'All'
const RANGES: { id: RangeId; label: string; sessions: number | null }[] = [
  { id: '1M', label: '1M', sessions: 22 },
  { id: '3M', label: '3M', sessions: 66 },
  { id: '6M', label: '6M', sessions: 130 },
  { id: 'All', label: 'All', sessions: null },
]

const range = ref<RangeId>('3M')
const showMa = ref(true)
const showVolume = ref(true)
const hoverIndex = ref<number | null>(null)

const slice = computed(() => {
  const selected = RANGES.find((r) => r.id === range.value)
  const all = props.detail.history
  if (!selected?.sessions) return { points: all, offset: 0 }
  const points = all.slice(-selected.sessions)
  return { points, offset: all.length - points.length }
})

const ma20Full = computed(() => sma(props.detail.history.map((p) => p.close), 20))
const ma50Full = computed(() => sma(props.detail.history.map((p) => p.close), 50))

const chart = computed(() => {
  const points = slice.value.points
  if (points.length < 2) return null
  const width = 980
  const height = 430
  const left = 8
  const right = 76
  const top = 16
  const axisBottom = 26
  const volumeHeight = showVolume.value ? 58 : 0
  const volumeGap = showVolume.value ? 10 : 0
  const plotBottom = height - axisBottom - volumeHeight - volumeGap
  const volumeTop = plotBottom + volumeGap

  const lows = points.map((p) => p.low)
  const highs = points.map((p) => p.high)
  const rawMin = Math.min(...lows)
  const rawMax = Math.max(...highs)
  const span = Math.max(rawMax - rawMin, 1)
  const min = rawMin - span * 0.06
  const max = rawMax + span * 0.06
  const maxVolume = Math.max(...points.map((p) => p.volume), 1)

  const step = (width - left - right) / points.length
  const candleW = Math.max(2, Math.min(18, step * 0.62))
  const xAt = (i: number) => left + step * i + step / 2
  const yAt = (price: number) => top + (1 - (price - min) / (max - min)) * (plotBottom - top)
  const volumeY = (volume: number) => volumeTop + volumeHeight - (volume / maxVolume) * volumeHeight

  const candles = points.map((point, i) => ({
    x: xAt(i),
    up: point.close >= point.open,
    wickY1: yAt(point.high),
    wickY2: yAt(point.low),
    bodyY: yAt(Math.max(point.open, point.close)),
    bodyH: Math.max(1, Math.abs(yAt(point.open) - yAt(point.close))),
    volY: volumeY(point.volume),
    volH: Math.max(1, volumeTop + volumeHeight - volumeY(point.volume)),
    index: i,
  }))

  const lineFor = (series: (number | null)[]) =>
    points
      .map((_, i) => {
        const value = series[slice.value.offset + i]
        return value == null ? null : `${i === 0 ? 'M' : 'L'}${xAt(i).toFixed(1)},${yAt(value).toFixed(1)}`
      })
      .filter((part): part is string => part != null)
      .join(' ')

  const gridlines = [0, 1, 2, 3, 4].map((i) => {
    const price = max - ((max - min) / 4) * i
    return { y: yAt(price), label: formatNumber(price) }
  })

  const labelEvery = Math.max(1, Math.floor(points.length / 5))
  const labels = points
    .map((point, i) => ({ i, date: point.date }))
    .filter((entry) => entry.i % labelEvery === 0 || entry.i === points.length - 1)

  const lastPoint = points[points.length - 1]
  return {
    width,
    height,
    left,
    right,
    top,
    plotBottom,
    volumeTop,
    volumeHeight,
    axisBottom,
    candles,
    candleW,
    sma20Line: showMa.value ? lineFor(ma20Full.value) : '',
    sma50Line: showMa.value ? lineFor(ma50Full.value) : '',
    gridlines,
    labels,
    lastY: yAt(lastPoint.close),
    lastLabel: formatNumber(lastPoint.close),
    points,
  }
})

const hovered = computed<HistoryPoint | null>(() => {
  if (!chart.value) return null
  const index = hoverIndex.value ?? chart.value.points.length - 1
  return chart.value.points[Math.min(Math.max(index, 0), chart.value.points.length - 1)] ?? null
})

const hoveredChangePct = computed(() => {
  const points = props.detail.history
  const point = hovered.value
  if (!point) return null
  const idx = points.findIndex((p) => p.date === point.date)
  const prev = points[idx - 1]
  if (!prev || prev.close === 0) return null
  return ((point.close - prev.close) / prev.close) * 100
})

function onHover(event: MouseEvent) {
  const target = event.currentTarget as SVGSVGElement
  const rect = target.getBoundingClientRect()
  if (!rect.width || !chart.value) return
  const x = ((event.clientX - rect.left) / rect.width) * chart.value.width
  const plotW = chart.value.width - chart.value.left - chart.value.right
  const step = plotW / chart.value.points.length
  const index = Math.floor((x - chart.value.left) / step)
  hoverIndex.value = Math.min(Math.max(index, 0), chart.value.points.length - 1)
}

const indicators = computed(() => {
  const closes = props.detail.history.map((p) => p.close)
  const sma20 = lastOf(sma(closes, 20))
  const sma50 = lastOf(sma(closes, 50))
  const sma200 = lastOf(sma(closes, 200))
  const rsi14 = lastOf(rsi(closes))
  const macdSeries = macd(closes)
  const macdValue = lastOf(macdSeries.macd)
  const macdSignal = lastOf(macdSeries.signal)
  const macdHist = lastOf(macdSeries.hist)
  const boll = bollinger(closes)
  const bbMid = lastOf(boll.mid)
  const bbUpper = lastOf(boll.upper)
  const bbLower = lastOf(boll.lower)
  const bbPosition =
    bbUpper != null && bbLower != null && bbUpper > bbLower && closes.length
      ? ((closes[closes.length - 1] - bbLower) / (bbUpper - bbLower)) * 100
      : null
  const atrValue = lastOf(atr(props.detail.history))
  const stoch = stochastic(props.detail.history)
  const stochK = lastOf(stoch.k)
  const stochD = lastOf(stoch.d)
  const roc10 = lastOf(roc(closes, 10))
  const fmt = (value: number | null, digits = 0) => (value == null ? '—' : formatNumber(value, digits))

  return [
    {
      title: 'Moving averages',
      rows: [
        { label: 'SMA 20', value: fmt(sma20) },
        { label: 'SMA 50', value: fmt(sma50) },
        { label: 'SMA 200', value: fmt(sma200) },
      ],
    },
    {
      title: 'RSI (14)',
      rows: [
        { label: 'Value', value: fmt(rsi14, 1) },
        {
          label: 'Zone',
          value: rsi14 == null ? '—' : rsi14 >= 70 ? 'Overbought' : rsi14 <= 30 ? 'Oversold' : 'Neutral',
        },
      ],
      gauge: rsi14,
    },
    {
      title: 'MACD (12, 26, 9)',
      rows: [
        { label: 'MACD', value: fmt(macdValue, 2) },
        { label: 'Signal', value: fmt(macdSignal, 2) },
        { label: 'Histogram', value: fmt(macdHist, 2) },
      ],
    },
    {
      title: 'Bollinger (20, 2)',
      rows: [
        { label: 'Mid', value: fmt(bbMid) },
        { label: 'Upper', value: fmt(bbUpper) },
        { label: 'Lower', value: fmt(bbLower) },
        { label: 'Position in band', value: bbPosition == null ? '—' : `${formatNumber(bbPosition, 0)}%` },
      ],
    },
    {
      title: 'Volatility',
      rows: [
        { label: 'ATR (14)', value: fmt(atrValue) },
        {
          label: 'ATR % of price',
          value: atrValue != null && props.detail.last > 0 ? formatPct((atrValue / props.detail.last) * 100) : '—',
        },
      ],
    },
    {
      title: 'Momentum extras',
      rows: [
        { label: 'Stochastic %K', value: fmt(stochK, 1) },
        { label: 'Stochastic %D', value: fmt(stochD, 1) },
        { label: 'ROC (10)', value: roc10 == null ? '—' : formatPct(roc10) },
      ],
    },
  ]
})
</script>

<template>
  <section class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-2">
        <h2 class="font-mono text-sm font-medium">{{ detail.ticker || detail.symbolParam }}</h2>
        <span class="text-xs text-muted-foreground">Daily · TSE</span>
        <span v-if="detail.historySource === 'mock'" class="font-mono text-[11px] text-muted-foreground">sample series</span>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <div class="flex overflow-hidden rounded-md border" role="group" aria-label="Chart range">
          <button
            v-for="option in RANGES"
            :key="option.id"
            type="button"
            class="px-2.5 py-1.5 font-mono text-xs transition-colors"
            :class="range === option.id ? 'bg-primary/15 font-medium text-primary' : 'text-muted-foreground hover:bg-foreground/5'"
            :aria-pressed="range === option.id"
            @click="range = option.id; hoverIndex = null"
          >
            {{ option.label }}
          </button>
        </div>
        <label class="flex cursor-pointer items-center gap-1.5 text-xs text-muted-foreground">
          <input v-model="showMa" type="checkbox" class="h-3.5 w-3.5 accent-primary" />
          MA 20/50
        </label>
        <label class="flex cursor-pointer items-center gap-1.5 text-xs text-muted-foreground">
          <input v-model="showVolume" type="checkbox" class="h-3.5 w-3.5 accent-primary" />
          Volume
        </label>
      </div>
    </div>

    <p v-if="hovered" class="flex flex-wrap gap-x-4 gap-y-1 font-mono text-xs tabular-nums text-muted-foreground">
      <span class="text-foreground/80">{{ hovered.date }}</span>
      <span>O <span class="text-foreground/85">{{ formatNumber(hovered.open) }}</span></span>
      <span>H <span class="text-bid">{{ formatNumber(hovered.high) }}</span></span>
      <span>L <span class="text-ask">{{ formatNumber(hovered.low) }}</span></span>
      <span>C <span class="text-foreground/85">{{ formatNumber(hovered.close) }}</span></span>
      <span v-if="hoveredChangePct != null" :class="hoveredChangePct >= 0 ? 'text-bid' : 'text-ask'">{{ formatPct(hoveredChangePct) }}</span>
      <span>Vol {{ formatCompact(hovered.volume) }}</span>
      <span v-if="showMa" class="hidden sm:inline">
        <span class="text-primary">MA20</span> · <span class="text-muted-foreground">MA50</span>
      </span>
    </p>

    <div class="s-panel relative overflow-hidden p-2">
      <svg
        v-if="chart"
        :viewBox="`0 0 ${chart.width} ${chart.height}`"
        class="w-full cursor-crosshair select-none"
        role="img"
        aria-label="Daily candlestick chart"
        @mousemove="onHover"
        @mouseleave="hoverIndex = null"
      >
        <g v-for="line in chart.gridlines" :key="line.label">
          <line :x1="chart.left" :x2="chart.width - chart.right" :y1="line.y" :y2="line.y" stroke="hsl(var(--border))" stroke-opacity="0.5" />
          <text :x="chart.width - chart.right + 8" :y="line.y + 4" class="fill-muted-foreground font-mono text-[10px]">{{ line.label }}</text>
        </g>

        <line
          :x1="chart.left"
          :x2="chart.width - chart.right"
          :y1="chart.lastY"
          :y2="chart.lastY"
          stroke="hsl(var(--primary))"
          stroke-opacity="0.55"
          stroke-dasharray="4 4"
        />
        <rect :x="chart.width - chart.right + 2" :y="chart.lastY - 9" width="70" height="18" rx="3" fill="hsl(var(--primary))" />
        <text :x="chart.width - chart.right + 10" :y="chart.lastY + 4" class="fill-primary-foreground font-mono text-[10px] font-medium">{{ chart.lastLabel }}</text>

        <template v-if="showVolume && chart.volumeHeight">
          <line :x1="chart.left" :x2="chart.width - chart.right" :y1="chart.volumeTop" :y2="chart.volumeTop" stroke="hsl(var(--border))" stroke-opacity="0.5" />
        </template>

        <g v-for="candle in chart.candles" :key="candle.index">
          <line
            :x1="candle.x"
            :x2="candle.x"
            :y1="candle.wickY1"
            :y2="candle.wickY2"
            :stroke="candle.up ? 'hsl(var(--bid))' : 'hsl(var(--ask))'"
            stroke-width="1"
            opacity="0.8"
          />
          <rect
            :x="candle.x - chart.candleW / 2"
            :y="candle.bodyY"
            :width="chart.candleW"
            :height="candle.bodyH"
            :fill="candle.up ? 'hsl(var(--bid))' : 'hsl(var(--ask))'"
          />
          <rect
            v-if="showVolume"
            :x="candle.x - chart.candleW / 2"
            :y="candle.volY"
            :width="chart.candleW"
            :height="candle.volH"
            :fill="candle.up ? 'hsl(var(--bid))' : 'hsl(var(--ask))'"
            opacity="0.45"
          />
        </g>

        <path v-if="chart.sma50Line" :d="chart.sma50Line" fill="none" stroke="hsl(var(--muted-foreground))" stroke-width="1" stroke-dasharray="5 3" opacity="0.8" />
        <path v-if="chart.sma20Line" :d="chart.sma20Line" fill="none" stroke="hsl(var(--primary))" stroke-width="1.4" />

        <line
          v-if="hoverIndex != null && chart.candles[hoverIndex]"
          :x1="chart.candles[hoverIndex].x"
          :x2="chart.candles[hoverIndex].x"
          :y1="chart.top"
          :y2="chart.height - chart.axisBottom"
          stroke="hsl(var(--foreground))"
          stroke-opacity="0.3"
          stroke-dasharray="3 3"
        />

        <text
          v-for="label in chart.labels"
          :key="label.i"
          :x="chart.candles[label.i].x"
          :y="chart.height - 6"
          text-anchor="middle"
          class="fill-muted-foreground font-mono text-[10px]"
        >
          {{ label.date.slice(2) }}
        </text>
      </svg>
      <p v-else class="py-24 text-center text-sm text-muted-foreground">No daily bars for this instrument yet.</p>
    </div>

    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
      <article v-for="card in indicators" :key="card.title" class="s-panel p-4">
        <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">{{ card.title }}</h3>
        <div v-if="card.gauge != null" class="mt-3">
          <div class="relative h-1.5 rounded-full bg-gradient-to-r from-ask/60 via-muted to-bid/60">
            <span
              class="absolute top-1/2 h-3 w-3 -translate-x-1/2 -translate-y-1/2 rounded-full border-2 border-background bg-foreground"
              :style="{ left: `${Math.min(100, Math.max(0, card.gauge))}%` }"
            />
          </div>
          <div class="mt-1.5 flex justify-between font-mono text-[10px] text-muted-foreground">
            <span>0</span><span>30</span><span>50</span><span>70</span><span>100</span>
          </div>
        </div>
        <dl class="mt-2 divide-y divide-border/40 text-sm">
          <div v-for="row in card.rows" :key="row.label" class="flex items-baseline justify-between gap-4 py-2">
            <dt class="text-muted-foreground">{{ row.label }}</dt>
            <dd class="font-mono tabular-nums">{{ row.value }}</dd>
          </div>
        </dl>
      </article>
    </div>
  </section>
</template>
