<script setup lang="ts">
import {
  Activity,
  ArrowDown,
  ArrowUp,
  ArrowUpRight,
  ChartNoAxesCombined,
  Search,
  Star,
  TrendingUp,
  WifiOff,
} from "@lucide/vue";
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { getMarketSummary, getQuote, getQuotes, getSeries } from "./api/market";
import type { MarketSummary, PriceSeries, Quote } from "./api/market";
import TrendChart from "./components/TrendChart.vue";

const summary = ref<MarketSummary | null>(null);
const quotes = ref<Quote[]>([]);
const selectedQuote = ref<Quote | null>(null);
const series = ref<PriceSeries | null>(null);
const query = ref("");
const activeTab = ref<"market" | "watchlist">("market");
const sortBy = ref("symbol");
const sortOrder = ref<"asc" | "desc">("asc");
const selectedSymbol = ref("");
const chartPeriod = ref<PriceSeries["period"]>("1d");
const loading = ref(true);
const detailLoading = ref(false);
const summaryError = ref("");
const quoteListError = ref("");
const actionError = ref("");
const loadError = computed(
  () => actionError.value || summaryError.value || quoteListError.value,
);
const detailError = ref("");
const searchInput = ref<HTMLInputElement | null>(null);
const watchlist = ref<string[]>(loadWatchlist());

const visibleQuotes = computed(() =>
  activeTab.value === "watchlist"
    ? quotes.value.filter((quote) => watchlist.value.includes(quote.symbol))
    : quotes.value,
);

function loadWatchlist(): string[] {
  try {
    const value: unknown = JSON.parse(
      localStorage.getItem("huiyan-watchlist") || "[]",
    );
    return Array.isArray(value)
      ? value.filter((symbol): symbol is string => typeof symbol === "string")
      : [];
  } catch {
    return [];
  }
}

function persistWatchlist() {
  try {
    localStorage.setItem("huiyan-watchlist", JSON.stringify(watchlist.value));
  } catch {
    actionError.value = "浏览器无法保存自选列表，请检查本地存储设置";
  }
}

function isWatched(symbol: string) {
  return watchlist.value.includes(symbol);
}

function toggleWatchlist(symbol: string) {
  watchlist.value = isWatched(symbol)
    ? watchlist.value.filter((item) => item !== symbol)
    : [...watchlist.value, symbol];
  actionError.value = "";
  persistWatchlist();
}

async function loadSummary() {
  try {
    summary.value = await getMarketSummary();
    summaryError.value = "";
  } catch (error) {
    summaryError.value =
      error instanceof Error ? error.message : "市场摘要加载失败";
  }
}

async function reloadData() {
  await Promise.all([loadSummary(), loadQuotes()]);
}

async function loadQuotes() {
  loading.value = true;
  try {
    const result = await getQuotes(query.value, sortBy.value, sortOrder.value);
    quotes.value = result.items;
    quoteListError.value = "";
    if (
      result.items.length &&
      !result.items.some((quote) => quote.symbol === selectedSymbol.value)
    ) {
      selectedSymbol.value = result.items[0].symbol;
    } else if (!result.items.length) {
      selectedSymbol.value = "";
      selectedQuote.value = null;
      series.value = null;
    }
  } catch (error) {
    quoteListError.value =
      error instanceof Error ? error.message : "行情列表加载失败";
  } finally {
    loading.value = false;
  }
}

async function loadSelectedQuote(
  symbol: string,
  period: PriceSeries["period"],
) {
  detailLoading.value = true;
  detailError.value = "";
  series.value = null;
  try {
    const [quoteResult, seriesResult] = await Promise.all([
      getQuote(symbol),
      getSeries(symbol, period),
    ]);
    if (selectedSymbol.value !== symbol || chartPeriod.value !== period) return;
    selectedQuote.value = quoteResult;
    series.value = seriesResult;
  } catch (error) {
    detailError.value =
      error instanceof Error ? error.message : "标的详情加载失败";
    series.value = null;
  } finally {
    if (selectedSymbol.value === symbol && chartPeriod.value === period)
      detailLoading.value = false;
  }
}

function changeSort(field: string) {
  if (sortBy.value === field) {
    sortOrder.value = sortOrder.value === "asc" ? "desc" : "asc";
  } else {
    sortBy.value = field;
    sortOrder.value = field === "symbol" || field === "name" ? "asc" : "desc";
  }
}

