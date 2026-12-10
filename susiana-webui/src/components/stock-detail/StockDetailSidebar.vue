<script setup lang="ts">
import type { Component } from 'vue'
import {
  CalendarDays,
  ChartCandlestick,
  ChartLine,
  History,
  Info,
  Newspaper,
  Scale,
} from 'lucide-vue-next'
import { STOCK_SECTIONS, type StockSectionId } from '@/lib/stock-detail'

const props = defineProps<{
  active: StockSectionId
  historyCount: number
  newsCount: number
}>()

const emit = defineEmits<{
  select: [section: StockSectionId]
}>()

const ICONS: Record<StockSectionId, Component> = {
  today: CalendarDays,
  analysis: ChartLine,
  history: History,
  technical: ChartCandlestick,
  fundamental: Scale,
  news: Newspaper,
  info: Info,
}

function hint(id: StockSectionId): string {
  if (id === 'history' && props.historyCount > 0) return `${props.historyCount} days`
  if (id === 'news' && props.newsCount > 0) return `${props.newsCount} items`
  return ''
}
</script>

<template>
  <nav
    class="s-panel flex gap-1 overflow-x-auto p-2 xl:sticky xl:top-[4.5rem] xl:flex-col xl:overflow-visible"
    aria-label="Instrument sections"
  >
    <p class="hidden px-2 pb-1 pt-1 text-[11px] uppercase tracking-[0.16em] text-muted-foreground xl:block">
      Sections
    </p>
    <button
      v-for="section in STOCK_SECTIONS"
      :key="section.id"
      type="button"
      class="flex shrink-0 items-center gap-2 rounded-md px-2.5 py-2 text-left text-sm transition-colors xl:w-full"
      :class="
        active === section.id
          ? 's-nav-link-active'
          : 'text-sidebar-foreground/85 hover:bg-foreground/5'
      "
      :aria-current="active === section.id ? 'page' : undefined"
      @click="emit('select', section.id)"
    >
      <component :is="ICONS[section.id]" class="h-4 w-4 shrink-0" />
      <span class="font-medium">{{ section.label }}</span>
      <span v-if="hint(section.id)" class="ml-auto hidden font-mono text-[11px] text-muted-foreground xl:block">
        {{ hint(section.id) }}
      </span>
    </button>
  </nav>
</template>
