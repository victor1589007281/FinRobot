// Package main provides the CLI entry point for FinRobot
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/agents"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/agents/workflow"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/config"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/functional"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/llm"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/tools"
)

var (
	cfgFile string
	cfg     *config.Config
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "finrobot",
		Short: "FinRobot - AI Agent Platform for Financial Analysis",
		Long: `FinRobot is an AI Agent platform tailored for financial applications,
powered by Large Language Models (LLMs). It provides automated investment research,
equity analysis, and financial report generation.`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			var err error
			cfg, err = config.LoadConfig(cfgFile)
			return err
		},
	}

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file path")

	rootCmd.AddCommand(forecastCmd())
	rootCmd.AddCommand(reportCmd())
	rootCmd.AddCommand(analyzeCmd())
	rootCmd.AddCommand(chatCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// forecastCmd creates the forecast command
func forecastCmd() *cobra.Command {
	var ticker string
	var date string
	var debug bool

	cmd := &cobra.Command{
		Use:   "forecast",
		Short: "Predict stock price movement direction",
		Long:  `Use Market Analyst agent to predict stock price movements based on company financials and news.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if ticker == "" {
				return fmt.Errorf("ticker symbol is required")
			}

			if date == "" {
				date = time.Now().Format("2006-01-02")
			}

			return runForecast(ticker, date, debug)
		},
	}

	cmd.Flags().StringVar(&ticker, "ticker", "", "Stock ticker symbol (e.g., NVDA)")
	cmd.Flags().StringVar(&date, "date", "", "Analysis date (YYYY-MM-DD), defaults to today")
	cmd.Flags().BoolVar(&debug, "debug", false, "Enable debug mode")

	return cmd
}

// reportCmd creates the report command
func reportCmd() *cobra.Command {
	var ticker string
	var year string
	var outputDir string

	cmd := &cobra.Command{
		Use:   "report",
		Short: "Generate equity research report",
		Long:  `Use Expert Investor agent to generate a comprehensive equity research report in PDF format.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if ticker == "" {
				return fmt.Errorf("ticker symbol is required")
			}

			if year == "" {
				year = fmt.Sprintf("%d", time.Now().Year()-1)
			}

			if outputDir == "" {
				outputDir = "./reports"
			}

			return runReport(ticker, year, outputDir)
		},
	}

	cmd.Flags().StringVar(&ticker, "ticker", "", "Stock ticker symbol (e.g., MSFT)")
	cmd.Flags().StringVar(&year, "year", "", "Fiscal year (e.g., 2023)")
	cmd.Flags().StringVar(&outputDir, "output", "", "Output directory for reports")

	return cmd
}

// analyzeCmd creates the analyze command
func analyzeCmd() *cobra.Command {
	var ticker string
	var analysisType string

	cmd := &cobra.Command{
		Use:   "analyze",
		Short: "Perform financial analysis",
		Long:  `Perform various types of financial analysis on a company.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if ticker == "" {
				return fmt.Errorf("ticker symbol is required")
			}

			return runAnalysis(ticker, analysisType)
		},
	}

	cmd.Flags().StringVar(&ticker, "ticker", "", "Stock ticker symbol")
	cmd.Flags().StringVar(&analysisType, "type", "summary", "Analysis type: summary, income, balance, cashflow, risk")

	return cmd
}

// chatCmd creates the chat command
func chatCmd() *cobra.Command {
	var agentName string

	cmd := &cobra.Command{
		Use:   "chat",
		Short: "Interactive chat with FinRobot agent",
		Long:  `Start an interactive chat session with a FinRobot agent.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runChat(agentName)
		},
	}

	cmd.Flags().StringVar(&agentName, "agent", "Market_Analyst", "Agent name to chat with")

	return cmd
}

