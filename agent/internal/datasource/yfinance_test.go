package datasource

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestYFinanceClient_GetStockData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"chart": map[string]interface{}{
				"result": []map[string]interface{}{
					{
						"meta": map[string]interface{}{
							"symbol":             "AAPL",
							"currency":           "USD",
							"exchangeName":       "NASDAQ",
							"regularMarketPrice": 175.50,
						},
						"timestamp": []int64{
							time.Now().Add(-48 * time.Hour).Unix(),
							time.Now().Add(-24 * time.Hour).Unix(),
							time.Now().Unix(),
						},
						"indicators": map[string]interface{}{
							"quote": []map[string]interface{}{
								{
									"open":   []float64{170.0, 172.0, 174.0},
									"high":   []float64{175.0, 176.0, 178.0},
									"low":    []float64{169.0, 171.0, 173.0},
									"close":  []float64{173.0, 175.0, 176.0},
									"volume": []int64{50000000, 48000000, 52000000},
								},
							},
							"adjclose": []map[string]interface{}{
								{
									"adjclose": []float64{173.0, 175.0, 176.0},
								},
							},
						},
					},
				},
				"error": nil,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewYFinanceClient()
	client.httpClient.SetBaseURL(server.URL)

	stockData, err := client.GetStockData("AAPL", "2024-01-01", "2024-01-31")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if stockData.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", stockData.Symbol)
	}

	if len(stockData.Data) != 3 {
		t.Errorf("expected 3 data points, got %d", len(stockData.Data))
	}

	// Verify first data point
	if stockData.Data[0].Open != 170.0 {
		t.Errorf("expected open 170.0, got %f", stockData.Data[0].Open)
	}

	if stockData.Data[0].Close != 173.0 {
		t.Errorf("expected close 173.0, got %f", stockData.Data[0].Close)
	}
}

func TestYFinanceClient_GetStockInfo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"quoteResponse": map[string]interface{}{
				"result": []map[string]interface{}{
					{
						"symbol":           "AAPL",
						"shortName":        "Apple Inc.",
						"longName":         "Apple Inc.",
						"currency":         "USD",
						"exchange":         "NASDAQ",
						"marketCap":        2800000000000.0,
						"trailingPE":       28.5,
						"forwardPE":        25.0,
						"priceToBook":      45.0,
						"dividendYield":    0.005,
						"fiftyTwoWeekHigh": 199.62,
						"fiftyTwoWeekLow":  124.17,
					},
				},
				"error": nil,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewYFinanceClient()
	client.httpClient.SetBaseURL(server.URL)

	stockInfo, err := client.GetStockInfo("AAPL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if stockInfo.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", stockInfo.Symbol)
	}

	if stockInfo.ShortName != "Apple Inc." {
		t.Errorf("expected short name 'Apple Inc.', got %s", stockInfo.ShortName)
	}

	if stockInfo.PERatio != 28.5 {
		t.Errorf("expected PE ratio 28.5, got %f", stockInfo.PERatio)
	}

	if stockInfo.FiftyTwoWeekHigh != 199.62 {
		t.Errorf("expected 52 week high 199.62, got %f", stockInfo.FiftyTwoWeekHigh)
	}
}

func TestYFinanceClient_GetStockData_InvalidDateFormat(t *testing.T) {
	client := NewYFinanceClient()

	_, err := client.GetStockData("AAPL", "invalid-date", "2024-01-31")
	if err == nil {
		t.Error("expected error for invalid start date format")
	}

	_, err = client.GetStockData("AAPL", "2024-01-01", "invalid-date")
	if err == nil {
		t.Error("expected error for invalid end date format")
	}
}

func TestYFinanceClient_GetStockDataFormatted(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"chart": map[string]interface{}{
				"result": []map[string]interface{}{
					{
						"meta": map[string]interface{}{
							"symbol": "AAPL",
						},
						"timestamp": []int64{time.Now().Unix()},
						"indicators": map[string]interface{}{
							"quote": []map[string]interface{}{
								{
									"open":   []float64{170.0},
									"high":   []float64{175.0},
									"low":    []float64{169.0},
									"close":  []float64{173.0},
									"volume": []int64{50000000},
								},
							},
							"adjclose": []map[string]interface{}{
								{"adjclose": []float64{173.0}},
							},
						},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewYFinanceClient()
	client.httpClient.SetBaseURL(server.URL)

	formatted, err := client.GetStockDataFormatted("AAPL", "2024-01-01", "2024-01-31")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if formatted == "" {
		t.Error("expected non-empty formatted string")
	}

	// Check that it contains expected headers
	if !contains(formatted, "Date") {
		t.Error("expected formatted string to contain 'Date'")
	}

	if !contains(formatted, "Close") {
		t.Error("expected formatted string to contain 'Close'")
	}
}

func TestYFinanceClient_GetStockInfo_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"quoteResponse": map[string]interface{}{
				"result": []map[string]interface{}{},
				"error":  nil,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewYFinanceClient()
	client.httpClient.SetBaseURL(server.URL)

	_, err := client.GetStockInfo("INVALID")
	if err == nil {
		t.Error("expected error for invalid symbol")
	}
}

func TestYFinanceClient_GetIncomeStatement(t *testing.T) {
	client := NewYFinanceClient()

	stmt, err := client.GetIncomeStatement("AAPL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if stmt.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", stmt.Symbol)
	}
}

func TestYFinanceClient_GetBalanceSheet(t *testing.T) {
	client := NewYFinanceClient()

	sheet, err := client.GetBalanceSheet("AAPL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if sheet.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", sheet.Symbol)
	}
}

func TestYFinanceClient_GetCashFlow(t *testing.T) {
	client := NewYFinanceClient()

	cf, err := client.GetCashFlow("AAPL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cf.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", cf.Symbol)
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
