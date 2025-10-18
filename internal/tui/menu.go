package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	menuTitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00AAFF")).
			Bold(true)

	menuItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AAAAAA")).
			PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#00FF88")).
				Bold(true).
				PaddingLeft(2)

	menuHelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666")).
			Italic(true).
			MarginTop(1)
)

type MenuItem struct {
	Title       string
	Description string
	Command     string
}

type MenuModel struct {
	cursor    int
	items     []MenuItem
	selected  string
	quitting  bool
	width     int
	height    int
}

func NewMenuModel() MenuModel {
	items := []MenuItem{
		{
			Title:       "🔍 Debug Analysis",
			Description: "Run diagnostic checks on your WordPress installation",
			Command:     "check",
		},
		{
			Title:       "📋 List Rules",
			Description: "View all available diagnostic rules",
			Command:     "rules:list",
		},
		{
			Title:       "❌ Exit",
			Description: "Return to terminal",
			Command:     "exit",
		},
	}

	return MenuModel{
		items: items,
	}
}

func (m MenuModel) Init() tea.Cmd {
	return nil
}

func (m MenuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}

		case "enter":
			m.selected = m.items[m.cursor].Command
			return m, tea.Quit
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	return m, nil
}

func (m MenuModel) View() string {
	if m.quitting && m.selected == "" {
		return ""
	}

	logo := `   _                        _                 _ _
  (_) ___  __ _ _ __  _ __ (_) ___        ___| (_)
  | |/ _ \/ _` + "`" + ` | '_ \| '_ \| |/ _ \_____ / __| | |
  | |  __/ (_| | | | | | | | |  __/_____| (__| | |
 _/ |\___|\__,_|_| |_|_| |_|_|\___|      \___|_|_|
|__/
`

	s := menuTitleStyle.Render(logo) + "\n"
	s += evidenceStyle.Render("jeannie-cli: 🧞  Jeannie — Your friendly site-check genie for WordPress Debugging.") + "\n"
	s += evidenceStyle.Render("             Granting one debug wish at a time") + "\n\n"

	s += menuTitleStyle.Render("✨ What would you like me to do?") + "\n\n"

	for i, item := range m.items {
		cursor := "  "
		if m.cursor == i {
			cursor = "▶ "
			s += selectedItemStyle.Render(fmt.Sprintf("%s%s", cursor, item.Title)) + "\n"
			s += selectedItemStyle.Render(fmt.Sprintf("   %s", item.Description)) + "\n"
		} else {
			s += menuItemStyle.Render(fmt.Sprintf("%s%s", cursor, item.Title)) + "\n"
			s += menuItemStyle.Render(fmt.Sprintf("   %s", item.Description)) + "\n"
		}
		s += "\n"
	}

	s += menuHelpStyle.Render("Use ↑/↓ or j/k to navigate • Enter to select • q to quit") + "\n"

	return s
}

func (m MenuModel) Selected() string {
	return m.selected
}
