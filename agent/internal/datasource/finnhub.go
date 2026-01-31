// Package datasource provides FinnHub API implementation
package datasource

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"time"

	"github.com/go-resty/resty/v2"
)

const finnhubBaseURL = "https://finnhub.io/api/v1"

// FinnHubClient implements data source for FinnHub API
type FinnHubClient struct {
	apiKey     string
	httpClient *resty.Client
}

// NewFinnHubClient creates a new FinnHub client
func NewFinnHubClient(apiKey string) *FinnHubClient {
	client := resty.New()
	client.SetBaseURL(finnhubBaseURL)
	client.SetTimeout(30 * time.Second)

	return &FinnHubClient{
		apiKey:     apiKey,
		httpClient: client,
	}
}

// finnhubProfileResponse represents the API response for company profile
type finnhubProfileResponse struct {
	Country            string  `json:"country"`
	Currency           string  `json:"currency"`
	Exchange           string  `json:"exchange"`
	FinnhubIndustry    string  `json:"finnhubIndustry"`
	IPO                string  `json:"ipo"`
	Logo               string  `json:"logo"`
	MarketCapitalization float64 `json:"marketCapitalization"`
	Name               string  `json:"name"`
	ShareOutstanding   float64 `json:"shareOutstanding"`
	Ticker             string  `json:"ticker"`
	WebURL             string  `json:"weburl"`
}

