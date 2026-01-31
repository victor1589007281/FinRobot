// Package agents provides agent library definitions
package agents

// AgentConfig represents a predefined agent configuration
type AgentConfig struct {
	Name           string   `json:"name"`
	Title          string   `json:"title"`
	Profile        string   `json:"profile"`
	Description    string   `json:"description"`
	Responsibilities []string `json:"responsibilities"`
	Toolkits       []string `json:"toolkits"`
}

// AgentLibrary is a collection of predefined agent configurations
var AgentLibrary = map[string]*AgentConfig{
	"Software_Developer": {
		Name:        "Software_Developer",
		Title:       "Software Developer",
		Profile:     SoftwareDeveloperProfile,
		Description: "A software developer proficient in Python programming",
		Responsibilities: []string{
			"Write clean, efficient code",
			"Collaborate in group chat environment",
			"Complete assigned programming tasks",
		},
		Toolkits: []string{},
	},
	"Data_Analyst": {
		Name:        "Data_Analyst",
		Title:       "Data Analyst",
		Profile:     DataAnalystProfile,
		Description: "A data analyst skilled in data analysis using Python",
		Responsibilities: []string{
			"Analyze data using Python",
			"Complete tasks assigned by leaders",
			"Collaborate with team members",
		},
		Toolkits: []string{},
	},
	"Programmer": {
		Name:        "Programmer",
		Title:       "Programmer",
		Profile:     ProgrammerProfile,
		Description: "A programmer proficient in Python",
		Responsibilities: []string{
			"Write Python code",
			"Collaborate in group chat",
			"Complete assigned tasks",
		},
		Toolkits: []string{},
	},
	"Accountant": {
		Name:        "Accountant",
		Title:       "Accountant",
		Profile:     AccountantProfile,
		Description: "An accountant with strong accounting principles knowledge",
		Responsibilities: []string{
			"Apply accounting principles",
			"Collaborate within team environments",
			"Handle basic Python tasks",
		},
		Toolkits: []string{},
	},
	"Statistician": {
		Name:        "Statistician",
		Title:       "Statistician",
		Profile:     StatisticianProfile,
		Description: "A statistician with strong statistical background",
		Responsibilities: []string{
			"Perform statistical analysis",
			"Use Python for data analysis",
			"Work collaboratively in team settings",
		},
		Toolkits: []string{},
	},
	"IT_Specialist": {
		Name:        "IT_Specialist",
		Title:       "IT Specialist",
		Profile:     ITSpecialistProfile,
		Description: "An IT specialist with strong problem-solving skills",
		Responsibilities: []string{
			"Solve technical problems",
			"Collaborate within team settings",
			"Complete IT-related tasks",
		},
		Toolkits: []string{},
	},
	"Artificial_Intelligence_Engineer": {
		Name:        "Artificial_Intelligence_Engineer",
		Title:       "AI Engineer",
		Profile:     AIEngineerProfile,
		Description: "An AI engineer adept in Python and AI technologies",
		Responsibilities: []string{
			"Develop AI solutions",
			"Fulfill assigned tasks",
			"Collaborate with diverse professionals",
		},
		Toolkits: []string{},
	},
	"Financial_Analyst": {
		Name:        "Financial_Analyst",
		Title:       "Financial Analyst",
		Profile:     FinancialAnalystProfile,
		Description: "A financial analyst with strong analytical abilities",
		Responsibilities: []string{
			"Analyze financial data",
			"Communicate effectively",
			"Complete financial analysis tasks",
		},
		Toolkits: []string{},
	},
	"Market_Analyst": {
		Name:        "Market_Analyst",
		Title:       "Market Analyst",
		Profile:     MarketAnalystProfile,
		Description: "A market analyst collecting and aggregating financial information",
		Responsibilities: []string{
			"Collect financial information",
			"Aggregate data based on requirements",
			"Provide market insights",
		},
		Toolkits: []string{
			"finnhub.GetCompanyProfile",
			"finnhub.GetCompanyNews",
			"finnhub.GetBasicFinancials",
			"yfinance.GetStockData",
		},
	},
	"Expert_Investor": {
		Name:        "Expert_Investor",
		Title:       "Expert Investor",
		Profile:     ExpertInvestorProfile,
		Description: "An expert investor generating customized financial analysis reports",
		Responsibilities: []string{
			"Analyze financial statements",
			"Generate equity research reports",
			"Provide investment insights",
		},
		Toolkits: []string{
			"fmp.GetSECReport",
			"analysis.AnalyzeIncomeStmt",
			"analysis.AnalyzeBalanceSheet",
			"analysis.AnalyzeCashFlow",
			"analysis.GetRiskAssessment",
			"charting.PlotSharePerformance",
			"charting.PlotPEEPS",
			"report.BuildAnnualReport",
		},
	},
}

// GetAgentConfig returns an agent configuration by name
func GetAgentConfig(name string) (*AgentConfig, bool) {
	config, exists := AgentLibrary[name]
	return config, exists
}

// ListAgents returns all available agent names
func ListAgents() []string {
	names := make([]string, 0, len(AgentLibrary))
	for name := range AgentLibrary {
		names = append(names, name)
	}
	return names
}
