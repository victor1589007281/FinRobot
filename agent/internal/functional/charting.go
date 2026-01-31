// Package functional provides chart generation utilities
package functional

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-echarts/go-echarts/v2/types"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/datasource"
)

// ChartUtils provides chart generation utilities
type ChartUtils struct {
	yfinance *datasource.YFinanceClient
	fmp      *datasource.FMPClient
}

// NewChartUtils creates a new ChartUtils instance
func NewChartUtils(fmpKey string) *ChartUtils {
	return &ChartUtils{
		yfinance: datasource.NewYFinanceClient(),
		fmp:      datasource.NewFMPClient(fmpKey),
	}
}

// PlotSharePerformance generates a stock price performance chart
func (c *ChartUtils) PlotSharePerformance(symbol, startDate, endDate, savePath string) error {
	// Get stock data
	stockData, err := c.yfinance.GetStockData(symbol, startDate, endDate)
	if err != nil {
		return fmt.Errorf("failed to get stock data: %w", err)
	}

	if len(stockData.Data) == 0 {
		return fmt.Errorf("no stock data available for %s", symbol)
	}

	// Prepare data for chart
	dates := make([]string, len(stockData.Data))
	prices := make([]opts.LineData, len(stockData.Data))
	volumes := make([]opts.BarData, len(stockData.Data))

	for i, d := range stockData.Data {
		dates[i] = d.Date.Format("2006-01-02")
		prices[i] = opts.LineData{Value: d.Close}
		volumes[i] = opts.BarData{Value: d.Volume}
	}

	// Create line chart for prices
	line := charts.NewLine()
	line.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Theme:  types.ThemeWesteros,
			Width:  "800px",
			Height: "400px",
		}),
		charts.WithTitleOpts(opts.Title{
			Title:    fmt.Sprintf("%s Share Performance", symbol),
			Subtitle: fmt.Sprintf("From %s to %s", startDate, endDate),
		}),
		charts.WithTooltipOpts(opts.Tooltip{
			Show:    opts.Bool(true),
			Trigger: "axis",
		}),
		charts.WithLegendOpts(opts.Legend{
			Show: opts.Bool(true),
		}),
		charts.WithXAxisOpts(opts.XAxis{
			Type: "category",
		}),
		charts.WithYAxisOpts(opts.YAxis{
			Type: "value",
			Name: "Price ($)",
		}),
	)

	line.SetXAxis(dates).
		AddSeries("Close Price", prices).
		SetSeriesOptions(
			charts.WithLineChartOpts(opts.LineChart{
				Smooth:     opts.Bool(true),
				ShowSymbol: opts.Bool(false),
			}),
			charts.WithAreaStyleOpts(opts.AreaStyle{
				Opacity: 0.2,
			}),
		)

	// Save to file
	dir := filepath.Dir(savePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	f, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	return line.Render(f)
}

// PlotPEEPS generates a PE ratio and EPS chart
func (c *ChartUtils) PlotPEEPS(symbol, savePath string) error {
	// Get financial metrics
	metrics, err := c.fmp.GetFinancialMetrics(symbol, 5)
	if err != nil {
		return fmt.Errorf("failed to get financial metrics: %w", err)
	}

	// Extract PE and EPS data
	var years []string
	var peData []opts.BarData
	var epsData []opts.LineData

	if epsMetrics, ok := metrics.Metrics["EPS"]; ok {
		for _, m := range epsMetrics {
			years = append(years, fmt.Sprintf("%d", m.Year))
			epsData = append(epsData, opts.LineData{Value: m.Value})
		}
	}

	// Create bar chart for PE with line for EPS
	bar := charts.NewBar()
	bar.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Theme:  types.ThemeWesteros,
			Width:  "800px",
			Height: "400px",
		}),
		charts.WithTitleOpts(opts.Title{
			Title:    fmt.Sprintf("%s PE Ratio & EPS", symbol),
			Subtitle: "Historical Performance",
		}),
		charts.WithTooltipOpts(opts.Tooltip{
			Show:    opts.Bool(true),
			Trigger: "axis",
		}),
		charts.WithLegendOpts(opts.Legend{
			Show: opts.Bool(true),
		}),
		charts.WithYAxisOpts(opts.YAxis{
			Type: "value",
			Name: "EPS ($)",
		}),
	)

	bar.SetXAxis(years).
		AddSeries("PE Ratio", peData).
		AddSeries("EPS", epsData)

	// Create overlay line chart
	line := charts.NewLine()
	line.SetXAxis(years).
		AddSeries("EPS Trend", epsData).
		SetSeriesOptions(
			charts.WithLineChartOpts(opts.LineChart{
				Smooth: opts.Bool(true),
			}),
		)

	bar.Overlap(line)

	// Save to file
	dir := filepath.Dir(savePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	f, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	return bar.Render(f)
}

