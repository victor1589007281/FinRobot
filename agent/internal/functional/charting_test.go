package functional

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewChartUtils(t *testing.T) {
	chartUtils := NewChartUtils("test-key")

	if chartUtils == nil {
		t.Error("expected non-nil chart utils")
	}

	if chartUtils.yfinance == nil {
		t.Error("expected non-nil yfinance client")
	}

	if chartUtils.fmp == nil {
		t.Error("expected non-nil FMP client")
	}
}

func TestChartUtils_PlotSharePerformance(t *testing.T) {
	t.Skip("Skipping test that requires external API calls")

	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	chartUtils := NewChartUtils("test-key")
	savePath := filepath.Join(tempDir, "share_performance.html")

	err = chartUtils.PlotSharePerformance("AAPL", "2024-01-01", "2024-01-31", savePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check file was created
	if _, err := os.Stat(savePath); os.IsNotExist(err) {
		t.Error("expected file to be created")
	}
}

func TestChartUtils_PlotPEEPS(t *testing.T) {
	t.Skip("Skipping test that requires external API calls")

	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	chartUtils := NewChartUtils("test-key")
	savePath := filepath.Join(tempDir, "pe_eps.html")

	err = chartUtils.PlotPEEPS("AAPL", savePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestChartUtils_PlotFinancialMetrics(t *testing.T) {
	t.Skip("Skipping test that requires external API calls")

	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	chartUtils := NewChartUtils("test-key")
	savePath := filepath.Join(tempDir, "financial_metrics.html")

	err = chartUtils.PlotFinancialMetrics("AAPL", 5, savePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestChartUtils_PlotCompetitorComparison(t *testing.T) {
	t.Skip("Skipping test that requires external API calls")

	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	chartUtils := NewChartUtils("test-key")
	savePath := filepath.Join(tempDir, "competitor_comparison.html")

	err = chartUtils.PlotCompetitorComparison("AAPL", []string{"MSFT", "GOOGL"}, "Revenue", savePath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
