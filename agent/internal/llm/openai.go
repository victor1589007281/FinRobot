// Package llm provides OpenAI client implementation
package llm

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
)

// OpenAIClient implements the Client interface for OpenAI
type OpenAIClient struct {
	model       *openai.ChatModel
	modelName   string
	temperature float64
}

// NewOpenAIClient creates a new OpenAI client
func NewOpenAIClient(cfg *Config) (*OpenAIClient, error) {
	opts := []openai.Option{
		openai.WithModel(cfg.Model),
		openai.WithAPIKey(cfg.APIKey),
		openai.WithTemperature(float32(cfg.Temperature)),
		openai.WithTimeout(time.Duration(cfg.Timeout) * time.Second),
	}

	if cfg.BaseURL != "" {
		opts = append(opts, openai.WithBaseURL(cfg.BaseURL))
	}

	model, err := openai.NewChatModel(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create OpenAI model: %w", err)
	}

	return &OpenAIClient{
		model:       model,
		modelName:   cfg.Model,
		temperature: cfg.Temperature,
	}, nil
}

// Chat sends messages and returns a response
func (c *OpenAIClient) Chat(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	resp, err := c.model.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("failed to generate response: %w", err)
	}
	return resp, nil
}

// ChatStream sends messages and streams the response
func (c *OpenAIClient) ChatStream(ctx context.Context, messages []*schema.Message) (<-chan *schema.Message, error) {
	reader, err := c.model.Stream(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("failed to start stream: %w", err)
	}

	ch := make(chan *schema.Message, 100)
	go func() {
		defer close(ch)
		defer reader.Close()

		for {
			msg, err := reader.Recv()
			if err != nil {
				return
			}
			ch <- msg
		}
	}()

	return ch, nil
}

// GetModel returns the model name
func (c *OpenAIClient) GetModel() string {
	return c.modelName
}

// BindTools binds tools to the model
func (c *OpenAIClient) BindTools(tools []schema.ToolInfo) error {
	return c.model.BindTools(tools)
}
