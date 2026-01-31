// +build integration

package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/config"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/llm"
	"github.com/cloudwego/eino/schema"
)

func TestOpenAIClient_Integration(t *testing.T) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	cfg, err := config.LoadConfig("")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	client, err := llm.NewOpenAIClient(cfg)
	if err != nil {
		t.Fatalf("failed to create OpenAI client: %v", err)
	}

	t.Run("SimpleChat", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		messages := []*schema.Message{
			{
				Role:    schema.System,
				Content: "You are a helpful assistant. Be concise.",
			},
			{
				Role:    schema.User,
				Content: "What is 2+2?",
			},
		}

		response, err := client.Chat(ctx, messages)
		if err != nil {
			t.Fatalf("chat error: %v", err)
		}

		if response == nil {
			t.Fatal("expected non-nil response")
		}

		if response.Content == "" {
			t.Error("expected non-empty response content")
		}

		t.Logf("Response: %s", response.Content)
	})

	t.Run("FinancialQuestion", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		messages := []*schema.Message{
			{
				Role:    schema.System,
				Content: "You are a financial analyst. Provide brief, accurate analysis.",
			},
			{
				Role:    schema.User,
				Content: "What is a P/E ratio and why is it important?",
			},
		}

		response, err := client.Chat(ctx, messages)
		if err != nil {
			t.Fatalf("chat error: %v", err)
		}

		if response.Content == "" {
			t.Error("expected non-empty response content")
		}

		// Check that the response mentions P/E ratio concepts
		content := response.Content
		if !containsAny(content, []string{"price", "earnings", "valuation", "ratio"}) {
			t.Error("expected response to discuss P/E ratio concepts")
		}

		t.Logf("Financial Response: %s", content[:min(300, len(content))])
	})

	t.Run("MultiTurnConversation", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		messages := []*schema.Message{
			{
				Role:    schema.System,
				Content: "You are a financial advisor.",
			},
			{
				Role:    schema.User,
				Content: "I'm interested in tech stocks.",
			},
		}

		response1, err := client.Chat(ctx, messages)
		if err != nil {
			t.Fatalf("first chat error: %v", err)
		}

		// Add response to messages
		messages = append(messages, response1)
		messages = append(messages, &schema.Message{
			Role:    schema.User,
			Content: "What are the risks?",
		})

		response2, err := client.Chat(ctx, messages)
		if err != nil {
			t.Fatalf("second chat error: %v", err)
		}

		if response2.Content == "" {
			t.Error("expected non-empty response content")
		}

		// Should mention risks
		if !containsAny(response2.Content, []string{"risk", "volatil", "market", "decline"}) {
			t.Error("expected response to discuss risks")
		}

		t.Logf("Multi-turn Response: %s", response2.Content[:min(300, len(response2.Content))])
	})
}

func TestOpenAIClient_Streaming(t *testing.T) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		t.Skip("OPENAI_API_KEY not set, skipping integration test")
	}

	cfg, err := config.LoadConfig("")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	client, err := llm.NewOpenAIClient(cfg)
	if err != nil {
		t.Fatalf("failed to create OpenAI client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "You are a helpful assistant. Be concise.",
		},
		{
			Role:    schema.User,
			Content: "Count from 1 to 5.",
		},
	}

	streamChan, err := client.ChatStream(ctx, messages)
	if err != nil {
		t.Fatalf("stream error: %v", err)
	}

	var fullContent string
	chunkCount := 0

	for chunk := range streamChan {
		fullContent += chunk.Content
		chunkCount++
	}

	if chunkCount == 0 {
		t.Error("expected at least one chunk")
	}

	if fullContent == "" {
		t.Error("expected non-empty streamed content")
	}

	t.Logf("Received %d chunks, total content: %s", chunkCount, fullContent)
}

// Helper function
func containsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		for i := 0; i <= len(s)-len(substr); i++ {
			if s[i:i+len(substr)] == substr {
				return true
			}
		}
	}
	return false
}
