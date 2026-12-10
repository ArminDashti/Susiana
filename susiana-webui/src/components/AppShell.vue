<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import {
  ArrowRightLeft,
  Bitcoin,
  ChartCandlestick,
  ChartLine,
  Gem,
  LayoutDashboard,
  LogOut,
  PanelLeftClose,
  PanelLeftOpen,
  Settings,
} from 'lucide-vue-next'
import { getStoredUser, logout } from '@/lib/auth'
import { collectLinks, link, type NavItem } from '@/lib/navigation'
import { buildStockMarketNav } from '@/lib/stock-market'
import { Button } from '@/components/ui/button'
import GlobalSearch, { type SearchItem } from '@/components/GlobalSearch.vue'
import SettingsModal from '@/components/SettingsModal.vue'
import SidebarNavItems from '@/components/SidebarNavItems.vue'
import { useMarketLive } from '@/lib/market-live'

const SIDEBAR_COLLAPSED_KEY = 'susiana.sidebar.collapsed'

const navItems: NavItem[] = [
  link('Dashboard', '/dashboard', LayoutDashboard),
  {
    key: 'stock-market',
    label: 'Stock market',
    icon: ChartCandlestick,
    children: buildStockMarketNav(),
  },
  link('Crypto', '/crypto', Bitcoin),
  link('Commodity', '/commodity', Gem),
  link('Indexes', '/indexes', ChartLine),
  link('FX', '/fx', ArrowRightLeft),
]

const searchItems = computed<SearchItem[]>(() =>
  navItems.flatMap((item) =>
    collectLinks([item]).map((linkItem) => ({
      label: linkItem.label,
      to: linkItem.to,
      group: item.children ? item.label : '',
    })),
  ),
)

const route = useRoute()
const router = useRouter()
const user = computed(() => getStoredUser())

const sidebarCollapsed = ref(localStorage.getItem(SIDEBAR_COLLAPSED_KEY) === 'true')
// Open state per nav node, keyed by group label or nav item key. Unset means "open when it holds the active page".
const openNodes = ref<Record<string, boolean>>({})
const settingsOpen = ref(false)

const { connected: apiLive } = useMarketLive()

function openSettings() {
  settingsOpen.value = true
}

function closeSettings() {
  settingsOpen.value = false
}

watch(sidebarCollapsed, (value) => {
  localStorage.setItem(SIDEBAR_COLLAPSED_KEY, String(value))
})

function onLogout() {
  logout()
  router.push({ name: 'login' })
}

function isActive(to: string): boolean {
  return route.path === to || route.path.startsWith(`${to}/`)
}

function containsActive(items: NavItem[]): boolean {
  return items.some(
    (item) =>
      (item.to !== undefined && isActive(item.to)) ||
      (item.children !== undefined && containsActive(item.children)),
  )
}

function isOpen(key: string, items: NavItem[]): boolean {
  return openNodes.value[key] ?? containsActive(items)
}

function toggleNode(key: string, items: NavItem[]) {
  openNodes.value[key] = !isOpen(key, items)
}

function toggleSidebar() {
  sidebarCollapsed.value = !sidebarCollapsed.value
}

function linkClass(to: string): string {
  return isActive(to) ? 's-nav-link-active' : 's-nav-link'
}

// Marks every folder on the path to the active page as open, so the current page is always visible.
function openActiveBranch(items: NavItem[]): boolean {
  let active = false
  for (const item of items) {
    const childActive = item.children !== undefined && openActiveBranch(item.children)
    const selfActive = item.to !== undefined && isActive(item.to)
    if (childActive) openNodes.value[item.key] = true
    if (childActive || selfActive) active = true
  }
  return active
}

watch(
  () => route.path,
  () => {
    for (const item of navItems) {
      if (item.children && openActiveBranch(item.children)) {
        openNodes.value[item.key] = true
      }
    }
  },
  { immediate: true },
)
</script>

