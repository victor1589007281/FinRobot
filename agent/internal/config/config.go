// Package config provides configuration management for FinRobot
package config

import (
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	LLM      LLMConfig      `mapstructure:"llm"`
	APIKeys  APIKeysConfig  `mapstructure:"api_keys"`
	Agent    AgentConfig    `mapstructure:"agent"`
	Output   OutputConfig   `mapstructure:"output"`
}

// LLMConfig represents LLM provider configuration
type LLMConfig struct {
	Provider    string  `mapstructure:"provider"`
	Model       string  `mapstructure:"model"`
	APIKey      string  `mapstructure:"api_key"`
	BaseURL     string  `mapstructure:"base_url"`
	Timeout     int     `mapstructure:"timeout"`
	Temperature float64 `mapstructure:"temperature"`
}

// APIKeysConfig represents external API keys
type APIKeysConfig struct {
	FinnHub string `mapstructure:"finnhub"`
	FMP     string `mapstructure:"fmp"`
	SEC     string `mapstructure:"sec"`
}

// AgentConfig represents agent behavior configuration
type AgentConfig struct {
	Default        string `mapstructure:"default"`
	MaxTurns       int    `mapstructure:"max_turns"`
	HumanInputMode string `mapstructure:"human_input_mode"`
}

// OutputConfig represents output directory configuration
type OutputConfig struct {
	WorkDir   string `mapstructure:"work_dir"`
	ReportDir string `mapstructure:"report_dir"`
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		LLM: LLMConfig{
			Provider:    "openai",
			Model:       "gpt-4o",
			APIKey:      os.Getenv("OPENAI_API_KEY"),
			BaseURL:     "https://api.openai.com/v1",
			Timeout:     120,
			Temperature: 0.5,
		},
		APIKeys: APIKeysConfig{
			FinnHub: os.Getenv("FINNHUB_API_KEY"),
			FMP:     os.Getenv("FMP_API_KEY"),
			SEC:     os.Getenv("SEC_API_KEY"),
		},
		Agent: AgentConfig{
			Default:        "Expert_Investor",
			MaxTurns:       50,
			HumanInputMode: "NEVER",
		},
		Output: OutputConfig{
			WorkDir:   "./output",
			ReportDir: "./reports",
		},
	}
}

// LoadConfig loads configuration from file and environment
func LoadConfig(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
	}

	// Read config file if exists
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
		// Config file not found, use defaults + env vars
	}

	// Environment variable binding
	viper.SetEnvPrefix("FINROBOT")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Override with environment variables
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		viper.Set("llm.api_key", apiKey)
	}
	if apiKey := os.Getenv("FINNHUB_API_KEY"); apiKey != "" {
		viper.Set("api_keys.finnhub", apiKey)
	}
	if apiKey := os.Getenv("FMP_API_KEY"); apiKey != "" {
		viper.Set("api_keys.fmp", apiKey)
	}
	if apiKey := os.Getenv("SEC_API_KEY"); apiKey != "" {
		viper.Set("api_keys.sec", apiKey)
	}

	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Add validation logic as needed
	return nil
}
