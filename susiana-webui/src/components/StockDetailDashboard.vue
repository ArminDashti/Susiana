<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import type { StockDetailMock } from '@/mocks/market'
import { formatCompact, formatNumber, formatPct } from '@/lib/utils'
import DataGrid from '@/components/DataGrid.vue'
import type { GridColumn } from '@/mocks/columns'

const props = defineProps<{
  detail: StockDetailMock
}>()

const now = ref(new Date())
let timer: number | undefined

onMounted(() => {
  timer = window.setInterval(() => {
    now.value = new Date()
  }, 1000)
})
onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})

const clock = computed(() => now.value.toLocaleTimeString('en-GB', { hour12: false }))
const changePositive = computed(() => props.detail.change >= 0)

const peerColumns: GridColumn[] = [
  { key: 'symbol' },
  { key: 'close', format: 'number' },
  { key: 'last', format: 'number' },
  { key: 'count', format: 'number' },
  { key: 'volume', format: 'compact' },
  { key: 'value', format: 'compact' },
]

const announcementColumns: GridColumn[] = [
  { key: 'date' },
  { key: 'title', format: 'text' },
]

const kpis = computed(() => [
  { label: 'Open', value: formatNumber(props.detail.open) },
  { label: 'Prev close', value: formatNumber(props.detail.prev_close) },
  { label: 'Day range', value: `${formatNumber(props.detail.day_low)} - ${formatNumber(props.detail.day_high)}` },
  { label: 'Volume', value: formatCompact(props.detail.volume) },
  { label: 'Turnover', value: formatCompact(props.detail.turnover) },
  { label: 'Trades', value: formatNumber(props.detail.trades) },
])

const ranges = computed(() => [
  { label: 'Session', low: props.detail.day_low, high: props.detail.day_high },
  { label: 'Daily limits', low: props.detail.lower_limit, high: props.detail.upper_limit },
  { label: '52-week', low: props.detail.year_low, high: props.detail.year_high },
])

const valuation = computed(() => [
  { label: 'Market cap', value: formatCompact(props.detail.market_cap) },
  { label: 'EPS', value: formatNumber(props.detail.eps) },
  { label: 'P/E', value: formatNumber(props.detail.pe_ratio, 2) },
  { label: 'Group P/E', value: formatNumber(props.detail.group_pe, 2) },
  { label: 'P/S', value: formatNumber(props.detail.ps_ratio, 2) },
])

const company = computed(() => [
  { label: 'Shares outstanding', value: formatCompact(props.detail.shares_outstanding) },
  { label: 'Base volume', value: formatNumber(props.detail.base_volume) },
  { label: 'Free float', value: `${formatNumber(props.detail.free_float, 0)}%` },
  { label: 'Avg monthly volume', value: formatCompact(props.detail.avg_monthly_volume) },
])

const hasClientFlow = computed(
  () =>
    props.detail.retail_buy_volume +
      props.detail.institutional_buy_volume +
      props.detail.retail_sell_volume +
      props.detail.institutional_sell_volume >
    0,
)

