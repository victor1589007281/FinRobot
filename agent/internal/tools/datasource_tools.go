// Package tools provides data source tools for FinRobot
package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/schema"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/datasource"
)

// DataSourceTools holds all data source tool implementations
type DataSourceTools struct {
	finnhub  *datasource.FinnHubClient
	yfinance *datasource.YFinanceClient
	fmp      *datasource.FMPClient
	sec      *datasource.SECClient
}

// NewDataSourceTools creates a new DataSourceTools instance
func NewDataSourceTools(finnhubKey, fmpKey string) *DataSourceTools {
	return &DataSourceTools{
		finnhub:  datasource.NewFinnHubClient(finnhubKey),
		yfinance: datasource.NewYFinanceClient(),
		fmp:      datasource.NewFMPClient(fmpKey),
		sec:      datasource.NewSECClient(),
	}
}

// RegisterAll registers all data source tools to the registry
func (d *DataSourceTools) RegisterAll(registry *Registry) {
	// FinnHub tools
	registry.Register(d.getCompanyProfileTool())
	registry.Register(d.getCompanyNewsTool())
	registry.Register(d.getBasicFinancialsTool())

	// YFinance tools
	registry.Register(d.getStockDataTool())
	registry.Register(d.getStockInfoTool())
	registry.Register(d.getIncomeStmtTool())
	registry.Register(d.getBalanceSheetTool())
	registry.Register(d.getCashFlowTool())

	// FMP tools
	registry.Register(d.getSECReportTool())
	registry.Register(d.getFinancialMetricsTool())
	registry.Register(d.getTargetPriceTool())

	// SEC tools
	registry.Register(d.get10KSectionTool())
}

// getCompanyProfileTool returns the company profile tool
func (d *DataSourceTools) getCompanyProfileTool() Tool {
	return NewBaseTool(
		"get_company_profile",
		"Get a company's profile information including name, industry, market cap, and description",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type:        "string",
					Desc:        "The stock ticker symbol (e.g., AAPL, NVDA)",
				},
			},
			Required: []string{"symbol"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			return d.finnhub.GetCompanyProfileFormatted(args.Symbol)
		},
	)
}

// getCompanyNewsTool returns the company news tool
func (d *DataSourceTools) getCompanyNewsTool() Tool {
	return NewBaseTool(
		"get_company_news",
		"Retrieve market news related to a designated company within a date range",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
				"start_date": {
					Type: "string",
					Desc: "Start date for news search (YYYY-MM-DD)",
				},
				"end_date": {
					Type: "string",
					Desc: "End date for news search (YYYY-MM-DD)",
				},
				"max_news": {
					Type: "integer",
					Desc: "Maximum number of news articles to return (default: 10)",
				},
			},
			Required: []string{"symbol", "start_date", "end_date"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol    string `json:"symbol"`
				StartDate string `json:"start_date"`
				EndDate   string `json:"end_date"`
				MaxNews   int    `json:"max_news"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			if args.MaxNews == 0 {
				args.MaxNews = 10
			}
			return d.finnhub.GetCompanyNewsFormatted(args.Symbol, args.StartDate, args.EndDate, args.MaxNews)
		},
	)
}

// getBasicFinancialsTool returns the basic financials tool
func (d *DataSourceTools) getBasicFinancialsTool() Tool {
	return NewBaseTool(
		"get_basic_financials",
		"Get latest basic financial metrics for a company including PE ratio, market cap, margins, etc.",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
			},
			Required: []string{"symbol"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			return d.finnhub.GetBasicFinancialsFormatted(args.Symbol)
		},
	)
}

// getStockDataTool returns the stock data tool
func (d *DataSourceTools) getStockDataTool() Tool {
	return NewBaseTool(
		"get_stock_data",
		"Retrieve historical stock price data including OHLCV for a given date range",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
				"start_date": {
					Type: "string",
					Desc: "Start date (YYYY-MM-DD)",
				},
				"end_date": {
					Type: "string",
					Desc: "End date (YYYY-MM-DD)",
				},
			},
			Required: []string{"symbol", "start_date", "end_date"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol    string `json:"symbol"`
				StartDate string `json:"start_date"`
				EndDate   string `json:"end_date"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			return d.yfinance.GetStockDataFormatted(args.Symbol, args.StartDate, args.EndDate)
		},
	)
}

// getStockInfoTool returns the stock info tool
func (d *DataSourceTools) getStockInfoTool() Tool {
	return NewBaseTool(
		"get_stock_info",
		"Get detailed stock information including current price, PE ratio, market cap, 52-week range",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
			},
			Required: []string{"symbol"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			return d.yfinance.GetStockInfoFormatted(args.Symbol)
		},
	)
}

