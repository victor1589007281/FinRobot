// Package llm provides LLM client abstraction
package llm

import (
	"context"

	"github.com/cloudwego/eino/schema"
)

// Client defines the interface for LLM clients
type Client interface {
	// Chat sends messages and returns a response
	Chat(ctx context.Context, messages []*schema.Message) (*schema.Message, error)

	// ChatStream sends messages and streams the response
	ChatStream(ctx context.Context, messages []*schema.Message) (<-chan *schema.Message, error)

	// GetModel returns the model name
	GetModel() string
}

// ChatRequest represents a chat request
type ChatRequest struct {
	Messages    []*schema.Message
	Temperature float64
	MaxTokens   int
	Tools       []schema.ToolInfo
}

// ChatResponse represents a chat response
type ChatResponse struct {
	Message   *schema.Message
	ToolCalls []ToolCall
}

// ToolCall represents a tool call from LLM
type ToolCall struct {
	ID       string
	Name     string
	Arguments string
}

// Config holds LLM client configuration
type Config struct {
	Provider    string
	Model       string
	APIKey      string
	BaseURL     string
	Timeout     int
	Temperature float64
}

// NewClient creates a new LLM client based on provider
func NewClient(cfg *Config) (Client, error) {
	switch cfg.Provider {
	case "openai", "":
		return NewOpenAIClient(cfg)
	default:
		return NewOpenAIClient(cfg) // Default to OpenAI-compatible
	}
}
