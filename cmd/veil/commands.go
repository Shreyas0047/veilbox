package main

import "github.com/spf13/cobra"

// registerCommands attaches all veil subcommands to the root command.
func registerCommands(root *cobra.Command) {
	root.AddCommand(
		newOnboardCmd(),
		newInstallCmd(),
		newBoxCmd(),
		newAuthCmd(),
		newDoctorCmd(),
		newEnvironmentCmd(),
		newStatusCmd(),
		newCompletionCmd(),
		newPlanCmd(),
	)
}
