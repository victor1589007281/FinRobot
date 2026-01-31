// Package workflow provides agent workflow implementations
package workflow

import (
	"context"
	"fmt"
	"strings"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/agents"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/llm"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/tools"
)

// SingleAssistant represents a single agent workflow
type SingleAssistant struct {
	agent       *agents.FinRobotAgent
	maxTurns    int
	terminated  bool
}

// SingleAssistantConfig holds configuration for SingleAssistant
type SingleAssistantConfig struct {
	AgentName    string
	AgentConfig  *agents.AgentConfig
	LLMConfig    *llm.Config
	MaxTurns     int
	Tools        []tools.Tool
}

// NewSingleAssistant creates a new SingleAssistant workflow
func NewSingleAssistant(cfg *SingleAssistantConfig) (*SingleAssistant, error) {
	// Create LLM client
	llmClient, err := llm.NewClient(cfg.LLMConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM client: %w", err)
	}

	// Create agent
	var agent *agents.FinRobotAgent
	if cfg.AgentConfig != nil {
		agent, err = agents.NewFinRobotAgent(cfg.AgentConfig, llmClient)
	} else {
		agent, err = agents.NewFinRobotAgentByName(cfg.AgentName, llmClient)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}

	// Register tools
	if len(cfg.Tools) > 0 {
		agent.RegisterTools(cfg.Tools)
	}

	maxTurns := cfg.MaxTurns
	if maxTurns == 0 {
		maxTurns = 10
	}

	return &SingleAssistant{
		agent:    agent,
		maxTurns: maxTurns,
	}, nil
}

// Chat initiates a conversation with the agent
func (s *SingleAssistant) Chat(ctx context.Context, message string) (string, error) {
	s.terminated = false
	var lastResponse string
	var turn int

	for turn = 0; turn < s.maxTurns && !s.terminated; turn++ {
		var response string
		var err error

		if turn == 0 {
			response, err = s.agent.Chat(ctx, message)
		} else {
			// Continue conversation if not terminated
			if !s.agent.IsTerminated(lastResponse) {
				break
			}
			response, err = s.agent.Chat(ctx, "Please continue.")
		}

		if err != nil {
			return "", fmt.Errorf("chat failed at turn %d: %w", turn, err)
		}

		lastResponse = response

		// Check for termination
		if s.agent.IsTerminated(response) {
			s.terminated = true
			// Remove TERMINATE from the response
			lastResponse = strings.TrimSuffix(strings.TrimSpace(response), agents.TerminationMessage)
			lastResponse = strings.TrimSpace(lastResponse)
		}
	}

	fmt.Printf("Chat finished after %d turns. Terminated: %v\n", turn, s.terminated)
	return lastResponse, nil
}

// ChatStream streams the conversation response
func (s *SingleAssistant) ChatStream(ctx context.Context, message string) (<-chan string, error) {
	ch := make(chan string, 100)

	go func() {
		defer close(ch)

		response, err := s.Chat(ctx, message)
		if err != nil {
			ch <- fmt.Sprintf("Error: %v", err)
			return
		}

		// Stream word by word for demonstration
		words := strings.Fields(response)
		for _, word := range words {
			ch <- word + " "
		}
	}()

	return ch, nil
}

// Reset clears the conversation state
func (s *SingleAssistant) Reset() {
	s.agent.Reset()
	s.terminated = false
}

// IsTerminated returns whether the conversation has terminated
func (s *SingleAssistant) IsTerminated() bool {
	return s.terminated
}

// GetAgent returns the underlying agent
func (s *SingleAssistant) GetAgent() *agents.FinRobotAgent {
	return s.agent
}
