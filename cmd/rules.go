package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"jeannie/internal/rules"
	"jeannie/internal/tui"
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "Manage rules",
	Long:  `Manage detection rules for the scanner.`,
}

var rulesPullCmd = &cobra.Command{
	Use:   "pull [repository-url]",
	Short: "Pull rules from a GitHub repository",
	Long:  `Download and install rules from a GitHub repository.`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		repoURL := ""
		if len(args) > 0 {
			repoURL = args[0]
		} else {
			// Use default repository from config
			repoURL = rules.GetDefaultRulesRepo()
		}

		// Run TUI for pulling rules
		p := tea.NewProgram(tui.NewRulesPullModel(repoURL))
		if _, err := p.Run(); err != nil {
			return err
		}

		return nil
	},
}

var rulesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available rules",
	Long:  `Display all currently installed rules.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		rulesList, err := rules.ListRules()
		if err != nil {
			return err
		}

		if len(rulesList) == 0 {
			fmt.Println("No rules installed. Run 'jeannie-cli rules pull' to download rules.")
			return nil
		}

		// Display rules using TUI
		p := tea.NewProgram(tui.NewRulesListModel(rulesList))
		if _, err := p.Run(); err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rulesCmd.AddCommand(rulesPullCmd)
	rulesCmd.AddCommand(rulesListCmd)
}
