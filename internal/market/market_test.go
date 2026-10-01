package market

import (
	"context"
	"errors"
	"testing"
)

func TestListFiltersByCodeOrName(t *testing.T) {
	provider := DemoQuoteProvider{}
	quotes := provider.List(context.Background(), "  茅台 ", "symbol", "asc")
	if len(quotes) != 1 || quotes[0].Symbol != "600519" {
		t.Fatalf("quotes = %#v, sample name = %q, want only 600519", quotes, demoQuotes[0].Name)
	}
	quotes = provider.List(context.Background(), "000001", "symbol", "asc")
	if len(quotes) != 1 || quotes[0].Name != "平安银行" {
		t.Fatalf("quotes = %#v, want 平安银行", quotes)
	}
}

func TestListSortsOnlyKnownFields(t *testing.T) {
	provider := DemoQuoteProvider{}
	quotes := provider.List(context.Background(), "", "changePercent", "desc")
	if quotes[0].Symbol != "300750" {
		t.Fatalf("first quote = %s, want 300750", quotes[0].Symbol)
	}
	quotes = provider.List(context.Background(), "", "unknown", "asc")
	if quotes[0].Symbol != "000001" {
		t.Fatalf("unknown sort field should use symbol, got %s", quotes[0].Symbol)
	}
}

func TestSeriesRejectsUnsupportedPeriod(t *testing.T) {
	_, err := (DemoQuoteProvider{}).Series(context.Background(), "600519", "5y")
	if !errors.Is(err, ErrInvalidPeriod) {
		t.Fatalf("error = %v, want ErrInvalidPeriod", err)
	}
}

func TestDemoDataIsExplicitlyMarked(t *testing.T) {
	quote, ok := (DemoQuoteProvider{}).Get(context.Background(), "600519")
	if !ok || quote.DataStatus != "demo" {
		t.Fatalf("quote = %#v, found = %t, want demo data", quote, ok)
	}
}
