// Package agents provides the core FinRobot agent implementation
package agents

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/llm"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/tools"
)

// FinRobotAgent represents a financial AI agent
type FinRobotAgent struct {
	name          string
	systemMessage string
	description   string
	llmClient     llm.Client
	tools         []schema.ToolInfo
	toolExecutors map[string]tools.ToolExecutor
	history       []*schema.Message
}

// NewFinRobotAgent creates a new FinRobot agent
func NewFinRobotAgent(agentConfig *AgentConfig, llmClient llm.Client) (*FinRobotAgent, error) {
	if agentConfig == nil {
		return nil, fmt.Errorf("agent config cannot be nil")
	}

	agent := &FinRobotAgent{
		name:          agentConfig.Name,
		systemMessage: agentConfig.Profile,
		description:   agentConfig.Description,
		llmClient:     llmClient,
		tools:         make([]schema.ToolInfo, 0),
		toolExecutors: make(map[string]tools.ToolExecutor),
		history:       make([]*schema.Message, 0),
	}

	// Build description from responsibilities if available
	if len(agentConfig.Responsibilities) > 0 {
		responsibilities := strings.Join(agentConfig.Responsibilities, "\n - ")
		agent.description = fmt.Sprintf("Name: %s\nResponsibility:\n - %s",
			agentConfig.Name, responsibilities)
	}

	return agent, nil
}

// NewFinRobotAgentByName creates an agent from the library by name
func NewFinRobotAgentByName(name string, llmClient llm.Client) (*FinRobotAgent, error) {
	config, exists := GetAgentConfig(name)
	if !exists {
		return nil, fmt.Errorf("agent %s not found in library", name)
	}
	return NewFinRobotAgent(config, llmClient)
}

// GetName returns the agent name
func (a *FinRobotAgent) GetName() string {
	return a.name
}

// GetDescription returns the agent description
func (a *FinRobotAgent) GetDescription() string {
	return a.description
}

// GetSystemMessage returns the system message
func (a *FinRobotAgent) GetSystemMessage() string {
	return a.systemMessage
}

// RegisterTool registers a tool with the agent
func (a *FinRobotAgent) RegisterTool(info schema.ToolInfo, executor tools.ToolExecutor) {
	a.tools = append(a.tools, info)
	a.toolExecutors[info.Name] = executor
}

// RegisterTools registers multiple tools with the agent
func (a *FinRobotAgent) RegisterTools(toolsList []tools.Tool) {
	for _, tool := range toolsList {
		a.RegisterTool(tool.Info(), tool.Execute)
	}
}

// Chat sends a message and returns the response
func (a *FinRobotAgent) Chat(ctx context.Context, message string) (string, error) {
	// Add system message if history is empty
	if len(a.history) == 0 {
		a.history = append(a.history, &schema.Message{
			Role:    schema.System,
			Content: a.systemMessage,
		})
	}

	// Add user message
	a.history = append(a.history, &schema.Message{
		Role:    schema.User,
		Content: message,
	})

	// Generate response
	response, err := a.llmClient.Chat(ctx, a.history)
	if err != nil {
		return "", fmt.Errorf("chat failed: %w", err)
	}

	// Handle tool calls if present
	if len(response.ToolCalls) > 0 {
		return a.handleToolCalls(ctx, response)
	}

	// Add assistant response to history
	a.history = append(a.history, response)

	return response.Content, nil
}

// handleToolCalls processes tool calls from the LLM response
func (a *FinRobotAgent) handleToolCalls(ctx context.Context, response *schema.Message) (string, error) {
	a.history = append(a.history, response)

	for _, toolCall := range response.ToolCalls {
		executor, exists := a.toolExecutors[toolCall.Function.Name]
		if !exists {
			return "", fmt.Errorf("tool %s not found", toolCall.Function.Name)
		}

		// Execute the tool
		result, err := executor(ctx, toolCall.Function.Arguments)
		if err != nil {
			result = fmt.Sprintf("Error executing tool %s: %v", toolCall.Function.Name, err)
		}

		// Add tool result to history
		a.history = append(a.history, &schema.Message{
			Role:       schema.Tool,
			Content:    result,
			ToolCallID: toolCall.ID,
		})
	}

	// Continue conversation with tool results
	nextResponse, err := a.llmClient.Chat(ctx, a.history)
	if err != nil {
		return "", fmt.Errorf("chat after tool call failed: %w", err)
	}

	// Recursively handle more tool calls if needed
	if len(nextResponse.ToolCalls) > 0 {
		return a.handleToolCalls(ctx, nextResponse)
	}

	a.history = append(a.history, nextResponse)
	return nextResponse.Content, nil
}

// Reset clears the conversation history
func (a *FinRobotAgent) Reset() {
	a.history = make([]*schema.Message, 0)
}

// GetHistory returns the conversation history
func (a *FinRobotAgent) GetHistory() []*schema.Message {
	return a.history
}

// IsTerminated checks if the conversation should terminate
func (a *FinRobotAgent) IsTerminated(content string) bool {
	return strings.HasSuffix(strings.TrimSpace(content), TerminationMessage)
}
