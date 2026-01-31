package agents

import (
	"testing"
)

func TestGetAgentConfig(t *testing.T) {
	tests := []struct {
		name      string
		agentName string
		wantFound bool
	}{
		{
			name:      "Market Analyst exists",
			agentName: "Market_Analyst",
			wantFound: true,
		},
		{
			name:      "Expert Investor exists",
			agentName: "Expert_Investor",
			wantFound: true,
		},
		{
			name:      "Financial Analyst exists",
			agentName: "Financial_Analyst",
			wantFound: true,
		},
		{
			name:      "Data Analyst exists",
			agentName: "Data_Analyst",
			wantFound: true,
		},
		{
			name:      "Software Developer exists",
			agentName: "Software_Developer",
			wantFound: true,
		},
		{
			name:      "Non-existent agent",
			agentName: "Non_Existent_Agent",
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, found := GetAgentConfig(tt.agentName)
			if found != tt.wantFound {
				t.Errorf("GetAgentConfig(%s) found = %v, want %v", tt.agentName, found, tt.wantFound)
			}

			if tt.wantFound {
				if config == nil {
					t.Errorf("GetAgentConfig(%s) config = nil, want non-nil", tt.agentName)
				}
				if config.Name != tt.agentName {
					t.Errorf("GetAgentConfig(%s) config.Name = %s, want %s", tt.agentName, config.Name, tt.agentName)
				}
				if config.Profile == "" {
					t.Errorf("GetAgentConfig(%s) config.Profile is empty", tt.agentName)
				}
			}
		})
	}
}

func TestListAgents(t *testing.T) {
	agents := ListAgents()

	if len(agents) == 0 {
		t.Error("ListAgents() returned empty list")
	}

	// Check that all expected agents are in the list
	expectedAgents := []string{
		"Market_Analyst",
		"Expert_Investor",
		"Financial_Analyst",
		"Data_Analyst",
		"Software_Developer",
		"Programmer",
		"Accountant",
		"Statistician",
		"IT_Specialist",
		"Artificial_Intelligence_Engineer",
	}

	agentMap := make(map[string]bool)
	for _, agent := range agents {
		agentMap[agent] = true
	}

	for _, expected := range expectedAgents {
		if !agentMap[expected] {
			t.Errorf("ListAgents() missing expected agent: %s", expected)
		}
	}
}

func TestAgentLibrary_MarketAnalyst_HasToolkits(t *testing.T) {
	config, found := GetAgentConfig("Market_Analyst")
	if !found {
		t.Fatal("Market_Analyst not found")
	}

	if len(config.Toolkits) == 0 {
		t.Error("Market_Analyst should have toolkits")
	}

	// Check for expected toolkits
	expectedToolkits := []string{
		"finnhub.GetCompanyProfile",
		"finnhub.GetCompanyNews",
		"finnhub.GetBasicFinancials",
		"yfinance.GetStockData",
	}

	toolkitMap := make(map[string]bool)
	for _, toolkit := range config.Toolkits {
		toolkitMap[toolkit] = true
	}

	for _, expected := range expectedToolkits {
		if !toolkitMap[expected] {
			t.Errorf("Market_Analyst missing expected toolkit: %s", expected)
		}
	}
}

func TestAgentLibrary_ExpertInvestor_HasToolkits(t *testing.T) {
	config, found := GetAgentConfig("Expert_Investor")
	if !found {
		t.Fatal("Expert_Investor not found")
	}

	if len(config.Toolkits) == 0 {
		t.Error("Expert_Investor should have toolkits")
	}
}

func TestAgentConfig_HasValidFields(t *testing.T) {
	for name, config := range AgentLibrary {
		t.Run(name, func(t *testing.T) {
			if config.Name == "" {
				t.Errorf("Agent %s has empty Name", name)
			}

			if config.Profile == "" {
				t.Errorf("Agent %s has empty Profile", name)
			}

			if config.Name != name {
				t.Errorf("Agent key %s doesn't match config.Name %s", name, config.Name)
			}
		})
	}
}
