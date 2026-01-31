// Package workflow provides multi-agent workflow implementations
package workflow

import (
	"context"
	"fmt"
	"strings"

	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/agents"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/llm"
	"github.com/AI4Finance-Foundation/FinRobot/agent/internal/tools"
)

// MultiAssistant represents a multi-agent group chat workflow
type MultiAssistant struct {
	agents     []*agents.FinRobotAgent
	manager    *agents.FinRobotAgent
	llmClient  llm.Client
	maxTurns   int
	messages   []Message
}

// Message represents a message in the group chat
type Message struct {
	Role    string
	Name    string
	Content string
}

// MultiAssistantConfig holds configuration for MultiAssistant
type MultiAssistantConfig struct {
	AgentNames   []string
	AgentConfigs []*agents.AgentConfig
	LLMConfig    *llm.Config
	MaxTurns     int
	Tools        []tools.Tool
}

// NewMultiAssistant creates a new MultiAssistant workflow
func NewMultiAssistant(cfg *MultiAssistantConfig) (*MultiAssistant, error) {
	// Create LLM client
	llmClient, err := llm.NewClient(cfg.LLMConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM client: %w", err)
	}

	// Create agents
	agentList := make([]*agents.FinRobotAgent, 0)
	
	// Create from configs
	for _, config := range cfg.AgentConfigs {
		agent, err := agents.NewFinRobotAgent(config, llmClient)
		if err != nil {
			return nil, fmt.Errorf("failed to create agent %s: %w", config.Name, err)
		}
		if len(cfg.Tools) > 0 {
			agent.RegisterTools(cfg.Tools)
		}
		agentList = append(agentList, agent)
	}

	// Create from names
	for _, name := range cfg.AgentNames {
		agent, err := agents.NewFinRobotAgentByName(name, llmClient)
		if err != nil {
			return nil, fmt.Errorf("failed to create agent %s: %w", name, err)
		}
		if len(cfg.Tools) > 0 {
			agent.RegisterTools(cfg.Tools)
		}
		agentList = append(agentList, agent)
	}

	if len(agentList) == 0 {
		return nil, fmt.Errorf("at least one agent is required")
	}

	maxTurns := cfg.MaxTurns
	if maxTurns == 0 {
		maxTurns = 20
	}

	return &MultiAssistant{
		agents:    agentList,
		llmClient: llmClient,
		maxTurns:  maxTurns,
		messages:  make([]Message, 0),
	}, nil
}

// Chat initiates a group chat with the agents
func (m *MultiAssistant) Chat(ctx context.Context, message string) (string, error) {
	// Add user message
	m.messages = append(m.messages, Message{
		Role:    "user",
		Name:    "User",
		Content: message,
	})

	var lastResponse string
	currentAgentIdx := 0

	for turn := 0; turn < m.maxTurns; turn++ {
		// Select current agent (round-robin)
		currentAgent := m.agents[currentAgentIdx]

		// Build context for this agent
		contextMsg := m.buildContextMessage()

		// Get agent response
		response, err := currentAgent.Chat(ctx, contextMsg)
		if err != nil {
			return "", fmt.Errorf("agent %s failed: %w", currentAgent.GetName(), err)
		}

		// Add response to messages
		m.messages = append(m.messages, Message{
			Role:    "assistant",
			Name:    currentAgent.GetName(),
			Content: response,
		})

		lastResponse = response

		// Check for termination
		if currentAgent.IsTerminated(response) {
			lastResponse = strings.TrimSuffix(strings.TrimSpace(response), agents.TerminationMessage)
			break
		}

		// Move to next agent
		currentAgentIdx = (currentAgentIdx + 1) % len(m.agents)
	}

	return lastResponse, nil
}

// buildContextMessage builds the context message for an agent
func (m *MultiAssistant) buildContextMessage() string {
	var builder strings.Builder

	builder.WriteString("Previous conversation:\n\n")

	for _, msg := range m.messages {
		builder.WriteString(fmt.Sprintf("[%s]: %s\n\n", msg.Name, msg.Content))
	}

	builder.WriteString("\nPlease provide your response based on the above conversation.")

	return builder.String()
}

// Reset clears the conversation state
func (m *MultiAssistant) Reset() {
	m.messages = make([]Message, 0)
	for _, agent := range m.agents {
		agent.Reset()
	}
}

// GetAgents returns all agents
func (m *MultiAssistant) GetAgents() []*agents.FinRobotAgent {
	return m.agents
}

// GetMessages returns the conversation history
func (m *MultiAssistant) GetMessages() []Message {
	return m.messages
}

// MultiAssistantWithLeader represents a leader-based multi-agent workflow
type MultiAssistantWithLeader struct {
	leader    *agents.FinRobotAgent
	employees []*agents.FinRobotAgent
	llmClient llm.Client
	maxTurns  int
	messages  []Message
}

// MultiAssistantWithLeaderConfig holds configuration for MultiAssistantWithLeader
type MultiAssistantWithLeaderConfig struct {
	LeaderConfig    *agents.AgentConfig
	EmployeeConfigs []*agents.AgentConfig
	LLMConfig       *llm.Config
	MaxTurns        int
	Tools           []tools.Tool
}

