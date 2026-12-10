<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import StockDetailSidebar from '@/components/stock-detail/StockDetailSidebar.vue'
import TodaySection from '@/components/stock-detail/TodaySection.vue'
import AnalysisSection from '@/components/stock-detail/AnalysisSection.vue'
import HistorySection from '@/components/stock-detail/HistorySection.vue'
import TechnicalSection from '@/components/stock-detail/TechnicalSection.vue'
import FundamentalSection from '@/components/stock-detail/FundamentalSection.vue'
import NewsSection from '@/components/stock-detail/NewsSection.vue'
import InfoSection from '@/components/stock-detail/InfoSection.vue'
import { mockStockDetail, type StockDetailMock } from '@/mocks/market'
import { findStockBySymbol, type Stock } from '@/api/stocks'
import { getTseInstrument, TSE_INS_CODES, type TseInstrument } from '@/api/tse'
import { Button } from '@/components/ui/button'
import { isMarketSyncEvent, useMarketLive } from '@/lib/market-live'
import {
  isStockSection,
  mockDailyHistory,
  type StockDetailData,
  type StockSectionId,
} from '@/lib/stock-detail'

const route = useRoute()
const router = useRouter()
const symbol = computed(() => String(route.params.instrument ?? ''))

const detail = ref<StockDetailData>(fromMock(mockStockDetail(symbol.value), symbol.value))
const loading = ref(false)
const error = ref<string | null>(null)
const { onMarketEvent } = useMarketLive()

const section = computed<StockSectionId>(() => {
  const querySection = route.query.section
  if (typeof querySection === 'string' && isStockSection(querySection)) return querySection
  const metaSection = route.meta.section
  if (typeof metaSection === 'string' && isStockSection(metaSection)) return metaSection
  return 'today'
})

function selectSection(next: StockSectionId) {
  void router.replace({
    query: { ...route.query, section: next === 'today' ? undefined : next },
  })
}

function fromMock(base: StockDetailMock, symbolParam: string): StockDetailData {
  return {
    source: 'mock',
    historySource: 'mock',
    symbolParam,
    ticker: base.symbol,
    localTicker: '',
    isin: symbolParam.startsWith('IRO') ? symbolParam : '',
    insCode: '',
    companyNameFa: '',
    companyNameEn: base.company_name,
    sector: '',
    sectorCode: '',
    industryCode: '',
    board: '',
    boardCode: '',
    marketSegment: base.market_segment,
    tradingStatus: base.trading_status,
    exchangeCode: '',
    companyCode: '',
    issuerIsin: '',
    localSymbolLong: '',
    address: '',
    website: '',
    fiscalYearEnd: '',
    asOf: base.as_of ?? '',
    last: base.last,
    close: base.close,
    open: base.open,
    prevClose: base.prev_close,
    change: base.change,
    changePct: base.change_pct,
    dayLow: base.day_low,
    dayHigh: base.day_high,
    lowerLimit: base.lower_limit,
    upperLimit: base.upper_limit,
    weekLow: base.week_low,
    weekHigh: base.week_high,
    yearLow: base.year_low,
    yearHigh: base.year_high,
    volume: base.volume,
    turnover: base.turnover,
    trades: base.trades,
    sharesOutstanding: base.shares_outstanding,
    baseVolume: base.base_volume,
    freeFloat: base.free_float,
    avgMonthlyVolume: base.avg_monthly_volume,
    eps: base.eps,
    peRatio: base.pe_ratio,
    groupPe: base.group_pe,
    psRatio: base.ps_ratio,
    retailBuyVolume: base.retail_buy_volume,
    institutionalBuyVolume: base.institutional_buy_volume,
    retailBuyCount: base.retail_buy_count,
    institutionalBuyCount: base.institutional_buy_count,
    retailSellVolume: base.retail_sell_volume,
    institutionalSellVolume: base.institutional_sell_volume,
    retailSellCount: base.retail_sell_count,
    institutionalSellCount: base.institutional_sell_count,
    history: mockDailyHistory(symbolParam, base.last),
    bids: base.bids,
    asks: base.asks,
    announcements: base.announcements,
    peers: base.peers
      .filter((peer) => typeof peer.symbol === 'string')
      .map((peer) => ({
        symbol: String(peer.symbol),
        last: Number(peer.last ?? peer.close ?? 0),
        volume: Number(peer.volume ?? 0),
      })),
  }
}

