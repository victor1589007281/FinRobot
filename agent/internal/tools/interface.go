// Package tools provides tool definitions and registration for FinRobot
package tools

import (
	"context"

	"github.com/cloudwego/eino/schema"
)

// ToolExecutor is a function that executes a tool
type ToolExecutor func(ctx context.Context, arguments string) (string, error)

// Tool represents a tool that can be used by agents
type Tool interface {
	// Info returns the tool information for LLM
	Info() schema.ToolInfo

	// Execute runs the tool with given arguments
	Execute(ctx context.Context, arguments string) (string, error)
}

// BaseTool provides a base implementation for tools
type BaseTool struct {
	name        string
	description string
	parameters  *schema.ParameterInfo
	executor    ToolExecutor
}

// NewBaseTool creates a new base tool
func NewBaseTool(name, description string, parameters *schema.ParameterInfo, executor ToolExecutor) *BaseTool {
	return &BaseTool{
		name:        name,
		description: description,
		parameters:  parameters,
		executor:    executor,
	}
}

// Info returns the tool information
func (t *BaseTool) Info() schema.ToolInfo {
	return schema.ToolInfo{
		Name: t.name,
		Desc: t.description,
		ParamsOneOf: schema.NewParamsOneOfByParams(
			t.parameters,
		),
	}
}

// Execute runs the tool
func (t *BaseTool) Execute(ctx context.Context, arguments string) (string, error) {
	return t.executor(ctx, arguments)
}

// Registry holds all registered tools
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates a new tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds a tool to the registry
func (r *Registry) Register(tool Tool) {
	r.tools[tool.Info().Name] = tool
}

// Get returns a tool by name
func (r *Registry) Get(name string) (Tool, bool) {
	tool, exists := r.tools[name]
	return tool, exists
}

// GetAll returns all registered tools
func (r *Registry) GetAll() []Tool {
	tools := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// GetByNames returns tools by a list of names
func (r *Registry) GetByNames(names []string) []Tool {
	tools := make([]Tool, 0, len(names))
	for _, name := range names {
		if tool, exists := r.tools[name]; exists {
			tools = append(tools, tool)
		}
	}
	return tools
}

// GetInfos returns tool infos for LLM binding
func (r *Registry) GetInfos() []schema.ToolInfo {
	infos := make([]schema.ToolInfo, 0, len(r.tools))
	for _, tool := range r.tools {
		infos = append(infos, tool.Info())
	}
	return infos
}

// StringProperty creates a string parameter property
func StringProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "string",
		"description": description,
	}
}

// IntegerProperty creates an integer parameter property
func IntegerProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "integer",
		"description": description,
	}
}

// NumberProperty creates a number parameter property
func NumberProperty(description string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "number",
		"description": description,
	}
}

// ArrayProperty creates an array parameter property
func ArrayProperty(description string, itemType string) map[string]interface{} {
	return map[string]interface{}{
		"type":        "array",
		"description": description,
		"items": map[string]interface{}{
			"type": itemType,
		},
	}
}