// NewMultiAssistantWithLeader creates a new leader-based workflow
func NewMultiAssistantWithLeader(cfg *MultiAssistantWithLeaderConfig) (*MultiAssistantWithLeader, error) {
	// Create LLM client
	llmClient, err := llm.NewClient(cfg.LLMConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM client: %w", err)
	}

	// Build group description for leader
	var groupDesc strings.Builder
	for _, empConfig := range cfg.EmployeeConfigs {
		groupDesc.WriteString(fmt.Sprintf("Name: %s\nDescription: %s\n\n",
			empConfig.Name, empConfig.Description))
	}

	// Update leader config with group description
	leaderConfig := *cfg.LeaderConfig
	leaderConfig.Profile = fmt.Sprintf(agents.LeaderSystemMessage, groupDesc.String()) + "\n\n" + leaderConfig.Profile

	// Create leader
	leader, err := agents.NewFinRobotAgent(&leaderConfig, llmClient)
	if err != nil {
		return nil, fmt.Errorf("failed to create leader: %w", err)
	}

	// Create employees
	employees := make([]*agents.FinRobotAgent, 0, len(cfg.EmployeeConfigs))
	for _, config := range cfg.EmployeeConfigs {
		emp, err := agents.NewFinRobotAgent(config, llmClient)
		if err != nil {
			return nil, fmt.Errorf("failed to create employee %s: %w", config.Name, err)
		}
		if len(cfg.Tools) > 0 {
			emp.RegisterTools(cfg.Tools)
		}
		employees = append(employees, emp)
	}

	maxTurns := cfg.MaxTurns
	if maxTurns == 0 {
		maxTurns = 30
	}

	return &MultiAssistantWithLeader{
		leader:    leader,
		employees: employees,
		llmClient: llmClient,
		maxTurns:  maxTurns,
		messages:  make([]Message, 0),
	}, nil
}

// Chat initiates a leader-directed conversation
func (m *MultiAssistantWithLeader) Chat(ctx context.Context, message string) (string, error) {
	// Leader receives the initial message
	leaderResponse, err := m.leader.Chat(ctx, message)
	if err != nil {
		return "", fmt.Errorf("leader failed: %w", err)
	}

	m.messages = append(m.messages, Message{
		Role:    "user",
		Name:    "User",
		Content: message,
	})

	m.messages = append(m.messages, Message{
		Role:    "assistant",
		Name:    m.leader.GetName(),
		Content: leaderResponse,
	})

	// Process delegation requests
	for turn := 0; turn < m.maxTurns; turn++ {
		// Check if leader is delegating to an employee
		employee := m.findDelegatedEmployee(leaderResponse)
		if employee == nil {
			// No delegation, conversation complete
			break
		}

		// Extract task for employee
		task := m.extractTask(leaderResponse, employee.GetName())

		// Employee processes the task
		empResponse, err := employee.Chat(ctx, task)
		if err != nil {
			return "", fmt.Errorf("employee %s failed: %w", employee.GetName(), err)
		}

		m.messages = append(m.messages, Message{
			Role:    "assistant",
			Name:    employee.GetName(),
			Content: empResponse,
		})

		// Leader reviews the result
		reviewMsg := fmt.Sprintf("Employee %s has completed their task:\n\n%s\n\nPlease continue coordinating or provide the final response.",
			employee.GetName(), empResponse)

		leaderResponse, err = m.leader.Chat(ctx, reviewMsg)
		if err != nil {
			return "", fmt.Errorf("leader review failed: %w", err)
		}

		m.messages = append(m.messages, Message{
			Role:    "assistant",
			Name:    m.leader.GetName(),
			Content: leaderResponse,
		})

		// Check for termination
		if m.leader.IsTerminated(leaderResponse) {
			leaderResponse = strings.TrimSuffix(strings.TrimSpace(leaderResponse), agents.TerminationMessage)
			break
		}
	}

	return leaderResponse, nil
}

// findDelegatedEmployee finds an employee being delegated to
func (m *MultiAssistantWithLeader) findDelegatedEmployee(response string) *agents.FinRobotAgent {
	for _, emp := range m.employees {
		pattern := fmt.Sprintf("[%s]", emp.GetName())
		if strings.Contains(response, pattern) {
			return emp
		}
	}
	return nil
}

// extractTask extracts the task from a delegation message
func (m *MultiAssistantWithLeader) extractTask(response, employeeName string) string {
	pattern := fmt.Sprintf("[%s]", employeeName)
	idx := strings.Index(response, pattern)
	if idx == -1 {
		return response
	}
	return strings.TrimSpace(response[idx+len(pattern):])
}

// Reset clears the conversation state
func (m *MultiAssistantWithLeader) Reset() {
	m.messages = make([]Message, 0)
	m.leader.Reset()
	for _, emp := range m.employees {
		emp.Reset()
	}
}

// GetLeader returns the leader agent
func (m *MultiAssistantWithLeader) GetLeader() *agents.FinRobotAgent {
	return m.leader
}

// GetEmployees returns all employee agents
func (m *MultiAssistantWithLeader) GetEmployees() []*agents.FinRobotAgent {
	return m.employees
}
