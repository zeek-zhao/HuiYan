package market

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

var ErrInvalidPeriod = errors.New("unsupported chart period")

type Quote struct {
	Symbol        string  `json:"symbol"`
	Name          string  `json:"name"`
	Market        string  `json:"market"`
	Price         float64 `json:"price"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"changePercent"`
	Volume        int64   `json:"volume"`
	DataStatus    string  `json:"dataStatus"`
	AsOf          string  `json:"asOf"`
}

type MarketIndex struct {
	Symbol        string  `json:"symbol"`
	Name          string  `json:"name"`
	Value         float64 `json:"value"`
	Change        float64 `json:"change"`
	ChangePercent float64 `json:"changePercent"`
}

type Summary struct {
	DataStatus string        `json:"dataStatus"`
	AsOf       string        `json:"asOf"`
	Indices    []MarketIndex `json:"indices"`
	Advancers  int           `json:"advancers"`
	Decliners  int           `json:"decliners"`
	Unchanged  int           `json:"unchanged"`
}

type DataPoint struct {
	Time  string  `json:"time"`
	Price float64 `json:"price"`
}

type Series struct {
	Symbol     string      `json:"symbol"`
	Period     string      `json:"period"`
	DataStatus string      `json:"dataStatus"`
	Points     []DataPoint `json:"points"`
}

type QuoteProvider interface {
	Summary(context.Context) Summary
	List(context.Context, string, string, string) []Quote
	Get(context.Context, string) (Quote, bool)
	Series(context.Context, string, string) (Series, error)
}

type DemoQuoteProvider struct{}

const demoAsOf = "2026-09-30T15:00:00+08:00"

var demoQuotes = []Quote{
	{Symbol: "600519", Name: "贵州茅台", Market: "沪市主板", Price: 1488.00, Change: 18.40, ChangePercent: 1.25, Volume: 28400, DataStatus: "demo", AsOf: demoAsOf},
	{Symbol: "000001", Name: "平安银行", Market: "深市主板", Price: 12.86, Change: -0.17, ChangePercent: -1.30, Volume: 1832000, DataStatus: "demo", AsOf: demoAsOf},
	{Symbol: "300750", Name: "宁德时代", Market: "创业板", Price: 268.40, Change: 5.20, ChangePercent: 1.98, Volume: 456700, DataStatus: "demo", AsOf: demoAsOf},
	{Symbol: "601318", Name: "中国平安", Market: "沪市主板", Price: 52.18, Change: 0.62, ChangePercent: 1.20, Volume: 692300, DataStatus: "demo", AsOf: demoAsOf},
	{Symbol: "002594", Name: "比亚迪", Market: "深市主板", Price: 322.60, Change: -3.40, ChangePercent: -1.04, Volume: 317900, DataStatus: "demo", AsOf: demoAsOf},
	{Symbol: "000858", Name: "五粮液", Market: "深市主板", Price: 126.74, Change: 0, ChangePercent: 0, Volume: 205600, DataStatus: "demo", AsOf: demoAsOf},
}

func (DemoQuoteProvider) Summary(context.Context) Summary {
	return Summary{
		DataStatus: "demo",
		AsOf:       demoAsOf,
		Indices: []MarketIndex{
			{Symbol: "000001", Name: "上证指数", Value: 3892.42, Change: 18.63, ChangePercent: 0.48},
			{Symbol: "399001", Name: "深证成指", Value: 12408.16, Change: -35.20, ChangePercent: -0.28},
			{Symbol: "399006", Name: "创业板指", Value: 2864.08, Change: 21.46, ChangePercent: 0.75},
			{Symbol: "000300", Name: "沪深300", Value: 4618.35, Change: 12.84, ChangePercent: 0.28},
		},
		Advancers: 3,
		Decliners: 2,
		Unchanged: 1,
	}
}

func (DemoQuoteProvider) List(_ context.Context, query, sortBy, sortOrder string) []Quote {
	query = strings.ToLower(strings.TrimSpace(query))
	quotes := make([]Quote, 0, len(demoQuotes))
	for _, quote := range demoQuotes {
		if query == "" || strings.Contains(strings.ToLower(quote.Symbol+quote.Name), query) {
			quotes = append(quotes, quote)
		}
	}

	less := func(left, right Quote) bool {
		switch sortBy {
		case "name":
			return left.Name < right.Name
		case "price":
			return left.Price < right.Price
		case "changePercent":
			return left.ChangePercent < right.ChangePercent
		case "volume":
			return left.Volume < right.Volume
		default:
			return left.Symbol < right.Symbol
		}
	}
	sort.Slice(quotes, func(left, right int) bool {
		if sortOrder == "desc" {
			return less(quotes[right], quotes[left])
		}
		return less(quotes[left], quotes[right])
	})
	return quotes
}

func (DemoQuoteProvider) Get(_ context.Context, symbol string) (Quote, bool) {
	for _, quote := range demoQuotes {
		if quote.Symbol == symbol {
			return quote, true
		}
	}
	return Quote{}, false
}

func (provider DemoQuoteProvider) Series(ctx context.Context, symbol, period string) (Series, error) {
	quote, ok := provider.Get(ctx, symbol)
	if !ok {
		return Series{}, fmt.Errorf("unknown symbol %s", symbol)
	}
	if period != "1d" && period != "1w" && period != "1m" {
		return Series{}, ErrInvalidPeriod
	}

	labels := map[string][]string{
		"1d": {"09:30", "10:00", "10:30", "11:00", "11:30", "13:00", "13:30", "14:00", "14:30", "15:00"},
		"1w": {"09/24", "09/25", "09/26", "09/27", "09/28", "09/29", "09/30"},
		"1m": {"09/03", "09/06", "09/09", "09/12", "09/15", "09/18", "09/21", "09/24", "09/27", "09/30"},
	}
	steps := []float64{-0.006, -0.002, 0.001, 0.004, 0.002, -0.001, 0.003, 0.005, 0.002, 0}
	points := make([]DataPoint, 0, len(labels[period]))
	price := quote.Price * (1 - quote.ChangePercent/100)
	for index, label := range labels[period] {
		price *= 1 + steps[index%len(steps)]
		points = append(points, DataPoint{Time: label, Price: price})
	}
	points[len(points)-1].Price = quote.Price
	return Series{Symbol: symbol, Period: period, DataStatus: "demo", Points: points}, nil
}
