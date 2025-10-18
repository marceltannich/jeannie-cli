package report

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type Report struct {
	SiteURL      string
	WPVersion    string
	PHPVersion   string
	Theme        string
	ActivePlugins []string
	MemoryLimit  string
	MaxUploadSize string
	Debug        string
	WPCLIAvailable bool
	Error        string
}

// Generate creates a diagnostic report using WP-CLI
func Generate(path string) (*Report, error) {
	report := &Report{}

	// Check if WP-CLI is available
	if !isWPCLIAvailable() {
		report.WPCLIAvailable = false
		report.Error = "WP-CLI not found. Install from https://wp-cli.org"
		return report, nil
	}

	report.WPCLIAvailable = true

	// Get WordPress version
	if output, err := runWPCLI(path, "core", "version"); err == nil {
		report.WPVersion = strings.TrimSpace(output)
	}

	// Get site URL
	if output, err := runWPCLI(path, "option", "get", "siteurl"); err == nil {
		report.SiteURL = strings.TrimSpace(output)
	}

	// Get active theme
	if output, err := runWPCLI(path, "theme", "list", "--status=active", "--field=name"); err == nil {
		report.Theme = strings.TrimSpace(output)
	}

	// Get active plugins
	if output, err := runWPCLI(path, "plugin", "list", "--status=active", "--field=name"); err == nil {
		plugins := strings.Split(strings.TrimSpace(output), "\n")
		for _, plugin := range plugins {
			if plugin != "" {
				report.ActivePlugins = append(report.ActivePlugins, plugin)
			}
		}
	}

	// Get PHP version
	if output, err := runWPCLI(path, "eval", "echo PHP_VERSION;"); err == nil {
		report.PHPVersion = strings.TrimSpace(output)
	}

	// Get memory limit
	if output, err := runWPCLI(path, "eval", "echo WP_MEMORY_LIMIT;"); err == nil {
		report.MemoryLimit = strings.TrimSpace(output)
	}

	// Get max upload size
	if output, err := runWPCLI(path, "eval", "echo size_format(wp_max_upload_size());"); err == nil {
		report.MaxUploadSize = strings.TrimSpace(output)
	}

	// Check debug mode
	if output, err := runWPCLI(path, "eval", "echo WP_DEBUG ? 'enabled' : 'disabled';"); err == nil {
		report.Debug = strings.TrimSpace(output)
	}

	return report, nil
}

// isWPCLIAvailable checks if WP-CLI is installed
func isWPCLIAvailable() bool {
	cmd := exec.Command("wp", "--version")
	return cmd.Run() == nil
}

// runWPCLI executes a WP-CLI command
func runWPCLI(path string, args ...string) (string, error) {
	// Add --path argument
	fullArgs := append([]string{"--path=" + path}, args...)
	fullArgs = append(fullArgs, "--quiet", "--skip-plugins", "--skip-themes")

	cmd := exec.Command("wp", fullArgs...)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("wp-cli error: %s", stderr.String())
	}

	return out.String(), nil
}