const chart = computed(() => {
  const rows = props.detail.chart
  if (rows.length < 2) return null
  const width = 900
  const height = 300
  const left = 10
  const right = 62
  const top = 14
  const bottom = 26
  const prices = rows.map((p) => p.price)
  const rawMin = Math.min(...prices)
  const rawMax = Math.max(...prices)
  const span = Math.max(rawMax - rawMin, 1)
  const min = rawMin - span * 0.08
  const max = rawMax + span * 0.08
  const x = (i: number) => left + (i / (rows.length - 1)) * (width - left - right)
  const y = (price: number) => top + (1 - (price - min) / (max - min)) * (height - top - bottom)
  const points = rows.map((row, i) => ({ x: x(i), y: y(row.price), price: row.price, t: row.t }))
  const line = points.map((p, i) => `${i === 0 ? 'M' : 'L'}${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(' ')
  const area = `${line} L${points[points.length - 1].x.toFixed(1)},${(height - bottom).toFixed(1)} L${points[0].x.toFixed(1)},${(height - bottom).toFixed(1)} Z`
  const gridlines = [0, 1, 2, 3].map((i) => {
    const price = max - ((max - min) / 3) * i
    return { y: y(price), label: formatNumber(price) }
  })
  const labels = [0, Math.floor((rows.length - 1) / 2), rows.length - 1].map((i) => ({
    x: x(i),
    text: rows[i].t,
  }))
  const last = points[points.length - 1]
  return { width, height, line, area, gridlines, labels, last, min: rawMin, max: rawMax }
})

const book = computed(() => {
  const bids = props.detail.bids.slice(0, 5)
  const asks = props.detail.asks.slice(0, 5)
  const maxVolume = Math.max(1, ...bids.map((b) => b.volume), ...asks.map((a) => a.volume))
  const bestBid = bids[0]?.price ?? 0
  const bestAsk = asks[0]?.price ?? 0
  const spread = bestBid && bestAsk ? bestAsk - bestBid : 0
  return {
    bids: bids.map((b) => ({ ...b, depth: (b.volume / maxVolume) * 100 })),
    asks: asks.map((a) => ({ ...a, depth: (a.volume / maxVolume) * 100 })),
    bestBid,
    bestAsk,
    spread,
    spreadPct: bestBid ? (spread / bestBid) * 100 : 0,
  }
})

function pctOf(part: number, total: number): string {
  if (!total) return '0%'
  return `${((part / total) * 100).toFixed(1)}%`
}

function positionOf(value: number, low: number, high: number): number {
  if (!high || high <= low) return 0
  return Math.min(100, Math.max(0, ((value - low) / (high - low)) * 100))
}

const bestSpreadLabel = computed(() =>
  book.value.bestBid
    ? `${formatNumber(book.value.spread)} (${formatNumber(book.value.spreadPct, 2)}%)`
    : 'n/a',
)
</script>

<template>
  <div class="space-y-4" dir="ltr">
    <section class="s-panel overflow-hidden">
      <div class="grid lg:grid-cols-[minmax(0,1fr)_320px]">
        <div class="flex flex-col gap-3 p-5">
          <div class="flex flex-wrap items-center gap-2 text-[11px] font-medium uppercase tracking-wide">
            <span class="rounded-sm border border-primary/30 bg-primary/10 px-2 py-0.5 text-primary">
              {{ detail.market_segment || 'TSE' }}
            </span>
            <span
              class="rounded-sm border px-2 py-0.5"
              :class="changePositive ? 'border-bid/30 text-bid' : 'border-ask/30 text-ask'"
            >
              {{ changePositive ? 'Gaining' : 'Declining' }}
            </span>
            <span class="text-muted-foreground">{{ clock }}</span>
          </div>
          <div>
            <h2 class="text-2xl font-semibold leading-tight">
              <span dir="auto">{{ detail.company_name }}</span>
            </h2>
            <p class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
              <span class="font-mono text-foreground">{{ detail.symbol }}</span>
              <span v-if="detail.as_of">Last session {{ detail.as_of }}</span>
              <span>{{ detail.trading_status }}</span>
            </p>
          </div>
        </div>
        <div class="flex flex-col justify-center gap-2 border-t border-border/70 p-5 lg:border-l lg:border-t-0">
          <p class="text-[11px] font-medium uppercase tracking-wide text-muted-foreground">Last price</p>
          <p class="font-mono text-4xl font-semibold tabular-nums">{{ formatNumber(detail.last) }}</p>
          <p
            class="inline-flex w-fit items-center gap-2 rounded-sm px-2 py-0.5 font-mono text-sm tabular-nums"
            :class="changePositive ? 'bg-bid/10 text-bid' : 'bg-ask/10 text-ask'"
          >
            {{ changePositive ? '+' : '' }}{{ formatNumber(detail.change) }} ({{
              formatPct(detail.change_pct)
            }})
          </p>
        </div>
      </div>

      <dl class="grid grid-cols-2 divide-x divide-border/70 border-t border-border/70 sm:grid-cols-3 xl:grid-cols-6">
        <div v-for="kpi in kpis" :key="kpi.label" class="px-4 py-3">
          <dt class="text-[11px] uppercase tracking-wide text-muted-foreground">{{ kpi.label }}</dt>
          <dd class="mt-0.5 font-mono text-sm tabular-nums">{{ kpi.value }}</dd>
        </div>
      </dl>
    </section>

    <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_360px]">
      <section class="s-panel flex flex-col p-4">
        <div class="mb-3 flex items-baseline justify-between">
          <h3 class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Price history</h3>
          <span class="font-mono text-[11px] text-muted-foreground">close, last 15 sessions</span>
        </div>
        <div v-if="chart" class="flex-1">
          <svg :viewBox="`0 0 ${chart.width} ${chart.height}`" class="w-full" role="img" aria-label="Price history">
            <defs>
              <linearGradient id="priceFill" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="hsl(var(--primary))" stop-opacity="0.28" />
                <stop offset="100%" stop-color="hsl(var(--primary))" stop-opacity="0.02" />
              </linearGradient>
            </defs>
            <g v-for="line in chart.gridlines" :key="line.label">
              <line
                :x1="8"
                :x2="chart.width - 58"
                :y1="line.y"
                :y2="line.y"
                stroke="hsl(var(--border))"
                stroke-dasharray="2 4"
              />
              <text
                :x="chart.width - 54"
                :y="line.y + 4"
                class="fill-muted-foreground font-mono text-[11px]"
              >
                {{ line.label }}
              </text>
            </g>
            <path :d="chart.area" fill="url(#priceFill)" />
            <path :d="chart.line" fill="none" stroke="hsl(var(--primary))" stroke-width="2" />
            <circle :cx="chart.last.x" :cy="chart.last.y" r="3.5" fill="hsl(var(--primary))" />
            <text
              v-for="label in chart.labels"
              :key="label.text"
              :x="label.x"
              :y="chart.height - 6"
              class="fill-muted-foreground font-mono text-[11px]"
              :text-anchor="label.x < 40 ? 'start' : label.x > chart.width - 90 ? 'end' : 'middle'"
            >
              {{ label.text }}
            </text>
          </svg>
        </div>
        <p v-else class="flex flex-1 items-center justify-center py-16 text-sm text-muted-foreground">
          No price history for this instrument
        </p>
      </section>

      <section class="s-panel flex flex-col p-4">
        <div class="mb-3 flex items-baseline justify-between">
          <h3 class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Order book</h3>
          <span class="font-mono text-[11px] text-muted-foreground">
            spread {{ bestSpreadLabel }}
          </span>
        </div>
        <table class="w-full text-xs">
          <thead>
            <tr class="text-[10px] uppercase tracking-wide text-muted-foreground">
              <th class="pb-1 text-right font-medium">bid volume</th>
              <th class="pb-1 text-right font-medium">orders</th>
              <th class="pb-1 text-right font-medium">bid</th>
              <th class="pb-1 pl-3 text-left font-medium">ask</th>
              <th class="pb-1 text-right font-medium">volume</th>
              <th class="pb-1 text-right font-medium">orders</th>
            </tr>
          </thead>
          <tbody class="font-mono tabular-nums">
            <tr v-for="i in 5" :key="i" class="border-t border-border/60">
              <td class="py-1.5 text-right">
                <span class="relative inline-block w-full text-right">
                  <span
                    class="absolute inset-y-0 right-0 rounded-sm bg-bid/10"
                    :style="{ width: (book.bids[i - 1]?.depth ?? 0) + '%' }"
                  />
                  <span class="relative">{{ formatCompact(book.bids[i - 1]?.volume ?? 0) }}</span>
                </span>
              </td>
              <td class="py-1.5 text-right text-muted-foreground">{{ book.bids[i - 1]?.count ?? '-' }}</td>
              <td class="py-1.5 text-right font-semibold text-bid">
                {{ book.bids[i - 1] ? formatNumber(book.bids[i - 1].price) : '-' }}
              </td>
              <td class="py-1.5 pl-3 text-left font-semibold text-ask">
                {{ book.asks[i - 1] ? formatNumber(book.asks[i - 1].price) : '-' }}
              </td>
              <td class="py-1.5 text-right">
                <span class="relative inline-block w-full text-right">
                  <span
                    class="absolute inset-y-0 left-0 rounded-sm bg-ask/10"
                    :style="{ width: (book.asks[i - 1]?.depth ?? 0) + '%' }"
                  />
                  <span class="relative">{{ formatCompact(book.asks[i - 1]?.volume ?? 0) }}</span>
                </span>
              </td>
              <td class="py-1.5 text-right text-muted-foreground">{{ book.asks[i - 1]?.count ?? '-' }}</td>
            </tr>
          </tbody>
        </table>
        <p v-if="!book.bids.length && !book.asks.length" class="py-10 text-center text-sm text-muted-foreground">
          No open orders
        </p>
      </section>
    </div>

    <div class="grid gap-4 lg:grid-cols-2 2xl:grid-cols-4">
      <section class="s-panel p-4">
        <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Valuation</h3>
        <dl class="space-y-1.5 text-sm">
          <div v-for="row in valuation" :key="row.label" class="flex justify-between gap-3">
            <dt class="text-muted-foreground">{{ row.label }}</dt>
            <dd class="font-mono tabular-nums">{{ row.value }}</dd>
          </div>
        </dl>
      </section>

      <section class="s-panel p-4">
        <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Company</h3>
        <dl class="space-y-1.5 text-sm">
          <div v-for="row in company" :key="row.label" class="flex justify-between gap-3">
            <dt class="text-muted-foreground">{{ row.label }}</dt>
            <dd class="font-mono tabular-nums">{{ row.value }}</dd>
          </div>
        </dl>
      </section>

      <section class="s-panel p-4 lg:col-span-2">
        <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Ranges</h3>
        <div class="space-y-3">
          <div v-for="range in ranges" :key="range.label">
            <div class="mb-1 flex justify-between text-xs text-muted-foreground">
              <span>{{ range.label }}</span>
              <span class="font-mono tabular-nums text-foreground">
                {{ formatNumber(range.low) }} - {{ formatNumber(range.high) }}
              </span>
            </div>
            <div class="relative h-1.5 overflow-hidden rounded-sm bg-muted">
              <span
                class="absolute inset-y-0 left-0 rounded-sm bg-primary/70"
                :style="{ width: positionOf(detail.last, range.low, range.high) + '%' }"
              />
            </div>
          </div>
        </div>
      </section>
    </div>

    <div class="grid gap-4 xl:grid-cols-3">
      <section v-if="hasClientFlow" class="s-panel p-4">
        <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
          Retail / institutional
        </h3>
        <table class="w-full text-xs">
          <thead>
            <tr class="text-[10px] uppercase tracking-wide text-muted-foreground">
              <th class="py-1 text-left font-medium"></th>
              <th class="py-1 text-right font-medium">buy vol</th>
              <th class="py-1 text-right font-medium">share</th>
              <th class="py-1 text-right font-medium">sell vol</th>
              <th class="py-1 text-right font-medium">share</th>
            </tr>
          </thead>
          <tbody class="font-mono tabular-nums">
            <tr class="border-t border-border/60">
              <td class="py-1.5">retail</td>
              <td class="py-1.5 text-right">{{ formatCompact(detail.retail_buy_volume) }}</td>
              <td class="py-1.5 text-right text-muted-foreground">
                {{ pctOf(detail.retail_buy_volume, detail.retail_buy_volume + detail.institutional_buy_volume) }}
              </td>
              <td class="py-1.5 text-right">{{ formatCompact(detail.retail_sell_volume) }}</td>
              <td class="py-1.5 text-right text-muted-foreground">
                {{ pctOf(detail.retail_sell_volume, detail.retail_sell_volume + detail.institutional_sell_volume) }}
              </td>
            </tr>
            <tr class="border-t border-border/60">
              <td class="py-1.5">institutional</td>
              <td class="py-1.5 text-right">{{ formatCompact(detail.institutional_buy_volume) }}</td>
              <td class="py-1.5 text-right text-muted-foreground">
                {{
                  pctOf(detail.institutional_buy_volume, detail.retail_buy_volume + detail.institutional_buy_volume)
                }}
              </td>
              <td class="py-1.5 text-right">{{ formatCompact(detail.institutional_sell_volume) }}</td>
              <td class="py-1.5 text-right text-muted-foreground">
                {{
                  pctOf(
                    detail.institutional_sell_volume,
                    detail.retail_sell_volume + detail.institutional_sell_volume,
                  )
                }}
              </td>
            </tr>
          </tbody>
        </table>
      </section>
      <section v-else class="s-panel flex flex-col justify-center p-4">
        <h3 class="mb-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
          Retail / institutional
        </h3>
        <p class="text-sm text-muted-foreground">
          Client-type flows are not published by this data source, so buy and sell splits stay blank.
        </p>
      </section>

      <section class="s-panel p-4">
        <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Announcements</h3>
        <DataGrid :columns="announcementColumns" :rows="detail.announcements" :searchable="false" row-key="title" />
      </section>

      <section class="s-panel p-4">
        <h3 class="mb-3 text-xs font-semibold uppercase tracking-wide text-muted-foreground">Peer group</h3>
        <DataGrid :columns="peerColumns" :rows="detail.peers" :searchable="false" row-key="symbol" />
      </section>
    </div>
  </div>
</template>
