package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"huiyan/internal/market"
)

type stocksResponse struct {
	DataStatus string         `json:"dataStatus"`
	Items      []market.Quote `json:"items"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

func summaryHandler(provider market.QuoteProvider) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		writeJSON(response, http.StatusOK, provider.Summary(request.Context()))
	}
}

func stocksHandler(provider market.QuoteProvider) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		query := strings.TrimSpace(request.URL.Query().Get("q"))
		if len([]rune(query)) > 50 {
			writeAPIError(response, http.StatusBadRequest, "invalid_query", "搜索内容不能超过 50 个字符")
			return
		}

		sortBy := request.URL.Query().Get("sortBy")
		if sortBy == "" {
			sortBy = "symbol"
		}
		if sortBy != "symbol" && sortBy != "name" && sortBy != "price" && sortBy != "changePercent" && sortBy != "volume" {
			writeAPIError(response, http.StatusBadRequest, "invalid_sort", "不支持该排序字段")
			return
		}

		sortOrder := request.URL.Query().Get("sortOrder")
		if sortOrder == "" {
			sortOrder = "asc"
		}
		if sortOrder != "asc" && sortOrder != "desc" {
			writeAPIError(response, http.StatusBadRequest, "invalid_sort_order", "排序方向只能是 asc 或 desc")
			return
		}

		writeJSON(response, http.StatusOK, stocksResponse{
			DataStatus: "demo",
			Items:      provider.List(request.Context(), query, sortBy, sortOrder),
		})
	}
}

func stockHandler(provider market.QuoteProvider) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		quote, found := provider.Get(request.Context(), request.PathValue("symbol"))
		if !found {
			writeAPIError(response, http.StatusNotFound, "stock_not_found", "未找到该股票")
			return
		}
		writeJSON(response, http.StatusOK, quote)
	}
}

func seriesHandler(provider market.QuoteProvider) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		symbol := request.PathValue("symbol")
		if _, found := provider.Get(request.Context(), symbol); !found {
			writeAPIError(response, http.StatusNotFound, "stock_not_found", "未找到该股票")
			return
		}

		period := request.URL.Query().Get("period")
		if period == "" {
			period = "1d"
		}
		series, err := provider.Series(request.Context(), symbol, period)
		if errors.Is(err, market.ErrInvalidPeriod) {
			writeAPIError(response, http.StatusBadRequest, "invalid_period", "周期只能是 1d、1w 或 1m")
			return
		}
		if err != nil {
			writeAPIError(response, http.StatusInternalServerError, "series_unavailable", "暂时无法获取走势数据")
			return
		}
		writeJSON(response, http.StatusOK, series)
	}
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.WriteHeader(status)
	if err := json.NewEncoder(response).Encode(value); err != nil {
		return
	}
}

func writeAPIError(response http.ResponseWriter, status int, code, message string) {
	writeJSON(response, status, errorResponse{Error: apiError{Code: code, Message: message}})
}
