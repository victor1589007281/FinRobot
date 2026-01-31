// Package functional provides analysis and reporting utilities
package functional

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/datasource"
)

// ReportAnalysisUtils provides utilities for financial report analysis
type ReportAnalysisUtils struct {
	yfinance *datasource.YFinanceClient
	sec      *datasource.SECClient
	fmp      *datasource.FMPClient
}

// NewReportAnalysisUtils creates a new ReportAnalysisUtils instance
func NewReportAnalysisUtils(fmpKey string) *ReportAnalysisUtils {
	return &ReportAnalysisUtils{
		yfinance: datasource.NewYFinanceClient(),
		sec:      datasource.NewSECClient(),
		fmp:      datasource.NewFMPClient(fmpKey),
	}
}

// combinePrompt combines instruction, resource, and optional table string
func combinePrompt(instruction, resource string, tableStr string) string {
	if tableStr != "" {
		return fmt.Sprintf("%s\n\nResource: %s\n\nInstruction: %s", tableStr, resource, instruction)
	}
	return fmt.Sprintf("Resource: %s\n\nInstruction: %s", resource, instruction)
}

// saveToFile saves data to a file
func saveToFile(data, filePath string) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	return os.WriteFile(filePath, []byte(data), 0644)
}

// AnalyzeIncomeStmt generates income statement analysis instructions
func (r *ReportAnalysisUtils) AnalyzeIncomeStmt(symbol, fyear, savePath string) (string, error) {
	// Get income statement
	incomeStmt, err := r.yfinance.GetIncomeStatement(symbol)
	if err != nil {
		return "", fmt.Errorf("failed to get income statement: %w", err)
	}

	dfString := fmt.Sprintf("Income statement:\n%+v", incomeStmt)

	instruction := `Conduct a comprehensive analysis of the company's income statement for the current fiscal year. 
Start with an overall revenue record, including Year-over-Year or Quarter-over-Quarter comparisons, 
and break down revenue sources to identify primary contributors and trends. Examine the Cost of 
Goods Sold for potential cost control issues. Review profit margins such as gross, operating, 
and net profit margins to evaluate cost efficiency, operational effectiveness, and overall profitability. 
Analyze Earnings Per Share to understand investor perspectives. Compare these metrics with historical 
data and industry or competitor benchmarks to identify growth patterns, profitability trends, and 
operational challenges. The output should be a strategic overview of the company's financial health 
in a single paragraph, less than 130 words, summarizing the previous analysis into 4-5 key points under 
respective subheadings with specific discussion and strong data support.`

	// Get 10-K section 7 (MD&A)
	sectionText, err := r.sec.Get10KSection(symbol, fyear, "7")
	if err != nil {
		sectionText = "Section 7 not available"
	}

	prompt := combinePrompt(instruction, sectionText, dfString)

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// AnalyzeBalanceSheet generates balance sheet analysis instructions
func (r *ReportAnalysisUtils) AnalyzeBalanceSheet(symbol, fyear, savePath string) (string, error) {
	balanceSheet, err := r.yfinance.GetBalanceSheet(symbol)
	if err != nil {
		return "", fmt.Errorf("failed to get balance sheet: %w", err)
	}

	dfString := fmt.Sprintf("Balance sheet:\n%+v", balanceSheet)

	instruction := `Delve into a detailed scrutiny of the company's balance sheet for the most recent fiscal year, pinpointing 
the structure of assets, liabilities, and shareholders' equity to decode the firm's financial stability and 
operational efficiency. Focus on evaluating the liquidity through current assets versus current liabilities, 
the solvency via long-term debt ratios, and the equity position to gauge long-term investment potential. 
Contrast these metrics with previous years' data to highlight financial trends, improvements, or deteriorations. 
Finalize with a strategic assessment of the company's financial leverage, asset management, and capital structure, 
providing insights into its fiscal health and future prospects in a single paragraph. Less than 130 words.`

	sectionText, err := r.sec.Get10KSection(symbol, fyear, "7")
	if err != nil {
		sectionText = "Section 7 not available"
	}

	prompt := combinePrompt(instruction, sectionText, dfString)

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// AnalyzeCashFlow generates cash flow analysis instructions
func (r *ReportAnalysisUtils) AnalyzeCashFlow(symbol, fyear, savePath string) (string, error) {
	cashFlow, err := r.yfinance.GetCashFlow(symbol)
	if err != nil {
		return "", fmt.Errorf("failed to get cash flow: %w", err)
	}

	dfString := fmt.Sprintf("Cash flow statement:\n%+v", cashFlow)

	instruction := `Dive into a comprehensive evaluation of the company's cash flow for the latest fiscal year, focusing on cash inflows 
and outflows across operating, investing, and financing activities. Examine the operational cash flow to assess the 
core business profitability, scrutinize investing activities for insights into capital expenditures and investments, 
and review financing activities to understand debt, equity movements, and dividend policies. Compare these cash movements 
to prior periods to discern trends, sustainability, and liquidity risks. Conclude with an informed analysis of the company's 
cash management effectiveness, liquidity position, and potential for future growth or financial challenges in a single paragraph. 
Less than 130 words.`

	sectionText, err := r.sec.Get10KSection(symbol, fyear, "7")
	if err != nil {
		sectionText = "Section 7 not available"
	}

	prompt := combinePrompt(instruction, sectionText, dfString)

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// AnalyzeSegmentStmt generates segment analysis instructions
func (r *ReportAnalysisUtils) AnalyzeSegmentStmt(symbol, fyear, savePath string) (string, error) {
	incomeStmt, err := r.yfinance.GetIncomeStatement(symbol)
	if err != nil {
		return "", fmt.Errorf("failed to get income statement: %w", err)
	}

	dfString := fmt.Sprintf("Income statement (Segment Analysis):\n%+v", incomeStmt)

	instruction := `Identify the company's business segments and create a segment analysis using the Management's Discussion and Analysis 
and the income statement, subdivided by segment with clear headings. Address revenue and net profit with specific data, 
and calculate the changes. Detail strategic partnerships and their impacts, including details like the companies or organizations. 
Describe product innovations and their effects on income growth. Quantify market share and its changes, or state market position 
and its changes. Analyze market dynamics and profit challenges, noting any effects from national policy changes. Include the cost side, 
detailing operational costs, innovation investments, and expenses from channel expansion, etc. Support each statement with evidence, 
keeping each segment analysis concise and under 60 words, accurately sourcing information. For each segment, consolidate the most 
significant findings into one clear, concise paragraph, excluding less critical or vaguely described aspects to ensure clarity and 
reliance on evidence-backed information. For each segment, the output should be one single paragraph within 150 words.`

	sectionText, err := r.sec.Get10KSection(symbol, fyear, "7")
	if err != nil {
		sectionText = "Section 7 not available"
	}

	prompt := combinePrompt(instruction, sectionText, dfString)

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// IncomeSummarization generates income summarization instructions
func (r *ReportAnalysisUtils) IncomeSummarization(symbol, fyear, incomeStmtAnalysis, segmentAnalysis, savePath string) (string, error) {
	instruction := fmt.Sprintf(`Income statement analysis: %s,
Segment analysis: %s,
Synthesize the findings from the in-depth income statement analysis and segment analysis into a single, coherent paragraph. 
It should be fact-based and data-driven. First, present and assess overall revenue and profit situation, noting significant 
trends and changes. Second, examine the performance of the various business segments, with an emphasis on their revenue and 
profit changes, revenue contributions and market dynamics. For information not covered in the first two areas, identify and 
integrate key findings related to operation, potential risks and strategic opportunities for growth and stability into the analysis. 
For each part, integrate historical data comparisons and provide relevant facts, metrics or data as evidence. The entire synthesis 
should be presented as a continuous paragraph without the use of bullet points. Use subtitles and numbering for each key point. 
The total output should be less than 160 words.`,
		incomeStmtAnalysis, segmentAnalysis)

	sectionText, err := r.sec.Get10KSection(symbol, fyear, "7")
	if err != nil {
		sectionText = "Section 7 not available"
	}

	prompt := combinePrompt(instruction, sectionText, "")

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// GetRiskAssessment generates risk assessment instructions
func (r *ReportAnalysisUtils) GetRiskAssessment(symbol, fyear, savePath string) (string, error) {
	stockInfo, err := r.yfinance.GetStockInfo(symbol)
	if err != nil {
		return "", fmt.Errorf("failed to get stock info: %w", err)
	}

	riskFactors, err := r.sec.Get10KSection(symbol, fyear, "1A")
	if err != nil {
		riskFactors = "Risk factors section not available"
	}

	sectionText := fmt.Sprintf("Company Name: %s\n\nRisk factors:\n%s\n\n",
		stockInfo.ShortName, riskFactors)

	instruction := `According to the given information in the 10-k report, summarize the top 3 key risks of the company. 
Then, for each key risk, break down the risk assessment into the following aspects:
1. Industry Vertical Risk: How does this industry vertical compare with others in terms of risk? Consider factors such as regulation, market volatility, and competitive landscape.
2. Cyclicality: How cyclical is this industry? Discuss the impact of economic cycles on the company's performance.
3. Risk Quantification: Enumerate the key risk factors with supporting data if the company or segment is deemed risky.
4. Downside Protections: If the company or segment is less risky, discuss the downside protections in place. Consider factors such as diversification, long-term contracts, and government regulation.

Finally, provide a detailed and nuanced assessment that reflects the true risk landscape of the company. And Avoid any bullet points in your response.`

	prompt := combinePrompt(instruction, sectionText, "")

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// GetCompetitorsAnalysis generates competitor analysis instructions
func (r *ReportAnalysisUtils) GetCompetitorsAnalysis(symbol string, competitors []string, fyear, savePath string) (string, error) {
	// Get financial data for main company and competitors
	financialData, err := r.fmp.GetCompetitorFinancialMetrics(symbol, competitors, 4)
	if err != nil {
		return "", fmt.Errorf("failed to get competitor metrics: %w", err)
	}

	// Build table string
	var tableStr strings.Builder
	for metric, data := range financialData.Metrics {
		tableStr.WriteString(fmt.Sprintf("\n\n%s:\n", metric))
		for company, metrics := range data.Metrics {
			tableStr.WriteString(fmt.Sprintf("%s: %v\n", company, metrics))
		}
	}

	instruction := fmt.Sprintf(`Analyze the financial metrics for %s and its competitors: %v across multiple years (indicated as 0, 1, 2, 3, with 0 being the latest year and 3 the earliest year). Focus on the following metrics: EBITDA Margin, EV/EBITDA, FCF Conversion, Gross Margin, ROIC, Revenue, and Revenue Growth. 
For each year: Year-over-Year Trends: Identify and discuss the trends for each metric from the earliest year (3) to the latest year (0) for %s.
Competitor Comparison: For each year, compare %s against its competitors for each metric. Evaluate how %s performs relative to its competitors, noting where it outperforms or lags behind.

Conclusion: Summarize the overall financial health of %s based on these metrics. Discuss how %s's performance over these years and across these metrics might justify or contradict its current market valuation.
Avoid using any bullet points.`,
		symbol, competitors, symbol, symbol, symbol, symbol, symbol)

	resource := fmt.Sprintf("Financial metrics for %s and %v.", symbol, competitors)
	prompt := combinePrompt(instruction, resource, tableStr.String())

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// AnalyzeBusinessHighlights generates business highlights analysis instructions
func (r *ReportAnalysisUtils) AnalyzeBusinessHighlights(symbol, fyear, savePath string) (string, error) {
	businessSummary, err := r.sec.Get10KSection(symbol, fyear, "1")
	if err != nil {
		businessSummary = "Business section not available"
	}

	section7, err := r.sec.Get10KSection(symbol, fyear, "7")
	if err != nil {
		section7 = "Section 7 not available"
	}

	sectionText := fmt.Sprintf("Business summary:\n%s\n\nManagement's Discussion and Analysis:\n%s",
		businessSummary, section7)

	instruction := `According to the given information, describe the performance highlights for each company's business line.
Each business description should contain one sentence of a summarization and one sentence of explanation.`

	prompt := combinePrompt(instruction, sectionText, "")

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// AnalyzeCompanyDescription generates company description analysis instructions
func (r *ReportAnalysisUtils) AnalyzeCompanyDescription(symbol, fyear, savePath string) (string, error) {
	stockInfo, err := r.yfinance.GetStockInfo(symbol)
	if err != nil {
		return "", fmt.Errorf("failed to get stock info: %w", err)
	}

	businessSummary, err := r.sec.Get10KSection(symbol, fyear, "1")
	if err != nil {
		businessSummary = "Business section not available"
	}

	section7, err := r.sec.Get10KSection(symbol, fyear, "7")
	if err != nil {
		section7 = "Section 7 not available"
	}

	sectionText := fmt.Sprintf("Company Name: %s\n\nBusiness summary:\n%s\n\nManagement's Discussion and Analysis:\n%s",
		stockInfo.ShortName, businessSummary, section7)

	instruction := `According to the given information, 
1. Briefly describe the company overview and company's industry, using the structure: "Founded in xxxx, 'company name' is a xxxx that provides .....
2. Highlight core strengths and competitive advantages key products or services,
3. Include topics about end market (geography), major customers (blue chip or not), market share for market position section,
4. Identify current industry trends, opportunities, and challenges that influence the company's strategy,
5. Outline recent strategic initiatives such as product launches, acquisitions, or new partnerships, and describe the company's response to market conditions. 
Less than 300 words.`

	prompt := combinePrompt(instruction, sectionText, "")

	if err := saveToFile(prompt, savePath); err != nil {
		return "", err
	}

	return fmt.Sprintf("instruction & resources saved to %s", savePath), nil
}

// KeyData represents key financial data for a report
type KeyData struct {
	Rating             string  `json:"rating"`
	TargetPrice        float64 `json:"target_price"`
	AvgDailyVolume6M   string  `json:"avg_daily_volume_6m"`
	ClosingPrice       string  `json:"closing_price"`
	MarketCap          string  `json:"market_cap"`
	FiftyTwoWeekRange  string  `json:"52_week_range"`
	BVPS               string  `json:"bvps"`
	Currency           string  `json:"currency"`
}

// GetKeyData returns key financial data for a report
func (r *ReportAnalysisUtils) GetKeyData(symbol, filingDateStr string) (*KeyData, error) {
	filingDate, err := time.Parse("2006-01-02", filingDateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid filing date format: %w", err)
	}

	// Get stock info
	info, err := r.yfinance.GetStockInfo(symbol)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock info: %w", err)
	}

	// Get historical data for 52 weeks
	startDate := filingDate.AddDate(-1, 0, 0).Format("2006-01-02")
	endDate := filingDate.Format("2006-01-02")

	stockData, err := r.yfinance.GetStockData(symbol, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock data: %w", err)
	}

	// Calculate metrics
	var closePrice float64
	var fiftyTwoWeekHigh, fiftyTwoWeekLow float64
	var totalVolume int64
	var volumeCount int

	if len(stockData.Data) > 0 {
		closePrice = stockData.Data[len(stockData.Data)-1].Close
		fiftyTwoWeekHigh = stockData.Data[0].High
		fiftyTwoWeekLow = stockData.Data[0].Low

		// Calculate 6 months average volume
		sixMonthsAgo := filingDate.AddDate(0, -6, 0)
		for _, d := range stockData.Data {
			if d.High > fiftyTwoWeekHigh {
				fiftyTwoWeekHigh = d.High
			}
			if d.Low < fiftyTwoWeekLow {
				fiftyTwoWeekLow = d.Low
			}
			if d.Date.After(sixMonthsAgo) {
				totalVolume += d.Volume
				volumeCount++
			}
		}
	}

	avgDailyVolume := float64(0)
	if volumeCount > 0 {
		avgDailyVolume = float64(totalVolume) / float64(volumeCount)
	}

	// Get analyst recommendations
	recommendations, _ := r.yfinance.GetAnalystRecommendations(symbol)
	rating := "N/A"
	if recommendations != nil && recommendations.Recommendation != "" {
		rating = recommendations.Recommendation
	}

	// Get target price
	targetPrice, _ := r.fmp.GetTargetPrice(symbol, filingDateStr)

	// Get market cap
	marketCap, _ := r.fmp.GetHistoricalMarketCap(symbol, filingDateStr)

	// Get BVPS
	bvps, _ := r.fmp.GetHistoricalBVPS(symbol, filingDateStr)

	currency := info.Currency
	if currency == "" {
		currency = "USD"
	}

	return &KeyData{
		Rating:            rating,
		TargetPrice:       targetPrice,
		AvgDailyVolume6M:  fmt.Sprintf("%.2f", avgDailyVolume/1e6),
		ClosingPrice:      fmt.Sprintf("%.2f", closePrice),
		MarketCap:         fmt.Sprintf("%.2f", marketCap/1e6),
		FiftyTwoWeekRange: fmt.Sprintf("%.2f - %.2f", fiftyTwoWeekLow, fiftyTwoWeekHigh),
		BVPS:              fmt.Sprintf("%.2f", bvps),
		Currency:          currency,
	}, nil
}
