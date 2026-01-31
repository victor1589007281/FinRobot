package functional

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReportAnalysisUtils_AnalyzeIncomeStmt(t *testing.T) {
	// Create temp directory for test output
	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Note: This test requires mocking or actual API keys
	// For unit testing, we skip actual API calls
	t.Skip("Skipping test that requires external API calls")

	analyzer := NewReportAnalysisUtils("test-key")
	savePath := filepath.Join(tempDir, "income_analysis.txt")

	result, err := analyzer.AnalyzeIncomeStmt("AAPL", "2023", savePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == "" {
		t.Error("expected non-empty result")
	}

	// Check file was created
	if _, err := os.Stat(savePath); os.IsNotExist(err) {
		t.Error("expected file to be created")
	}
}

func TestReportAnalysisUtils_AnalyzeBalanceSheet(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	t.Skip("Skipping test that requires external API calls")

	analyzer := NewReportAnalysisUtils("test-key")
	savePath := filepath.Join(tempDir, "balance_analysis.txt")

	result, err := analyzer.AnalyzeBalanceSheet("AAPL", "2023", savePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == "" {
		t.Error("expected non-empty result")
	}
}

func TestReportAnalysisUtils_AnalyzeCashFlow(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	t.Skip("Skipping test that requires external API calls")

	analyzer := NewReportAnalysisUtils("test-key")
	savePath := filepath.Join(tempDir, "cashflow_analysis.txt")

	result, err := analyzer.AnalyzeCashFlow("AAPL", "2023", savePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result == "" {
		t.Error("expected non-empty result")
	}
}

func TestCombinePrompt(t *testing.T) {
	tests := []struct {
		name        string
		instruction string
		resource    string
		tableStr    string
		wantContains []string
	}{
		{
			name:        "with table",
			instruction: "Test instruction",
			resource:    "Test resource",
			tableStr:    "Test table",
			wantContains: []string{"Test instruction", "Test resource", "Test table"},
		},
		{
			name:        "without table",
			instruction: "Test instruction",
			resource:    "Test resource",
			tableStr:    "",
			wantContains: []string{"Test instruction", "Test resource"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := combinePrompt(tt.instruction, tt.resource, tt.tableStr)

			for _, want := range tt.wantContains {
				if !containsStr(result, want) {
					t.Errorf("result should contain %q", want)
				}
			}
		})
	}
}

func TestSaveToFile(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	testData := "Test content"
	filePath := filepath.Join(tempDir, "subdir", "test.txt")

	err = saveToFile(testData, filePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		t.Error("expected file to be created")
	}

	// Verify content
	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if string(content) != testData {
		t.Errorf("expected content %q, got %q", testData, string(content))
	}
}

func TestKeyData_Struct(t *testing.T) {
	keyData := &KeyData{
		Rating:            "Buy",
		TargetPrice:       200.0,
		AvgDailyVolume6M:  "50.00",
		ClosingPrice:      "175.50",
		MarketCap:         "2800000.00",
		FiftyTwoWeekRange: "124.17 - 199.62",
		BVPS:              "4.25",
		Currency:          "USD",
	}

	if keyData.Rating != "Buy" {
		t.Errorf("expected rating 'Buy', got %s", keyData.Rating)
	}

	if keyData.TargetPrice != 200.0 {
		t.Errorf("expected target price 200.0, got %f", keyData.TargetPrice)
	}

	if keyData.Currency != "USD" {
		t.Errorf("expected currency 'USD', got %s", keyData.Currency)
	}
}

func TestReportAnalysisUtils_GetKeyData(t *testing.T) {
	t.Skip("Skipping test that requires external API calls")

	analyzer := NewReportAnalysisUtils("test-key")
	filingDate := time.Now().AddDate(-1, 0, 0).Format("2006-01-02")

	keyData, err := analyzer.GetKeyData("AAPL", filingDate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if keyData == nil {
		t.Error("expected non-nil key data")
	}

	if keyData.Currency == "" {
		t.Error("expected non-empty currency")
	}
}

func TestNewReportAnalysisUtils(t *testing.T) {
	analyzer := NewReportAnalysisUtils("test-key")

	if analyzer == nil {
		t.Error("expected non-nil analyzer")
	}

	if analyzer.yfinance == nil {
		t.Error("expected non-nil yfinance client")
	}

	if analyzer.sec == nil {
		t.Error("expected non-nil SEC client")
	}

	if analyzer.fmp == nil {
		t.Error("expected non-nil FMP client")
	}
}

// Helper function
func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
