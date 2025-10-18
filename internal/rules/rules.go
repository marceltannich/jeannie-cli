package rules

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"jeannie/embeddedrules"
)

const (
	defaultRulesRepo = "https://github.com/marceltannich/jeannie-rules"
	rulesDir         = ".jeannie/rules" // Custom rules location
)

// Rule represents a detection rule
type Rule struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	PassedMessage   string           `json:"passed_message"`
	Severity        string           `json:"severity"`
	Fix             string           `json:"fix"`
	CheckType       string           `json:"check_type"`
	TargetFiles     []string         `json:"target_files"`
	TargetDir       string           `json:"target_directory"`
	PluginSlugs     []string         `json:"plugin_slugs"`
	FileExtensions  []string         `json:"file_extensions"`
	Patterns        []string         `json:"patterns"`
	ConfigChecks    []ConfigCheck    `json:"config_checks"`
	EvidenceFormat  string           `json:"evidence_format"`
	DBQuery         string           `json:"query"`
	Threshold       *Threshold       `json:"threshold"`
	ThresholdLevels []ThresholdLevel `json:"threshold_levels"`
}

type ConfigCheck struct {
	File        string `json:"file"`
	Pattern     string `json:"pattern"`
	MatchMeans  string `json:"match_means"` // "issue" or "ok"
}

type Threshold struct {
	Operator string  `json:"operator"` // ">", "<", "==", "!="
	Value    float64 `json:"value"`
}

type ThresholdLevel struct {
	MaxValue       float64 `json:"max_value"`       // Maximum value for this level (use 0 for unlimited)
	Severity       string  `json:"severity"`        // Severity for this level: "info", "warning", "critical"
	MessageFormat  string  `json:"message_format"`  // Message template for this level
}

// Check applies the rule to a WordPress installation
// Returns: (matched, evidence, passed, description, severity)
// - matched: whether the rule produced a result
// - evidence: details about what was found
// - passed: true if no issue, false if issue detected
// - description: custom description (empty to use default)
// - severity: custom severity (empty to use default)
func (r *Rule) Check(rootPath string) (bool, string, bool, string, string) {
	switch r.CheckType {
	case "file_exists":
		return r.checkFileExists(rootPath)
	case "file_exists_with_config":
		return r.checkFileExistsWithConfig(rootPath)
	case "directory_has_files":
		return r.checkDirectoryHasFiles(rootPath)
	case "directory_has_subdirs":
		return r.checkDirectoryHasSubdirs(rootPath)
	case "directory_has_content":
		return r.checkDirectoryHasContent(rootPath)
	case "plugin_active":
		return r.checkPluginActive(rootPath)
	case "db_query":
		return r.checkDBQuery(rootPath)
	case "directory_scan":
		return r.checkDirectoryScan(rootPath)
	default:
		return false, "", false, "", ""
	}
}

func (r *Rule) checkFileExists(rootPath string) (bool, string, bool, string, string) {
	for _, targetFile := range r.TargetFiles {
		fullPath := filepath.Join(rootPath, targetFile)
		if _, err := os.Stat(fullPath); err == nil {
			// File exists - this is an issue for this check type
			evidence := strings.ReplaceAll(r.EvidenceFormat, "${file}", targetFile)
			return true, evidence, false, "", ""
		}
	}
	// File doesn't exist - return passed with custom message if provided
	return true, "", true, "", ""
}

func (r *Rule) checkFileExistsWithConfig(rootPath string) (bool, string, bool, string, string) {
	// Check if target files exist
	fileExists := false
	var existingFile string

	for _, targetFile := range r.TargetFiles {
		fullPath := filepath.Join(rootPath, targetFile)
		if _, err := os.Stat(fullPath); err == nil {
			fileExists = true
			existingFile = targetFile
			break
		}
	}

	if !fileExists {
		return false, "", true, "", ""
	}

	// Check config files for additional conditions
	for _, configCheck := range r.ConfigChecks {
		configPath := filepath.Join(rootPath, configCheck.File)
		content, err := os.ReadFile(configPath)
		if err != nil {
			continue
		}

		// Use regex pattern matching
		re, err := regexp.Compile(configCheck.Pattern)
		if err != nil {
			// If regex fails, fall back to simple string matching
			matched := strings.Contains(string(content), configCheck.Pattern)
			if configCheck.MatchMeans == "issue" && matched {
				return r.buildEvidence(existingFile, string(content))
			}
			continue
		}

		matched := re.MatchString(string(content))

		if configCheck.MatchMeans == "issue" && matched {
			return r.buildEvidence(existingFile, string(content))
		}
	}

	return false, "", true, "", ""
}