// runForecast executes the market forecasting workflow
func runForecast(ticker, date string, debug bool) error {
	ctx := context.Background()

	fmt.Printf("🔍 Analyzing %s as of %s...\n\n", ticker, date)

	// Create data source tools
	dsTools := tools.NewDataSourceTools(cfg.APIKeys.FinnHub, cfg.APIKeys.FMP)
	registry := tools.NewRegistry()
	dsTools.RegisterAll(registry)

	// Create single assistant
	assistant, err := workflow.NewSingleAssistant(&workflow.SingleAssistantConfig{
		AgentName: "Market_Analyst",
		LLMConfig: &llm.Config{
			Provider:    cfg.LLM.Provider,
			Model:       cfg.LLM.Model,
			APIKey:      cfg.LLM.APIKey,
			BaseURL:     cfg.LLM.BaseURL,
			Timeout:     cfg.LLM.Timeout,
			Temperature: cfg.LLM.Temperature,
		},
		MaxTurns: cfg.Agent.MaxTurns,
		Tools:    registry.GetAll(),
	})
	if err != nil {
		return fmt.Errorf("failed to create assistant: %w", err)
	}

	// Build the forecast prompt
	prompt := fmt.Sprintf(`Use all the tools provided to retrieve information available for %s upon %s. 
Analyze the positive developments and potential concerns of %s with 2-4 most important factors respectively and keep them concise. 
Most factors should be inferred from company related news. 
Then make a rough prediction (e.g. up/down by 2-3%%) of the %s stock price movement for next week. 
Provide a summary analysis to support your prediction.`,
		ticker, date, ticker, ticker)

	// Execute
	response, err := assistant.Chat(ctx, prompt)
	if err != nil {
		return fmt.Errorf("forecast failed: %w", err)
	}

	fmt.Println("\n📊 Market Forecast Result:")
	fmt.Println("=" + string(make([]byte, 50)))
	fmt.Println(response)

	return nil
}

// runReport executes the equity research report workflow
func runReport(ticker, year, outputDir string) error {
	ctx := context.Background()

	fmt.Printf("📝 Generating equity research report for %s (FY%s)...\n\n", ticker, year)

	// Create data source tools
	dsTools := tools.NewDataSourceTools(cfg.APIKeys.FinnHub, cfg.APIKeys.FMP)
	registry := tools.NewRegistry()
	dsTools.RegisterAll(registry)

	// Create single assistant with Expert Investor
	assistant, err := workflow.NewSingleAssistant(&workflow.SingleAssistantConfig{
		AgentName: "Expert_Investor",
		LLMConfig: &llm.Config{
			Provider:    cfg.LLM.Provider,
			Model:       cfg.LLM.Model,
			APIKey:      cfg.LLM.APIKey,
			BaseURL:     cfg.LLM.BaseURL,
			Timeout:     cfg.LLM.Timeout,
			Temperature: cfg.LLM.Temperature,
		},
		MaxTurns: 50,
		Tools:    registry.GetAll(),
	})
	if err != nil {
		return fmt.Errorf("failed to create assistant: %w", err)
	}

	// Build the report prompt
	prompt := fmt.Sprintf(`With the tools you've been provided, write an annual equity research report based on %s's %s 10-K report.
Pay attention to the following:
1. Gather preliminary data including 10-K report sections, market data, and financial ratios
2. Analyze financial statements: income statement, balance sheet, and cash flow
3. Write company overview and performance analysis
4. Assess risks based on 10-K risk factors section
5. The report should be comprehensive with specific data support
6. Format the output as a professional equity research report

Work directory: %s`, ticker, year, outputDir)

	// Execute
	response, err := assistant.Chat(ctx, prompt)
	if err != nil {
		return fmt.Errorf("report generation failed: %w", err)
	}

	fmt.Println("\n📄 Report Generated:")
	fmt.Println("=" + string(make([]byte, 50)))
	fmt.Println(response)

	// Also generate a quick PDF report
	reportUtils := functional.NewReportLabUtils(cfg.APIKeys.FMP)
	pdfPath := fmt.Sprintf("%s/%s_Quick_Report.pdf", outputDir, ticker)
	if err := reportUtils.BuildQuickReport(ticker, pdfPath); err != nil {
		fmt.Printf("Warning: PDF generation failed: %v\n", err)
	} else {
		fmt.Printf("\n📁 PDF Report saved to: %s\n", pdfPath)
	}

	return nil
}

