// +build integration

package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/agents"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/agents/workflow"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/config"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/llm"
)

func skipIfNoAPIKey(t *testing.T) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}
}

func TestSingleAssistantWorkflow_Integration(t *testing.T) {
	skipIfNoAPIKey(t)

	cfg, err := config.LoadConfig("")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	llmClient, err := llm.NewOpenAIClient(cfg)
	if err != nil {
		t.Fatalf("failed to create LLM client: %v", err)
	}

	agentConfig, found := agents.GetAgentConfig("Market_Analyst")
	if !found {
		t.Fatal("Market_Analyst not found")
	}

	agent, err := agents.NewFinRobotAgent(agentConfig, llmClient)
	if err != nil {
		t.Fatalf("failed to create agent: %v", err)
	}

	wf := workflow.NewSingleAssistant(agent, &workflow.WorkflowConfig{
		MaxTurns:       10,
		HumanInputMode: "NEVER",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	result, err := wf.Run(ctx, "What is the current stock price trend for AAPL?")
	if err != nil {
		t.Fatalf("workflow error: %v", err)
	}

	if result == "" {
		t.Error("expected non-empty result")
	}

	t.Logf("Workflow result: %s", result[:min(500, len(result))])
}

func TestMultiAssistantWorkflow_Integration(t *testing.T) {
	skipIfNoAPIKey(t)

	cfg, err := config.LoadConfig("")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	llmClient, err := llm.NewOpenAIClient(cfg)
	if err != nil {
		t.Fatalf("failed to create LLM client: %v", err)
	}

	// Create multiple agents
	agentNames := []string{"Market_Analyst", "Financial_Analyst"}
	var agentList []*agents.FinRobotAgent

	for _, name := range agentNames {
		agentConfig, found := agents.GetAgentConfig(name)
		if !found {
			t.Fatalf("agent %s not found", name)
		}

		agent, err := agents.NewFinRobotAgent(agentConfig, llmClient)
		if err != nil {
			t.Fatalf("failed to create agent %s: %v", name, err)
		}
		agentList = append(agentList, agent)
	}

	wf := workflow.NewMultiAssistant(agentList, &workflow.WorkflowConfig{
		MaxTurns:       15,
		HumanInputMode: "NEVER",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	result, err := wf.Run(ctx, "Analyze MSFT stock: get the stock data and provide financial analysis.")
	if err != nil {
		t.Fatalf("workflow error: %v", err)
	}

	if result == "" {
		t.Error("expected non-empty result")
	}

	t.Logf("Multi-assistant workflow result: %s", result[:min(500, len(result))])
}

func TestReportGeneration_Integration(t *testing.T) {
	skipIfNoAPIKey(t)

	if os.Getenv("FMP_API_KEY") == "" {
		t.Skip("FMP_API_KEY not set, skipping report generation test")
	}

	cfg, err := config.LoadConfig("")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	llmClient, err := llm.NewOpenAIClient(cfg)
	if err != nil {
		t.Fatalf("failed to create LLM client: %v", err)
	}

	agentConfig, found := agents.GetAgentConfig("Expert_Investor")
	if !found {
		t.Fatal("Expert_Investor not found")
	}

	agent, err := agents.NewFinRobotAgent(agentConfig, llmClient)
	if err != nil {
		t.Fatalf("failed to create agent: %v", err)
	}

	// Create temp directory for output
	tempDir, err := os.MkdirTemp("", "finrobot-integration-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	wf := workflow.NewSingleAssistant(agent, &workflow.WorkflowConfig{
		MaxTurns:       30,
		HumanInputMode: "NEVER",
		WorkDir:        tempDir,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	prompt := `Generate a brief financial analysis report for AAPL. 
Include:
1. Company overview
2. Recent financial performance
3. Risk assessment

Save the output to the work directory.`

	result, err := wf.Run(ctx, prompt)
	if err != nil {
		t.Fatalf("workflow error: %v", err)
	}

	if result == "" {
		t.Error("expected non-empty result")
	}

	t.Logf("Report generation result: %s", result[:min(500, len(result))])
}

// Helper function
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
