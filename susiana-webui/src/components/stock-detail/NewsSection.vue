<script setup lang="ts">
import { computed, ref } from 'vue'
import type { StockDetailData } from '@/lib/stock-detail'

const props = defineProps<{ detail: StockDetailData }>()

const query = ref('')

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  const items = props.detail.announcements
  if (!q) return items
  return items.filter((item) => `${item.date} ${item.title}`.toLowerCase().includes(q))
})
</script>

<template>
  <section class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-[11px] uppercase tracking-[0.16em] text-muted-foreground">News</h2>
        <p class="mt-2 text-sm text-muted-foreground">
          Company announcements on file
          <span v-if="detail.source !== 'tse'">· sample data until the live feed returns this instrument</span>
        </p>
      </div>
      <span class="font-mono text-xs text-muted-foreground">{{ filtered.length }} items</span>
    </div>

    <input
      v-model="query"
      type="search"
      placeholder="Filter announcements…"
      class="s-field h-9 max-w-sm text-sm"
      aria-label="Filter announcements"
    />

    <div class="s-panel overflow-hidden">
      <ul v-if="filtered.length" class="divide-y divide-border/60">
        <li v-for="item in filtered" :key="`${item.date}-${item.title}`" class="flex gap-4 px-4 py-3 text-sm hover:bg-accent/40">
          <span class="w-24 shrink-0 font-mono text-xs tabular-nums text-muted-foreground">{{ item.date }}</span>
          <span class="min-w-0 leading-relaxed">{{ item.title }}</span>
        </li>
      </ul>
      <p v-else class="px-4 py-10 text-center text-sm text-muted-foreground">
        {{ query ? 'No announcements match the filter.' : 'Nothing published for this instrument yet.' }}
      </p>
    </div>

    <p v-if="detail.source === 'tse'" class="text-xs leading-relaxed text-muted-foreground">
      No live news feed is wired to this page yet — announcements above come from the saved sample set.
    </p>
  </section>
</template>
