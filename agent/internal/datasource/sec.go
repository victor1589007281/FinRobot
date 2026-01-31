// Package datasource provides SEC Filings API implementation
package datasource

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	secBaseURL    = "https://www.sec.gov"
	secEdgarURL   = "https://data.sec.gov"
)

// SECClient implements data source for SEC Edgar API
type SECClient struct {
	httpClient *resty.Client
}

// NewSECClient creates a new SEC client
func NewSECClient() *SECClient {
	client := resty.New()
	client.SetTimeout(60 * time.Second)
	client.SetHeader("User-Agent", "FinRobot/1.0 (financial research)")
	client.SetHeader("Accept-Encoding", "gzip, deflate")

	return &SECClient{
		httpClient: client,
	}
}

// Section mappings for 10-K reports
var sectionMappings = map[string]string{
	"1":    "Business",
	"1A":   "Risk Factors",
	"1B":   "Unresolved Staff Comments",
	"2":    "Properties",
	"3":    "Legal Proceedings",
	"4":    "Mine Safety Disclosures",
	"5":    "Market for Registrant's Common Equity",
	"6":    "Selected Financial Data",
	"7":    "Management's Discussion and Analysis",
	"7A":   "Quantitative and Qualitative Disclosures About Market Risk",
	"8":    "Financial Statements and Supplementary Data",
	"9":    "Changes in and Disagreements with Accountants",
	"9A":   "Controls and Procedures",
	"9B":   "Other Information",
	"10":   "Directors, Executive Officers and Corporate Governance",
	"11":   "Executive Compensation",
	"12":   "Security Ownership",
	"13":   "Certain Relationships and Related Transactions",
	"14":   "Principal Accounting Fees and Services",
}

// secCompanyFilingsResponse represents the company filings response
type secCompanyFilingsResponse struct {
	CIK     string `json:"cik"`
	Name    string `json:"name"`
	Filings struct {
		Recent struct {
			AccessionNumber []string `json:"accessionNumber"`
			FilingDate      []string `json:"filingDate"`
			ReportDate      []string `json:"reportDate"`
			Form            []string `json:"form"`
			PrimaryDocument []string `json:"primaryDocument"`
		} `json:"recent"`
	} `json:"filings"`
}

