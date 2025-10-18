package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"jeannie/internal/rules"
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00AAFF")).
			Bold(true)

	ruleNameStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFAA00"))

	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AAAAAA"))
)

type RulesListModel struct {
	rules  []rules.Rule
	width  int
	height int
}

func NewRulesListModel(rules []rules.Rule) RulesListModel {
	return RulesListModel{
		rules: rules,
	}
}

func (m RulesListModel) Init() tea.Cmd {
	return nil
}

func (m RulesListModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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

func (m RulesListModel) View() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("📋 Available Rules"))
	b.WriteString("\n\n")

	for i, rule := range m.rules {
		b.WriteString(fmt.Sprintf("%d. %s\n",
			i+1,
			ruleNameStyle.Render(rule.ID)))

		if rule.Name != "" {
			b.WriteString(fmt.Sprintf("   %s\n", rule.Name))
		}

		if rule.Description != "" {
			b.WriteString(fmt.Sprintf("   %s\n", descStyle.Render(rule.Description)))
		}

		b.WriteString("\n")
	}

	b.WriteString(fmt.Sprintf("\nTotal rules: %d\n", len(m.rules)))
	b.WriteString("\nPress 'q' to quit.\n")
	return b.String()
}
