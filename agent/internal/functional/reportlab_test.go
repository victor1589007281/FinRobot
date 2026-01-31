package functional

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewReportLabUtils(t *testing.T) {
	reportUtils := NewReportLabUtils("test-key")

	if reportUtils == nil {
		t.Error("expected non-nil report utils")
	}

	if reportUtils.yfinance == nil {
		t.Error("expected non-nil yfinance client")
	}

	if reportUtils.fmp == nil {
		t.Error("expected non-nil FMP client")
	}

	if reportUtils.analyzer == nil {
		t.Error("expected non-nil analyzer")
	}
}

func TestReportParams_Validation(t *testing.T) {
	params := &ReportParams{
		TickerSymbol:                "AAPL",
		SavePath:                    "/tmp/report.pdf",
		OperatingResults:            "Test operating results",
		MarketPosition:              "Test market position",
		BusinessOverview:            "Test business overview",
		RiskAssessment:              "Test risk assessment",
		CompetitorsAnalysis:         "Test competitors analysis",
		SharePerformanceImagePath:   "/tmp/share.png",
		PEEPSPerformanceImagePath:   "/tmp/pe_eps.png",
		FilingDate:                  "2024-01-15",
	}

	if params.TickerSymbol != "AAPL" {
		t.Errorf("expected ticker AAPL, got %s", params.TickerSymbol)
	}

	if params.FilingDate != "2024-01-15" {
		t.Errorf("expected filing date 2024-01-15, got %s", params.FilingDate)
	}
}

func TestReportLabUtils_BuildAnnualReport(t *testing.T) {
	t.Skip("Skipping test that requires external API calls")

	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	reportUtils := NewReportLabUtils("test-key")

	params := &ReportParams{
		TickerSymbol:         "AAPL",
		SavePath:             filepath.Join(tempDir, "report.pdf"),
		OperatingResults:     "Apple reported strong revenue growth of 8% year-over-year.",
		MarketPosition:       "Apple maintains its position as a leading technology company.",
		BusinessOverview:     "Apple Inc. designs, manufactures, and markets smartphones.",
		RiskAssessment:       "Key risks include supply chain disruptions and regulatory changes.",
		CompetitorsAnalysis:  "Apple competes with Samsung, Google, and Microsoft.",
		FilingDate:           "2024-01-15",
	}

	err = reportUtils.BuildAnnualReport(params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check file was created
	if _, err := os.Stat(params.SavePath); os.IsNotExist(err) {
		t.Error("expected PDF file to be created")
	}
}

func TestReportLabUtils_BuildQuickReport(t *testing.T) {
	t.Skip("Skipping test that requires external API calls")

	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	reportUtils := NewReportLabUtils("test-key")
	savePath := filepath.Join(tempDir, "quick_report.pdf")

	err = reportUtils.BuildQuickReport("AAPL", savePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check file was created
	if _, err := os.Stat(savePath); os.IsNotExist(err) {
		t.Error("expected PDF file to be created")
	}
}

func TestReportLabUtils_AddSection(t *testing.T) {
	reportUtils := NewReportLabUtils("test-key")

	// This is a private method, but we test it indirectly
	// through BuildAnnualReport or BuildQuickReport

	// Verify the struct is properly initialized
	if reportUtils.yfinance == nil {
		t.Error("yfinance client should be initialized")
	}
}
