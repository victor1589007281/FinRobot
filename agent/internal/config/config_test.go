package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg == nil {
		t.Fatal("expected non-nil config")
	}

	// Test LLM defaults
	if cfg.LLM.Provider != "openai" {
		t.Errorf("expected provider 'openai', got '%s'", cfg.LLM.Provider)
	}

	if cfg.LLM.Model != "gpt-4o" {
		t.Errorf("expected model 'gpt-4o', got '%s'", cfg.LLM.Model)
	}

	if cfg.LLM.BaseURL != "https://api.openai.com/v1" {
		t.Errorf("expected base URL 'https://api.openai.com/v1', got '%s'", cfg.LLM.BaseURL)
	}

	if cfg.LLM.Timeout != 120 {
		t.Errorf("expected timeout 120, got %d", cfg.LLM.Timeout)
	}

	if cfg.LLM.Temperature != 0.5 {
		t.Errorf("expected temperature 0.5, got %f", cfg.LLM.Temperature)
	}

	// Test Agent defaults
	if cfg.Agent.Default != "Expert_Investor" {
		t.Errorf("expected default agent 'Expert_Investor', got '%s'", cfg.Agent.Default)
	}

	if cfg.Agent.MaxTurns != 50 {
		t.Errorf("expected max turns 50, got %d", cfg.Agent.MaxTurns)
	}

	if cfg.Agent.HumanInputMode != "NEVER" {
		t.Errorf("expected human input mode 'NEVER', got '%s'", cfg.Agent.HumanInputMode)
	}

	// Test Output defaults
	if cfg.Output.WorkDir != "./output" {
		t.Errorf("expected work dir './output', got '%s'", cfg.Output.WorkDir)
	}

	if cfg.Output.ReportDir != "./reports" {
		t.Errorf("expected report dir './reports', got '%s'", cfg.Output.ReportDir)
	}
}

func TestLoadConfig_FromFile(t *testing.T) {
	// Create temp config file
	tempDir, err := os.MkdirTemp("", "finrobot-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configContent := `
llm:
  provider: openai
  model: gpt-4
  base_url: https://custom.api.com/v1
  timeout: 60
  temperature: 0.7

agent:
  default: Market_Analyst
  max_turns: 30
  human_input_mode: ALWAYS

output:
  work_dir: /tmp/output
  report_dir: /tmp/reports
`

	configPath := filepath.Join(tempDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write config file: %v", err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify loaded values
	if cfg.LLM.Model != "gpt-4" {
		t.Errorf("expected model 'gpt-4', got '%s'", cfg.LLM.Model)
	}

	if cfg.LLM.BaseURL != "https://custom.api.com/v1" {
		t.Errorf("expected custom base URL, got '%s'", cfg.LLM.BaseURL)
	}

	if cfg.LLM.Timeout != 60 {
		t.Errorf("expected timeout 60, got %d", cfg.LLM.Timeout)
	}

	if cfg.Agent.Default != "Market_Analyst" {
		t.Errorf("expected default agent 'Market_Analyst', got '%s'", cfg.Agent.Default)
	}

	if cfg.Agent.MaxTurns != 30 {
		t.Errorf("expected max turns 30, got %d", cfg.Agent.MaxTurns)
	}
}

func TestLoadConfig_WithEnvVars(t *testing.T) {
	// Set environment variables
	os.Setenv("OPENAI_API_KEY", "test-openai-key")
	os.Setenv("FINNHUB_API_KEY", "test-finnhub-key")
	os.Setenv("FMP_API_KEY", "test-fmp-key")
	defer func() {
		os.Unsetenv("OPENAI_API_KEY")
		os.Unsetenv("FINNHUB_API_KEY")
		os.Unsetenv("FMP_API_KEY")
	}()

	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.LLM.APIKey != "test-openai-key" {
		t.Errorf("expected API key from env, got '%s'", cfg.LLM.APIKey)
	}

	if cfg.APIKeys.FinnHub != "test-finnhub-key" {
		t.Errorf("expected FinnHub key from env, got '%s'", cfg.APIKeys.FinnHub)
	}

	if cfg.APIKeys.FMP != "test-fmp-key" {
		t.Errorf("expected FMP key from env, got '%s'", cfg.APIKeys.FMP)
	}
}

func TestLoadConfig_FileNotFound(t *testing.T) {
	// LoadConfig should not fail if file is not found
	// It should use defaults
	cfg, err := LoadConfig("/non/existent/path/config.yaml")
	if err != nil {
		t.Fatalf("unexpected error for non-existent file: %v", err)
	}

	// Should return default config
	if cfg.LLM.Provider != "openai" {
		t.Errorf("expected default provider 'openai', got '%s'", cfg.LLM.Provider)
	}
}

func TestConfig_Validate(t *testing.T) {
	cfg := DefaultConfig()

	err := cfg.Validate()
	if err != nil {
		t.Errorf("validation should pass for default config: %v", err)
	}
}

func TestLLMConfig_Fields(t *testing.T) {
	llmConfig := LLMConfig{
		Provider:    "openai",
		Model:       "gpt-4",
		APIKey:      "test-key",
		BaseURL:     "https://api.openai.com/v1",
		Timeout:     120,
		Temperature: 0.5,
	}

	if llmConfig.Provider != "openai" {
		t.Errorf("expected provider 'openai', got '%s'", llmConfig.Provider)
	}

	if llmConfig.Model != "gpt-4" {
		t.Errorf("expected model 'gpt-4', got '%s'", llmConfig.Model)
	}
}

func TestAPIKeysConfig_Fields(t *testing.T) {
	apiKeys := APIKeysConfig{
		FinnHub: "finnhub-key",
		FMP:     "fmp-key",
		SEC:     "sec-key",
	}

	if apiKeys.FinnHub != "finnhub-key" {
		t.Errorf("expected FinnHub key 'finnhub-key', got '%s'", apiKeys.FinnHub)
	}

	if apiKeys.FMP != "fmp-key" {
		t.Errorf("expected FMP key 'fmp-key', got '%s'", apiKeys.FMP)
	}

	if apiKeys.SEC != "sec-key" {
		t.Errorf("expected SEC key 'sec-key', got '%s'", apiKeys.SEC)
	}
}
