package scanner

import (
	"fmt"
	"os"
	"path/filepath"

	"jeannie/internal/rules"
)

type ScanResult struct {
	RuleID      string
	Description string
	Evidence    string
	Fix         string
	Severity    string
	Passed      bool // true if check passed (no issue)
}

// IsWordPressRoot checks if the given path is a WordPress installation root
func IsWordPressRoot(path string) bool {
	wpConfig := filepath.Join(path, "wp-config.php")
	wpContent := filepath.Join(path, "wp-content")

	// Check for wp-config.php and wp-content directory
	if _, err := os.Stat(wpConfig); os.IsNotExist(err) {
		return false
	}

	if stat, err := os.Stat(wpContent); os.IsNotExist(err) || !stat.IsDir() {
		return false
	}

	return true
}

// Scan performs a scan on the given path using loaded rules
func Scan(path string) ([]ScanResult, error) {
	// Check if path exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("path does not exist: %s", path)
	}

	// Load all rules
	rulesList, err := rules.LoadRules()
	if err != nil {
		return nil, fmt.Errorf("failed to load rules: %w", err)
	}

	if len(rulesList) == 0 {
		return nil, fmt.Errorf("no rules loaded. Run 'jeannie-cli rules pull' to download rules")
	}

	var results []ScanResult

	// Apply each rule (rules can check files, DB, config, etc.)
	for _, rule := range rulesList {
		_, evidence, passed, customDesc, customSeverity := rule.Check(path)

		// Use passed message if check passed and custom message is set
		description := rule.Description
		if passed && rule.PassedMessage != "" {
			description = rule.PassedMessage
		}
		// Override with custom description if provided
		if customDesc != "" {
			description = customDesc
		}

		// Use custom severity if provided, otherwise use rule's default severity
		severity := rule.Severity
		if customSeverity != "" {
			severity = customSeverity
		}

		// Always include the result to show complete status
		results = append(results, ScanResult{
			RuleID:      rule.ID,
			Description: description,
			Evidence:    evidence,
			Fix:         rule.Fix,
			Severity:    severity,
			Passed:      passed,
		})
	}

	return results, nil
}
