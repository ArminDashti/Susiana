<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { RefreshCw, Search } from 'lucide-vue-next'
import { getTseScreener, type TseScreenerRow } from '@/api/tse'
import { Button } from '@/components/ui/button'
import { formatCompact, formatNumber, formatPct } from '@/lib/utils'

type SortKey =
  | 'ticker'
  | 'prev_close'
  | 'last'
  | 'change_pct'
  | 'low'
  | 'high'
  | 'open'
  | 'close'
  | 'volume'
  | 'value'
  | 'trades'
  | 'pe'
  | 'eps'

type Column = {
  key: SortKey
  label: string
  numeric: boolean
  hint?: string
}

const COLUMNS: Column[] = [
  { key: 'ticker', label: 'Company', numeric: false },
  { key: 'prev_close', label: 'Yesterday', numeric: true, hint: 'Previous session close' },
  { key: 'last', label: 'Last', numeric: true, hint: 'Last traded price' },
  { key: 'change_pct', label: 'Change', numeric: true, hint: 'Change vs. previous close' },
  { key: 'low', label: 'Low', numeric: true, hint: 'Day low' },
  { key: 'high', label: 'High', numeric: true, hint: 'Day high' },
  { key: 'open', label: 'Open', numeric: true, hint: 'First trade price' },
  { key: 'close', label: 'End', numeric: true, hint: 'Closing (final) price' },
  { key: 'volume', label: 'Volume', numeric: true, hint: 'Traded shares' },
  { key: 'value', label: 'Trade value', numeric: true, hint: 'Traded value in IRR' },
  { key: 'trades', label: 'Trades', numeric: true, hint: 'Number of trades' },
  { key: 'pe', label: 'P/E', numeric: true, hint: 'Price to earnings' },
  { key: 'eps', label: 'EPS', numeric: true, hint: 'Earnings per share (IRR)' },
]

const PAGE_SIZE = 100
const AUTO_REFRESH_MS = 60_000

const router = useRouter()

const rows = ref<TseScreenerRow[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const updatedAt = ref<Date | null>(null)
const query = ref('')
const board = ref('all')
const sortKey = ref<SortKey>('value')
const sortDir = ref<'asc' | 'desc'>('desc')
const page = ref(1)

let timer: ReturnType<typeof setInterval> | null = null

async function load() {
  loading.value = true
  error.value = null
  try {
    const res = await getTseScreener()
    rows.value = res.data ?? []
    updatedAt.value = res.updated_at ? new Date(res.updated_at) : new Date()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Could not load the market watch'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
  timer = setInterval(() => void load(), AUTO_REFRESH_MS)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})

const boards = computed(() => {
  const set = new Set<string>()
  for (const row of rows.value) {
    if (row.market_segment) set.add(row.market_segment)
  }
  return [...set].sort()
})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  return rows.value.filter((row) => {
    if (board.value !== 'all' && row.market_segment !== board.value) return false
    if (!q) return true
    return (
      row.ticker.toLowerCase().includes(q) ||
      row.company.toLowerCase().includes(q) ||
      row.isin.toLowerCase().includes(q)
    )
  })
})

const sorted = computed(() => {
  const list = [...filtered.value]
  const key = sortKey.value
  const dir = sortDir.value === 'asc' ? 1 : -1
  list.sort((a, b) => {
    if (key === 'ticker') return a.ticker.localeCompare(b.ticker, 'fa') * dir
    const av = a[key] ?? 0
    const bv = b[key] ?? 0
    return (av - bv) * dir
  })
  return list
})

const pageCount = computed(() => Math.max(1, Math.ceil(sorted.value.length / PAGE_SIZE)))
const pageRows = computed(() => {
  const start = (page.value - 1) * PAGE_SIZE
  return sorted.value.slice(start, start + PAGE_SIZE)
})

watch([query, board], () => {
  page.value = 1
})

watch(pageCount, (count) => {
  if (page.value > count) page.value = count
})

const summary = computed(() => {
  let advancers = 0
  let decliners = 0
  let value = 0
  let volume = 0
  for (const row of filtered.value) {
    if (row.change_pct > 0) advancers += 1
    else if (row.change_pct < 0) decliners += 1
    value += row.value
    volume += row.volume
  }
  return { advancers, decliners, value, volume }
})

function toggleSort(key: SortKey) {
  if (sortKey.value === key) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortKey.value = key
    sortDir.value = key === 'ticker' ? 'asc' : 'desc'
  }
  page.value = 1
}

function price(value: number): string {
  return value > 0 ? formatNumber(value, 0) : '—'
}

function pe(value: number): string {
  return value > 0 ? formatNumber(value, 1) : '—'
}

function changeClass(value: number): string {
  if (value > 0) return 'text-bid'
  if (value < 0) return 'text-ask'
  return 'text-muted-foreground'
}

function updatedLabel(): string {
  if (!updatedAt.value) return '—'
  return updatedAt.value.toLocaleTimeString('en-GB', { hour12: false })
}

function openRow(row: TseScreenerRow) {
  // URL carries the ISIN (ASCII), never the Persian ticker.
  const id = row.isin || row.ins_code || row.ticker
  if (!id) return
  router.push(`/stock-market/iran/${encodeURIComponent(id)}`)
}
</script>