// GetSECReport returns SEC report information from SEC EDGAR
func (c *SECClient) GetSECReport(symbol, year string) (*SECReport, error) {
	// First, get the CIK for the symbol
	cik, err := c.getCIK(symbol)
	if err != nil {
		return nil, err
	}

	// Get company filings
	var result secCompanyFilingsResponse
	paddedCIK := fmt.Sprintf("%010s", cik)
	
	resp, err := c.httpClient.R().
		SetResult(&result).
		Get(fmt.Sprintf("%s/submissions/CIK%s.json", secEdgarURL, paddedCIK))

	if err != nil {
		return nil, fmt.Errorf("failed to get SEC filings: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("API error: %s", resp.Status())
	}

	// Find the 10-K for the requested year
	filings := result.Filings.Recent
	for i, form := range filings.Form {
		if form == "10-K" {
			filingDate, err := time.Parse("2006-01-02", filings.FilingDate[i])
			if err != nil {
				continue
			}

			// Check if the filing is for the requested fiscal year
			if fmt.Sprintf("%d", filingDate.Year()) == year ||
				fmt.Sprintf("%d", filingDate.Year()-1) == year {
				
				accession := strings.ReplaceAll(filings.AccessionNumber[i], "-", "")
				url := fmt.Sprintf("%s/Archives/edgar/data/%s/%s/%s",
					secBaseURL, cik, accession, filings.PrimaryDocument[i])

				return &SECReport{
					Symbol:          symbol,
					FilingDate:      filingDate,
					ReportType:      "10-K",
					URL:             url,
					AccessionNumber: filings.AccessionNumber[i],
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("10-K report not found for %s in year %s", symbol, year)
}

// secTickerResponse represents the ticker lookup response
type secTickerResponse map[string]struct {
	CIK    int    `json:"cik_str"`
	Ticker string `json:"ticker"`
	Title  string `json:"title"`
}

// getCIK looks up the CIK for a ticker symbol
func (c *SECClient) getCIK(symbol string) (string, error) {
	var result secTickerResponse

	resp, err := c.httpClient.R().
		SetResult(&result).
		Get(secEdgarURL + "/submissions/company_tickers.json")

	if err != nil {
		return "", fmt.Errorf("failed to get CIK lookup: %w", err)
	}

	if resp.IsError() {
		return "", fmt.Errorf("API error: %s", resp.Status())
	}

	symbol = strings.ToUpper(symbol)
	for _, company := range result {
		if company.Ticker == symbol {
			return fmt.Sprintf("%d", company.CIK), nil
		}
	}

	return "", fmt.Errorf("CIK not found for symbol %s", symbol)
}

// Get10KSection returns a specific section from 10-K report
func (c *SECClient) Get10KSection(symbol, year string, section interface{}) (string, error) {
	// Get the 10-K report URL
	report, err := c.GetSECReport(symbol, year)
	if err != nil {
		return "", err
	}

	// Download the 10-K document
	resp, err := c.httpClient.R().
		Get(report.URL)

	if err != nil {
		return "", fmt.Errorf("failed to download 10-K: %w", err)
	}

	if resp.IsError() {
		return "", fmt.Errorf("failed to download 10-K: %s", resp.Status())
	}

	content := resp.String()

	// Convert section to string
	var sectionKey string
	switch v := section.(type) {
	case string:
		sectionKey = v
	case int:
		sectionKey = fmt.Sprintf("%d", v)
	default:
		return "", fmt.Errorf("invalid section type: %T", section)
	}

	// Get section name
	sectionName, ok := sectionMappings[sectionKey]
	if !ok {
		return "", fmt.Errorf("unknown section: %s", sectionKey)
	}

	// Extract section content using regex patterns
	sectionContent := extractSection(content, sectionKey, sectionName)
	if sectionContent == "" {
		return fmt.Sprintf("Section %s (%s) not found in the 10-K report", sectionKey, sectionName), nil
	}

	// Clean up HTML and limit length
	cleanContent := cleanHTMLContent(sectionContent)
	if len(cleanContent) > 50000 {
		cleanContent = cleanContent[:50000] + "... [truncated]"
	}

	return cleanContent, nil
}

// Get10KSectionFormatted returns formatted section content
func (c *SECClient) Get10KSectionFormatted(symbol, year string, section interface{}) (string, error) {
	content, err := c.Get10KSection(symbol, year, section)
	if err != nil {
		return "", err
	}

	var sectionKey string
	switch v := section.(type) {
	case string:
		sectionKey = v
	case int:
		sectionKey = fmt.Sprintf("%d", v)
	}

	sectionName := sectionMappings[sectionKey]

	return fmt.Sprintf("[10-K Section %s: %s for %s (FY%s)]:\n\n%s",
		sectionKey, sectionName, symbol, year, content), nil
}

// extractSection extracts a specific section from the 10-K content
func extractSection(content, sectionKey, sectionName string) string {
	// Build regex patterns for section start
	patterns := []string{
		fmt.Sprintf(`(?i)item\s*%s[.\s]*%s`, sectionKey, regexp.QuoteMeta(sectionName)),
		fmt.Sprintf(`(?i)item\s*%s\.`, sectionKey),
		fmt.Sprintf(`(?i)part\s+[iv]+[.\s]*item\s*%s`, sectionKey),
	}

	var startIndex int = -1
	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		loc := re.FindStringIndex(content)
		if loc != nil {
			startIndex = loc[0]
			break
		}
	}

	if startIndex == -1 {
		return ""
	}

	// Find the next section (Item X+1)
	nextSectionPattern := regexp.MustCompile(`(?i)item\s*\d+[a-z]?\.`)
	matches := nextSectionPattern.FindAllStringIndex(content[startIndex+100:], -1)
	
	endIndex := len(content)
	if len(matches) > 0 {
		endIndex = startIndex + 100 + matches[0][0]
	}

	return content[startIndex:endIndex]
}

// cleanHTMLContent removes HTML tags and cleans up the content
func cleanHTMLContent(content string) string {
	// Remove HTML tags
	tagRegex := regexp.MustCompile(`<[^>]*>`)
	content = tagRegex.ReplaceAllString(content, " ")

	// Remove extra whitespace
	spaceRegex := regexp.MustCompile(`\s+`)
	content = spaceRegex.ReplaceAllString(content, " ")

	// Remove HTML entities
	content = strings.ReplaceAll(content, "&nbsp;", " ")
	content = strings.ReplaceAll(content, "&amp;", "&")
	content = strings.ReplaceAll(content, "&lt;", "<")
	content = strings.ReplaceAll(content, "&gt;", ">")
	content = strings.ReplaceAll(content, "&quot;", "\"")
	content = strings.ReplaceAll(content, "&#39;", "'")

	return strings.TrimSpace(content)
}

// Ensure SECClient implements SECSource interface
var _ SECSource = (*SECClient)(nil)