// buildEvidence creates the evidence string with variable substitution
func (r *Rule) buildEvidence(file string, configContent string) (bool, string, bool, string, string) {
	evidence := r.EvidenceFormat
	evidence = strings.ReplaceAll(evidence, "${file}", file)

	// Extract WP_CACHE value if present
	wpCacheValue := "unknown"
	re := regexp.MustCompile(`define\s*\(\s*['"]WP_CACHE['"]\s*,\s*(true|false|1|0)\s*\)`)
	if matches := re.FindStringSubmatch(configContent); len(matches) > 1 {
		wpCacheValue = matches[1]
	}
	evidence = strings.ReplaceAll(evidence, "${wp_cache_value}", wpCacheValue)

	return true, evidence, false, "", ""
}

func (r *Rule) checkDBQuery(rootPath string) (bool, string, bool, string, string) {
	// Parse wp-config.php for database credentials
	wpConfigPath := filepath.Join(rootPath, "wp-config.php")
	content, err := os.ReadFile(wpConfigPath)
	if err != nil {
		// Cannot read wp-config.php - skip this check
		return false, "", true, "", ""
	}

	configStr := string(content)

	// Extract database credentials using regex
	dbName := extractDefine(configStr, "DB_NAME")
	dbUser := extractDefine(configStr, "DB_USER")
	dbPassword := extractDefine(configStr, "DB_PASSWORD")
	dbHost := extractDefine(configStr, "DB_HOST")
	tablePrefix := extractVariable(configStr, "table_prefix")

	if dbName == "" || dbUser == "" || dbHost == "" {
		// Missing credentials - skip this check
		return false, "", true, "", ""
	}

	// Default table prefix if not found
	if tablePrefix == "" {
		tablePrefix = "wp_"
	}

	// Replace wp_ prefix in query with actual table prefix
	query := strings.ReplaceAll(r.DBQuery, "wp_", tablePrefix)

	// Build DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s", dbUser, dbPassword, dbHost, dbName)

	// Connect to database
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		// Cannot connect - skip this check
		return false, "", true, "", ""
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		// Connection failed - skip this check
		return false, "", true, "", ""
	}

	// Execute query
	var count int64
	err = db.QueryRow(query).Scan(&count)
	if err != nil {
		// Query failed - skip this check
		return false, "", true, "", ""
	}

	// Check threshold
	if r.Threshold != nil {
		exceeds := false
		switch r.Threshold.Operator {
		case ">":
			exceeds = float64(count) > r.Threshold.Value
		case "<":
			exceeds = float64(count) < r.Threshold.Value
		case ">=":
			exceeds = float64(count) >= r.Threshold.Value
		case "<=":
			exceeds = float64(count) <= r.Threshold.Value
		case "==":
			exceeds = float64(count) == r.Threshold.Value
		case "!=":
			exceeds = float64(count) != r.Threshold.Value
		}

		if exceeds {
			// Threshold exceeded - issue found
			evidence := r.EvidenceFormat
			evidence = strings.ReplaceAll(evidence, "${count}", fmt.Sprintf("%d", count))
			return true, evidence, false, "", ""
		}
	}

	// Threshold not exceeded - pass
	return true, "", true, "", ""
}

// extractDefine extracts a define value from wp-config.php
func extractDefine(content, name string) string {
	// Match: define('DB_NAME', 'value') or define("DB_NAME", "value")
	pattern := fmt.Sprintf(`define\s*\(\s*['"]%s['"]\s*,\s*['"]([^'"]+)['"]`, regexp.QuoteMeta(name))
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// extractVariable extracts a variable value from wp-config.php
func extractVariable(content, name string) string {
	// Match: $table_prefix = 'wp_';
	pattern := fmt.Sprintf(`\$%s\s*=\s*['"]([^'"]+)['"]`, regexp.QuoteMeta(name))
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(content)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

func (r *Rule) checkDirectoryHasFiles(rootPath string) (bool, string, bool, string, string) {
	dirPath := filepath.Join(rootPath, r.TargetDir)

	// Check if directory exists
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		// Directory doesn't exist - pass
		return true, "", true, "", ""
	}

	// Read directory contents
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return true, "", true, "", ""
	}

	// Find files matching the extensions
	var foundFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		// Check if file matches any of the extensions
		for _, ext := range r.FileExtensions {
			if strings.HasSuffix(name, ext) {
				foundFiles = append(foundFiles, name)
				break
			}
		}
	}

	// If files found, it's a warning
	if len(foundFiles) > 0 {
		evidence := r.EvidenceFormat
		evidence = strings.ReplaceAll(evidence, "${count}", fmt.Sprintf("%d", len(foundFiles)))
		evidence = strings.ReplaceAll(evidence, "${files}", strings.Join(foundFiles, ", "))
		return true, evidence, false, "", ""
	}

	// No files found - pass
	return true, "", true, "", ""
}