function formatPrice(value: number) {
  return value.toLocaleString("zh-CN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}

function formatSigned(value: number, suffix = "") {
  return `${value > 0 ? "+" : ""}${value.toFixed(2)}${suffix}`;
}

function formatVolume(value: number) {
  return `${(value / 10000).toFixed(1)}万`;
}

function isPositive(value: number) {
  return value >= 0;
}

function focusSearchShortcut(event: KeyboardEvent) {
  const target = event.target;
  if (
    event.key === "/" &&
    !(target instanceof HTMLInputElement) &&
    !(target instanceof HTMLTextAreaElement)
  ) {
    event.preventDefault();
    searchInput.value?.focus();
  }
}

watch(
  [query, sortBy, sortOrder],
  (_, __, onCleanup) => {
    const timer = window.setTimeout(() => void loadQuotes(), 180);
    onCleanup(() => window.clearTimeout(timer));
  },
  { immediate: true },
);

watch([selectedSymbol, chartPeriod], ([symbol, period]) => {
  if (symbol) void loadSelectedQuote(symbol, period);
});

onMounted(() => {
  window.addEventListener("keydown", focusSearchShortcut);
  void loadSummary();
});

onBeforeUnmount(() =>
  window.removeEventListener("keydown", focusSearchShortcut),
);
</script>

<template>
  <div class="app-shell">
    <header class="topbar">
      <a class="brand" href="#top" aria-label="慧眼盯盘首页">
        <span class="brand-mark"
          ><ChartNoAxesCombined :size="20" :stroke-width="2.2"
        /></span>
        <span class="brand-name">慧眼<span>盯盘</span></span>
      </a>

      <nav class="primary-nav" aria-label="主导航">
        <button
          class="nav-item"
          :class="{ active: activeTab === 'market' }"
          type="button"
          @click="activeTab = 'market'"
        >
          市场总览
        </button>
        <button
          class="nav-item"
          :class="{ active: activeTab === 'watchlist' }"
          type="button"
          @click="activeTab = 'watchlist'"
        >
          自选关注
        </button>
      </nav>

      <div class="topbar-status">
        <span class="demo-indicator"><span />演示行情</span>
        <span class="status-divider" />
        <span class="market-session"
          ><Activity :size="14" />样例交易日 09/30</span
        >
      </div>
    </header>

    <main id="top" class="workspace">
      <section class="page-heading">
        <div>
          <div class="eyebrow">
            <span class="eyebrow-line" />A 股市场
            <span class="eyebrow-dot">/</span> 行情终端
          </div>
          <h1>市场观察</h1>
          <p>把关注的变化，放在一处看清。</p>
        </div>
        <div class="session-note">
          <span class="session-label">样例数据时点</span>
          <strong>{{
            summary?.asOf.slice(0, 16).replace("T", " ") || "2026-09-30 15:00"
          }}</strong>
          <span>非实时行情，仅供界面演示</span>
        </div>
      </section>

      <div v-if="loadError" class="error-banner" role="alert">
        <WifiOff :size="17" />
        <span>{{ loadError }}</span>
        <button type="button" @click="void reloadData()">重新加载</button>
      </div>

      <section class="summary-grid" aria-label="市场概况">
        <article class="summary-item summary-primary">
          <div class="summary-label">
            市场涨跌家数 <span class="mini-dot" />
          </div>
          <div class="breadth-counts">
            <strong class="up-text"
              >{{ summary?.advancers ?? "—" }}<small>涨</small></strong
            >
            <span class="breadth-divider" />
            <strong class="down-text"
              >{{ summary?.decliners ?? "—" }}<small>跌</small></strong
            >
            <span class="breadth-divider" />
            <strong>{{ summary?.unchanged ?? "—" }}<small>平</small></strong>
          </div>
          <div class="summary-foot">样例股票涨跌分布</div>
        </article>
        <article class="summary-item">
          <div class="summary-label">关注标的 <Star :size="14" /></div>
          <div class="summary-value">
            {{ watchlist.length }}<small>只</small>
          </div>
          <div class="summary-foot">保存在当前浏览器</div>
        </article>
        <article class="summary-item">
          <div class="summary-label">指数观察 <Activity :size="14" /></div>
          <div class="summary-value">
            {{ summary?.indices.length ?? "—" }}<small>个</small>
          </div>
          <div class="summary-foot">主要市场指数样例</div>
        </article>
        <article class="summary-item summary-note">
          <div class="summary-label">
            数据说明 <span class="status-square" />
          </div>
          <div class="note-title">静态演示数据</div>
          <div class="summary-foot">不代表真实或实时行情</div>
        </article>
      </section>

      <section class="indices-section" aria-label="主要指数">
        <div class="section-kicker">
          <span class="section-index">01</span>主要指数
        </div>
        <div class="indices-track">
          <article
            v-for="index in summary?.indices || []"
            :key="index.symbol"
            class="index-item"
          >
            <span class="index-name">{{ index.name }}</span>
            <strong>{{ formatPrice(index.value) }}</strong>
            <span
              class="index-change"
              :class="isPositive(index.change) ? 'positive' : 'negative'"
            >
              {{ formatSigned(index.change) }}
              <small>{{ formatSigned(index.changePercent, "%") }}</small>
            </span>
          </article>
          <div v-if="!summary" class="index-loading">正在读取样例指数…</div>
        </div>
      </section>

      <div class="content-grid">
        <section class="quotes-panel" aria-labelledby="quotes-title">
          <div class="panel-heading">
            <div>
              <div class="section-kicker">
                <span class="section-index">02</span>行情列表
              </div>
              <h2 id="quotes-title">关注的市场变化</h2>
            </div>
            <div class="table-tools">
              <label class="search-field">
                <Search :size="16" />
                <input
                  ref="searchInput"
                  v-model="query"
                  aria-label="搜索股票代码或名称"
                  placeholder="代码 / 名称"
                  type="search"
                />
              </label>
              <div class="view-tabs" role="tablist" aria-label="行情列表范围">
                <button
                  type="button"
                  role="tab"
                  :aria-selected="activeTab === 'market'"
                  :class="{ selected: activeTab === 'market' }"
                  @click="activeTab = 'market'"
                >
                  全部
                </button>
                <button
                  type="button"
                  role="tab"
                  :aria-selected="activeTab === 'watchlist'"
                  :class="{ selected: activeTab === 'watchlist' }"
                  @click="activeTab = 'watchlist'"
                >
                  自选 {{ watchlist.length }}
                </button>
              </div>
            </div>
          </div>

          <div class="table-scroll">
            <table class="quotes-table">
              <thead>
                <tr>
                  <th scope="col">关注</th>
                  <th scope="col">
                    <button
                      type="button"
                      class="sort-button"
                      @click="changeSort('symbol')"
                    >
                      代码 / 名称 <ArrowDown :size="13" />
                    </button>
                  </th>
                  <th scope="col" class="numeric">
                    <button
                      type="button"
                      class="sort-button"
                      @click="changeSort('price')"
                    >
                      最新价
                      <ArrowDown
                        v-if="sortBy === 'price' && sortOrder === 'asc'"
                        :size="13"
                      /><ArrowUp v-else :size="13" />
                    </button>
                  </th>
                  <th scope="col" class="numeric">
                    <button
                      type="button"
                      class="sort-button"
                      @click="changeSort('changePercent')"
                    >
                      涨跌幅
                      <ArrowDown
                        v-if="sortBy === 'changePercent' && sortOrder === 'asc'"
                        :size="13"
                      /><ArrowUp v-else :size="13" />
                    </button>
                  </th>
                  <th scope="col" class="numeric volume-column">
                    <button
                      type="button"
                      class="sort-button"
                      @click="changeSort('volume')"
                    >
                      成交量
                      <ArrowDown
                        v-if="sortBy === 'volume' && sortOrder === 'asc'"
                        :size="13"
                      /><ArrowUp v-else :size="13" />
                    </button>
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="quote in visibleQuotes"
                  :key="quote.symbol"
                  :class="{ 'row-selected': selectedSymbol === quote.symbol }"
                  tabindex="0"
                  @click="selectedSymbol = quote.symbol"
                  @keydown.enter="selectedSymbol = quote.symbol"
                >
                  <td>
                    <button
                      class="icon-button watch-button"
                      :class="{ watched: isWatched(quote.symbol) }"
                      type="button"
                      :aria-label="
                        isWatched(quote.symbol)
                          ? `移除${quote.name}自选`
                          : `添加${quote.name}自选`
                      "
                      :title="isWatched(quote.symbol) ? '移除自选' : '添加自选'"
                      @click.stop="toggleWatchlist(quote.symbol)"
                    >
                      <Star
                        :size="16"
                        :fill="
                          isWatched(quote.symbol) ? 'currentColor' : 'none'
                        "
                      />
                    </button>
                  </td>
                  <td>
                    <div class="stock-identity">
                      <strong>{{ quote.name }}</strong
                      ><span
                        >{{ quote.symbol }} <i>{{ quote.market }}</i></span
                      >
                    </div>
                  </td>
                  <td class="numeric price-cell">
                    {{ formatPrice(quote.price) }}
                  </td>
                  <td class="numeric">
                    <span
                      class="change-pill"
                      :class="
                        isPositive(quote.changePercent)
                          ? 'positive'
                          : 'negative'
                      "
                      >{{ formatSigned(quote.changePercent, "%") }}</span
                    >
                  </td>
                  <td class="numeric volume-column volume-cell">
                    {{ formatVolume(quote.volume) }}
                  </td>
                </tr>
                <tr v-if="loading && !visibleQuotes.length">
                  <td colspan="5" class="table-state">正在载入演示行情…</td>
                </tr>
                <tr v-else-if="!loading && !visibleQuotes.length">
                  <td colspan="5" class="table-state">
                    {{
                      activeTab === "watchlist" && !query
                        ? "还没有关注标的"
                        : "没有找到匹配的股票"
                    }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <footer class="table-footer">
            <span
              ><span class="footer-pulse" />{{
                visibleQuotes.length
              }}
              个样例标的</span
            ><span>搜索结果 · 演示数据</span>
          </footer>
        </section>

        <aside class="detail-rail" aria-label="标的详情与走势">
          <section class="detail-panel">
            <div class="detail-heading">
              <div>
                <div class="section-kicker">
                  <span class="section-index">03</span>标的详情
                </div>
                <span class="detail-caption">当前选中</span>
              </div>
              <button
                v-if="selectedQuote"
                class="icon-button detail-star"
                type="button"
                :aria-label="
                  isWatched(selectedQuote.symbol) ? '移除自选' : '添加自选'
                "
                :title="
                  isWatched(selectedQuote.symbol) ? '移除自选' : '添加自选'
                "
                @click="toggleWatchlist(selectedQuote.symbol)"
              >
                <Star
                  :size="17"
                  :fill="
                    isWatched(selectedQuote.symbol) ? 'currentColor' : 'none'
                  "
                />
              </button>
            </div>
            <template v-if="selectedQuote">
              <div class="detail-stock-title">
                <div>
                  <h2>{{ selectedQuote.name }}</h2>
                  <span
                    >{{ selectedQuote.symbol }} ·
                    {{ selectedQuote.market }}</span
                  >
                </div>
                <span class="detail-live-tag">样例</span>
              </div>
              <div class="detail-price-line">
                <strong>{{ formatPrice(selectedQuote.price) }}</strong
                ><span
                  :class="
                    isPositive(selectedQuote.changePercent)
                      ? 'positive'
                      : 'negative'
                  "
                  >{{ formatSigned(selectedQuote.change) }} ({{
                    formatSigned(selectedQuote.changePercent, "%")
                  }})</span
                >
              </div>
              <div class="detail-chart-heading">
                <span>价格走势</span><span>单位 · 元</span>
              </div>
              <div class="period-tabs" role="tablist" aria-label="走势周期">
                <button
                  v-for="period in [
                    ['1d', '日'],
                    ['1w', '周'],
                    ['1m', '月'],
                  ] as const"
                  :key="period[0]"
                  type="button"
                  role="tab"
                  :aria-selected="chartPeriod === period[0]"
                  :class="{ selected: chartPeriod === period[0] }"
                  @click="chartPeriod = period[0]"
                >
                  {{ period[1] }}
                </button>
              </div>
              <div v-if="detailLoading && !series" class="chart-state">
                正在载入走势…
              </div>
              <div v-else-if="detailError" class="chart-state chart-error">
                {{ detailError }}
              </div>
              <TrendChart
                v-else
                :series="series"
                :change-percent="selectedQuote.changePercent"
              />
              <div class="quote-facts">
                <div>
                  <span>成交量</span
                  ><strong>{{ formatVolume(selectedQuote.volume) }}</strong>
                </div>
                <div>
                  <span>数据时点</span
                  ><strong>{{ selectedQuote.asOf.slice(11, 16) }}</strong>
                </div>
              </div>
            </template>
            <div v-else class="empty-detail">
              <TrendingUp :size="22" /><span>{{
                detailError || "选择一只股票查看详情"
              }}</span>
            </div>
          </section>

          <section class="rail-note">
            <span class="rail-note-icon"><Activity :size="15" /></span>
            <div>
              <strong>数据来自演示提供器</strong
              ><span>接入真实行情前，请先确认数据授权与服务商配置。</span>
            </div>
            <ArrowUpRight :size="15" />
          </section>
        </aside>
      </div>

      <footer class="workspace-footer">
        <span>慧眼盯盘 <i>·</i> 本地行情工作台</span
        ><span>演示数据仅用于功能展示，不构成投资建议</span>
      </footer>
    </main>
  </div>
</template>
