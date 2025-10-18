package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"jeannie/internal/rules"
)

var (
	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF88")).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true)

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00AAFF"))
)

type pullStatusMsg struct {
	status string
	err    error
}

type RulesPullModel struct {
	repoURL  string
	status   string
	err      error
	pulling  bool
	complete bool
}

func NewRulesPullModel(repoURL string) RulesPullModel {
	return RulesPullModel{
		repoURL: repoURL,
		pulling: true,
	}
}

func (m RulesPullModel) Init() tea.Cmd {
	return pullRules(m.repoURL)
}

func pullRules(repoURL string) tea.Cmd {
	return func() tea.Msg {
		err := rules.PullRules(repoURL)
		if err != nil {
			return pullStatusMsg{err: err}
		}
		return pullStatusMsg{status: "Rules pulled successfully!"}
	}
}

func (m RulesPullModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case pullStatusMsg:
		m.pulling = false
		m.complete = true
		m.status = msg.status
		m.err = msg.err
		return m, nil

	case tea.KeyMsg:
		if m.complete {
			switch msg.String() {
			case "q", "ctrl+c", "esc", "enter":
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

func (m RulesPullModel) View() string {
	if m.pulling {
		return fmt.Sprintf("%s\n\nPulling rules from: %s\n",
			infoStyle.Render("⏳ Downloading rules..."),
			m.repoURL)
	}

	if m.err != nil {
		return fmt.Sprintf("%s\n\n%s\n\nPress any key to exit.\n",
			errorStyle.Render("❌ Error pulling rules"),
			m.err.Error())
	}

	return fmt.Sprintf("%s\n\n%s\n\nPress any key to exit.\n",
		successStyle.Render("✅ Success!"),
		m.status)
}
