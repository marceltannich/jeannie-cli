package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"jeannie/internal/rules"
	"jeannie/internal/scanner"
	"jeannie/internal/tui"
)

var menuCmd = &cobra.Command{
	Use:   "menu",
	Short: "Launch interactive menu",
	Long:  `Start an interactive menu to choose what action to perform.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Launch menu
		menuModel := tui.NewMenuModel()
		p := tea.NewProgram(menuModel)
		finalModel, err := p.Run()
		if err != nil {
			return err
		}

		// Get selected command
		m := finalModel.(tui.MenuModel)
		selected := m.Selected()

		if selected == "" || selected == "exit" {
			return nil
		}

		// Execute selected command
		switch selected {
		case "check":
			return runCheck()
		case "rules:list":
			return runRulesList()
		default:
			return fmt.Errorf("unknown command: %s", selected)
		}
	},
}

func runCheck() error {
	// Verify we're in a WordPress installation
	if !scanner.IsWordPressRoot(".") {
		return fmt.Errorf("not a WordPress installation. Please run from the root directory (where wp-config.php is located)")
	}

	results, err := scanner.Scan(".")
	if err != nil {
		return err
	}

	p := tea.NewProgram(tui.NewCheckResultsModel(results))
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

func runRulesList() error {
	rulesList, err := rules.ListRules()
	if err != nil {
		return err
	}

	if len(rulesList) == 0 {
		fmt.Println("No rules installed. Run 'jeannie-cli rules pull' to download rules.")
		return nil
	}

	p := tea.NewProgram(tui.NewRulesListModel(rulesList))
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

func init() {
	rootCmd.AddCommand(menuCmd)

	// Make menu the default when no command is provided
	rootCmd.RunE = func(cmd *cobra.Command, args []string) error {
		// If no subcommand is provided, show menu
		if len(args) == 0 {
			return menuCmd.RunE(cmd, args)
		}
		return cmd.Help()
	}
}
