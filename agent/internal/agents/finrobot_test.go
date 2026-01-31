package agents

import (
	"context"
	"testing"

	"github.com/cloudwego/eino/schema"
)

// MockLLMClient implements llm.Client for testing
type MockLLMClient struct {
	responses []*schema.Message
	callCount int
}

func (m *MockLLMClient) Chat(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	m.callCount++
	if m.callCount <= len(m.responses) {
		return m.responses[m.callCount-1], nil
	}
	return &schema.Message{
		Role:    schema.Assistant,
		Content: "Default mock response TERMINATE",
	}, nil
}

func (m *MockLLMClient) ChatStream(ctx context.Context, messages []*schema.Message) (<-chan *schema.Message, error) {
	ch := make(chan *schema.Message, 1)
	go func() {
		defer close(ch)
		ch <- &schema.Message{
			Role:    schema.Assistant,
			Content: "Streamed response",
		}
	}()
	return ch, nil
}

func (m *MockLLMClient) GetModel() string {
	return "mock-model"
}

func TestNewFinRobotAgent(t *testing.T) {
	mockClient := &MockLLMClient{}

	config := &AgentConfig{
		Name:        "Test_Agent",
		Title:       "Test Agent",
		Profile:     "This is a test agent profile",
		Description: "Test agent description",
		Responsibilities: []string{
			"Test responsibility 1",
			"Test responsibility 2",
		},
		Toolkits: []string{},
	}

	agent, err := NewFinRobotAgent(config, mockClient)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if agent.GetName() != "Test_Agent" {
		t.Errorf("expected name Test_Agent, got %s", agent.GetName())
	}

	if agent.GetSystemMessage() != "This is a test agent profile" {
		t.Errorf("unexpected system message: %s", agent.GetSystemMessage())
	}
}

func TestNewFinRobotAgentByName(t *testing.T) {
	mockClient := &MockLLMClient{}

	agent, err := NewFinRobotAgentByName("Market_Analyst", mockClient)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if agent.GetName() != "Market_Analyst" {
		t.Errorf("expected name Market_Analyst, got %s", agent.GetName())
	}
}

func TestNewFinRobotAgentByName_NotFound(t *testing.T) {
	mockClient := &MockLLMClient{}

	_, err := NewFinRobotAgentByName("Non_Existent_Agent", mockClient)
	if err == nil {
		t.Error("expected error for non-existent agent")
	}
}

func TestFinRobotAgent_NilConfig(t *testing.T) {
	mockClient := &MockLLMClient{}

	_, err := NewFinRobotAgent(nil, mockClient)
	if err == nil {
		t.Error("expected error for nil config")
	}
}

func TestFinRobotAgent_Chat(t *testing.T) {
	mockClient := &MockLLMClient{
		responses: []*schema.Message{
			{
				Role:    schema.Assistant,
				Content: "This is a test response",
			},
		},
	}

	config := &AgentConfig{
		Name:        "Test_Agent",
		Profile:     "Test profile",
		Description: "Test description",
	}

	agent, err := NewFinRobotAgent(config, mockClient)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	response, err := agent.Chat(ctx, "Hello, test!")
	if err != nil {
		t.Fatalf("chat error: %v", err)
	}

	if response != "This is a test response" {
		t.Errorf("unexpected response: %s", response)
	}

	if mockClient.callCount != 1 {
		t.Errorf("expected 1 call, got %d", mockClient.callCount)
	}
}

func TestFinRobotAgent_Reset(t *testing.T) {
	mockClient := &MockLLMClient{
		responses: []*schema.Message{
			{
				Role:    schema.Assistant,
				Content: "Response 1",
			},
		},
	}

	config := &AgentConfig{
		Name:        "Test_Agent",
		Profile:     "Test profile",
		Description: "Test description",
	}

	agent, err := NewFinRobotAgent(config, mockClient)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	_, err = agent.Chat(ctx, "Message 1")
	if err != nil {
		t.Fatalf("chat error: %v", err)
	}

	// History should have messages
	if len(agent.GetHistory()) == 0 {
		t.Error("expected non-empty history after chat")
	}

	// Reset
	agent.Reset()

	// History should be empty
	if len(agent.GetHistory()) != 0 {
		t.Error("expected empty history after reset")
	}
}

func TestFinRobotAgent_IsTerminated(t *testing.T) {
	mockClient := &MockLLMClient{}

	config := &AgentConfig{
		Name:        "Test_Agent",
		Profile:     "Test profile",
		Description: "Test description",
	}

	agent, err := NewFinRobotAgent(config, mockClient)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		content    string
		terminated bool
	}{
		{"Regular message", false},
		{"Message with TERMINATE", true},
		{"TERMINATE", true},
		{"Some analysis TERMINATE", true},
		{"TERMINATED", false},
		{"terminate", false},
	}

	for _, tt := range tests {
		result := agent.IsTerminated(tt.content)
		if result != tt.terminated {
			t.Errorf("IsTerminated(%q) = %v, want %v", tt.content, result, tt.terminated)
		}
	}
}

func TestFinRobotAgent_GetDescription(t *testing.T) {
	mockClient := &MockLLMClient{}

	config := &AgentConfig{
		Name:        "Test_Agent",
		Profile:     "Test profile",
		Description: "Original description",
		Responsibilities: []string{
			"Responsibility 1",
			"Responsibility 2",
		},
	}

	agent, err := NewFinRobotAgent(config, mockClient)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	description := agent.GetDescription()
	if description == "" {
		t.Error("expected non-empty description")
	}

	// Should contain the agent name
	if !containsSubstring(description, "Test_Agent") {
		t.Error("description should contain agent name")
	}
}

// Helper function
func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