func (r *Rule) checkDirectoryHasSubdirs(rootPath string) (bool, string, bool, string, string) {
	dirPath := filepath.Join(rootPath, r.TargetDir)

	// Check if directory exists
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		// Directory doesn't exist - pass
		return true, "", true, "", ""
	}

	// Read directory contents
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return true, "", true, "", ""
	}

	// Find subdirectories
	var foundDirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			foundDirs = append(foundDirs, entry.Name())
		}
	}

	// If subdirectories found, it's a warning
	if len(foundDirs) > 0 {
		evidence := r.EvidenceFormat
		evidence = strings.ReplaceAll(evidence, "${count}", fmt.Sprintf("%d", len(foundDirs)))
		evidence = strings.ReplaceAll(evidence, "${dirs}", strings.Join(foundDirs, ", "))
		return true, evidence, false, "", ""
	}

	// No subdirectories found - pass
	return true, "", true, "", ""
}

func (r *Rule) checkDirectoryHasContent(rootPath string) (bool, string, bool, string, string) {
	dirPath := filepath.Join(rootPath, r.TargetDir)

	// Check if directory exists
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		// Directory doesn't exist - pass
		return true, "", true, "", ""
	}

	// Read directory contents
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return true, "", true, "", ""
	}

	// Find both files (matching extensions) and subdirectories
	var foundFiles []string
	var foundDirs []string

	for _, entry := range entries {
		if entry.IsDir() {
			foundDirs = append(foundDirs, entry.Name())
		} else {
			name := entry.Name()
			// Check if file matches any of the extensions
			for _, ext := range r.FileExtensions {
				if strings.HasSuffix(name, ext) {
					foundFiles = append(foundFiles, name)
					break
				}
			}
		}
	}

	totalCount := len(foundFiles) + len(foundDirs)

	// If any content found, it's a warning
	if totalCount > 0 {
		evidence := r.EvidenceFormat
		evidence = strings.ReplaceAll(evidence, "${count}", fmt.Sprintf("%d", totalCount))

		// Build combined list
		var items []string
		items = append(items, foundFiles...)
		items = append(items, foundDirs...)
		evidence = strings.ReplaceAll(evidence, "${items}", strings.Join(items, ", "))

		return true, evidence, false, "", ""
	}

	// No content found - pass
	return true, "", true, "", ""
}

func (r *Rule) checkPluginActive(rootPath string) (bool, string, bool, string, string) {
	pluginsDir := filepath.Join(rootPath, "wp-content", "plugins")

	// Check if plugins directory exists
	if _, err := os.Stat(pluginsDir); os.IsNotExist(err) {
		// No plugins directory - pass
		return true, "", true, "", ""
	}

	// Check which plugins from the list are installed
	var foundPlugins []string
	for _, slug := range r.PluginSlugs {
		pluginPath := filepath.Join(pluginsDir, slug)
		if _, err := os.Stat(pluginPath); err == nil {
			foundPlugins = append(foundPlugins, slug)
		}
	}

	// If any of the target plugins are found, it's a match
	if len(foundPlugins) > 0 {
		evidence := r.EvidenceFormat
		evidence = strings.ReplaceAll(evidence, "${count}", fmt.Sprintf("%d", len(foundPlugins)))
		evidence = strings.ReplaceAll(evidence, "${plugins}", strings.Join(foundPlugins, ", "))
		return true, evidence, false, "", ""
	}

	// No target plugins found - pass
	return true, "", true, "", ""
}

