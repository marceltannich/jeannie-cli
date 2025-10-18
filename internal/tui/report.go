package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"jeannie/internal/report"
)

var (
	reportTitleStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#00AAFF")).
				Bold(true).
				MarginBottom(1)

	reportHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFAA00")).
				Bold(true)

	reportValueStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#AAAAAA"))

	reportErrorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF0000")).
				Bold(true)
)

type ReportModel struct {
	report *report.Report
	width  int
	height int
}

func NewReportModel(report *report.Report) ReportModel {
	return ReportModel{
		report: report,
	}
}

func (m ReportModel) Init() tea.Cmd {
	return nil
}

func (m ReportModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

func (m ReportModel) View() string {
	var b strings.Builder

	logo := `   _                        _                 _ _
  (_) ___  __ _ _ __  _ __ (_) ___        ___| (_)
  | |/ _ \/ _` + "`" + ` | '_ \| '_ \| |/ _ \_____ / __| | |
  | |  __/ (_| | | | | | | | |  __/_____| (__| | |
 _/ |\___|\__,_|_| |_|_| |_|_|\___|      \___|_|_|
|__/
`

	b.WriteString(reportTitleStyle.Render(logo))
	b.WriteString(evidenceStyle.Render("jeannie-cli: 🧞  Jeannie — Your friendly site-check genie for WordPress Debugging."))
	b.WriteString("\n")
	b.WriteString(evidenceStyle.Render("             Granting one debug wish at a time"))
	b.WriteString("\n\n")

	if !m.report.WPCLIAvailable {
		b.WriteString(reportErrorStyle.Render("❌ WP-CLI Not Available"))
		b.WriteString("\n\n")
		b.WriteString(reportValueStyle.Render(m.report.Error))
		b.WriteString("\n\n")
		b.WriteString(checkHelpStyle.Render("Press 'q' to quit"))
		b.WriteString("\n")
		return b.String()
	}

	b.WriteString(reportTitleStyle.Render("📊 WordPress Environment Report"))
	b.WriteString("\n\n")

	// Site Info
	b.WriteString(reportHeaderStyle.Render("🌐 Site Information"))
	b.WriteString("\n")
	if m.report.SiteURL != "" {
		b.WriteString(fmt.Sprintf("   Site URL:        %s\n", reportValueStyle.Render(m.report.SiteURL)))
	}
	if m.report.WPVersion != "" {
		b.WriteString(fmt.Sprintf("   WordPress:       %s\n", reportValueStyle.Render(m.report.WPVersion)))
	}
	if m.report.PHPVersion != "" {
		b.WriteString(fmt.Sprintf("   PHP Version:     %s\n", reportValueStyle.Render(m.report.PHPVersion)))
	}
	b.WriteString("\n")

	// Theme
	b.WriteString(reportHeaderStyle.Render("🎨 Active Theme"))
	b.WriteString("\n")
	if m.report.Theme != "" {
		b.WriteString(fmt.Sprintf("   %s\n", reportValueStyle.Render(m.report.Theme)))
	} else {
		b.WriteString(reportValueStyle.Render("   None active\n"))
	}
	b.WriteString("\n")

	// Plugins
	b.WriteString(reportHeaderStyle.Render("🔌 Active Plugins"))
	b.WriteString(fmt.Sprintf(" (%d)\n", len(m.report.ActivePlugins)))
	if len(m.report.ActivePlugins) > 0 {
		for _, plugin := range m.report.ActivePlugins {
			b.WriteString(fmt.Sprintf("   • %s\n", reportValueStyle.Render(plugin)))
		}
	} else {
		b.WriteString(reportValueStyle.Render("   No active plugins\n"))
	}
	b.WriteString("\n")

	// System Info
	b.WriteString(reportHeaderStyle.Render("⚙️  System Configuration"))
	b.WriteString("\n")
	if m.report.MemoryLimit != "" {
		b.WriteString(fmt.Sprintf("   Memory Limit:    %s\n", reportValueStyle.Render(m.report.MemoryLimit)))
	}
	if m.report.MaxUploadSize != "" {
		b.WriteString(fmt.Sprintf("   Max Upload:      %s\n", reportValueStyle.Render(m.report.MaxUploadSize)))
	}
	if m.report.Debug != "" {
		b.WriteString(fmt.Sprintf("   Debug Mode:      %s\n", reportValueStyle.Render(m.report.Debug)))
	}
	b.WriteString("\n")

	b.WriteString(checkHelpStyle.Render("✨ Your environment report has been granted! Press 'q' to quit."))
	b.WriteString("\n")
	return b.String()
}