// runAnalysis executes various financial analyses
func runAnalysis(ticker, analysisType string) error {
	fmt.Printf("📊 Running %s analysis for %s...\n\n", analysisType, ticker)

	analyzer := functional.NewReportAnalysisUtils(cfg.APIKeys.FMP)
	year := fmt.Sprintf("%d", time.Now().Year()-1)
	outputDir := "./output"

	var result string
	var err error

	switch analysisType {
	case "income":
		result, err = analyzer.AnalyzeIncomeStmt(ticker, year, fmt.Sprintf("%s/income_analysis.txt", outputDir))
	case "balance":
		result, err = analyzer.AnalyzeBalanceSheet(ticker, year, fmt.Sprintf("%s/balance_analysis.txt", outputDir))
	case "cashflow":
		result, err = analyzer.AnalyzeCashFlow(ticker, year, fmt.Sprintf("%s/cashflow_analysis.txt", outputDir))
	case "risk":
		result, err = analyzer.GetRiskAssessment(ticker, year, fmt.Sprintf("%s/risk_analysis.txt", outputDir))
	case "summary":
		result, err = analyzer.AnalyzeCompanyDescription(ticker, year, fmt.Sprintf("%s/company_summary.txt", outputDir))
	default:
		return fmt.Errorf("unknown analysis type: %s", analysisType)
	}

	if err != nil {
		return fmt.Errorf("analysis failed: %w", err)
	}

	fmt.Println(result)
	return nil
}

// runChat starts an interactive chat session
func runChat(agentName string) error {
	ctx := context.Background()

	// Validate agent name
	if _, exists := agents.GetAgentConfig(agentName); !exists {
		fmt.Println("Available agents:")
		for _, name := range agents.ListAgents() {
			fmt.Printf("  - %s\n", name)
		}
		return fmt.Errorf("unknown agent: %s", agentName)
	}

	fmt.Printf("💬 Starting chat with %s...\n", agentName)
	fmt.Println("Type 'exit' or 'quit' to end the conversation.")
	fmt.Println("=" + string(make([]byte, 50)))

	// Create data source tools
	dsTools := tools.NewDataSourceTools(cfg.APIKeys.FinnHub, cfg.APIKeys.FMP)
	registry := tools.NewRegistry()
	dsTools.RegisterAll(registry)

	// Create assistant
	assistant, err := workflow.NewSingleAssistant(&workflow.SingleAssistantConfig{
		AgentName: agentName,
		LLMConfig: &llm.Config{
			Provider:    cfg.LLM.Provider,
			Model:       cfg.LLM.Model,
			APIKey:      cfg.LLM.APIKey,
			BaseURL:     cfg.LLM.BaseURL,
			Timeout:     cfg.LLM.Timeout,
			Temperature: cfg.LLM.Temperature,
		},
		MaxTurns: cfg.Agent.MaxTurns,
		Tools:    registry.GetAll(),
	})
	if err != nil {
		return fmt.Errorf("failed to create assistant: %w", err)
	}

	// Simple interactive loop (for demonstration)
	fmt.Println("\nThis is a demonstration CLI. For full interactive mode, integrate with a terminal input library.")
	fmt.Println("\nExample usage:")
	fmt.Println("  finrobot forecast --ticker NVDA --date 2024-05-10")
	fmt.Println("  finrobot report --ticker MSFT --year 2023")
	fmt.Println("  finrobot analyze --ticker AAPL --type summary")

	// Demo message
	demoMessage := "What are the key things I should know about analyzing a company's financial health?"
	fmt.Printf("\n[Demo] User: %s\n\n", demoMessage)

	response, err := assistant.Chat(ctx, demoMessage)
	if err != nil {
		return fmt.Errorf("chat failed: %w", err)
	}

	fmt.Printf("[%s]: %s\n", agentName, response)

	return nil
}