<template>
  <div class="space-y-4">
    <!-- Toolbar -->
    <div class="s-panel flex flex-wrap items-center gap-2 px-3 py-2.5">
      <div class="relative min-w-[14rem] flex-1">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <input
          v-model="query"
          type="search"
          placeholder="Filter by company, ticker, or ISIN…"
          class="s-field h-9 pl-8 text-sm"
        />
      </div>
      <select v-model="board" class="s-field h-9 max-w-[13rem] text-sm">
        <option value="all">All boards</option>
        <option v-for="item in boards" :key="item" :value="item">{{ item }}</option>
      </select>
      <span class="px-1 font-mono text-xs text-muted-foreground">
        {{ filtered.length }} / {{ rows.length }} companies
      </span>
      <Button size="sm" variant="ghost" class="h-9 gap-1.5 px-2.5 text-xs text-muted-foreground hover:text-foreground" :disabled="loading" @click="load">
        <RefreshCw class="h-3.5 w-3.5" :class="loading ? 'motion-safe:animate-spin' : ''" />
        {{ loading ? 'Refreshing' : 'Refresh' }}
      </Button>
      <span class="font-mono text-[11px] text-muted-foreground">Updated {{ updatedLabel() }}</span>
    </div>

    <!-- Market summary -->
    <div class="grid grid-cols-2 gap-2 lg:grid-cols-4">
      <div class="s-panel px-3 py-2.5">
        <p class="text-[11px] uppercase tracking-[0.12em] text-muted-foreground">Advancers</p>
        <p class="mt-1 font-mono text-lg font-semibold tabular-nums text-bid">{{ summary.advancers }}</p>
      </div>
      <div class="s-panel px-3 py-2.5">
        <p class="text-[11px] uppercase tracking-[0.12em] text-muted-foreground">Decliners</p>
        <p class="mt-1 font-mono text-lg font-semibold tabular-nums text-ask">{{ summary.decliners }}</p>
      </div>
      <div class="s-panel px-3 py-2.5">
        <p class="text-[11px] uppercase tracking-[0.12em] text-muted-foreground">Trade value</p>
        <p class="mt-1 font-mono text-lg font-semibold tabular-nums">{{ formatCompact(summary.value) }}</p>
        <p class="text-[10px] text-muted-foreground">IRR</p>
      </div>
      <div class="s-panel px-3 py-2.5">
        <p class="text-[11px] uppercase tracking-[0.12em] text-muted-foreground">Volume</p>
        <p class="mt-1 font-mono text-lg font-semibold tabular-nums">{{ formatCompact(summary.volume) }}</p>
        <p class="text-[10px] text-muted-foreground">shares</p>
      </div>
    </div>

    <p v-if="error" class="rounded-md border border-ask/40 bg-ask/10 px-3 py-2 text-sm text-ask">
      {{ error }}
    </p>

    <!-- Screener table -->
    <div class="s-panel overflow-hidden">
      <div class="max-h-[calc(100vh-19rem)] overflow-auto">
        <table class="s-data-table w-full min-w-[1080px] border-collapse text-sm">
          <thead class="sticky top-0 z-10">
            <tr>
              <th
                v-for="col in COLUMNS"
                :key="col.key"
                class="cursor-pointer select-none whitespace-nowrap px-3 py-2.5"
                :class="col.numeric ? 'text-right' : 'text-left'"
                :title="col.hint"
                @click="toggleSort(col.key)"
              >
                {{ col.label }}
                <span v-if="sortKey === col.key" class="ml-1 text-[10px]">{{ sortDir === 'asc' ? '▲' : '▼' }}</span>
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in pageRows" :key="row.ins_code" class="cursor-pointer" @click="openRow(row)">
              <td class="whitespace-nowrap px-3 py-2">
                <div class="flex flex-col leading-tight">
                  <span class="font-medium">{{ row.ticker }}</span>
                  <span class="max-w-[15rem] truncate text-[11px] text-muted-foreground">{{ row.company }}</span>
                </div>
              </td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums text-muted-foreground">
                {{ price(row.prev_close) }}
              </td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums font-medium">
                {{ price(row.last) }}
              </td>
              <td
                class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums"
                :class="changeClass(row.change_pct)"
              >
                {{ row.prev_close > 0 ? formatPct(row.change_pct) : '—' }}
              </td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums">{{ price(row.low) }}</td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums">{{ price(row.high) }}</td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums">{{ price(row.open) }}</td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums">{{ price(row.close) }}</td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums">
                {{ row.volume > 0 ? formatCompact(row.volume) : '—' }}
              </td>
              <td
                class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums"
                :title="row.value > 0 ? `${formatNumber(row.value, 0)} IRR` : undefined"
              >
                {{ row.value > 0 ? formatCompact(row.value) : '—' }}
              </td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums">
                {{ row.trades > 0 ? formatNumber(row.trades, 0) : '—' }}
              </td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums text-muted-foreground">
                {{ pe(row.pe) }}
              </td>
              <td class="whitespace-nowrap px-3 py-2 text-right font-mono text-[13px] tabular-nums text-muted-foreground">
                {{ pe(row.eps) }}
              </td>
            </tr>
            <tr v-if="!loading && pageRows.length === 0">
              <td :colspan="COLUMNS.length" class="px-3 py-10 text-center text-muted-foreground">
                {{ loading ? 'Loading…' : 'No companies match the current filter' }}
              </td>
            </tr>
            <tr v-if="loading && rows.length === 0">
              <td :colspan="COLUMNS.length" class="px-3 py-10 text-center text-muted-foreground">Loading market watch…</td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="filtered.length > PAGE_SIZE" class="flex flex-wrap items-center justify-between gap-2 border-t px-3 py-2">
        <span class="font-mono text-xs text-muted-foreground">
          Page {{ page }} of {{ pageCount }} · {{ filtered.length }} rows
        </span>
        <div class="flex items-center gap-1">
          <Button size="sm" variant="ghost" class="h-7 px-2 text-xs" :disabled="page <= 1" @click="page -= 1">Prev</Button>
          <Button size="sm" variant="ghost" class="h-7 px-2 text-xs" :disabled="page >= pageCount" @click="page += 1">Next</Button>
        </div>
      </div>
    </div>
  </div>
</template>
