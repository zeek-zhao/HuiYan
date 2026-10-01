package httpapi

import (
	"encoding/json"
	"net/http"

	"huiyan/internal/market"
)

type healthResponse struct {
	Status string `json:"status"`
}

func NewRouter() http.Handler {
	return NewRouterWithProvider(market.DemoQuoteProvider{})
}

func NewRouterWithProvider(provider market.QuoteProvider) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("GET /api/v1/market/summary", summaryHandler(provider))
	mux.HandleFunc("GET /api/v1/stocks", stocksHandler(provider))
	mux.HandleFunc("GET /api/v1/stocks/{symbol}", stockHandler(provider))
	mux.HandleFunc("GET /api/v1/stocks/{symbol}/series", seriesHandler(provider))
	return mux
}

func healthHandler(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(response).Encode(healthResponse{Status: "ok"}); err != nil {
		http.Error(response, "响应写入失败", http.StatusInternalServerError)
	}
}