function applyStockIdentity(target: StockDetailData, stock: Stock | null) {
  if (!stock) return
  target.ticker = stock.ticker || stock.local_ticker || target.ticker
  target.localTicker = stock.local_ticker ?? ''
  target.isin = stock.isin || target.isin
  target.insCode = stock.tsetmc_code ?? target.insCode
  target.sectorCode = stock.sector_code ?? ''
  target.boardCode = stock.board_code ?? ''
  target.exchangeCode = stock.exchange_code ?? ''
  target.companyCode = stock.company_code ?? ''
  target.localSymbolLong = stock.local_symbol_long ?? ''
  target.issuerIsin = stock.issuer_isin ?? ''
  target.industryCode = stock.industry_code ?? ''
  target.address = stock.address ?? ''
  target.website = stock.website ?? ''
  target.fiscalYearEnd = stock.fiscal_year_end ?? ''
  if (stock.security_name) {
    target.companyNameFa = target.companyNameFa || stock.security_name
    target.companyNameEn = target.companyNameEn || stock.security_name
  }
  target.marketSegment = stock.market_segment || target.marketSegment
  target.tradingStatus = stock.trading_status || target.tradingStatus
}

function fromTse(t: TseInstrument, stock: Stock | null, base: StockDetailMock, symbolParam: string): StockDetailData {
  const data = fromMock(base, symbolParam)
  data.source = 'tse'
  applyStockIdentity(data, stock)
  data.historySource = 'tse'
  data.ticker = t.ticker || data.ticker
  data.isin = t.isin || data.isin
  data.insCode = t.ins_code || data.insCode
  data.companyNameFa = t.name_fa || data.companyNameFa
  data.companyNameEn = t.name_en || data.companyNameEn
  data.sector = t.sector || data.sector
  data.board = t.board || data.board
  data.marketSegment = t.market_segment || t.board || data.marketSegment
  data.tradingStatus = t.trading_status || data.tradingStatus
  data.sharesOutstanding = t.shares_outstanding || data.sharesOutstanding
  data.baseVolume = t.base_volume || data.baseVolume
  data.eps = t.eps || data.eps
  data.peRatio = t.pe_ratio || data.peRatio
  data.psRatio = t.ps_ratio || data.psRatio
  data.lowerLimit = t.price_min || data.lowerLimit
  data.upperLimit = t.price_max || data.upperLimit
  data.weekLow = t.week_low || data.weekLow
  data.weekHigh = t.week_high || data.weekHigh
  data.yearLow = t.year_low || data.yearLow
  data.yearHigh = t.year_high || data.yearHigh
  data.avgMonthlyVolume = t.avg_monthly_volume || data.avgMonthlyVolume
  data.last = t.last || data.last
  data.close = t.close || data.close
  data.open = t.open || data.open
  data.prevClose = t.prev_close || data.prevClose
  data.dayLow = t.day_low || data.dayLow
  data.dayHigh = t.day_high || data.dayHigh
  data.change = t.change
  data.changePct = t.change_pct
  data.volume = t.volume || data.volume
  data.turnover = t.turnover || data.turnover
  data.trades = t.trades || data.trades
  data.asOf = t.as_of || data.asOf
  data.bids = t.bids
  data.asks = t.asks
  data.peers = []
  // Fields the TSE feed does not publish: clear the sample values seeded by
  // fromMock so sections show "not published" instead of invented numbers.
  data.retailBuyVolume = stock?.retail_buy_volume ?? 0
  data.institutionalBuyVolume = stock?.institutional_buy_volume ?? 0
  data.retailBuyCount = stock?.retail_buy_count ?? 0
  data.institutionalBuyCount = stock?.institutional_buy_count ?? 0
  data.retailSellVolume = stock?.retail_sell_volume ?? 0
  data.institutionalSellVolume = stock?.institutional_sell_volume ?? 0
  data.retailSellCount = stock?.retail_sell_count ?? 0
  data.institutionalSellCount = stock?.institutional_sell_count ?? 0
  data.groupPe = 0
  data.freeFloat = stock?.free_float ?? 0
  if (t.history?.length) {
    data.history = t.history.map((row) => ({
      date: row.date,
      open: row.open,
      high: row.high,
      low: row.low,
      close: row.close,
      last: row.last,
      volume: row.volume,
      turnover: row.turnover,
      trades: row.trades,
    }))
  }
  return data
}

