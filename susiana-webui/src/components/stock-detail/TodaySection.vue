<script setup lang="ts">
import { computed } from 'vue'
import type { StockDetailData } from '@/lib/stock-detail'
import { formatCompact, formatNumber, formatPct } from '@/lib/utils'

const props = defineProps<{ detail: StockDetailData }>()

const positive = computed(() => props.detail.change >= 0)

const kpis = computed(() => [
  { label: 'Open', value: formatNumber(props.detail.open) },
  { label: 'Close', value: formatNumber(props.detail.close) },
  { label: 'Prev close', value: formatNumber(props.detail.prevClose) },
  { label: 'Day range', value: `${formatNumber(props.detail.dayLow)} – ${formatNumber(props.detail.dayHigh)}` },
  { label: 'Volume', value: formatCompact(props.detail.volume) },
  { label: 'Turnover', value: formatCompact(props.detail.turnover) },
  { label: 'Trades', value: formatNumber(props.detail.trades) },
  { label: 'Avg monthly volume', value: formatCompact(props.detail.avgMonthlyVolume) },
])

const ranges = computed(() => [
  { label: 'Session', low: props.detail.dayLow, high: props.detail.dayHigh },
  { label: 'Daily limits', low: props.detail.lowerLimit, high: props.detail.upperLimit },
  { label: '52-week', low: props.detail.yearLow, high: props.detail.yearHigh },
])

const book = computed(() => {
  const bids = props.detail.bids.slice(0, 5)
  const asks = props.detail.asks.slice(0, 5)
  const bestBid = bids[0]?.price ?? 0
  const bestAsk = asks[0]?.price ?? 0
  const spread = bestBid && bestAsk ? bestAsk - bestBid : 0
  return {
    bids,
    asks,
    spreadLabel:
      bestBid && bestAsk
        ? `${formatNumber(spread)} · ${formatNumber(bestBid ? (spread / bestBid) * 100 : 0, 2)}%`
        : '—',
  }
})

const hasClientFlow = computed(
  () =>
    props.detail.retailBuyVolume +
      props.detail.institutionalBuyVolume +
      props.detail.retailSellVolume +
      props.detail.institutionalSellVolume >
    0,
)

