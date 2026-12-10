<script setup lang="ts">
import { computed } from 'vue'
import type { StockDetailData } from '@/lib/stock-detail'
import { formatCompact, formatNumber, formatPct } from '@/lib/utils'

const props = defineProps<{ detail: StockDetailData }>()

const marketCap = computed(() => (props.detail.last > 0 && props.detail.sharesOutstanding > 0 ? props.detail.last * props.detail.sharesOutstanding : 0))
const earningsYield = computed(() => (props.detail.peRatio > 0 ? 100 / props.detail.peRatio : 0))
const salesPerShare = computed(() => (props.detail.psRatio > 0 && props.detail.last > 0 ? props.detail.last / props.detail.psRatio : 0))
const impliedRevenue = computed(() => (props.detail.psRatio > 0 ? marketCap.value / props.detail.psRatio : 0))
const freeFloatValue = computed(() => (marketCap.value > 0 && props.detail.freeFloat > 0 ? marketCap.value * (props.detail.freeFloat / 100) : 0))
const volumeVsAvg = computed(() => (props.detail.avgMonthlyVolume > 0 ? props.detail.volume / props.detail.avgMonthlyVolume : 0))
const distUpper = computed(() =>
  props.detail.upperLimit > 0 && props.detail.last > 0 ? ((props.detail.upperLimit - props.detail.last) / props.detail.last) * 100 : null,
)
const distLower = computed(() =>
  props.detail.lowerLimit > 0 && props.detail.last > 0 ? ((props.detail.last - props.detail.lowerLimit) / props.detail.last) * 100 : null,
)
const rangePosition = computed(() => {
  const { yearLow, yearHigh, last } = props.detail
  if (!yearHigh || yearHigh <= yearLow) return null
  return Math.min(100, Math.max(0, ((last - yearLow) / (yearHigh - yearLow)) * 100))
})

function num(value: number, digits = 0): string {
  return value > 0 ? formatNumber(value, digits) : '—'
}

function pct(value: number | null): string {
  return value == null ? '—' : formatPct(value)
}

const groups = computed(() => [
  {
    title: 'Valuation',
    rows: [
      { label: 'Market cap', value: marketCap.value > 0 ? formatCompact(marketCap.value) : '—', hint: 'Last price × shares outstanding' },
      { label: 'P/E ratio', value: num(props.detail.peRatio, 2) },
      { label: 'Group / sector P/E', value: num(props.detail.groupPe, 2) },
      { label: 'P/S ratio', value: num(props.detail.psRatio, 2) },
      { label: 'Earnings yield (1 ÷ P/E)', value: earningsYield.value > 0 ? formatPct(earningsYield.value) : '—' },
    ],
  },
  {
    title: 'Per-share figures',
    rows: [
      { label: 'EPS (estimated)', value: num(props.detail.eps) },
      { label: 'Book / intrinsic value', value: '—', hint: 'Not published by the source' },
      { label: 'Sales per share (implied)', value: salesPerShare.value > 0 ? formatNumber(salesPerShare.value) : '—', hint: 'Price ÷ P/S' },
      { label: 'Revenue (implied)', value: impliedRevenue.value > 0 ? formatCompact(impliedRevenue.value) : '—', hint: 'Market cap ÷ P/S' },
      { label: 'Dividend yield', value: '—', hint: 'Not published by the source' },
    ],
  },
  {
    title: 'Capital & liquidity',
    rows: [
      { label: 'Shares outstanding', value: props.detail.sharesOutstanding > 0 ? formatCompact(props.detail.sharesOutstanding) : '—' },
      { label: 'Free float', value: props.detail.freeFloat > 0 ? `${formatNumber(props.detail.freeFloat, 0)}%` : '—' },
      { label: 'Free-float value', value: freeFloatValue.value > 0 ? formatCompact(freeFloatValue.value) : '—' },
      { label: 'Base volume', value: num(props.detail.baseVolume) },
      { label: 'Avg monthly volume', value: props.detail.avgMonthlyVolume > 0 ? formatCompact(props.detail.avgMonthlyVolume) : '—' },
      {
        label: 'Today vs monthly avg',
        value: volumeVsAvg.value > 0 ? `${formatNumber(volumeVsAvg.value * 100, 0)}%` : '—',
      },
    ],
  },
  {
    title: 'Price limits & range',
    rows: [
      { label: 'Daily upper limit', value: num(props.detail.upperLimit) },
      { label: 'Distance to upper limit', value: pct(distUpper.value) },
      { label: 'Daily lower limit', value: num(props.detail.lowerLimit) },
      { label: 'Distance to lower limit', value: pct(distLower.value) },
      { label: '52-week range', value: props.detail.yearHigh > 0 ? `${formatNumber(props.detail.yearLow)} – ${formatNumber(props.detail.yearHigh)}` : '—' },
      {
        label: 'Position in 52-week range',
        value: rangePosition.value == null ? '—' : `${formatNumber(rangePosition.value, 0)}%`,
      },
    ],
  },
])

const peBar = computed(() => {
  const pe = props.detail.peRatio
  const group = props.detail.groupPe
  if (pe <= 0 || group <= 0) return null
  const max = Math.max(pe, group) * 1.15
  return {
    peWidth: (pe / max) * 100,
    groupWidth: (group / max) * 100,
    peLabel: formatNumber(pe, 2),
    groupLabel: formatNumber(group, 2),
    premium: formatPct(((pe - group) / group) * 100),
  }
})
</script>

<template>
  <section class="space-y-4">
    <div>
      <h2 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">Fundamental</h2>
      <p class="mt-2 max-w-2xl text-sm leading-relaxed text-muted-foreground">
        Valuation, per-share and liquidity figures a trader checks before sizing a position. Fields the source
        does not publish are shown as — rather than estimated.
      </p>
    </div>

    <article v-if="peBar" class="s-panel p-4">
      <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">P/E vs group</h3>
      <div class="mt-4 space-y-3 text-sm">
        <div>
          <div class="mb-1 flex justify-between text-xs text-muted-foreground">
            <span>This stock</span><span class="font-mono tabular-nums text-foreground/85">{{ peBar.peLabel }}</span>
          </div>
          <div class="h-2 rounded-full bg-muted">
            <div class="h-full rounded-full bg-primary" :style="{ width: `${peBar.peWidth}%` }" />
          </div>
        </div>
        <div>
          <div class="mb-1 flex justify-between text-xs text-muted-foreground">
            <span>Group</span><span class="font-mono tabular-nums text-foreground/85">{{ peBar.groupLabel }}</span>
          </div>
          <div class="h-2 rounded-full bg-muted">
            <div class="h-full rounded-full bg-foreground/50" :style="{ width: `${peBar.groupWidth}%` }" />
          </div>
        </div>
        <p class="font-mono text-xs tabular-nums text-muted-foreground">vs group {{ peBar.premium }}</p>
      </div>
    </article>

    <div class="grid gap-4 lg:grid-cols-2">
      <article v-for="group in groups" :key="group.title" class="s-panel p-4">
        <h3 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">{{ group.title }}</h3>
        <dl class="mt-3 divide-y divide-border/40 text-sm">
          <div v-for="row in group.rows" :key="row.label" class="flex items-baseline justify-between gap-4 py-2">
            <dt class="min-w-0">
              <span class="text-muted-foreground">{{ row.label }}</span>
              <span v-if="'hint' in row && row.hint" class="block text-[11px] text-muted-foreground/80">{{ row.hint }}</span>
            </dt>
            <dd class="shrink-0 font-mono tabular-nums">{{ row.value }}</dd>
          </div>
        </dl>
      </article>
    </div>
  </section>
</template>