<template>
  <div class="flex h-full min-h-0">
    <aside
      class="flex shrink-0 flex-col border-r border-border/80 bg-sidebar text-sidebar-foreground transition-[width] duration-200"
      :class="sidebarCollapsed ? 'w-14' : 'w-[15.5rem]'"
    >
      <div class="flex items-center gap-3 border-b border-border/70 px-3 py-4">
        <span v-if="!sidebarCollapsed" class="s-brand-mark" aria-hidden="true" />
        <div v-if="!sidebarCollapsed" class="min-w-0 flex-1">
          <RouterLink to="/dashboard" class="block text-[1.05rem] font-semibold tracking-tight">
            Susiana
          </RouterLink>
          <p class="text-[13px] leading-snug text-muted-foreground">Markets, indexes, and flow</p>
        </div>
        <Button
          variant="ghost"
          size="sm"
          class="shrink-0 px-2"
          :class="sidebarCollapsed ? 'mx-auto' : ''"
          :title="sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'"
          :aria-label="sidebarCollapsed ? 'Expand sidebar' : 'Collapse sidebar'"
          @click="toggleSidebar"
        >
          <PanelLeftOpen v-if="sidebarCollapsed" class="h-4 w-4" />
          <PanelLeftClose v-else class="h-4 w-4" />
        </Button>
      </div>

      <nav class="flex-1 overflow-y-auto px-2 py-3">
        <!-- Collapsed: icons only -->
        <template v-if="sidebarCollapsed">
          <RouterLink
            v-for="item in collectLinks(navItems)"
            :key="item.key"
            :to="item.to"
            :title="item.label"
            :aria-label="item.label"
            class="mb-0.5 flex items-center justify-center rounded-md p-2"
            :class="isActive(item.to) ? 'bg-primary/12 text-primary' : 'text-sidebar-foreground/80 hover:bg-foreground/5'"
          >
            <component :is="item.icon" v-if="item.icon" class="h-4 w-4 shrink-0" />
          </RouterLink>
        </template>

        <!-- Expanded: icon + name items, Stock market expands to its exchanges -->
        <SidebarNavItems
          v-else
          :items="navItems"
          :is-open="isOpen"
          :toggle="toggleNode"
          :link-class="linkClass"
        />
      </nav>

      <div
        class="flex gap-1 border-t px-3 py-3"
        :class="sidebarCollapsed ? 'flex-col items-center' : 'items-center justify-between'"
      >
        <div v-if="!sidebarCollapsed" class="min-w-0">
          <p class="truncate text-sm font-medium">{{ user?.display_name ?? 'User' }}</p>
          <p class="truncate text-xs text-muted-foreground">{{ user?.username }}</p>
        </div>
        <div class="flex gap-1">
          <Button variant="ghost" size="sm" class="px-2" title="Settings" @click="openSettings">
            <Settings class="h-4 w-4" />
          </Button>
          <Button variant="ghost" size="sm" class="px-2" title="Log out" @click="onLogout">
            <LogOut class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </aside>
    <main class="s-app-bg min-w-0 flex-1 overflow-auto">
      <header
        class="sticky top-0 z-10 flex flex-wrap items-center justify-between gap-3 border-b border-border/80 bg-background/85 px-5 py-3 backdrop-blur-md sm:px-7"
      >
        <div class="flex min-w-0 items-center gap-3">
          <h1 class="truncate text-lg font-semibold tracking-tight">{{ route.meta.title ?? 'Susiana' }}</h1>
          <span
            class="inline-flex shrink-0 items-center gap-1.5 rounded-md border px-2 py-0.5 font-mono text-[11px]"
            :class="apiLive ? 'border-bid/35 text-bid' : 'border-border text-muted-foreground'"
            :title="apiLive ? 'Live link to API' : 'API stream disconnected'"
          >
            <span
              class="h-1.5 w-1.5 rounded-full"
              :class="apiLive ? 'bg-bid motion-safe:animate-pulse' : 'bg-muted-foreground/45'"
            />
            {{ apiLive ? 'Live' : 'Offline' }}
          </span>
        </div>
        <GlobalSearch :items="searchItems" />
      </header>
      <div class="px-4 py-4 sm:px-6 sm:py-6">
        <slot />
      </div>
    </main>
    <SettingsModal :open="settingsOpen" @close="closeSettings" />
  </div>
</template>
