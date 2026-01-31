// +build integration

package integration

import (
	"os"
	"testing"
	"time"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/datasource"
)

func TestFinnHubClient_Integration(t *testing.T) {
	apiKey := os.Getenv("FINNHUB_API_KEY")
	if apiKey == "" {
		t.Skip("FINNHUB_API_KEY not set, skipping integration test")
	}

	client := datasource.NewFinnHubClient(apiKey)

	t.Run("GetCompanyProfile", func(t *testing.T) {
		profile, err := client.GetCompanyProfile("AAPL")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if profile.Symbol != "AAPL" {
			t.Errorf("expected symbol AAPL, got %s", profile.Symbol)
		}

		if profile.Name == "" {
			t.Error("expected non-empty company name")
		}

		t.Logf("Company: %s, Industry: %s", profile.Name, profile.Industry)
	})

	t.Run("GetCompanyNews", func(t *testing.T) {
		endDate := time.Now().Format("2006-01-02")
		startDate := time.Now().AddDate(0, 0, -7).Format("2006-01-02")

		news, err := client.GetCompanyNews("AAPL", startDate, endDate, 5)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(news) == 0 {
			t.Log("Warning: no news returned (may be normal during weekends/holidays)")
		} else {
			t.Logf("Retrieved %d news items", len(news))
			t.Logf("First headline: %s", news[0].Headline)
		}
	})

	t.Run("GetBasicFinancials", func(t *testing.T) {
		financials, err := client.GetBasicFinancials("AAPL")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if financials.Symbol != "AAPL" {
			t.Errorf("expected symbol AAPL, got %s", financials.Symbol)
		}

		if len(financials.Metrics) == 0 {
			t.Error("expected non-empty metrics")
		}

		t.Logf("Retrieved %d metrics", len(financials.Metrics))
	})
}

func TestYFinanceClient_Integration(t *testing.T) {
	client := datasource.NewYFinanceClient()

	t.Run("GetStockData", func(t *testing.T) {
		endDate := time.Now().Format("2006-01-02")
		startDate := time.Now().AddDate(0, -1, 0).Format("2006-01-02")

		stockData, err := client.GetStockData("AAPL", startDate, endDate)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if stockData.Symbol != "AAPL" {
			t.Errorf("expected symbol AAPL, got %s", stockData.Symbol)
		}

		if len(stockData.Data) == 0 {
			t.Error("expected non-empty data")
		}

		t.Logf("Retrieved %d data points", len(stockData.Data))
		if len(stockData.Data) > 0 {
			t.Logf("Latest close: %.2f", stockData.Data[len(stockData.Data)-1].Close)
		}
	})

	t.Run("GetStockInfo", func(t *testing.T) {
		info, err := client.GetStockInfo("MSFT")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if info.Symbol != "MSFT" {
			t.Errorf("expected symbol MSFT, got %s", info.Symbol)
		}

		t.Logf("Company: %s, PE: %.2f", info.ShortName, info.PERatio)
	})

	t.Run("GetIncomeStatement", func(t *testing.T) {
		stmt, err := client.GetIncomeStatement("GOOGL")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if stmt.Symbol != "GOOGL" {
			t.Errorf("expected symbol GOOGL, got %s", stmt.Symbol)
		}

		t.Logf("Retrieved income statement with %d periods", len(stmt.Data))
	})
}

func TestFMPClient_Integration(t *testing.T) {
	apiKey := os.Getenv("FMP_API_KEY")
	if apiKey == "" {
		t.Skip("FMP_API_KEY not set, skipping integration test")
	}

	client := datasource.NewFMPClient(apiKey)

	t.Run("GetSECReport", func(t *testing.T) {
		report, err := client.GetSECReport("AAPL", "2023")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if report.Symbol != "AAPL" {
			t.Errorf("expected symbol AAPL, got %s", report.Symbol)
		}

		if report.ReportType != "10-K" {
			t.Errorf("expected report type 10-K, got %s", report.ReportType)
		}

		t.Logf("Report date: %s, Link: %s", report.FilingDate, report.Link)
	})

	t.Run("GetFinancialMetrics", func(t *testing.T) {
		metrics, err := client.GetFinancialMetrics("AAPL", 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if metrics.Symbol != "AAPL" {
			t.Errorf("expected symbol AAPL, got %s", metrics.Symbol)
		}

		if len(metrics.Metrics) == 0 {
			t.Error("expected non-empty metrics")
		}

		t.Logf("Retrieved %d metric categories", len(metrics.Metrics))
	})

	t.Run("GetHistoricalMarketCap", func(t *testing.T) {
		date := time.Now().AddDate(0, -6, 0).Format("2006-01-02")
		
		marketCap, err := client.GetHistoricalMarketCap("MSFT", date)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if marketCap <= 0 {
			t.Error("expected positive market cap")
		}

		t.Logf("Historical market cap: %.2f billion", marketCap/1e9)
	})

	t.Run("GetTargetPrice", func(t *testing.T) {
		avgPrice, err := client.GetTargetPrice("AAPL", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if avgPrice <= 0 {
			t.Error("expected positive target price")
		}

		t.Logf("Average target price: %.2f", avgPrice)
	})
}
