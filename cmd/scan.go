package cmd

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"jeannie/internal/scanner"
	"jeannie/internal/tui"
)

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Scan a directory or file for issues",
	Long:  `Scan the specified path using loaded rules to identify potential issues.`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}

		// Run the scanner
		results, err := scanner.Scan(path)
		if err != nil {
			return err
		}

		// Display results using TUI
		p := tea.NewProgram(tui.NewScanResultsModel(results))
		if _, err := p.Run(); err != nil {
			return err
		}

		return nil
	},
}
