package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"jeannie/internal/scanner"
	"jeannie/internal/tui"
)

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Run all checks on the current WordPress installation",
	Long:  `Performs a comprehensive scan of the current WordPress installation using all available rules.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Verify we're in a WordPress installation
		if !scanner.IsWordPressRoot(".") {
			return fmt.Errorf("not a WordPress installation. Please run from the root directory (where wp-config.php is located)")
		}

		// Run the scanner
		results, err := scanner.Scan(".")
		if err != nil {
			return err
		}

		// Display results using TUI
		p := tea.NewProgram(tui.NewCheckResultsModel(results))
		if _, err := p.Run(); err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