const spark = computed(() => {
  const rows = props.detail.history.slice(-30)
  if (rows.length < 2) return null
  const width = 920
  const height = 180
  const left = 4
  const right = 64
  const top = 14
  const bottom = 24
  const prices = rows.map((p) => p.close)
  const rawMin = Math.min(...prices)
  const rawMax = Math.max(...prices)
  const span = Math.max(rawMax - rawMin, 1)
  const min = rawMin - span * 0.1
  const max = rawMax + span * 0.1
  const x = (i: number) => left + (i / (rows.length - 1)) * (width - left - right)
  const y = (price: number) => top + (1 - (price - min) / (max - min)) * (height - top - bottom)
  const points = rows.map((row, i) => ({ x: x(i), y: y(row.close) }))
  const line = points.map((p, i) => `${i === 0 ? 'M' : 'L'}${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ')
  const area = `${line} L${points[points.length - 1].x.toFixed(1)},${(height - bottom).toFixed(1)} L${points[0].x.toFixed(1)},${(height - bottom).toFixed(1)} Z`
  const gridlines = [0, 1, 2, 3].map((i) => {
    const price = max - ((max - min) / 3) * i
    return { y: y(price), label: formatNumber(price) }
  })
  return {
    width,
    height,
    line,
    area,
    gridlines,
    last: points[points.length - 1],
    firstLabel: rows[0].date,
    lastLabel: rows[rows.length - 1].date,
  }
})

function positionOf(value: number, low: number, high: number): number {
  if (!high || high <= low) return 0
  return Math.min(100, Math.max(0, ((value - low) / (high - low)) * 100))
}

function pctOf(part: number, total: number): string {
  if (!total) return '0%'
  return `${((part / total) * 100).toFixed(1)}%`
}
</script>

<template>
  <section class="space-y-8">
    <header class="flex flex-wrap items-end justify-between gap-x-8 gap-y-5 border-b border-border/60 pb-6">
      <div class="min-w-0">
        <div
          class="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-[11px] uppercase tracking-[0.16em] text-muted-foreground"
        >
          <span>{{ detail.marketSegment || 'TSE' }}</span>
          <span class="text-border">/</span>
          <span :class="positive ? 'text-bid' : 'text-ask'">{{ positive ? 'Gaining' : 'Declining' }}</span>
          <span v-if="detail.asOf" class="text-border">/</span>
          <span v-if="detail.asOf" class="font-mono tracking-normal">{{ detail.asOf }}</span>
        </div>
        <h2 class="mt-3 text-[1.75rem] font-medium leading-tight tracking-tight">
          <span dir="auto">{{ detail.companyNameFa || detail.companyNameEn || detail.ticker || detail.symbolParam }}</span>
        </h2>
        <p class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
          <span class="font-mono text-foreground/80">{{ detail.ticker || detail.symbolParam }}</span>
          <span v-if="detail.isin" class="font-mono">{{ detail.isin }}</span>
          <span>{{ detail.tradingStatus }}</span>
        </p>
      </div>
      <div class="text-right">
        <p class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Last price</p>
        <p class="mt-1 font-mono text-[2.75rem] font-medium leading-none tracking-tight tabular-nums">
          {{ formatNumber(detail.last) }}
        </p>
        <p class="mt-2 font-mono text-sm tabular-nums" :class="positive ? 'text-bid' : 'text-ask'">
          {{ positive ? '+' : '' }}{{ formatNumber(detail.change) }} ({{ formatPct(detail.changePct) }})
        </p>
      </div>
    </header>

    <dl class="grid grid-cols-2 gap-x-6 gap-y-5 sm:grid-cols-4">
      <div v-for="kpi in kpis" :key="kpi.label">
        <dt class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">{{ kpi.label }}</dt>
        <dd class="mt-1.5 font-mono text-[15px] tabular-nums">{{ kpi.value }}</dd>
      </div>
    </dl>

    <div class="grid gap-x-10 gap-y-8 xl:grid-cols-[minmax(0,1fr)_330px]">
      <div>
        <div class="mb-4 flex items-baseline justify-between gap-4">
          <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Price trend</h3>
          <span class="font-mono text-[11px] text-muted-foreground">close · last 30 sessions</span>
        </div>
        <div v-if="spark">
          <svg :viewBox="`0 0 ${spark.width} ${spark.height}`" class="w-full" role="img" aria-label="Close price trend">
            <defs>
              <linearGradient id="todayFill" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="hsl(var(--primary))" stop-opacity="0.12" />
                <stop offset="100%" stop-color="hsl(var(--primary))" stop-opacity="0" />
              </linearGradient>
            </defs>
            <g v-for="line in spark.gridlines" :key="line.label">
              <line :x1="0" :x2="spark.width - 60" :y1="line.y" :y2="line.y" stroke="hsl(var(--border))" stroke-opacity="0.55" />
              <text :x="spark.width - 56" :y="line.y + 4" class="fill-muted-foreground font-mono text-[10px]">{{ line.label }}</text>
            </g>
            <path :d="spark.area" fill="url(#todayFill)" />
            <path :d="spark.line" fill="none" stroke="hsl(var(--primary))" stroke-width="1.5" />
            <circle :cx="spark.last.x" :cy="spark.last.y" r="2.5" fill="hsl(var(--primary))" />
            <text :x="4" :y="spark.height - 4" class="fill-muted-foreground font-mono text-[10px]">{{ spark.firstLabel }}</text>
            <text :x="spark.width - 64" :y="spark.height - 4" text-anchor="end" class="fill-muted-foreground font-mono text-[10px]">{{ spark.lastLabel }}</text>
          </svg>
        </div>
        <p v-else class="py-16 text-sm text-muted-foreground">No price history for this instrument.</p>
      </div>

      <div>
        <div class="mb-4 flex items-baseline justify-between gap-4">
          <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Order book</h3>
          <span class="font-mono text-[11px] text-muted-foreground">spread {{ book.spreadLabel }}</span>
        </div>
        <table v-if="book.bids.length || book.asks.length" class="w-full text-[13px]">
          <thead>
            <tr class="text-[10px] uppercase tracking-[0.14em] text-muted-foreground">
              <th class="pb-2 text-left font-normal">bid</th>
              <th class="pb-2 text-right font-normal">volume</th>
              <th class="pb-2 pl-4 text-right font-normal">ask</th>
              <th class="pb-2 text-right font-normal">volume</th>
            </tr>
          </thead>
          <tbody class="font-mono tabular-nums">
            <tr v-for="i in 5" :key="i" class="border-t border-border/40">
              <td class="py-2 text-left text-bid">{{ book.bids[i - 1] ? formatNumber(book.bids[i - 1].price) : '' }}</td>
              <td class="py-2 text-right text-foreground/75">{{ book.bids[i - 1] ? formatCompact(book.bids[i - 1].volume) : '' }}</td>
              <td class="py-2 pl-4 text-right text-ask">{{ book.asks[i - 1] ? formatNumber(book.asks[i - 1].price) : '' }}</td>
              <td class="py-2 text-right text-foreground/75">{{ book.asks[i - 1] ? formatCompact(book.asks[i - 1].volume) : '' }}</td>
            </tr>
          </tbody>
        </table>
        <p v-else class="py-16 text-sm text-muted-foreground">No open orders.</p>
      </div>
    </div>

    <div class="grid gap-x-10 gap-y-8 border-t border-border/60 pt-8 lg:grid-cols-3">
      <div>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Ranges</h3>
        <div class="space-y-5 pt-2">
          <div v-for="range in ranges" :key="range.label">
            <div class="mb-2 flex justify-between text-xs text-muted-foreground">
              <span>{{ range.label }}</span>
              <span class="font-mono tabular-nums text-foreground/80">{{ formatNumber(range.low) }} – {{ formatNumber(range.high) }}</span>
            </div>
            <div class="relative h-px bg-border">
              <span
                class="absolute -top-[2px] h-[5px] w-[5px] rounded-full bg-primary"
                :style="{ left: `calc(${positionOf(detail.last, range.low, range.high)}% - 2px)` }"
              />
            </div>
          </div>
        </div>
      </div>

      <div>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Retail / institutional</h3>
        <div v-if="hasClientFlow" class="space-y-1 text-sm">
          <div class="flex justify-between gap-4 py-2">
            <span class="text-muted-foreground">Retail buy</span>
            <span class="font-mono tabular-nums">
              {{ formatCompact(detail.retailBuyVolume) }}
              <span class="text-muted-foreground">· {{ pctOf(detail.retailBuyVolume, detail.retailBuyVolume + detail.institutionalBuyVolume) }}</span>
            </span>
          </div>
          <div class="flex justify-between gap-4 py-2">
            <span class="text-muted-foreground">Institutional buy</span>
            <span class="font-mono tabular-nums">
              {{ formatCompact(detail.institutionalBuyVolume) }}
              <span class="text-muted-foreground">· {{ pctOf(detail.institutionalBuyVolume, detail.retailBuyVolume + detail.institutionalBuyVolume) }}</span>
            </span>
          </div>
          <div class="flex justify-between gap-4 py-2">
            <span class="text-muted-foreground">Retail sell</span>
            <span class="font-mono tabular-nums">
              {{ formatCompact(detail.retailSellVolume) }}
              <span class="text-muted-foreground">· {{ pctOf(detail.retailSellVolume, detail.retailSellVolume + detail.institutionalSellVolume) }}</span>
            </span>
          </div>
          <div class="flex justify-between gap-4 py-2">
            <span class="text-muted-foreground">Institutional sell</span>
            <span class="font-mono tabular-nums">
              {{ formatCompact(detail.institutionalSellVolume) }}
              <span class="text-muted-foreground">· {{ pctOf(detail.institutionalSellVolume, detail.retailSellVolume + detail.institutionalSellVolume) }}</span>
            </span>
          </div>
        </div>
        <p v-else class="pt-1 text-sm leading-relaxed text-muted-foreground">Client-type splits are not published by the source.</p>
      </div>

      <div>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Latest announcement</h3>
        <p v-if="detail.announcements.length" class="pt-1 text-sm leading-relaxed">
          <span class="font-mono text-xs text-muted-foreground">{{ detail.announcements[0].date }}</span>
          <span class="mt-1 block">{{ detail.announcements[0].title }}</span>
        </p>
        <p v-else class="pt-1 text-sm text-muted-foreground">Nothing published.</p>
      </div>
    </div>
  </section>
</template>
