<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import type { StockDetailMock } from '@/mocks/market'
import { formatCompact, formatNumber, formatPct } from '@/lib/utils'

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

const kpis = computed(() => [
  { label: 'Open', value: formatNumber(props.detail.open) },
  { label: 'Prev close', value: formatNumber(props.detail.prev_close) },
  { label: 'Day range', value: `${formatNumber(props.detail.day_low)} – ${formatNumber(props.detail.day_high)}` },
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
  { label: 'Market segment', value: props.detail.market_segment || '—' },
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
  const width = 920
  const height = 260
  const left = 4
  const right = 64
  const top = 18
  const bottom = 26
  const prices = rows.map((p) => p.price)
  const rawMin = Math.min(...prices)
  const rawMax = Math.max(...prices)
  const span = Math.max(rawMax - rawMin, 1)
  const min = rawMin - span * 0.1
  const max = rawMax + span * 0.1
  const x = (i: number) => left + (i / (rows.length - 1)) * (width - left - right)
  const y = (price: number) => top + (1 - (price - min) / (max - min)) * (height - top - bottom)
  const points = rows.map((row, i) => ({ x: x(i), y: y(row.price), price: row.price }))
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
  return { width, height, line, area, gridlines, labels, last: points[points.length - 1] }
})

const book = computed(() => {
  const bids = props.detail.bids.slice(0, 5)
  const asks = props.detail.asks.slice(0, 5)
  const bestBid = bids[0]?.price ?? 0
  const bestAsk = asks[0]?.price ?? 0
  const spread = bestBid && bestAsk ? bestAsk - bestBid : 0
  return {
    bids,
    asks,
    bestBid,
    bestAsk,
    spread,
    spreadPct: bestBid ? (spread / bestBid) * 100 : 0,
  }
})

