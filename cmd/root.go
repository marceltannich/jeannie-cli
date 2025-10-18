package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	appVersion string
	rootCmd    = &cobra.Command{
		Use:   "jeannie-cli",
		Short: "🧞 Jeannie - Your friendly site-check genie for WordPress Debugging",
		Long:  `A TUI application to help technical support engineers work more efficiently.

Run without arguments to launch the interactive menu, or use specific commands:
  jeannie-cli check   - Run diagnostic checks
  jeannie-cli menu    - Launch interactive menu`,
	}
)

func Execute(version string) error {
	appVersion = version
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(scanCmd)
	rootCmd.AddCommand(rulesCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("🧞 Jeannie v%s\n", appVersion)
	},
}
