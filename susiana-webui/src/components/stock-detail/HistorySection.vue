<script setup lang="ts">
import { computed } from 'vue'
import DataGrid from '@/components/DataGrid.vue'
import type { GridColumn, MarketRow } from '@/mocks/columns'
import type { StockDetailData } from '@/lib/stock-detail'

const props = defineProps<{ detail: StockDetailData }>()

const COLUMNS: GridColumn[] = [
  { key: 'date', label: 'Date' },
  { key: 'open', label: 'Open', format: 'number' },
  { key: 'high', label: 'High', format: 'number' },
  { key: 'low', label: 'Low', format: 'number' },
  { key: 'close', label: 'Close', format: 'number' },
  { key: 'change_pct', label: 'Change %', format: 'pct' },
  { key: 'volume', label: 'Volume', format: 'compact' },
  { key: 'turnover', label: 'Turnover', format: 'compact' },
  { key: 'trades', label: 'Trades', format: 'number' },
]

const rows = computed<MarketRow[]>(() =>
  [...props.detail.history]
    .reverse()
    .map((point, index, reversed) => {
      const prev = reversed[index + 1]
      const changePct = prev && prev.close > 0 ? ((point.close - prev.close) / prev.close) * 100 : null
      return {
        date: point.date,
        open: point.open,
        high: point.high,
        low: point.low,
        close: point.close,
        change_pct: changePct,
        volume: point.volume,
        turnover: point.turnover,
        trades: point.trades,
      }
    }),
)
</script>

<template>
  <section class="space-y-4">
    <div class="flex flex-wrap items-baseline justify-between gap-3">
      <div>
        <h2 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">History</h2>
        <p class="mt-2 text-sm text-muted-foreground">
          One row per trading day, newest first
          <span v-if="detail.historySource === 'mock'">· sample series</span>
        </p>
      </div>
      <span class="font-mono text-xs text-muted-foreground">{{ rows.length }} sessions</span>
    </div>
    <DataGrid :columns="COLUMNS" :rows="rows" row-key="date" />
  </section>
</template>
