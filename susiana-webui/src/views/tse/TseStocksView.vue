<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import DataGrid from '@/components/DataGrid.vue'
import { TSE_LIST_COLUMNS } from '@/mocks/columns'
import type { MarketRow } from '@/mocks/columns'
import { mockTseStocks } from '@/mocks/market'
import { listStocks } from '@/api/stocks'
import { isMarketSyncEvent, useMarketLive } from '@/lib/market-live'

const rows = ref<MarketRow[]>([...mockTseStocks])
const loading = ref(false)
const error = ref<string | null>(null)
const router = useRouter()
const { onMarketEvent } = useMarketLive()

async function loadStocks() {
  loading.value = true
  error.value = null
  try {
    const res = await listStocks({ page: 1, limit: 100 })
    if (res.data?.length) {
      rows.value = res.data.map((s) => ({
        ticker: s.ticker || s.local_ticker || s.isin,
        isin: s.isin,
        last: s.last ?? null,
        close: s.close ?? null,
        open: s.open ?? null,
        volume: s.volume ?? null,
        turnover: s.turnover ?? null,
        trades: s.trades ?? null,
        pe_ratio: s.pe_ratio ?? null,
        eps: s.eps ?? null,
      }))
    }
  } catch (e) {
    error.value = e instanceof Error ? `${e.message} — showing mock rows` : 'API unavailable — showing mock rows'
  } finally {
    loading.value = false
  }
}

onMounted(loadStocks)

onMarketEvent((event) => {
  if (isMarketSyncEvent(event)) void loadStocks()
})

function onRowClick(row: MarketRow) {
  // URL carries the ISIN (ASCII), never the Persian ticker.
  const symbol = String(row.isin ?? row.ticker ?? '')
  if (symbol) router.push(`/stock-market/iran/${encodeURIComponent(symbol)}`)
}
</script>

<template>
  <div class="space-y-3">
    <p class="text-sm text-muted-foreground">
      Click a row to open the stock dashboard. History:
      <code class="rounded bg-muted px-1">/stock-market/iran/&lt;symbol&gt;/history</code>
    </p>
    <DataGrid
      :columns="TSE_LIST_COLUMNS"
      :rows="rows"
      :loading="loading"
      :error="error"
      row-key="ticker"
      @row-click="onRowClick"
    />
  </div>
</template>
