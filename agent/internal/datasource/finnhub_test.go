package datasource

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFinnHubClient_GetCompanyProfile(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stock/profile2" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		symbol := r.URL.Query().Get("symbol")
		if symbol != "AAPL" {
			t.Errorf("unexpected symbol: %s", symbol)
		}

		response := map[string]interface{}{
			"country":            "US",
			"currency":           "USD",
			"exchange":           "NASDAQ",
			"finnhubIndustry":    "Technology",
			"ipo":                "1980-12-12",
			"logo":               "https://example.com/logo.png",
			"marketCapitalization": 2500000.0,
			"name":               "Apple Inc",
			"shareOutstanding":   16000.0,
			"ticker":             "AAPL",
			"weburl":             "https://apple.com",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create client with mock server
	client := &FinnHubClient{
		apiKey:     "test-key",
		httpClient: createTestClient(server.URL),
	}

	profile, err := client.GetCompanyProfile("AAPL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.Symbol != "AAPL" {
		t.Errorf("expected symbol AAPL, got %s", profile.Symbol)
	}

	if profile.Name != "Apple Inc" {
		t.Errorf("expected name 'Apple Inc', got %s", profile.Name)
	}

	if profile.Industry != "Technology" {
		t.Errorf("expected industry 'Technology', got %s", profile.Industry)
	}
}

func TestFinnHubClient_GetCompanyProfileFormatted(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"country":            "US",
			"currency":           "USD",
			"exchange":           "NASDAQ",
			"finnhubIndustry":    "Technology",
			"ipo":                "1980-12-12",
			"marketCapitalization": 2500000.0,
			"name":               "Apple Inc",
			"shareOutstanding":   16000.0,
			"ticker":             "AAPL",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := &FinnHubClient{
		apiKey:     "test-key",
		httpClient: createTestClient(server.URL),
	}

	formatted, err := client.GetCompanyProfileFormatted("AAPL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if formatted == "" {
		t.Error("expected non-empty formatted string")
	}

	if len(formatted) < 100 {
		t.Error("formatted string seems too short")
	}
}

func TestFinnHubClient_GetCompanyNews(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/company-news" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		response := []map[string]interface{}{
			{
				"category": "company",
				"datetime": time.Now().Unix(),
				"headline": "Test News Headline 1",
				"id":       1,
				"source":   "Reuters",
				"summary":  "This is a test news summary 1",
				"url":      "https://example.com/news1",
			},
			{
				"category": "company",
				"datetime": time.Now().Add(-time.Hour).Unix(),
				"headline": "Test News Headline 2",
				"id":       2,
				"source":   "Bloomberg",
				"summary":  "This is a test news summary 2",
				"url":      "https://example.com/news2",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := &FinnHubClient{
		apiKey:     "test-key",
		httpClient: createTestClient(server.URL),
	}

	news, err := client.GetCompanyNews("AAPL", "2024-01-01", "2024-01-31", 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(news) != 2 {
		t.Errorf("expected 2 news items, got %d", len(news))
	}

	if news[0].Headline == "" {
		t.Error("expected non-empty headline")
	}
}

func TestFinnHubClient_GetCompanyNews_MaxLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return more news than maxNews
		response := make([]map[string]interface{}, 20)
		for i := 0; i < 20; i++ {
			response[i] = map[string]interface{}{
				"category": "company",
				"datetime": time.Now().Add(-time.Duration(i) * time.Hour).Unix(),
				"headline": "Test News Headline",
				"id":       i,
				"source":   "Test",
				"summary":  "Test summary",
				"url":      "https://example.com",
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := &FinnHubClient{
		apiKey:     "test-key",
		httpClient: createTestClient(server.URL),
	}

	news, err := client.GetCompanyNews("AAPL", "2024-01-01", "2024-01-31", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(news) != 5 {
		t.Errorf("expected 5 news items (limited), got %d", len(news))
	}
}

func TestFinnHubClient_GetBasicFinancials(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stock/metric" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		response := map[string]interface{}{
			"metric": map[string]interface{}{
				"marketCapitalization": 2500000.0,
				"peRatio":              25.5,
				"52WeekHigh":           180.0,
				"52WeekLow":            120.0,
			},
			"series": map[string]interface{}{
				"annual":    map[string]interface{}{},
				"quarterly": map[string]interface{}{},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := &FinnHubClient{
		apiKey:     "test-key",
		httpClient: createTestClient(server.URL),
	}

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

	if financials.Metrics["marketCapitalization"] != 2500000.0 {
		t.Errorf("unexpected market cap: %f", financials.Metrics["marketCapitalization"])
	}
}

func TestFinnHubClient_GetCompanyProfile_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return empty response for unknown symbol
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{})
	}))
	defer server.Close()

	client := &FinnHubClient{
		apiKey:     "test-key",
		httpClient: createTestClient(server.URL),
	}

	_, err := client.GetCompanyProfile("INVALID")
	if err == nil {
		t.Error("expected error for invalid symbol")
	}
}

// Helper function to create test client
func createTestClient(baseURL string) *resty.Client {
	client := resty.New()
	client.SetBaseURL(baseURL)
	client.SetTimeout(5 * time.Second)
	return client
}
