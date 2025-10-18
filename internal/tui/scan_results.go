package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"jeannie/internal/scanner"
)

var (
	warningStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFAA00")).
			Bold(true)

	ruleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00AAFF"))

	evidenceStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")).
			Italic(true)

	fixStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#00FF88"))
)

type ScanResultsModel struct {
	results []scanner.ScanResult
	width   int
	height  int
}

func NewScanResultsModel(results []scanner.ScanResult) ScanResultsModel {
	return ScanResultsModel{
		results: results,
	}
}

func (m ScanResultsModel) Init() tea.Cmd {
	return nil
}

func (m ScanResultsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

func (m ScanResultsModel) View() string {
	if len(m.results) == 0 {
		return "✅ No issues found!\n\nPress 'q' to quit.\n"
	}

	var b strings.Builder
	b.WriteString("🧞 Jeannie says:\n")

	for _, result := range m.results {
		b.WriteString(fmt.Sprintf("%s %s\n",
			warningStyle.Render("⚠️"),
			ruleStyle.Render(result.RuleID)))

		// Description with proper indentation
		desc := strings.TrimSpace(result.Description)
		b.WriteString(fmt.Sprintf("   %s\n", desc))

		// Evidence
		if result.Evidence != "" {
			b.WriteString(fmt.Sprintf("   %s\n",
				evidenceStyle.Render(fmt.Sprintf("Evidence: %s", result.Evidence))))
		}

		// Fix suggestion
		if result.Fix != "" {
			b.WriteString(fmt.Sprintf("   %s\n",
				fixStyle.Render(fmt.Sprintf("Fix: %s", result.Fix))))
		}

		b.WriteString("\n")
	}

	b.WriteString("\nPress 'q' to quit.\n")
	return b.String()
}
