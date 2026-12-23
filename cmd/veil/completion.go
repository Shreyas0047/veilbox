package main

import (
	"github.com/spf13/cobra"
)

// newCompletionCmd wires Cobra's built-in shell completion. The default Cobra
// completion command is disabled on the root; we re-expose it here explicitly
// so the CLI contract includes `veil completion bash`.
func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                   "completion [bash|zsh|fish|powershell]",
		Short:                 "Generate shell completion scripts",
		DisableFlagsInUseLine: true,
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "bash",
		Short: "Generate the bash completion script",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			return rootCmd.GenBashCompletionV2(c.OutOrStdout(), true)
		},
	})
	return cmd
}
