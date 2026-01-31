package datasource

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFMPClient_GetSECReport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []map[string]interface{}{
			{
				"symbol":          "AAPL",
				"fillingDate":     "2024-02-01",
				"acceptedDate":    "2024-02-01 16:00:00",
				"cik":             "0000320193",
				"type":            "10-K",
				"link":            "https://www.sec.gov/...",
				"finalLink":       "https://www.sec.gov/.../aapl-10k.htm",
				"accessionNumber": "0000320193-24-000006",
			},
			{
				"symbol":          "AAPL",
				"fillingDate":     "2023-02-03",
				"acceptedDate":    "2023-02-03 16:00:00",
				"cik":             "0000320193",
				"type":            "10-K",
				"link":            "https://www.sec.gov/...",
				"finalLink":       "https://www.sec.gov/.../aapl-10k-2023.htm",
				"accessionNumber": "0000320193-23-000006",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewFMPClient("test-key")
	client.httpClient.SetBaseURL(server.URL)

	report, err := client.GetSECReport("AAPL", "2024")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", report.Symbol)
	}

	if report.ReportType != "10-K" {
		t.Errorf("expected report type 10-K, got %s", report.ReportType)
	}
}

func TestFMPClient_GetFinancialMetrics(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []map[string]interface{}{
			{
				"symbol":             "AAPL",
				"date":               "2024-09-30",
				"period":             "FY",
				"revenue":            391035000000.0,
				"costOfRevenue":      214137000000.0,
				"grossProfit":        176898000000.0,
				"grossProfitRatio":   0.4523,
				"operatingIncome":    118658000000.0,
				"operatingIncomeRatio": 0.3034,
				"netIncome":          96995000000.0,
				"netIncomeRatio":     0.2480,
				"eps":                6.13,
				"epsdiluted":         6.11,
				"ebitda":             130541000000.0,
				"ebitdaratio":        0.3339,
			},
			{
				"symbol":             "AAPL",
				"date":               "2023-09-30",
				"period":             "FY",
				"revenue":            383285000000.0,
				"costOfRevenue":      214137000000.0,
				"grossProfit":        169148000000.0,
				"grossProfitRatio":   0.4413,
				"operatingIncome":    114301000000.0,
				"operatingIncomeRatio": 0.2982,
				"netIncome":          96995000000.0,
				"netIncomeRatio":     0.2531,
				"eps":                6.16,
				"epsdiluted":         6.13,
				"ebitda":             125820000000.0,
				"ebitdaratio":        0.3282,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewFMPClient("test-key")
	client.httpClient.SetBaseURL(server.URL)

	metrics, err := client.GetFinancialMetrics("AAPL", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if metrics.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", metrics.Symbol)
	}

	if len(metrics.Metrics) == 0 {
		t.Error("expected non-empty metrics")
	}

	// Check for expected metrics
	if _, ok := metrics.Metrics["Revenue"]; !ok {
		t.Error("expected Revenue metric")
	}

	if _, ok := metrics.Metrics["Gross Margin"]; !ok {
		t.Error("expected Gross Margin metric")
	}

	if _, ok := metrics.Metrics["EPS"]; !ok {
		t.Error("expected EPS metric")
	}
}

func TestFMPClient_GetCompetitorFinancialMetrics(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		response := []map[string]interface{}{
			{
				"symbol":           "AAPL",
				"date":             "2024-09-30",
				"revenue":          391035000000.0,
				"grossProfitRatio": 0.4523,
				"eps":              6.13,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewFMPClient("test-key")
	client.httpClient.SetBaseURL(server.URL)

	metrics, err := client.GetCompetitorFinancialMetrics("AAPL", []string{"MSFT", "GOOGL"}, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if metrics.MainCompany != "AAPL" {
		t.Errorf("expected main company AAPL, got %s", metrics.MainCompany)
	}

	// Should have called API for main company + 2 competitors
	if callCount != 3 {
		t.Errorf("expected 3 API calls, got %d", callCount)
	}
}

func TestFMPClient_GetHistoricalMarketCap(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []map[string]interface{}{
			{
				"symbol":    "AAPL",
				"date":      "2024-01-15",
				"marketCap": 2850000000000.0,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewFMPClient("test-key")
	client.httpClient.SetBaseURL(server.URL)

	marketCap, err := client.GetHistoricalMarketCap("AAPL", "2024-01-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if marketCap != 2850000000000.0 {
		t.Errorf("expected market cap 2850000000000, got %f", marketCap)
	}
}

func TestFMPClient_GetTargetPrice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []map[string]interface{}{
			{
				"symbol":        "AAPL",
				"publishedDate": "2024-01-15",
				"priceTarget":   200.0,
				"analystName":   "John Doe",
			},
			{
				"symbol":        "AAPL",
				"publishedDate": "2024-01-10",
				"priceTarget":   210.0,
				"analystName":   "Jane Smith",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewFMPClient("test-key")
	client.httpClient.SetBaseURL(server.URL)

	avgPrice, err := client.GetTargetPrice("AAPL", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Average of 200 and 210
	expected := 205.0
	if avgPrice != expected {
		t.Errorf("expected average target price %f, got %f", expected, avgPrice)
	}
}

func TestFMPClient_GetHistoricalBVPS(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []map[string]interface{}{
			{
				"symbol":            "AAPL",
				"date":              "2024-01-15",
				"bookValuePerShare": 4.25,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewFMPClient("test-key")
	client.httpClient.SetBaseURL(server.URL)

	bvps, err := client.GetHistoricalBVPS("AAPL", "2024-01-15")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if bvps != 4.25 {
		t.Errorf("expected BVPS 4.25, got %f", bvps)
	}
}

func TestFMPClient_GetSECReport_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return empty array
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]map[string]interface{}{})
	}))
	defer server.Close()

	client := NewFMPClient("test-key")
	client.httpClient.SetBaseURL(server.URL)

	_, err := client.GetSECReport("INVALID", "2024")
	if err == nil {
		t.Error("expected error for not found report")
	}
}
