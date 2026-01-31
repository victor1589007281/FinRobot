// Package datasource provides Financial Modeling Prep API implementation
package datasource

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

const fmpBaseURL = "https://financialmodelingprep.com/api"

// FMPClient implements data source for Financial Modeling Prep API
type FMPClient struct {
	apiKey     string
	httpClient *resty.Client
}

// NewFMPClient creates a new FMP client
func NewFMPClient(apiKey string) *FMPClient {
	client := resty.New()
	client.SetBaseURL(fmpBaseURL)
	client.SetTimeout(30 * time.Second)

	return &FMPClient{
		apiKey:     apiKey,
		httpClient: client,
	}
}

// fmpFilingResponse represents an SEC filing from FMP
type fmpFilingResponse struct {
	Symbol          string `json:"symbol"`
	FillingDate     string `json:"fillingDate"`
	AcceptedDate    string `json:"acceptedDate"`
	CIK             string `json:"cik"`
	Type            string `json:"type"`
	Link            string `json:"link"`
	FinalLink       string `json:"finalLink"`
	AccessionNumber string `json:"accessionNumber"`
}

// GetSECReport returns SEC report information
func (c *FMPClient) GetSECReport(symbol, year string) (*SECReport, error) {
	var result []fmpFilingResponse

	resp, err := c.httpClient.R().
		SetQueryParam("apikey", c.apiKey).
		SetQueryParam("type", "10-K").
		SetResult(&result).
		Get(fmt.Sprintf("/v3/sec_filings/%s", symbol))

	if err != nil {
		return nil, fmt.Errorf("failed to get SEC filings: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	// Find the filing for the requested year
	for _, filing := range result {
		filingDate, err := time.Parse("2006-01-02", filing.FillingDate)
		if err != nil {
			continue
		}

		if fmt.Sprintf("%d", filingDate.Year()) == year || 
		   fmt.Sprintf("%d", filingDate.Year()-1) == year {
			return &SECReport{
				Symbol:          filing.Symbol,
				FilingDate:      filingDate,
				ReportType:      filing.Type,
				URL:             filing.FinalLink,
				AccessionNumber: filing.AccessionNumber,
			}, nil
		}
	}

	return nil, fmt.Errorf("10-K report not found for %s in year %s", symbol, year)
}

// GetSECReportFormatted returns formatted SEC report info
func (c *FMPClient) GetSECReportFormatted(symbol, year string) (string, error) {
	report, err := c.GetSECReport(symbol, year)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"[SEC Report for %s (FY%s)]:\n\n"+
			"Filing Date: %s\n"+
			"Report Type: %s\n"+
			"URL: %s\n"+
			"Accession Number: %s\n",
		report.Symbol, year,
		report.FilingDate.Format("2006-01-02"),
		report.ReportType,
		report.URL,
		report.AccessionNumber,
	), nil
}

// fmpFinancialMetricsResponse represents financial metrics from FMP
type fmpFinancialMetricsResponse struct {
	Symbol                string  `json:"symbol"`
	Date                  string  `json:"date"`
	Period                string  `json:"period"`
	Revenue               float64 `json:"revenue"`
	CostOfRevenue         float64 `json:"costOfRevenue"`
	GrossProfit           float64 `json:"grossProfit"`
	GrossProfitRatio      float64 `json:"grossProfitRatio"`
	OperatingIncome       float64 `json:"operatingIncome"`
	OperatingIncomeRatio  float64 `json:"operatingIncomeRatio"`
	NetIncome             float64 `json:"netIncome"`
	NetIncomeRatio        float64 `json:"netIncomeRatio"`
	EPS                   float64 `json:"eps"`
	EPSDiluted            float64 `json:"epsdiluted"`
	EBITDA                float64 `json:"ebitda"`
	EBITDARatio           float64 `json:"ebitdaratio"`
	FreeCashFlow          float64 `json:"freeCashFlow"`
}

// GetFinancialMetrics returns financial metrics for multiple years
func (c *FMPClient) GetFinancialMetrics(symbol string, years int) (*FinancialMetrics, error) {
	var result []fmpFinancialMetricsResponse

	resp, err := c.httpClient.R().
		SetQueryParam("apikey", c.apiKey).
		SetQueryParam("limit", fmt.Sprintf("%d", years)).
		SetResult(&result).
		Get(fmt.Sprintf("/v3/income-statement/%s", symbol))

	if err != nil {
		return nil, fmt.Errorf("failed to get financial metrics: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	metrics := &FinancialMetrics{
		Symbol:  symbol,
		Metrics: make(map[string][]YearValue),
	}

	for _, item := range result {
		date, err := time.Parse("2006-01-02", item.Date)
		if err != nil {
			continue
		}
		year := date.Year()

		addMetric := func(name string, value float64) {
			metrics.Metrics[name] = append(metrics.Metrics[name], YearValue{
				Year:  year,
				Value: value,
			})
		}

		addMetric("Revenue", item.Revenue)
		addMetric("Gross Profit", item.GrossProfit)
		addMetric("Gross Margin", item.GrossProfitRatio*100)
		addMetric("Operating Income", item.OperatingIncome)
		addMetric("Operating Margin", item.OperatingIncomeRatio*100)
		addMetric("Net Income", item.NetIncome)
		addMetric("Net Margin", item.NetIncomeRatio*100)
		addMetric("EPS", item.EPS)
		addMetric("EBITDA", item.EBITDA)
		addMetric("EBITDA Margin", item.EBITDARatio*100)
		addMetric("Free Cash Flow", item.FreeCashFlow)
	}

	return metrics, nil
}

// GetFinancialMetricsFormatted returns formatted financial metrics
func (c *FMPClient) GetFinancialMetricsFormatted(symbol string, years int) (string, error) {
	metrics, err := c.GetFinancialMetrics(symbol, years)
	if err != nil {
		return "", err
	}

	jsonBytes, err := json.MarshalIndent(metrics, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal metrics: %w", err)
	}

	return string(jsonBytes), nil
}

// GetCompetitorFinancialMetrics returns financial metrics comparison
func (c *FMPClient) GetCompetitorFinancialMetrics(symbol string, competitors []string, years int) (*CompetitorMetrics, error) {
	result := &CompetitorMetrics{
		MainCompany: symbol,
		Competitors: competitors,
		Metrics:     make(map[string]*FinancialMetrics),
	}

	// Get main company metrics
	mainMetrics, err := c.GetFinancialMetrics(symbol, years)
	if err != nil {
		return nil, fmt.Errorf("failed to get metrics for %s: %w", symbol, err)
	}
	result.Metrics[symbol] = mainMetrics

	// Get competitor metrics
	for _, comp := range competitors {
		compMetrics, err := c.GetFinancialMetrics(comp, years)
		if err != nil {
			continue // Skip failed competitors
		}
		result.Metrics[comp] = compMetrics
	}

	return result, nil
}

// fmpMarketCapResponse represents historical market cap
type fmpMarketCapResponse struct {
	Symbol    string  `json:"symbol"`
	Date      string  `json:"date"`
	MarketCap float64 `json:"marketCap"`
}

// GetHistoricalMarketCap returns historical market capitalization
func (c *FMPClient) GetHistoricalMarketCap(symbol, date string) (float64, error) {
	var result []fmpMarketCapResponse

	resp, err := c.httpClient.R().
		SetQueryParam("apikey", c.apiKey).
		SetQueryParam("from", date).
		SetQueryParam("to", date).
		SetResult(&result).
		Get(fmt.Sprintf("/v3/historical-market-capitalization/%s", symbol))

	if err != nil {
		return 0, fmt.Errorf("failed to get historical market cap: %w", err)
	}

	if resp.IsError() {
		return 0, fmt.Errorf("API error: %s", resp.Status())
	}

	if len(result) > 0 {
		return result[0].MarketCap, nil
	}

	return 0, fmt.Errorf("no market cap data found for %s on %s", symbol, date)
}

// fmpKeyMetricsResponse represents key metrics
type fmpKeyMetricsResponse struct {
	Symbol                string  `json:"symbol"`
	Date                  string  `json:"date"`
	BookValuePerShare     float64 `json:"bookValuePerShare"`
	TangibleBookValuePerShare float64 `json:"tangibleBookValuePerShare"`
	RevenuePerShare       float64 `json:"revenuePerShare"`
	NetIncomePerShare     float64 `json:"netIncomePerShare"`
	OperatingCashFlowPerShare float64 `json:"operatingCashFlowPerShare"`
	FreeCashFlowPerShare  float64 `json:"freeCashFlowPerShare"`
	PERatio               float64 `json:"peRatio"`
	PriceToSalesRatio     float64 `json:"priceToSalesRatio"`
	ROIC                  float64 `json:"roic"`
	ROE                   float64 `json:"roe"`
}

// GetHistoricalBVPS returns historical book value per share
func (c *FMPClient) GetHistoricalBVPS(symbol, date string) (float64, error) {
	var result []fmpKeyMetricsResponse

	resp, err := c.httpClient.R().
		SetQueryParam("apikey", c.apiKey).
		SetQueryParam("limit", "1").
		SetResult(&result).
		Get(fmt.Sprintf("/v3/key-metrics/%s", symbol))

	if err != nil {
		return 0, fmt.Errorf("failed to get BVPS: %w", err)
	}

	if resp.IsError() {
		return 0, fmt.Errorf("API error: %s", resp.Status())
	}

	if len(result) > 0 {
		return result[0].BookValuePerShare, nil
	}

	return 0, fmt.Errorf("no BVPS data found for %s", symbol)
}

// fmpTargetPriceResponse represents analyst target price
type fmpTargetPriceResponse struct {
	Symbol                string  `json:"symbol"`
	PublishedDate         string  `json:"publishedDate"`
	NewsURL               string  `json:"newsURL"`
	NewsTitle             string  `json:"newsTitle"`
	AnalystName           string  `json:"analystName"`
	PriceTarget           float64 `json:"priceTarget"`
	AdjPriceTarget        float64 `json:"adjPriceTarget"`
	PriceWhenPosted       float64 `json:"priceWhenPosted"`
	NewsPublisher         string  `json:"newsPublisher"`
	AnalystCompany        string  `json:"analystCompany"`
}

// GetTargetPrice returns analyst target price
func (c *FMPClient) GetTargetPrice(symbol, date string) (float64, error) {
	var result []fmpTargetPriceResponse

	resp, err := c.httpClient.R().
		SetQueryParam("apikey", c.apiKey).
		SetResult(&result).
		Get(fmt.Sprintf("/v4/price-target/%s", symbol))

	if err != nil {
		return 0, fmt.Errorf("failed to get target price: %w", err)
	}

	if resp.IsError() {
		return 0, fmt.Errorf("API error: %s", resp.Status())
	}

	// Calculate average target price
	if len(result) == 0 {
		return 0, fmt.Errorf("no target price data found for %s", symbol)
	}

	var sum float64
	for _, item := range result {
		sum += item.PriceTarget
	}

	return sum / float64(len(result)), nil
}

// Get10KSection is implemented in sec.go
// FMP provides 10-K filing URLs, but section parsing requires SEC client
func (c *FMPClient) Get10KSection(symbol, year string, section interface{}) (string, error) {
	return "", fmt.Errorf("use SECClient for 10-K section parsing")
}

// Ensure FMPClient implements SECSource interface
var _ SECSource = (*FMPClient)(nil)