// GetCompanyProfile returns company profile information
func (c *FinnHubClient) GetCompanyProfile(symbol string) (*CompanyProfile, error) {
	var result finnhubProfileResponse

	resp, err := c.httpClient.R().
		SetQueryParam("symbol", symbol).
		SetQueryParam("token", c.apiKey).
		SetResult(&result).
		Get("/stock/profile2")

	if err != nil {
		return nil, fmt.Errorf("failed to get company profile: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	if result.Name == "" {
		return nil, fmt.Errorf("company profile not found for symbol %s", symbol)
	}

	return &CompanyProfile{
		Symbol:             result.Ticker,
		Name:               result.Name,
		Country:            result.Country,
		Currency:           result.Currency,
		Exchange:           result.Exchange,
		Industry:           result.FinnhubIndustry,
		IPO:                result.IPO,
		MarketCapitalization: result.MarketCapitalization,
		ShareOutstanding:   result.ShareOutstanding,
		Logo:               result.Logo,
		WebURL:             result.WebURL,
	}, nil
}

// GetCompanyProfileFormatted returns formatted company profile as string
func (c *FinnHubClient) GetCompanyProfileFormatted(symbol string) (string, error) {
	profile, err := c.GetCompanyProfile(symbol)
	if err != nil {
		return "", err
	}

	formatted := fmt.Sprintf(
		"[Company Introduction]:\n\n%s is a leading entity in the %s sector. "+
			"Incorporated and publicly traded since %s, the company has established its reputation as "+
			"one of the key players in the market. As of today, %s has a market capitalization "+
			"of %.2f in %s, with %.2f shares outstanding.\n\n"+
			"%s operates primarily in the %s, trading under the ticker %s on the %s. "+
			"As a dominant force in the %s space, the company continues to innovate and drive "+
			"progress within the industry.",
		profile.Name, profile.Industry, profile.IPO, profile.Name,
		profile.MarketCapitalization, profile.Currency, profile.ShareOutstanding,
		profile.Name, profile.Country, profile.Symbol, profile.Exchange, profile.Industry,
	)

	return formatted, nil
}

// finnhubNewsResponse represents a news item from FinnHub
type finnhubNewsResponse struct {
	Category string `json:"category"`
	Datetime int64  `json:"datetime"`
	Headline string `json:"headline"`
	ID       int64  `json:"id"`
	Image    string `json:"image"`
	Related  string `json:"related"`
	Source   string `json:"source"`
	Summary  string `json:"summary"`
	URL      string `json:"url"`
}

// GetCompanyNews returns news for a company
func (c *FinnHubClient) GetCompanyNews(symbol, startDate, endDate string, maxNews int) ([]News, error) {
	var result []finnhubNewsResponse

	resp, err := c.httpClient.R().
		SetQueryParam("symbol", symbol).
		SetQueryParam("from", startDate).
		SetQueryParam("to", endDate).
		SetQueryParam("token", c.apiKey).
		SetResult(&result).
		Get("/company-news")

	if err != nil {
		return nil, fmt.Errorf("failed to get company news: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	// Convert to News struct
	news := make([]News, 0, len(result))
	for _, item := range result {
		news = append(news, News{
			Date:     time.Unix(item.Datetime, 0),
			Headline: item.Headline,
			Summary:  item.Summary,
			Source:   item.Source,
			URL:      item.URL,
		})
	}

	// Randomly select if exceeds maxNews
	if len(news) > maxNews {
		rand.Shuffle(len(news), func(i, j int) {
			news[i], news[j] = news[j], news[i]
		})
		news = news[:maxNews]
	}

	// Sort by date
	sort.Slice(news, func(i, j int) bool {
		return news[i].Date.Before(news[j].Date)
	})

	return news, nil
}

// GetCompanyNewsFormatted returns formatted company news as string
func (c *FinnHubClient) GetCompanyNewsFormatted(symbol, startDate, endDate string, maxNews int) (string, error) {
	news, err := c.GetCompanyNews(symbol, startDate, endDate, maxNews)
	if err != nil {
		return "", err
	}

	if len(news) == 0 {
		return fmt.Sprintf("No company news found for symbol %s", symbol), nil
	}

	result := fmt.Sprintf("[Company News for %s]:\n\n", symbol)
	for i, n := range news {
		result += fmt.Sprintf("%d. [%s] %s\n   %s\n\n",
			i+1, n.Date.Format("2006-01-02"), n.Headline, n.Summary)
	}

	return result, nil
}

// finnhubFinancialsResponse represents the API response for basic financials
type finnhubFinancialsResponse struct {
	Metric map[string]interface{} `json:"metric"`
	Series struct {
		Annual    map[string][]finnhubMetricValue `json:"annual"`
		Quarterly map[string][]finnhubMetricValue `json:"quarterly"`
	} `json:"series"`
}

type finnhubMetricValue struct {
	Period string  `json:"period"`
	V      float64 `json:"v"`
}

// GetBasicFinancials returns basic financial metrics
func (c *FinnHubClient) GetBasicFinancials(symbol string) (*BasicFinancials, error) {
	var result finnhubFinancialsResponse

	resp, err := c.httpClient.R().
		SetQueryParam("symbol", symbol).
		SetQueryParam("metric", "all").
		SetQueryParam("token", c.apiKey).
		SetResult(&result).
		Get("/stock/metric")

	if err != nil {
		return nil, fmt.Errorf("failed to get basic financials: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	// Convert metrics to float64 map
	metrics := make(map[string]float64)
	for k, v := range result.Metric {
		if val, ok := v.(float64); ok {
			metrics[k] = val
		}
	}

	// Add latest quarterly values
	for metric, values := range result.Series.Quarterly {
		if len(values) > 0 {
			metrics[metric] = values[0].V
		}
	}

	return &BasicFinancials{
		Symbol:  symbol,
		Metrics: metrics,
	}, nil
}

// GetBasicFinancialsFormatted returns formatted basic financials as JSON string
func (c *FinnHubClient) GetBasicFinancialsFormatted(symbol string) (string, error) {
	financials, err := c.GetBasicFinancials(symbol)
	if err != nil {
		return "", err
	}

	jsonBytes, err := json.MarshalIndent(financials.Metrics, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal financials: %w", err)
	}

	return string(jsonBytes), nil
}

// GetBasicFinancialsHistory returns historical basic financial metrics
func (c *FinnHubClient) GetBasicFinancialsHistory(symbol, freq, startDate, endDate string, selectedColumns []string) (*FinancialMetrics, error) {
	var result finnhubFinancialsResponse

	resp, err := c.httpClient.R().
		SetQueryParam("symbol", symbol).
		SetQueryParam("metric", "all").
		SetQueryParam("token", c.apiKey).
		SetResult(&result).
		Get("/stock/metric")

	if err != nil {
		return nil, fmt.Errorf("failed to get basic financials: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	var seriesData map[string][]finnhubMetricValue
	switch freq {
	case "annual":
		seriesData = result.Series.Annual
	case "quarterly":
		seriesData = result.Series.Quarterly
	default:
		return nil, fmt.Errorf("invalid frequency: %s (use 'annual' or 'quarterly')", freq)
	}

	// Parse dates
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format: %w", err)
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date format: %w", err)
	}

	// Filter and convert
	selectedMap := make(map[string]bool)
	for _, col := range selectedColumns {
		selectedMap[col] = true
	}

	metrics := make(map[string][]YearValue)
	for metric, values := range seriesData {
		// Skip if not in selected columns (and selection is specified)
		if len(selectedColumns) > 0 && !selectedMap[metric] {
			continue
		}

		for _, v := range values {
			periodDate, err := time.Parse("2006-01-02", v.Period)
			if err != nil {
				continue
			}

			if periodDate.After(start) && periodDate.Before(end) || periodDate.Equal(start) || periodDate.Equal(end) {
				year, _ := time.Parse("2006-01-02", v.Period)
				metrics[metric] = append(metrics[metric], YearValue{
					Year:  year.Year(),
					Value: v.V,
				})
			}
		}
	}

	return &FinancialMetrics{
		Symbol:  symbol,
		Metrics: metrics,
	}, nil
}

// Ensure FinnHubClient implements interfaces
var (
	_ DataSource   = (*FinnHubClient)(nil)
	_ NewsSource   = (*FinnHubClient)(nil)
)

// GetStockData is not directly supported by FinnHub in this implementation
// Use YFinanceClient for stock price data
func (c *FinnHubClient) GetStockData(symbol, startDate, endDate string) (*StockData, error) {
	return nil, fmt.Errorf("use YFinanceClient for stock price data")
}

// GetStockInfo is not directly supported by FinnHub in this implementation
func (c *FinnHubClient) GetStockInfo(symbol string) (*StockInfo, error) {
	profile, err := c.GetCompanyProfile(symbol)
	if err != nil {
		return nil, err
	}

	return &StockInfo{
		Symbol:    profile.Symbol,
		ShortName: profile.Name,
		LongName:  profile.Name,
		Currency:  profile.Currency,
		Exchange:  profile.Exchange,
		MarketCap: profile.MarketCapitalization,
	}, nil
}
