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
	Long:  `Manage detection rules for the scanner. Default rules are embedded in the binary.`,
}

var rulesPullCmd = &cobra.Command{
	Use:   "pull [repository-url]",
	Short: "Pull custom rules from a GitHub repository",
	Long: `Download and install custom rules from a GitHub repository.

Custom rules are stored in ~/.jeannie/rules and will override embedded rules with the same ID.
Default embedded rules are always available and don't need to be pulled.`,
	Args: cobra.MaximumNArgs(1),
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
	Short: "List all available rules (embedded + custom)",
	Long:  `Display all currently available rules including embedded defaults and custom rules from ~/.jeannie/rules.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		rulesList, err := rules.ListRules()
		if err != nil {
			return err
		}

		if len(rulesList) == 0 {
			fmt.Println("No rules available. This should not happen as embedded rules should always be present.")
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