// PlotFinancialMetrics generates a financial metrics comparison chart
func (c *ChartUtils) PlotFinancialMetrics(symbol string, years int, savePath string) error {
	metrics, err := c.fmp.GetFinancialMetrics(symbol, years)
	if err != nil {
		return fmt.Errorf("failed to get financial metrics: %w", err)
	}

	// Create radar chart for financial metrics
	radar := charts.NewRadar()
	radar.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Theme:  types.ThemeWesteros,
			Width:  "800px",
			Height: "600px",
		}),
		charts.WithTitleOpts(opts.Title{
			Title: fmt.Sprintf("%s Financial Metrics Overview", symbol),
		}),
		charts.WithTooltipOpts(opts.Tooltip{
			Show: opts.Bool(true),
		}),
	)

	// Define radar indicators
	indicators := []*opts.Indicator{
		{Name: "Revenue Growth", Max: 100},
		{Name: "Gross Margin", Max: 100},
		{Name: "Operating Margin", Max: 100},
		{Name: "Net Margin", Max: 100},
		{Name: "EBITDA Margin", Max: 100},
	}

	radar.SetGlobalOptions(
		charts.WithRadarComponentOpts(opts.RadarComponent{
			Indicator: indicators,
		}),
	)

	// Extract latest year data
	radarData := make([]float64, 5)
	if gm, ok := metrics.Metrics["Gross Margin"]; ok && len(gm) > 0 {
		radarData[1] = gm[0].Value
	}
	if om, ok := metrics.Metrics["Operating Margin"]; ok && len(om) > 0 {
		radarData[2] = om[0].Value
	}
	if nm, ok := metrics.Metrics["Net Margin"]; ok && len(nm) > 0 {
		radarData[3] = nm[0].Value
	}
	if em, ok := metrics.Metrics["EBITDA Margin"]; ok && len(em) > 0 {
		radarData[4] = em[0].Value
	}

	radar.AddSeries(symbol, []opts.RadarData{
		{Value: radarData, Name: symbol},
	})

	// Save to file
	dir := filepath.Dir(savePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	f, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	return radar.Render(f)
}

// PlotCompetitorComparison generates a competitor comparison chart
func (c *ChartUtils) PlotCompetitorComparison(symbol string, competitors []string, metric string, savePath string) error {
	// Get data for all companies
	allCompanies := append([]string{symbol}, competitors...)
	
	bar := charts.NewBar()
	bar.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Theme:  types.ThemeWesteros,
			Width:  "800px",
			Height: "400px",
		}),
		charts.WithTitleOpts(opts.Title{
			Title:    fmt.Sprintf("%s - Competitor Comparison", metric),
			Subtitle: fmt.Sprintf("%s vs %v", symbol, competitors),
		}),
		charts.WithTooltipOpts(opts.Tooltip{
			Show:    opts.Bool(true),
			Trigger: "axis",
		}),
		charts.WithLegendOpts(opts.Legend{
			Show: opts.Bool(true),
		}),
	)

	bar.SetXAxis(allCompanies)

	// Get metrics for each company
	var barData []opts.BarData
	for _, company := range allCompanies {
		metrics, err := c.fmp.GetFinancialMetrics(company, 1)
		if err != nil {
			barData = append(barData, opts.BarData{Value: 0})
			continue
		}
		
		if metricData, ok := metrics.Metrics[metric]; ok && len(metricData) > 0 {
			barData = append(barData, opts.BarData{Value: metricData[0].Value})
		} else {
			barData = append(barData, opts.BarData{Value: 0})
		}
	}

	bar.AddSeries(metric, barData)

	// Save to file
	dir := filepath.Dir(savePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	f, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	return bar.Render(f)
}