function fromStock(stock: Stock, base: StockDetailMock, symbolParam: string): StockDetailData {
  const data = fromMock(base, symbolParam)
  data.source = 'api'
  applyStockIdentity(data, stock)
  const last = stock.last ?? stock.close ?? base.last
  const close = stock.close ?? last
  const prev = close * 0.97
  data.last = last
  data.close = close
  data.open = stock.open ?? last
  data.prevClose = prev
  data.change = last - prev
  data.changePct = prev ? ((last - prev) / prev) * 100 : 0
  data.trades = stock.trades ?? base.trades
  data.volume = stock.volume ?? base.volume
  data.turnover = stock.turnover ?? base.turnover
  data.lowerLimit = stock.lower_limit ?? base.lower_limit
  data.upperLimit = stock.upper_limit ?? base.upper_limit
  data.sharesOutstanding = stock.shares_outstanding ?? base.shares_outstanding
  data.baseVolume = stock.base_volume ?? base.base_volume
  data.freeFloat = stock.free_float ?? base.free_float
  data.eps = stock.eps ?? base.eps
  data.peRatio = stock.pe_ratio ?? base.pe_ratio
  data.retailBuyVolume = stock.retail_buy_volume ?? base.retail_buy_volume
  data.institutionalBuyVolume = stock.institutional_buy_volume ?? base.institutional_buy_volume
  data.retailBuyCount = stock.retail_buy_count ?? base.retail_buy_count
  data.institutionalBuyCount = stock.institutional_buy_count ?? base.institutional_buy_count
  data.retailSellVolume = stock.retail_sell_volume ?? base.retail_sell_volume
  data.institutionalSellVolume = stock.institutional_sell_volume ?? base.institutional_sell_volume
  data.retailSellCount = stock.retail_sell_count ?? base.retail_sell_count
  data.institutionalSellCount = stock.institutional_sell_count ?? base.institutional_sell_count
  data.asOf = stock.as_of ?? data.asOf
  data.history = mockDailyHistory(symbolParam, last)
  return data
}

async function load() {
  loading.value = true
  error.value = null
  const symbolParam = symbol.value
  const base = mockStockDetail(symbolParam)
  try {
    const stock = await findStockBySymbol(symbolParam).catch(() => null)
    const insCode = stock?.tsetmc_code || TSE_INS_CODES[symbolParam.trim().toLowerCase()]
    if (insCode) {
      try {
        const instrument = await getTseInstrument(insCode)
        detail.value = fromTse(instrument, stock, base, symbolParam)
        return
      } catch (e) {
        detail.value = stock ? fromStock(stock, base, symbolParam) : fromMock(base, symbolParam)
        error.value = e instanceof Error ? `${e.message} — showing fallback data` : 'TSETMC error'
        return
      }
    }
    if (stock) {
      detail.value = fromStock(stock, base, symbolParam)
    } else {
      detail.value = fromMock(base, symbolParam)
      error.value = 'Stock not found in API — showing sample dashboard'
    }
  } catch (e) {
    detail.value = fromMock(base, symbolParam)
    error.value = e instanceof Error ? `${e.message} — showing sample dashboard` : 'API error'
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
      <nav class="flex items-center gap-2 text-sm" aria-label="Breadcrumb">
        <RouterLink class="text-muted-foreground transition-colors hover:text-foreground" to="/stock-market/iran">
          TSE
        </RouterLink>
        <span class="text-border">/</span>
        <span class="font-medium">{{ symbol }}</span>
      </nav>
      <div class="flex items-center gap-4 text-xs">
        <span class="inline-flex items-center gap-1.5 font-mono text-[11px] uppercase tracking-[0.14em]">
          <span
            class="h-1.5 w-1.5 rounded-full"
            :class="detail.source === 'tse' ? 'bg-bid' : 'bg-muted-foreground/50'"
          />
          <span :class="detail.source === 'tse' ? 'text-foreground/70' : 'text-muted-foreground'">
            {{ detail.source === 'tse' ? 'TSETMC' : detail.source === 'api' ? 'API' : 'Sample' }}
          </span>
        </span>
        <span v-if="loading" class="text-muted-foreground">Loading…</span>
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

    <div class="grid items-start gap-4 xl:grid-cols-[13rem_minmax(0,1fr)]">
      <StockDetailSidebar
        :active="section"
        :history-count="detail.history.length"
        :news-count="detail.announcements.length"
        @select="selectSection"
      />
      <div class="min-w-0">
        <TodaySection v-if="section === 'today'" :detail="detail" />
        <AnalysisSection v-else-if="section === 'analysis'" :detail="detail" />
        <HistorySection v-else-if="section === 'history'" :detail="detail" />
        <TechnicalSection v-else-if="section === 'technical'" :detail="detail" />
        <FundamentalSection v-else-if="section === 'fundamental'" :detail="detail" />
        <NewsSection v-else-if="section === 'news'" :detail="detail" />
        <InfoSection v-else :detail="detail" />
      </div>
    </div>
  </div>
</template>
