import { Building2, Flag, TrendingUp } from 'lucide-vue-next'
import { link, type NavItem } from '@/lib/navigation'

export const STOCK_MARKETS = [
  { label: 'Iran', slug: 'iran', icon: Flag },
  { label: 'Nasdaq', slug: 'nasdaq', icon: TrendingUp },
  { label: 'NYSE', slug: 'nyse', icon: Building2 },
]

export function countryPath(slug: string): string {
  return `/stock-market/${slug}`
}

export function buildStockMarketNav(): NavItem[] {
  return STOCK_MARKETS.map((market) => link(market.label, countryPath(market.slug), market.icon))
}
