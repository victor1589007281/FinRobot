// Package functional provides PDF report generation utilities
package functional

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jung-kurt/gofpdf"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/datasource"
)

// ReportLabUtils provides PDF report generation utilities
type ReportLabUtils struct {
	yfinance *datasource.YFinanceClient
	fmp      *datasource.FMPClient
	analyzer *ReportAnalysisUtils
}

// NewReportLabUtils creates a new ReportLabUtils instance
func NewReportLabUtils(fmpKey string) *ReportLabUtils {
	return &ReportLabUtils{
		yfinance: datasource.NewYFinanceClient(),
		fmp:      datasource.NewFMPClient(fmpKey),
		analyzer: NewReportAnalysisUtils(fmpKey),
	}
}

// ReportParams holds parameters for building an annual report
type ReportParams struct {
	TickerSymbol                string
	SavePath                    string
	OperatingResults            string
	MarketPosition              string
	BusinessOverview            string
	RiskAssessment              string
	CompetitorsAnalysis         string
	SharePerformanceImagePath   string
	PEEPSPerformanceImagePath   string
	FilingDate                  string
}

// BuildAnnualReport generates a PDF equity research report
func (r *ReportLabUtils) BuildAnnualReport(params *ReportParams) error {
	// Get company info
	stockInfo, err := r.yfinance.GetStockInfo(params.TickerSymbol)
	if err != nil {
		return fmt.Errorf("failed to get stock info: %w", err)
	}

	companyName := stockInfo.ShortName
	if companyName == "" {
		companyName = params.TickerSymbol
	}

	// Create PDF
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.SetAutoPageBreak(true, 10)

	// Add first page
	pdf.AddPage()

	// Title
	pdf.SetFont("Helvetica", "B", 16)
	pdf.SetTextColor(0, 51, 102)
	pdf.CellFormat(0, 10, fmt.Sprintf("Equity Research Report: %s", companyName), "", 1, "L", false, 0, "")
	pdf.Ln(5)

	// Report metadata
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(100, 100, 100)
	pdf.CellFormat(0, 5, "FinRobot - AI-Powered Financial Analysis", "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, fmt.Sprintf("Report Date: %s", params.FilingDate), "", 1, "L", false, 0, "")
	pdf.Ln(5)

	// Divider
	pdf.SetDrawColor(0, 51, 102)
	pdf.SetLineWidth(0.5)
	pdf.Line(10, pdf.GetY(), 200, pdf.GetY())
	pdf.Ln(5)

	// Key Data Section
	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetTextColor(0, 51, 102)
	pdf.CellFormat(0, 8, "Key Data", "", 1, "L", false, 0, "")

	keyData, err := r.analyzer.GetKeyData(params.TickerSymbol, params.FilingDate)
	if err == nil {
		pdf.SetFont("Helvetica", "", 9)
		pdf.SetTextColor(0, 0, 0)

		// Create key data table
		colWidth := 45.0
		lineHeight := 6.0

		keyDataItems := [][]string{
			{"Rating", keyData.Rating},
			{"Target Price", fmt.Sprintf("%s %.2f", keyData.Currency, keyData.TargetPrice)},
			{"6M Avg Daily Vol", fmt.Sprintf("%s mn", keyData.AvgDailyVolume6M)},
			{"Closing Price", fmt.Sprintf("%s %s", keyData.Currency, keyData.ClosingPrice)},
			{"Market Cap", fmt.Sprintf("%s %s mn", keyData.Currency, keyData.MarketCap)},
			{"52 Week Range", fmt.Sprintf("%s %s", keyData.Currency, keyData.FiftyTwoWeekRange)},
			{"BVPS", fmt.Sprintf("%s %s", keyData.Currency, keyData.BVPS)},
		}

		for _, item := range keyDataItems {
			pdf.SetFont("Helvetica", "B", 9)
			pdf.CellFormat(colWidth, lineHeight, item[0], "", 0, "L", false, 0, "")
			pdf.SetFont("Helvetica", "", 9)
			pdf.CellFormat(colWidth, lineHeight, item[1], "", 1, "L", false, 0, "")
		}
	}

	pdf.Ln(5)

	// Business Overview Section
	r.addSection(pdf, "Business Overview", params.BusinessOverview)

	// Market Position Section
	r.addSection(pdf, "Market Position", params.MarketPosition)

	// Operating Results Section
	r.addSection(pdf, "Operating Results", params.OperatingResults)

	// Financial Metrics Table
	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetTextColor(0, 51, 102)
	pdf.CellFormat(0, 8, "Financial Metrics", "", 1, "L", false, 0, "")

	metrics, err := r.fmp.GetFinancialMetrics(params.TickerSymbol, 5)
	if err == nil {
		r.addFinancialMetricsTable(pdf, metrics)
	}

	// Add images if available
	if params.SharePerformanceImagePath != "" {
		if _, err := os.Stat(params.SharePerformanceImagePath); err == nil {
			pdf.AddPage()
			pdf.SetFont("Helvetica", "B", 12)
			pdf.SetTextColor(0, 51, 102)
			pdf.CellFormat(0, 8, "Share Performance", "", 1, "L", false, 0, "")
			pdf.Ln(2)

			// Add image (gofpdf supports PNG, JPG, GIF)
			imgOptions := gofpdf.ImageOptions{
				ImageType: "PNG",
				ReadDpi:   true,
			}
			pdf.ImageOptions(params.SharePerformanceImagePath, 10, pdf.GetY(), 180, 0, false, imgOptions, 0, "")
		}
	}

	// Second page - Risk Assessment and Competitors Analysis
	pdf.AddPage()

	// Risk Assessment Section
	r.addSection(pdf, "Risk Assessment", params.RiskAssessment)

	// Competitors Analysis Section
	r.addSection(pdf, "Competitors Analysis", params.CompetitorsAnalysis)

	// Footer
	pdf.SetY(-20)
	pdf.SetFont("Helvetica", "I", 8)
	pdf.SetTextColor(128, 128, 128)
	pdf.CellFormat(0, 5, "Disclaimer: This report is generated by AI for informational purposes only.", "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "It should not be construed as financial advice.", "", 1, "C", false, 0, "")

	// Save PDF
	savePath := params.SavePath
	if filepath.Ext(savePath) != ".pdf" {
		savePath = filepath.Join(savePath, fmt.Sprintf("%s_Equity_Research_Report.pdf", params.TickerSymbol))
	}

	dir := filepath.Dir(savePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return pdf.OutputFileAndClose(savePath)
}

// addSection adds a section with title and content to the PDF
func (r *ReportLabUtils) addSection(pdf *gofpdf.Fpdf, title, content string) {
	// Check if we need a new page
	if pdf.GetY() > 250 {
		pdf.AddPage()
	}

	// Section title
	pdf.SetFont("Helvetica", "B", 12)
	pdf.SetTextColor(0, 51, 102)
	pdf.CellFormat(0, 8, title, "", 1, "L", false, 0, "")

	// Section content
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(0, 0, 0)
	pdf.MultiCell(0, 5, content, "", "J", false)
	pdf.Ln(5)
}

// addFinancialMetricsTable adds a financial metrics table to the PDF
func (r *ReportLabUtils) addFinancialMetricsTable(pdf *gofpdf.Fpdf, metrics *datasource.FinancialMetrics) {
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(0, 0, 0)

	// Table header
	colWidth := 30.0
	lineHeight := 5.0

	// Get years from metrics
	var years []int
	for _, data := range metrics.Metrics {
		for _, yv := range data {
			found := false
			for _, y := range years {
				if y == yv.Year {
					found = true
					break
				}
			}
			if !found {
				years = append(years, yv.Year)
			}
		}
		break
	}

	// Sort years (descending)
	for i := 0; i < len(years)-1; i++ {
		for j := i + 1; j < len(years); j++ {
			if years[j] > years[i] {
				years[i], years[j] = years[j], years[i]
			}
		}
	}

	// Header row
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetFillColor(240, 240, 240)
	pdf.CellFormat(colWidth, lineHeight, "Metric", "1", 0, "L", true, 0, "")
	for _, year := range years {
		pdf.CellFormat(colWidth, lineHeight, fmt.Sprintf("FY%d", year), "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Data rows
	pdf.SetFont("Helvetica", "", 8)
	metricNames := []string{"Revenue", "Gross Margin", "Operating Margin", "Net Margin", "EPS", "EBITDA Margin"}

	for _, metricName := range metricNames {
		data, ok := metrics.Metrics[metricName]
		if !ok {
			continue
		}

		// Create year-value map
		yearValueMap := make(map[int]float64)
		for _, yv := range data {
			yearValueMap[yv.Year] = yv.Value
		}

		pdf.CellFormat(colWidth, lineHeight, metricName, "1", 0, "L", false, 0, "")
		for _, year := range years {
			value := yearValueMap[year]
			var valueStr string
			if metricName == "Revenue" {
				valueStr = fmt.Sprintf("%.2fM", value/1e6)
			} else if metricName == "EPS" {
				valueStr = fmt.Sprintf("%.2f", value)
			} else {
				valueStr = fmt.Sprintf("%.1f%%", value)
			}
			pdf.CellFormat(colWidth, lineHeight, valueStr, "1", 0, "C", false, 0, "")
		}
		pdf.Ln(-1)
	}

	pdf.Ln(5)
}

// BuildQuickReport generates a quick summary report
func (r *ReportLabUtils) BuildQuickReport(symbol, savePath string) error {
	stockInfo, err := r.yfinance.GetStockInfo(symbol)
	if err != nil {
		return fmt.Errorf("failed to get stock info: %w", err)
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Title
	pdf.SetFont("Helvetica", "B", 20)
	pdf.SetTextColor(0, 51, 102)
	pdf.CellFormat(0, 15, fmt.Sprintf("%s Quick Report", symbol), "", 1, "C", false, 0, "")
	pdf.Ln(10)

	// Stock Info
	pdf.SetFont("Helvetica", "", 12)
	pdf.SetTextColor(0, 0, 0)

	info := [][]string{
		{"Company Name", stockInfo.LongName},
		{"Symbol", stockInfo.Symbol},
		{"Exchange", stockInfo.Exchange},
		{"Currency", stockInfo.Currency},
		{"Market Cap", fmt.Sprintf("%.2f B", stockInfo.MarketCap/1e9)},
		{"P/E Ratio", fmt.Sprintf("%.2f", stockInfo.PERatio)},
		{"52 Week High", fmt.Sprintf("%.2f", stockInfo.FiftyTwoWeekHigh)},
		{"52 Week Low", fmt.Sprintf("%.2f", stockInfo.FiftyTwoWeekLow)},
	}

	for _, item := range info {
		pdf.SetFont("Helvetica", "B", 11)
		pdf.CellFormat(60, 8, item[0]+":", "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 11)
		pdf.CellFormat(0, 8, item[1], "", 1, "L", false, 0, "")
	}

	// Save
	dir := filepath.Dir(savePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return pdf.OutputFileAndClose(savePath)
}
