// Package datasource provides interfaces and implementations for financial data sources
package datasource

import (
	"time"
)

// CompanyProfile represents basic company information
type CompanyProfile struct {
	Symbol             string  `json:"symbol"`
	Name               string  `json:"name"`
	Country            string  `json:"country"`
	Currency           string  `json:"currency"`
	Exchange           string  `json:"exchange"`
	Industry           string  `json:"industry"`
	Sector             string  `json:"sector"`
	IPO                string  `json:"ipo"`
	MarketCapitalization float64 `json:"marketCapitalization"`
	ShareOutstanding   float64 `json:"shareOutstanding"`
	Logo               string  `json:"logo"`
	WebURL             string  `json:"weburl"`
}

// News represents a news article
type News struct {
	Date     time.Time `json:"date"`
	Headline string    `json:"headline"`
	Summary  string    `json:"summary"`
	Source   string    `json:"source"`
	URL      string    `json:"url"`
}

// BasicFinancials represents basic financial metrics
type BasicFinancials struct {
	Symbol  string             `json:"symbol"`
	Metrics map[string]float64 `json:"metrics"`
}

// StockData represents historical stock price data
type StockData struct {
	Symbol string       `json:"symbol"`
	Data   []StockPrice `json:"data"`
}

// StockPrice represents a single day's price data
type StockPrice struct {
	Date     time.Time `json:"date"`
	Open     float64   `json:"open"`
	High     float64   `json:"high"`
	Low      float64   `json:"low"`
	Close    float64   `json:"close"`
	Volume   int64     `json:"volume"`
	AdjClose float64   `json:"adjClose"`
}

// StockInfo represents detailed stock information
type StockInfo struct {
	Symbol        string  `json:"symbol"`
	ShortName     string  `json:"shortName"`
	LongName      string  `json:"longName"`
	Currency      string  `json:"currency"`
	Exchange      string  `json:"exchange"`
	MarketCap     float64 `json:"marketCap"`
	PERatio       float64 `json:"peRatio"`
	ForwardPE     float64 `json:"forwardPE"`
	PriceToBook   float64 `json:"priceToBook"`
	DividendYield float64 `json:"dividendYield"`
	FiftyTwoWeekHigh float64 `json:"fiftyTwoWeekHigh"`
	FiftyTwoWeekLow  float64 `json:"fiftyTwoWeekLow"`
}

// IncomeStatement represents an income statement
type IncomeStatement struct {
	Symbol               string             `json:"symbol"`
	FiscalYear           string             `json:"fiscalYear"`
	TotalRevenue         float64            `json:"totalRevenue"`
	CostOfRevenue        float64            `json:"costOfRevenue"`
	GrossProfit          float64            `json:"grossProfit"`
	OperatingIncome      float64            `json:"operatingIncome"`
	NetIncome            float64            `json:"netIncome"`
	EPS                  float64            `json:"eps"`
	EBITDA               float64            `json:"ebitda"`
	AdditionalMetrics    map[string]float64 `json:"additionalMetrics"`
}

// BalanceSheet represents a balance sheet
type BalanceSheet struct {
	Symbol            string             `json:"symbol"`
	FiscalYear        string             `json:"fiscalYear"`
	TotalAssets       float64            `json:"totalAssets"`
	TotalLiabilities  float64            `json:"totalLiabilities"`
	TotalEquity       float64            `json:"totalEquity"`
	Cash              float64            `json:"cash"`
	TotalDebt         float64            `json:"totalDebt"`
	CurrentAssets     float64            `json:"currentAssets"`
	CurrentLiabilities float64           `json:"currentLiabilities"`
	AdditionalMetrics map[string]float64 `json:"additionalMetrics"`
}

// CashFlow represents a cash flow statement
type CashFlow struct {
	Symbol                   string             `json:"symbol"`
	FiscalYear               string             `json:"fiscalYear"`
	OperatingCashFlow        float64            `json:"operatingCashFlow"`
	InvestingCashFlow        float64            `json:"investingCashFlow"`
	FinancingCashFlow        float64            `json:"financingCashFlow"`
	FreeCashFlow             float64            `json:"freeCashFlow"`
	CapitalExpenditures      float64            `json:"capitalExpenditures"`
	AdditionalMetrics        map[string]float64 `json:"additionalMetrics"`
}

// AnalystRecommendation represents analyst recommendations
type AnalystRecommendation struct {
	Symbol           string `json:"symbol"`
	Recommendation   string `json:"recommendation"`
	TargetPrice      float64 `json:"targetPrice"`
	NumberOfAnalysts int    `json:"numberOfAnalysts"`
	StrongBuy        int    `json:"strongBuy"`
	Buy              int    `json:"buy"`
	Hold             int    `json:"hold"`
	Sell             int    `json:"sell"`
	StrongSell       int    `json:"strongSell"`
}

// SECReport represents an SEC filing report
type SECReport struct {
	Symbol       string    `json:"symbol"`
	FilingDate   time.Time `json:"filingDate"`
	ReportType   string    `json:"reportType"`
	URL          string    `json:"url"`
	AccessionNumber string `json:"accessionNumber"`
}

// FinancialMetrics represents financial metrics over time
type FinancialMetrics struct {
	Symbol  string                 `json:"symbol"`
	Metrics map[string][]YearValue `json:"metrics"`
}

// YearValue represents a value for a specific year
type YearValue struct {
	Year  int     `json:"year"`
	Value float64 `json:"value"`
}

// CompetitorMetrics represents competitor comparison metrics
type CompetitorMetrics struct {
	MainCompany  string                      `json:"mainCompany"`
	Competitors  []string                    `json:"competitors"`
	Metrics      map[string]*FinancialMetrics `json:"metrics"`
}

// DataSource defines the interface for financial data providers
type DataSource interface {
	// GetCompanyProfile returns company profile information
	GetCompanyProfile(symbol string) (*CompanyProfile, error)
	
	// GetStockData returns historical stock price data
	GetStockData(symbol, startDate, endDate string) (*StockData, error)
	
	// GetStockInfo returns detailed stock information
	GetStockInfo(symbol string) (*StockInfo, error)
}

// NewsSource defines the interface for news data providers
type NewsSource interface {
	// GetCompanyNews returns news for a company
	GetCompanyNews(symbol, startDate, endDate string, maxNews int) ([]News, error)
}

// FinancialSource defines the interface for financial statement providers
type FinancialSource interface {
	// GetBasicFinancials returns basic financial metrics
	GetBasicFinancials(symbol string) (*BasicFinancials, error)
	
	// GetIncomeStatement returns income statement
	GetIncomeStatement(symbol string) (*IncomeStatement, error)
	
	// GetBalanceSheet returns balance sheet
	GetBalanceSheet(symbol string) (*BalanceSheet, error)
	
	// GetCashFlow returns cash flow statement
	GetCashFlow(symbol string) (*CashFlow, error)
}

// SECSource defines the interface for SEC filing providers
type SECSource interface {
	// GetSECReport returns SEC report information
	GetSECReport(symbol, year string) (*SECReport, error)
	
	// Get10KSection returns a specific section from 10-K report
	Get10KSection(symbol, year string, section interface{}) (string, error)
}
