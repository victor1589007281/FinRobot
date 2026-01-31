// Package datasource provides YFinance API implementation
package datasource

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	yahooFinanceURL = "https://query1.finance.yahoo.com/v8/finance"
	yahooChartURL   = "https://query1.finance.yahoo.com/v8/finance/chart"
)

// YFinanceClient implements data source for Yahoo Finance API
type YFinanceClient struct {
	httpClient *resty.Client
}

// NewYFinanceClient creates a new Yahoo Finance client
func NewYFinanceClient() *YFinanceClient {
	client := resty.New()
	client.SetTimeout(30 * time.Second)
	client.SetHeader("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)")

	return &YFinanceClient{
		httpClient: client,
	}
}

// yahooChartResponse represents the chart API response
type yahooChartResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				Symbol             string  `json:"symbol"`
				Currency           string  `json:"currency"`
				ExchangeName       string  `json:"exchangeName"`
				RegularMarketPrice float64 `json:"regularMarketPrice"`
			} `json:"meta"`
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open   []float64 `json:"open"`
					High   []float64 `json:"high"`
					Low    []float64 `json:"low"`
					Close  []float64 `json:"close"`
					Volume []int64   `json:"volume"`
				} `json:"quote"`
				AdjClose []struct {
					AdjClose []float64 `json:"adjclose"`
				} `json:"adjclose"`
			} `json:"indicators"`
		} `json:"result"`
		Error *struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"error"`
	} `json:"chart"`
}

// GetStockData returns historical stock price data
func (c *YFinanceClient) GetStockData(symbol, startDate, endDate string) (*StockData, error) {
	// Parse dates
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format: %w", err)
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date format: %w", err)
	}

	var result yahooChartResponse
	resp, err := c.httpClient.R().
		SetQueryParam("period1", fmt.Sprintf("%d", start.Unix())).
		SetQueryParam("period2", fmt.Sprintf("%d", end.Unix())).
		SetQueryParam("interval", "1d").
		SetQueryParam("events", "history").
		SetResult(&result).
		Get(yahooChartURL + "/" + symbol)

	if err != nil {
		return nil, fmt.Errorf("failed to get stock data: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	if result.Chart.Error != nil {
		return nil, fmt.Errorf("Yahoo Finance error: %s", result.Chart.Error.Description)
	}

	if len(result.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data found for symbol %s", symbol)
	}

	chartData := result.Chart.Result[0]
	quotes := chartData.Indicators.Quote[0]

	var adjCloses []float64
	if len(chartData.Indicators.AdjClose) > 0 {
		adjCloses = chartData.Indicators.AdjClose[0].AdjClose
	}

	prices := make([]StockPrice, 0, len(chartData.Timestamp))
	for i, ts := range chartData.Timestamp {
		adjClose := quotes.Close[i]
		if i < len(adjCloses) {
			adjClose = adjCloses[i]
		}

		prices = append(prices, StockPrice{
			Date:     time.Unix(ts, 0),
			Open:     quotes.Open[i],
			High:     quotes.High[i],
			Low:      quotes.Low[i],
			Close:    quotes.Close[i],
			Volume:   quotes.Volume[i],
			AdjClose: adjClose,
		})
	}

	return &StockData{
		Symbol: symbol,
		Data:   prices,
	}, nil
}

// GetStockDataFormatted returns formatted stock data as string
func (c *YFinanceClient) GetStockDataFormatted(symbol, startDate, endDate string) (string, error) {
	data, err := c.GetStockData(symbol, startDate, endDate)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("[Stock Data for %s from %s to %s]:\n\n", symbol, startDate, endDate)
	result += "Date       | Open    | High    | Low     | Close   | Volume\n"
	result += "-----------|---------|---------|---------|---------|------------\n"

	for _, p := range data.Data {
		result += fmt.Sprintf("%s | %7.2f | %7.2f | %7.2f | %7.2f | %10d\n",
			p.Date.Format("2006-01-02"), p.Open, p.High, p.Low, p.Close, p.Volume)
	}

	return result, nil
}

// yahooQuoteResponse represents the quote API response
type yahooQuoteResponse struct {
	QuoteResponse struct {
		Result []struct {
			Symbol                     string  `json:"symbol"`
			ShortName                  string  `json:"shortName"`
			LongName                   string  `json:"longName"`
			Currency                   string  `json:"currency"`
			Exchange                   string  `json:"exchange"`
			MarketCap                  float64 `json:"marketCap"`
			TrailingPE                 float64 `json:"trailingPE"`
			ForwardPE                  float64 `json:"forwardPE"`
			PriceToBook                float64 `json:"priceToBook"`
			DividendYield              float64 `json:"dividendYield"`
			FiftyTwoWeekHigh           float64 `json:"fiftyTwoWeekHigh"`
			FiftyTwoWeekLow            float64 `json:"fiftyTwoWeekLow"`
			RegularMarketPrice         float64 `json:"regularMarketPrice"`
			RegularMarketDayHigh       float64 `json:"regularMarketDayHigh"`
			RegularMarketDayLow        float64 `json:"regularMarketDayLow"`
			RegularMarketVolume        int64   `json:"regularMarketVolume"`
			AverageDailyVolume10Day    int64   `json:"averageDailyVolume10Day"`
			AverageDailyVolume3Month   int64   `json:"averageDailyVolume3Month"`
		} `json:"result"`
		Error *struct {
			Code        string `json:"code"`
			Description string `json:"description"`
		} `json:"error"`
	} `json:"quoteResponse"`
}

// GetStockInfo returns detailed stock information
func (c *YFinanceClient) GetStockInfo(symbol string) (*StockInfo, error) {
	var result yahooQuoteResponse

	resp, err := c.httpClient.R().
		SetQueryParam("symbols", symbol).
		SetResult(&result).
		Get(yahooFinanceURL + "/quote")

	if err != nil {
		return nil, fmt.Errorf("failed to get stock info: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	if result.QuoteResponse.Error != nil {
		return nil, fmt.Errorf("Yahoo Finance error: %s", result.QuoteResponse.Error.Description)
	}

	if len(result.QuoteResponse.Result) == 0 {
		return nil, fmt.Errorf("no info found for symbol %s", symbol)
	}

	quote := result.QuoteResponse.Result[0]

	return &StockInfo{
		Symbol:           quote.Symbol,
		ShortName:        quote.ShortName,
		LongName:         quote.LongName,
		Currency:         quote.Currency,
		Exchange:         quote.Exchange,
		MarketCap:        quote.MarketCap,
		PERatio:          quote.TrailingPE,
		ForwardPE:        quote.ForwardPE,
		PriceToBook:      quote.PriceToBook,
		DividendYield:    quote.DividendYield,
		FiftyTwoWeekHigh: quote.FiftyTwoWeekHigh,
		FiftyTwoWeekLow:  quote.FiftyTwoWeekLow,
	}, nil
}

// GetStockInfoFormatted returns formatted stock info as JSON string
func (c *YFinanceClient) GetStockInfoFormatted(symbol string) (string, error) {
	info, err := c.GetStockInfo(symbol)
	if err != nil {
		return "", err
	}

	jsonBytes, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal stock info: %w", err)
	}

	return string(jsonBytes), nil
}

// GetCompanyProfile returns company profile (using stock info)
func (c *YFinanceClient) GetCompanyProfile(symbol string) (*CompanyProfile, error) {
	info, err := c.GetStockInfo(symbol)
	if err != nil {
		return nil, err
	}

	return &CompanyProfile{
		Symbol:             info.Symbol,
		Name:               info.LongName,
		Currency:           info.Currency,
		Exchange:           info.Exchange,
		MarketCapitalization: info.MarketCap,
	}, nil
}

// GetIncomeStatement returns income statement data
// Note: This is a simplified implementation using publicly available data
func (c *YFinanceClient) GetIncomeStatement(symbol string) (*IncomeStatement, error) {
	// Yahoo Finance doesn't provide direct API for financial statements
	// In a real implementation, you might need to scrape or use a different API
	return &IncomeStatement{
		Symbol:     symbol,
		FiscalYear: "TTM",
		// Additional fields would be populated from actual API
		AdditionalMetrics: make(map[string]float64),
	}, nil
}

// GetBalanceSheet returns balance sheet data
func (c *YFinanceClient) GetBalanceSheet(symbol string) (*BalanceSheet, error) {
	return &BalanceSheet{
		Symbol:            symbol,
		FiscalYear:        "TTM",
		AdditionalMetrics: make(map[string]float64),
	}, nil
}

// GetCashFlow returns cash flow data
func (c *YFinanceClient) GetCashFlow(symbol string) (*CashFlow, error) {
	return &CashFlow{
		Symbol:            symbol,
		FiscalYear:        "TTM",
		AdditionalMetrics: make(map[string]float64),
	}, nil
}

// GetAnalystRecommendations returns analyst recommendations
func (c *YFinanceClient) GetAnalystRecommendations(symbol string) (*AnalystRecommendation, error) {
	// This would require additional API calls in a full implementation
	return &AnalystRecommendation{
		Symbol: symbol,
	}, nil
}

// Ensure YFinanceClient implements interfaces
var (
	_ DataSource = (*YFinanceClient)(nil)
)
