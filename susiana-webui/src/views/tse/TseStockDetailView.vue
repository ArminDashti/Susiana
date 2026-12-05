<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import StockDetailDashboard from '@/components/StockDetailDashboard.vue'
import { mockStockDetail, type StockDetailMock } from '@/mocks/market'
import { findStockBySymbol } from '@/api/stocks'
import { getTseInstrument, TSE_INS_CODES, type TseInstrument } from '@/api/tse'
import { Button } from '@/components/ui/button'
import { isMarketSyncEvent, useMarketLive } from '@/lib/market-live'

const route = useRoute()
const symbol = computed(() => String(route.params.instrument ?? ''))
const detail = ref<StockDetailMock>(mockStockDetail(symbol.value))
const source = ref<'api' | 'mock' | 'tse'>('mock')
const loading = ref(false)
const error = ref<string | null>(null)
const { onMarketEvent } = useMarketLive()

function fromTse(t: TseInstrument, fallbackSymbol: string): StockDetailMock {
  return {
    company_name: t.name_fa || t.name_en || fallbackSymbol,
    symbol: t.ticker || fallbackSymbol,
    as_of: t.as_of,
    market_segment: t.market_segment || t.board,
    trading_status: t.trading_status,
    last: t.last,
    close: t.close,
    open: t.open,
    prev_close: t.prev_close,
    change: t.change,
    change_pct: t.change_pct,
    trades: t.trades,
    volume: t.volume,
    turnover: t.turnover,
    market_cap: t.last * t.shares_outstanding,
    day_low: t.day_low,
    day_high: t.day_high,
    lower_limit: t.price_min,
    upper_limit: t.price_max,
    week_low: t.week_low,
    week_high: t.week_high,
    year_low: t.year_low,
    year_high: t.year_high,
    shares_outstanding: t.shares_outstanding,
    base_volume: t.base_volume,
    free_float: 0,
    avg_monthly_volume: t.avg_monthly_volume,
    eps: t.eps,
    pe_ratio: t.pe_ratio,
    group_pe: 0,
    ps_ratio: t.ps_ratio,
    retail_buy_volume: 0,
    institutional_buy_volume: 0,
    retail_buy_count: 0,
    institutional_buy_count: 0,
    retail_sell_volume: 0,
    institutional_sell_volume: 0,
    retail_sell_count: 0,
    institutional_sell_count: 0,
    chart: t.history.slice(-15).map((row) => ({ t: row.date.slice(5), price: row.close })),
    bids: t.bids,
    asks: t.asks,
    announcements: [],
    peers: [],
  }
}

async function load() {
  loading.value = true
  error.value = null
  const base = mockStockDetail(symbol.value)
  const insCode = TSE_INS_CODES[symbol.value.trim().toLowerCase()]
  if (insCode) {
    try {
      const instrument = await getTseInstrument(insCode)
      detail.value = fromTse(instrument, symbol.value)
      source.value = 'tse'
      return
    } catch (e) {
      detail.value = base
      source.value = 'mock'
      error.value = e instanceof Error ? `${e.message} - showing mock dashboard` : 'TSETMC error'
      return
    } finally {
      loading.value = false
    }
  }
  try {
    const stock = await findStockBySymbol(symbol.value)
    if (stock) {
      const last = stock.last ?? stock.close ?? base.last
      const close = stock.close ?? last
      const open = stock.open ?? last
      const prev = close * 0.97
      detail.value = {
        ...base,
        company_name: stock.security_name || base.company_name,
        symbol: stock.ticker || stock.local_ticker || symbol.value,
        market_segment: stock.market_segment || base.market_segment,
        trading_status: stock.trading_status || base.trading_status,
        last: last ?? base.last,
        close: close ?? base.close,
        open: open ?? base.open,
        prev_close: prev,
        change: (last ?? 0) - prev,
        change_pct: prev ? (((last ?? 0) - prev) / prev) * 100 : 0,
        trades: stock.trades ?? base.trades,
        volume: stock.volume ?? base.volume,
        turnover: stock.turnover ?? base.turnover,
        lower_limit: stock.lower_limit ?? base.lower_limit,
        upper_limit: stock.upper_limit ?? base.upper_limit,
        shares_outstanding: stock.shares_outstanding ?? base.shares_outstanding,
        base_volume: stock.base_volume ?? base.base_volume,
        free_float: stock.free_float ?? base.free_float,
        eps: stock.eps ?? base.eps,
        pe_ratio: stock.pe_ratio ?? base.pe_ratio,
        retail_buy_volume: stock.retail_buy_volume ?? base.retail_buy_volume,
        institutional_buy_volume: stock.institutional_buy_volume ?? base.institutional_buy_volume,
        retail_buy_count: stock.retail_buy_count ?? base.retail_buy_count,
        institutional_buy_count: stock.institutional_buy_count ?? base.institutional_buy_count,
      }
      source.value = 'api'
    } else {
      detail.value = base
      source.value = 'mock'
      error.value = 'Stock not found in API — showing mock dashboard'
    }
  } catch (e) {
    detail.value = base
    source.value = 'mock'
    error.value = e instanceof Error ? `${e.message} — showing mock dashboard` : 'API error'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(symbol, load)

onMarketEvent((event) => {
  if (isMarketSyncEvent(event)) void load()
})
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <nav class="flex items-center gap-2 text-sm">
        <RouterLink class="text-muted-foreground transition-colors hover:text-foreground" to="/stock-market/iran">
          TSE
        </RouterLink>
        <span class="text-border">/</span>
        <span class="font-medium">{{ symbol }}</span>
        <RouterLink
          class="ml-1 text-xs text-muted-foreground transition-colors hover:text-foreground"
          :to="`/stock-market/iran/${encodeURIComponent(symbol)}/history`"
        >
          History
        </RouterLink>
      </nav>
      <div class="flex items-center gap-4 text-xs">
        <span class="inline-flex items-center gap-1.5 font-mono text-[11px] uppercase tracking-[0.14em]">
          <span
            class="h-1.5 w-1.5 rounded-full"
            :class="source === 'tse' ? 'bg-bid' : 'bg-muted-foreground/50'"
          />
          <span :class="source === 'tse' ? 'text-foreground/70' : 'text-muted-foreground'">
            {{ source === 'tse' ? 'TSETMC' : source === 'api' ? 'API' : 'Sample' }}
          </span>
        </span>
        <Button
          size="sm"
          variant="ghost"
          class="h-7 px-2 text-xs text-muted-foreground hover:text-foreground"
          :disabled="loading"
          @click="load"
        >
          Refresh
        </Button>
      </div>
    </div>
    <p v-if="error" class="text-sm text-muted-foreground">{{ error }}</p>
    <StockDetailDashboard :detail="detail" />
  </div>
</template>
