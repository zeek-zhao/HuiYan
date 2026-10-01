export interface MarketIndex {
  symbol: string;
  name: string;
  value: number;
  change: number;
  changePercent: number;
}

export interface MarketSummary {
  dataStatus: "demo";
  asOf: string;
  indices: MarketIndex[];
  advancers: number;
  decliners: number;
  unchanged: number;
}

export interface Quote {
  symbol: string;
  name: string;
  market: string;
  price: number;
  change: number;
  changePercent: number;
  volume: number;
  dataStatus: "demo";
  asOf: string;
}

export interface QuoteList {
  dataStatus: "demo";
  items: Quote[];
}

export interface PriceSeries {
  symbol: string;
  period: "1d" | "1w" | "1m";
  dataStatus: "demo";
  points: Array<{ time: string; price: number }>;
}

async function request<T>(path: string): Promise<T> {
  const response = await fetch(path, {
    headers: { Accept: "application/json" },
  });
  const payload: unknown = await response.json().catch(() => null);

  if (!response.ok) {
    const errorMessage =
      typeof payload === "object" && payload !== null && "error" in payload
        ? (payload as { error?: { message?: string } }).error?.message
        : undefined;
    throw new Error(errorMessage || `行情服务暂不可用（${response.status}）`);
  }

  return payload as T;
}

export function getMarketSummary() {
  return request<MarketSummary>("/api/v1/market/summary");
}

export function getQuotes(
  query: string,
  sortBy: string,
  sortOrder: "asc" | "desc",
) {
  const parameters = new URLSearchParams({ q: query, sortBy, sortOrder });
  return request<QuoteList>(`/api/v1/stocks?${parameters}`);
}

export function getQuote(symbol: string) {
  return request<Quote>(`/api/v1/stocks/${encodeURIComponent(symbol)}`);
}

export function getSeries(symbol: string, period: PriceSeries["period"]) {
  const parameters = new URLSearchParams({ period });
  return request<PriceSeries>(
    `/api/v1/stocks/${encodeURIComponent(symbol)}/series?${parameters}`,
  );
}
