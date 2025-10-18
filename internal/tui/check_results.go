package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"jeannie/internal/scanner"
)

var (
	checkTitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00AAFF")).
			Bold(true).
			MarginBottom(1)

	checkHeaderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Bold(true).
			MarginTop(1)

	checkPassedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF88"))

	criticalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true)

	summaryStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AAAAAA")).
			MarginTop(1).
			MarginBottom(1)

	checkHelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666")).
			Italic(true)
)

type CheckResultsModel struct {
	results []scanner.ScanResult
	width   int
	height  int
}

func NewCheckResultsModel(results []scanner.ScanResult) CheckResultsModel {
	return CheckResultsModel{
		results: results,
	}
}

func (m CheckResultsModel) Init() tea.Cmd {
	return nil
}

func (m CheckResultsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}

func (m CheckResultsModel) View() string {
	var b strings.Builder

	logo := `   _                        _                 _ _
  (_) ___  __ _ _ __  _ __ (_) ___        ___| (_)
  | |/ _ \/ _` + "`" + ` | '_ \| '_ \| |/ _ \_____ / __| | |
  | |  __/ (_| | | | | | | | |  __/_____| (__| | |
 _/ |\___|\__,_|_| |_|_| |_|_|\___|      \___|_|_|
|__/
`

	if len(m.results) == 0 {
		b.WriteString(checkTitleStyle.Render(logo))
		b.WriteString(evidenceStyle.Render("jeannie-cli: 🧞  Jeannie — Your friendly site-check genie for WordPress Debugging."))
		b.WriteString("\n")
		b.WriteString(evidenceStyle.Render("             Granting one debug wish at a time"))
		b.WriteString("\n\n")
		b.WriteString(checkPassedStyle.Render("✅  No rules configured"))
		b.WriteString("\n\n")
		b.WriteString(checkHelpStyle.Render("Press 'q' to quit"))
		b.WriteString("\n")
		return b.String()
	}

	// Categorize results
	var critical []scanner.ScanResult
	var warnings []scanner.ScanResult
	var passed []scanner.ScanResult

	for _, result := range m.results {
		if result.Passed {
			passed = append(passed, result)
		} else if result.Severity == "critical" {
			critical = append(critical, result)
		} else {
			warnings = append(warnings, result)
		}
	}

	// Title with logo
	b.WriteString(checkTitleStyle.Render(logo))
	b.WriteString(evidenceStyle.Render("jeannie-cli: 🧞  Jeannie — Your friendly site-check genie for WordPress Debugging."))
	b.WriteString("\n")
	b.WriteString(evidenceStyle.Render("             Granting one debug wish at a time"))
	b.WriteString("\n\n")

	// Summary with magical messaging
	totalIssues := len(critical) + len(warnings)
	if totalIssues > 0 {
		summary := fmt.Sprintf("🔮 I've discovered %d issue(s) in your WordPress realm:\n   %d critical, %d warning(s)",
			totalIssues, len(critical), len(warnings))
		b.WriteString(summaryStyle.Render(summary))
		b.WriteString("\n\n")
	} else {
		b.WriteString(summaryStyle.Render("✨ Your wishes have been granted! All checks passed perfectly!"))
		b.WriteString("\n\n")
	}

	// Critical issues first
	if len(critical) > 0 {
		b.WriteString(checkHeaderStyle.Render("🚨 Critical Issues"))
		b.WriteString("\n\n")
		for _, result := range critical {
			b.WriteString(criticalStyle.Render("  ❌  "))
			b.WriteString(result.Description)
			b.WriteString("\n")
			if result.Evidence != "" {
				b.WriteString(evidenceStyle.Render(fmt.Sprintf("      Evidence: %s", result.Evidence)))
				b.WriteString("\n")
			}
			if result.Fix != "" {
				b.WriteString(fixStyle.Render(fmt.Sprintf("      Fix: %s", result.Fix)))
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
	}

	// Warnings
	if len(warnings) > 0 {
		b.WriteString(checkHeaderStyle.Render("⚠️  Warnings"))
		b.WriteString("\n\n")
		for _, result := range warnings {
			b.WriteString(warningStyle.Render("  ⚠️  "))
			b.WriteString(result.Description)
			b.WriteString("\n")
			if result.Evidence != "" {
				b.WriteString(evidenceStyle.Render(fmt.Sprintf("      Evidence: %s", result.Evidence)))
				b.WriteString("\n")
			}
			if result.Fix != "" {
				b.WriteString(fixStyle.Render(fmt.Sprintf("      Fix: %s", result.Fix)))
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
	}

	// Passed checks
	if len(passed) > 0 {
		b.WriteString(checkHeaderStyle.Render("✅ Passed Checks"))
		b.WriteString("\n\n")
		for _, result := range passed {
			b.WriteString(checkPassedStyle.Render("  ✓  "))
			b.WriteString(result.Description)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(checkHelpStyle.Render("✨ Your diagnostic wishes have been granted! Press 'q' to return to your realm."))
	b.WriteString("\n")
	return b.String()
}