func (r *Rule) checkDirectoryScan(rootPath string) (bool, string, bool, string, string) {
	// TODO: Implement directory scanning
	// This would check for orphaned files
	return false, "", true, "", ""
}

// GetDefaultRulesRepo returns the default rules repository URL
func GetDefaultRulesRepo() string {
	// Check for environment variable or config file
	if repo := os.Getenv("JEANNIE_RULES_REPO"); repo != "" {
		return repo
	}
	return defaultRulesRepo
}

// getRulesDir returns the path to the rules directory
func getRulesDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, rulesDir), nil
}

// PullRules downloads rules from a GitHub repository and overwrites existing rules
func PullRules(repoURL string) error {
	// Get rules directory
	rulesPath, err := getRulesDir()
	if err != nil {
		return fmt.Errorf("failed to get rules directory: %w", err)
	}

	// Remove existing rules directory
	if _, err := os.Stat(rulesPath); err == nil {
		if err := os.RemoveAll(rulesPath); err != nil {
			return fmt.Errorf("failed to remove existing rules: %w", err)
		}
	}

	// Create fresh rules directory
	if err := os.MkdirAll(rulesPath, 0755); err != nil {
		return fmt.Errorf("failed to create rules directory: %w", err)
	}

	// TODO: Implement actual GitHub cloning/downloading
	// For now, this is a placeholder that would:
	// 1. Clone the repository or download as ZIP
	// 2. Extract rules from folders
	// 3. Validate rule format
	// 4. Save to rules directory (~/.jeannie/rules), overwriting everything

	return fmt.Errorf("rules pull not yet implemented - coming soon!")
}

// loadRulesFromDir loads rules from a specific directory
func loadRulesFromDir(rulesPath string) ([]Rule, error) {
	var rulesList []Rule

	// Check if rules directory exists
	if _, err := os.Stat(rulesPath); os.IsNotExist(err) {
		return []Rule{}, nil
	}

	// Walk through rules directory
	err := filepath.Walk(rulesPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Look for rule.json files
		if !info.IsDir() && strings.HasSuffix(info.Name(), "rule.json") {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			var rule Rule
			if err := json.Unmarshal(data, &rule); err != nil {
				return err
			}

			rulesList = append(rulesList, rule)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to load rules from %s: %w", rulesPath, err)
	}

	return rulesList, nil
}

// loadEmbeddedRules loads rules from the embedded ruleset directory
func loadEmbeddedRules() ([]Rule, error) {
	var rulesList []Rule

	// Walk through embedded rules directory
	err := fs.WalkDir(embeddedrules.FS, "ruleset", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Look for rule.json files
		if !d.IsDir() && strings.HasSuffix(d.Name(), "rule.json") {
			data, err := embeddedrules.FS.ReadFile(path)
			if err != nil {
				return err
			}

			var rule Rule
			if err := json.Unmarshal(data, &rule); err != nil {
				return err
			}

			rulesList = append(rulesList, rule)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to load embedded rules: %w", err)
	}

	return rulesList, nil
}

// ListRules returns all available rules (embedded + custom from ~/.jeannie/rules)
func ListRules() ([]Rule, error) {
	// First load embedded rules
	embeddedRulesList, err := loadEmbeddedRules()
	if err != nil {
		return nil, fmt.Errorf("failed to load embedded rules: %w", err)
	}

	// Then try to load custom rules from ~/.jeannie/rules
	rulesPath, err := getRulesDir()
	if err != nil {
		// If we can't get the custom rules dir, just return embedded rules
		return embeddedRulesList, nil
	}

	customRules, err := loadRulesFromDir(rulesPath)
	if err != nil {
		// If custom rules fail to load, just return embedded rules
		return embeddedRulesList, nil
	}

	// Merge custom rules with embedded rules (custom rules override embedded ones with same ID)
	rulesMap := make(map[string]Rule)

	// First add embedded rules
	for _, rule := range embeddedRulesList {
		rulesMap[rule.ID] = rule
	}

	// Then override with custom rules
	for _, rule := range customRules {
		rulesMap[rule.ID] = rule
	}

	// Convert map back to slice
	var allRules []Rule
	for _, rule := range rulesMap {
		allRules = append(allRules, rule)
	}

	return allRules, nil
}

// LoadRules loads all rules for scanning (embedded + custom)
func LoadRules() ([]Rule, error) {
	return ListRules()
}
