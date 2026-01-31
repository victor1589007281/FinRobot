package tools

import (
	"context"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestNewBaseTool(t *testing.T) {
	executor := func(ctx context.Context, arguments string) (string, error) {
		return "executed", nil
	}

	params := &schema.ParameterInfo{
		Type: "object",
		Properties: map[string]*schema.ParameterInfo{
			"param1": {
				Type: "string",
				Desc: "Test parameter",
			},
		},
		Required: []string{"param1"},
	}

	tool := NewBaseTool("test_tool", "Test tool description", params, executor)

	info := tool.Info()
	if info.Name != "test_tool" {
		t.Errorf("expected name 'test_tool', got '%s'", info.Name)
	}

	if info.Desc != "Test tool description" {
		t.Errorf("expected description 'Test tool description', got '%s'", info.Desc)
	}
}

func TestBaseTool_Execute(t *testing.T) {
	executed := false
	executor := func(ctx context.Context, arguments string) (string, error) {
		executed = true
		return "result: " + arguments, nil
	}

	tool := NewBaseTool("test_tool", "Test", nil, executor)

	ctx := context.Background()
	result, err := tool.Execute(ctx, "test_args")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !executed {
		t.Error("executor was not called")
	}

	if result != "result: test_args" {
		t.Errorf("unexpected result: %s", result)
	}
}

func TestNewRegistry(t *testing.T) {
	registry := NewRegistry()

	if registry == nil {
		t.Error("expected non-nil registry")
	}

	if registry.tools == nil {
		t.Error("expected non-nil tools map")
	}
}

func TestRegistry_Register(t *testing.T) {
	registry := NewRegistry()

	tool := NewBaseTool("test_tool", "Test", nil, func(ctx context.Context, args string) (string, error) {
		return "", nil
	})

	registry.Register(tool)

	retrieved, exists := registry.Get("test_tool")
	if !exists {
		t.Error("expected tool to exist in registry")
	}

	if retrieved.Info().Name != "test_tool" {
		t.Errorf("expected name 'test_tool', got '%s'", retrieved.Info().Name)
	}
}

func TestRegistry_Get_NotFound(t *testing.T) {
	registry := NewRegistry()

	_, exists := registry.Get("non_existent")
	if exists {
		t.Error("expected tool to not exist")
	}
}

func TestRegistry_GetAll(t *testing.T) {
	registry := NewRegistry()

	tool1 := NewBaseTool("tool1", "Tool 1", nil, func(ctx context.Context, args string) (string, error) {
		return "", nil
	})
	tool2 := NewBaseTool("tool2", "Tool 2", nil, func(ctx context.Context, args string) (string, error) {
		return "", nil
	})

	registry.Register(tool1)
	registry.Register(tool2)

	all := registry.GetAll()
	if len(all) != 2 {
		t.Errorf("expected 2 tools, got %d", len(all))
	}
}

func TestRegistry_GetByNames(t *testing.T) {
	registry := NewRegistry()

	tool1 := NewBaseTool("tool1", "Tool 1", nil, func(ctx context.Context, args string) (string, error) {
		return "", nil
	})
	tool2 := NewBaseTool("tool2", "Tool 2", nil, func(ctx context.Context, args string) (string, error) {
		return "", nil
	})
	tool3 := NewBaseTool("tool3", "Tool 3", nil, func(ctx context.Context, args string) (string, error) {
		return "", nil
	})

	registry.Register(tool1)
	registry.Register(tool2)
	registry.Register(tool3)

	tools := registry.GetByNames([]string{"tool1", "tool3"})
	if len(tools) != 2 {
		t.Errorf("expected 2 tools, got %d", len(tools))
	}

	// Test with non-existent name
	tools = registry.GetByNames([]string{"tool1", "non_existent"})
	if len(tools) != 1 {
		t.Errorf("expected 1 tool, got %d", len(tools))
	}
}

func TestRegistry_GetInfos(t *testing.T) {
	registry := NewRegistry()

	tool1 := NewBaseTool("tool1", "Tool 1", nil, func(ctx context.Context, args string) (string, error) {
		return "", nil
	})
	tool2 := NewBaseTool("tool2", "Tool 2", nil, func(ctx context.Context, args string) (string, error) {
		return "", nil
	})

	registry.Register(tool1)
	registry.Register(tool2)

	infos := registry.GetInfos()
	if len(infos) != 2 {
		t.Errorf("expected 2 infos, got %d", len(infos))
	}
}

func TestStringProperty(t *testing.T) {
	prop := StringProperty("test description")

	if prop["type"] != "string" {
		t.Errorf("expected type 'string', got '%s'", prop["type"])
	}

	if prop["description"] != "test description" {
		t.Errorf("expected description 'test description', got '%s'", prop["description"])
	}
}

func TestIntegerProperty(t *testing.T) {
	prop := IntegerProperty("test description")

	if prop["type"] != "integer" {
		t.Errorf("expected type 'integer', got '%s'", prop["type"])
	}
}

func TestNumberProperty(t *testing.T) {
	prop := NumberProperty("test description")

	if prop["type"] != "number" {
		t.Errorf("expected type 'number', got '%s'", prop["type"])
	}
}

func TestArrayProperty(t *testing.T) {
	prop := ArrayProperty("test description", "string")

	if prop["type"] != "array" {
		t.Errorf("expected type 'array', got '%s'", prop["type"])
	}

	items, ok := prop["items"].(map[string]interface{})
	if !ok {
		t.Error("expected items to be a map")
	}

	if items["type"] != "string" {
		t.Errorf("expected items type 'string', got '%s'", items["type"])
	}
}