const spreadLabel = computed(() =>
  book.value.bestBid && book.value.bestAsk
    ? `${formatNumber(book.value.spread)} · ${formatNumber(book.value.spreadPct, 2)}%`
    : '—',
)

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
  <div class="space-y-8" dir="ltr">
    <!-- Hero -->
    <header class="flex flex-wrap items-end justify-between gap-x-8 gap-y-5 border-b border-border/60 pb-6">
      <div class="min-w-0">
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">
          <span>{{ detail.market_segment || 'TSE' }}</span>
          <span class="text-border">/</span>
          <span :class="changePositive ? 'text-bid' : 'text-ask'">
            {{ changePositive ? 'Gaining' : 'Declining' }}
          </span>
          <span class="text-border">/</span>
          <span class="font-mono tracking-normal">{{ clock }}</span>
        </div>
        <h2 class="mt-3 text-[1.75rem] font-medium leading-tight tracking-tight">
          <span dir="auto">{{ detail.company_name }}</span>
        </h2>
        <p class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
          <span class="font-mono text-foreground/80">{{ detail.symbol }}</span>
          <span v-if="detail.as_of">Last session {{ detail.as_of }}</span>
          <span>{{ detail.trading_status }}</span>
        </p>
      </div>
      <div class="text-right">
        <p class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Last price</p>
        <p class="mt-1 font-mono text-[2.75rem] font-medium leading-none tracking-tight tabular-nums">
          {{ formatNumber(detail.last) }}
        </p>
        <p
          class="mt-2 font-mono text-sm tabular-nums"
          :class="changePositive ? 'text-bid' : 'text-ask'"
        >
          {{ changePositive ? '+' : '' }}{{ formatNumber(detail.change) }} ({{
            formatPct(detail.change_pct)
          }})
        </p>
      </div>
    </header>

    <!-- Stats -->
    <dl class="grid grid-cols-2 gap-x-6 gap-y-5 sm:grid-cols-3 xl:grid-cols-6">
      <div v-for="kpi in kpis" :key="kpi.label">
        <dt class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">{{ kpi.label }}</dt>
        <dd class="mt-1.5 font-mono text-[15px] tabular-nums">{{ kpi.value }}</dd>
      </div>
    </dl>

    <!-- Chart + book -->
    <div class="grid gap-x-10 gap-y-8 xl:grid-cols-[minmax(0,1fr)_330px]">
      <section>
        <div class="mb-4 flex items-baseline justify-between gap-4">
          <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Price history</h3>
          <span class="font-mono text-[11px] text-muted-foreground">close · 15 sessions</span>
        </div>
        <div v-if="chart">
          <svg :viewBox="`0 0 ${chart.width} ${chart.height}`" class="w-full" role="img" aria-label="Price history">
            <defs>
              <linearGradient id="priceFill" x1="0" y1="0" x2="0" y2="1">
                <stop offset="0%" stop-color="hsl(var(--primary))" stop-opacity="0.12" />
                <stop offset="100%" stop-color="hsl(var(--primary))" stop-opacity="0" />
              </linearGradient>
            </defs>
            <g v-for="line in chart.gridlines" :key="line.label">
              <line
                :x1="0"
                :x2="chart.width - 60"
                :y1="line.y"
                :y2="line.y"
                stroke="hsl(var(--border))"
                stroke-opacity="0.55"
              />
              <text
                :x="chart.width - 56"
                :y="line.y + 4"
                class="fill-muted-foreground font-mono text-[10px]"
              >
                {{ line.label }}
              </text>
            </g>
            <path :d="chart.area" fill="url(#priceFill)" />
            <path :d="chart.line" fill="none" stroke="hsl(var(--primary))" stroke-width="1.5" />
            <circle :cx="chart.last.x" :cy="chart.last.y" r="2.5" fill="hsl(var(--primary))" />
            <text
              v-for="label in chart.labels"
              :key="label.text"
              :x="label.x"
              :y="chart.height - 4"
              class="fill-muted-foreground font-mono text-[10px]"
              :text-anchor="label.x < 32 ? 'start' : label.x > chart.width - 90 ? 'end' : 'middle'"
            >
              {{ label.text }}
            </text>
          </svg>
        </div>
        <p v-else class="py-20 text-sm text-muted-foreground">No price history for this instrument.</p>
      </section>

      <section>
        <div class="mb-4 flex items-baseline justify-between gap-4">
          <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Order book</h3>
          <span class="font-mono text-[11px] text-muted-foreground">spread {{ spreadLabel }}</span>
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
              <td class="py-2 text-left text-bid">
                {{ book.bids[i - 1] ? formatNumber(book.bids[i - 1].price) : '' }}
              </td>
              <td class="py-2 text-right text-foreground/75">
                {{ book.bids[i - 1] ? formatCompact(book.bids[i - 1].volume) : '' }}
              </td>
              <td class="py-2 pl-4 text-right text-ask">
                {{ book.asks[i - 1] ? formatNumber(book.asks[i - 1].price) : '' }}
              </td>
              <td class="py-2 text-right text-foreground/75">
                {{ book.asks[i - 1] ? formatCompact(book.asks[i - 1].volume) : '' }}
              </td>
            </tr>
          </tbody>
        </table>
        <p v-else class="py-16 text-sm text-muted-foreground">No open orders.</p>
      </section>
    </div>

    <!-- Fundamentals -->
    <div class="grid gap-x-10 gap-y-8 border-t border-border/60 pt-8 lg:grid-cols-3">
      <section>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Valuation</h3>
        <dl class="divide-y divide-border/40 text-sm">
          <div v-for="row in valuation" :key="row.label" class="flex justify-between gap-4 py-2">
            <dt class="text-muted-foreground">{{ row.label }}</dt>
            <dd class="font-mono tabular-nums">{{ row.value }}</dd>
          </div>
        </dl>
      </section>

      <section>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Company</h3>
        <dl class="divide-y divide-border/40 text-sm">
          <div v-for="row in company" :key="row.label" class="flex justify-between gap-4 py-2">
            <dt class="text-muted-foreground">{{ row.label }}</dt>
            <dd class="max-w-[55%] truncate text-right font-mono tabular-nums">{{ row.value }}</dd>
          </div>
        </dl>
      </section>

      <section>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Ranges</h3>
        <div class="space-y-5 pt-2">
          <div v-for="range in ranges" :key="range.label">
            <div class="mb-2 flex justify-between text-xs text-muted-foreground">
              <span>{{ range.label }}</span>
              <span class="font-mono tabular-nums text-foreground/80">
                {{ formatNumber(range.low) }} – {{ formatNumber(range.high) }}
              </span>
            </div>
            <div class="relative h-px bg-border">
              <span
                class="absolute -top-[2px] h-[5px] w-[5px] rounded-full bg-primary"
                :style="{ left: `calc(${positionOf(detail.last, range.low, range.high)}% - 2px)` }"
              />
            </div>
          </div>
        </div>
      </section>
    </div>

    <!-- Flow + lists -->
    <div class="grid gap-x-10 gap-y-8 border-t border-border/60 pt-8 lg:grid-cols-3">
      <section>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">
          Retail / institutional
        </h3>
        <div v-if="hasClientFlow" class="space-y-3 text-sm">
          <div class="flex justify-between gap-4 py-2">
            <span class="text-muted-foreground">Retail buy</span>
            <span class="font-mono tabular-nums">
              {{ formatCompact(detail.retail_buy_volume) }}
              <span class="text-muted-foreground">
                · {{ pctOf(detail.retail_buy_volume, detail.retail_buy_volume + detail.institutional_buy_volume) }}
              </span>
            </span>
          </div>
          <div class="flex justify-between gap-4 py-2">
            <span class="text-muted-foreground">Institutional buy</span>
            <span class="font-mono tabular-nums">
              {{ formatCompact(detail.institutional_buy_volume) }}
              <span class="text-muted-foreground">
                · {{ pctOf(detail.institutional_buy_volume, detail.retail_buy_volume + detail.institutional_buy_volume) }}
              </span>
            </span>
          </div>
          <div class="flex justify-between gap-4 py-2">
            <span class="text-muted-foreground">Retail sell</span>
            <span class="font-mono tabular-nums">
              {{ formatCompact(detail.retail_sell_volume) }}
              <span class="text-muted-foreground">
                · {{ pctOf(detail.retail_sell_volume, detail.retail_sell_volume + detail.institutional_sell_volume) }}
              </span>
            </span>
          </div>
          <div class="flex justify-between gap-4 py-2">
            <span class="text-muted-foreground">Institutional sell</span>
            <span class="font-mono tabular-nums">
              {{ formatCompact(detail.institutional_sell_volume) }}
              <span class="text-muted-foreground">
                · {{ pctOf(detail.institutional_sell_volume, detail.retail_sell_volume + detail.institutional_sell_volume) }}
              </span>
            </span>
          </div>
        </div>
        <p v-else class="pt-1 text-sm leading-relaxed text-muted-foreground">
          Client-type splits are not published by the source.
        </p>
      </section>

      <section>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Announcements</h3>
        <div v-if="detail.announcements.length" class="divide-y divide-border/40 text-sm">
          <div v-for="item in detail.announcements" :key="item.title" class="flex gap-4 py-2">
            <span class="shrink-0 font-mono text-xs text-muted-foreground">{{ item.date }}</span>
            <span class="truncate">{{ item.title }}</span>
          </div>
        </div>
        <p v-else class="pt-1 text-sm text-muted-foreground">Nothing published.</p>
      </section>

      <section>
        <h3 class="mb-2 text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Peers</h3>
        <table v-if="detail.peers.length" class="w-full text-sm">
          <thead>
            <tr class="text-[10px] uppercase tracking-[0.14em] text-muted-foreground">
              <th class="pb-2 text-left font-normal">symbol</th>
              <th class="pb-2 text-right font-normal">last</th>
              <th class="pb-2 text-right font-normal">volume</th>
            </tr>
          </thead>
          <tbody class="font-mono tabular-nums">
            <tr v-for="peer in detail.peers" :key="String(peer.symbol)" class="border-t border-border/40">
              <td class="py-2">{{ peer.symbol }}</td>
              <td class="py-2 text-right">{{ formatNumber(Number(peer.last ?? 0)) }}</td>
              <td class="py-2 text-right text-muted-foreground">{{ formatCompact(Number(peer.volume ?? 0)) }}</td>
            </tr>
          </tbody>
        </table>
        <p v-else class="pt-1 text-sm text-muted-foreground">No peer data.</p>
      </section>
    </div>
  </div>
</template>
