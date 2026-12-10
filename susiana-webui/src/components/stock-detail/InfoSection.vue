<script setup lang="ts">
import { computed } from 'vue'
import type { StockDetailData } from '@/lib/stock-detail'
import { formatCompact, formatNumber } from '@/lib/utils'

const props = defineProps<{ detail: StockDetailData }>()

function dash(value: string | number): string {
  return value === '' || value === 0 || value == null ? '—' : String(value)
}

const identity = computed(() => [
  { label: 'Company (FA)', value: dash(props.detail.companyNameFa) },
  { label: 'Company (EN)', value: dash(props.detail.companyNameEn) },
  { label: 'Ticker', value: dash(props.detail.ticker) },
  { label: 'Local ticker', value: dash(props.detail.localTicker) },
  { label: 'ISIN', value: dash(props.detail.isin) },
  { label: 'TSETMC instrument code', value: dash(props.detail.insCode) },
  { label: 'Exchange code', value: dash(props.detail.exchangeCode) },
  { label: 'Company code', value: dash(props.detail.companyCode) },
  { label: 'Issuer ISIN', value: dash(props.detail.issuerIsin) },
  { label: 'Local symbol (long)', value: dash(props.detail.localSymbolLong) },
])

const listing = computed(() => [
  { label: 'Market segment', value: dash(props.detail.marketSegment) },
  { label: 'Board', value: dash(props.detail.board || props.detail.boardCode) },
  { label: 'Sector', value: dash(props.detail.sector) },
  { label: 'Sector code', value: dash(props.detail.sectorCode) },
  { label: 'Industry code', value: dash(props.detail.industryCode) },
  { label: 'Trading status', value: dash(props.detail.tradingStatus) },
  { label: 'As of', value: dash(props.detail.asOf) },
  { label: 'Fiscal year end', value: dash(props.detail.fiscalYearEnd) },
])

const capital = computed(() => [
  {
    label: 'Shares outstanding',
    value: props.detail.sharesOutstanding > 0 ? formatCompact(props.detail.sharesOutstanding) : '—',
  },
  { label: 'Base volume', value: props.detail.baseVolume > 0 ? formatNumber(props.detail.baseVolume) : '—' },
  {
    label: 'Free float',
    value: props.detail.freeFloat > 0 ? `${formatNumber(props.detail.freeFloat, 0)}%` : '—',
  },
  {
    label: 'Avg monthly volume',
    value: props.detail.avgMonthlyVolume > 0 ? formatCompact(props.detail.avgMonthlyVolume) : '—',
  },
])

const websiteHref = computed(() => {
  const site = props.detail.website.trim()
  if (!site) return null
  return /^https?:\/\//i.test(site) ? site : `https://${site}`
})
</script>

<template>
  <section class="space-y-4">
    <div>
      <h2 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Info</h2>
      <p class="mt-2 max-w-2xl text-sm leading-relaxed text-muted-foreground">
        Everything the data source publishes about this company and its listing. Fields that are not published
        are shown as —.
      </p>
    </div>

    <div class="grid gap-4 lg:grid-cols-2">
      <article class="s-panel p-4">
        <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Identity</h3>
        <dl class="mt-3 divide-y divide-border/40 text-sm">
          <div v-for="row in identity" :key="row.label" class="flex items-baseline justify-between gap-4 py-2">
            <dt class="shrink-0 text-muted-foreground">{{ row.label }}</dt>
            <dd class="min-w-0 truncate text-right font-mono tabular-nums" :class="row.value === '—' ? 'text-muted-foreground' : ''">
              <span dir="auto">{{ row.value }}</span>
            </dd>
          </div>
        </dl>
      </article>

      <article class="s-panel p-4">
        <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Listing</h3>
        <dl class="mt-3 divide-y divide-border/40 text-sm">
          <div v-for="row in listing" :key="row.label" class="flex items-baseline justify-between gap-4 py-2">
            <dt class="shrink-0 text-muted-foreground">{{ row.label }}</dt>
            <dd class="min-w-0 truncate text-right font-mono tabular-nums" :class="row.value === '—' ? 'text-muted-foreground' : ''">
              <span dir="auto">{{ row.value }}</span>
            </dd>
          </div>
        </dl>
      </article>

      <article class="s-panel p-4">
        <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Capital</h3>
        <dl class="mt-3 divide-y divide-border/40 text-sm">
          <div v-for="row in capital" :key="row.label" class="flex items-baseline justify-between gap-4 py-2">
            <dt class="text-muted-foreground">{{ row.label }}</dt>
            <dd class="font-mono tabular-nums">{{ row.value }}</dd>
          </div>
        </dl>
      </article>

      <article class="s-panel p-4">
        <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Contact</h3>
        <dl class="mt-3 divide-y divide-border/40 text-sm">
          <div class="flex items-baseline justify-between gap-4 py-2">
            <dt class="shrink-0 text-muted-foreground">Website</dt>
            <dd class="min-w-0 truncate text-right font-mono tabular-nums">
              <a
                v-if="websiteHref"
                :href="websiteHref"
                target="_blank"
                rel="noopener noreferrer"
                class="text-primary hover:underline"
              >
                {{ detail.website }}
              </a>
              <span v-else class="text-muted-foreground">—</span>
            </dd>
          </div>
          <div class="flex items-baseline justify-between gap-4 py-2">
            <dt class="shrink-0 text-muted-foreground">Address</dt>
            <dd class="max-w-[60%] text-right leading-relaxed" :class="detail.address ? '' : 'text-muted-foreground'">
              <span dir="auto">{{ detail.address || '—' }}</span>
            </dd>
          </div>
        </dl>
      </article>
    </div>

    <div v-if="detail.peers.length" class="s-panel p-4">
      <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Peers</h3>
      <table class="mt-3 w-full text-sm">
        <thead>
          <tr class="text-[10px] uppercase tracking-[0.14em] text-muted-foreground">
            <th class="pb-2 text-left font-normal">symbol</th>
            <th class="pb-2 text-right font-normal">last</th>
            <th class="pb-2 text-right font-normal">volume</th>
          </tr>
        </thead>
        <tbody class="font-mono tabular-nums">
          <tr v-for="peer in detail.peers" :key="peer.symbol" class="border-t border-border/40">
            <td class="py-2">{{ peer.symbol }}</td>
            <td class="py-2 text-right">{{ formatNumber(peer.last) }}</td>
            <td class="py-2 text-right text-muted-foreground">{{ formatCompact(peer.volume) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