// getIncomeStmtTool returns the income statement tool
func (d *DataSourceTools) getIncomeStmtTool() Tool {
	return NewBaseTool(
		"get_income_statement",
		"Get the company's income statement with revenue, expenses, and profit metrics",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
			},
			Required: []string{"symbol"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			stmt, err := d.yfinance.GetIncomeStatement(args.Symbol)
			if err != nil {
				return "", err
			}
			jsonBytes, err := json.MarshalIndent(stmt, "", "  ")
			if err != nil {
				return "", err
			}
			return string(jsonBytes), nil
		},
	)
}

// getBalanceSheetTool returns the balance sheet tool
func (d *DataSourceTools) getBalanceSheetTool() Tool {
	return NewBaseTool(
		"get_balance_sheet",
		"Get the company's balance sheet with assets, liabilities, and equity",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
			},
			Required: []string{"symbol"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			sheet, err := d.yfinance.GetBalanceSheet(args.Symbol)
			if err != nil {
				return "", err
			}
			jsonBytes, err := json.MarshalIndent(sheet, "", "  ")
			if err != nil {
				return "", err
			}
			return string(jsonBytes), nil
		},
	)
}

// getCashFlowTool returns the cash flow tool
func (d *DataSourceTools) getCashFlowTool() Tool {
	return NewBaseTool(
		"get_cash_flow",
		"Get the company's cash flow statement with operating, investing, and financing activities",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
			},
			Required: []string{"symbol"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			cf, err := d.yfinance.GetCashFlow(args.Symbol)
			if err != nil {
				return "", err
			}
			jsonBytes, err := json.MarshalIndent(cf, "", "  ")
			if err != nil {
				return "", err
			}
			return string(jsonBytes), nil
		},
	)
}

// getSECReportTool returns the SEC report tool
func (d *DataSourceTools) getSECReportTool() Tool {
	return NewBaseTool(
		"get_sec_report",
		"Get SEC 10-K report URL and filing date for a company",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
				"year": {
					Type: "string",
					Desc: "The fiscal year (e.g., 2023)",
				},
			},
			Required: []string{"symbol", "year"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
				Year   string `json:"year"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			return d.fmp.GetSECReportFormatted(args.Symbol, args.Year)
		},
	)
}

// getFinancialMetricsTool returns the financial metrics tool
func (d *DataSourceTools) getFinancialMetricsTool() Tool {
	return NewBaseTool(
		"get_financial_metrics",
		"Get financial metrics for a company over multiple years including revenue, margins, EPS",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
				"years": {
					Type: "integer",
					Desc: "Number of years of data to retrieve (default: 5)",
				},
			},
			Required: []string{"symbol"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
				Years  int    `json:"years"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			if args.Years == 0 {
				args.Years = 5
			}
			return d.fmp.GetFinancialMetricsFormatted(args.Symbol, args.Years)
		},
	)
}

// getTargetPriceTool returns the target price tool
func (d *DataSourceTools) getTargetPriceTool() Tool {
	return NewBaseTool(
		"get_target_price",
		"Get analyst target price for a stock",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
			},
			Required: []string{"symbol"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol string `json:"symbol"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			price, err := d.fmp.GetTargetPrice(args.Symbol, "")
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("Average analyst target price for %s: $%.2f", args.Symbol, price), nil
		},
	)
}

// get10KSectionTool returns the 10-K section tool
func (d *DataSourceTools) get10KSectionTool() Tool {
	return NewBaseTool(
		"get_10k_section",
		"Get a specific section from the company's 10-K annual report (e.g., 1: Business, 1A: Risk Factors, 7: MD&A)",
		&schema.ParameterInfo{
			Type: "object",
			Properties: map[string]*schema.ParameterInfo{
				"symbol": {
					Type: "string",
					Desc: "The stock ticker symbol",
				},
				"year": {
					Type: "string",
					Desc: "The fiscal year (e.g., 2023)",
				},
				"section": {
					Type: "string",
					Desc: "The section number (1, 1A, 1B, 2, 3, 4, 5, 6, 7, 7A, 8, 9, 9A, 9B, 10, 11, 12, 13, 14)",
				},
			},
			Required: []string{"symbol", "year", "section"},
		},
		func(ctx context.Context, arguments string) (string, error) {
			var args struct {
				Symbol  string `json:"symbol"`
				Year    string `json:"year"`
				Section string `json:"section"`
			}
			if err := json.Unmarshal([]byte(arguments), &args); err != nil {
				return "", fmt.Errorf("failed to parse arguments: %w", err)
			}
			return d.sec.Get10KSectionFormatted(args.Symbol, args.Year, args.Section)
		},
	)
}
