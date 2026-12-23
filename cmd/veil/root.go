// Package main implements the veil command-line interface for Veilbox.
package main

import (
	"github.com/spf13/cobra"
)

// globals holds resolved global configuration shared by all subcommands.
type globals struct {
	verbose    bool
	json       bool
	config     string
	stateDir   string
	catalogDir string
}

var g globals

var rootCmd = &cobra.Command{
	Use:   "veil",
	Short: "Veilbox — AI-native & vibe-coder Fedora workstation CLI",
	Long: "veil is the command-line control plane for Veilbox Linux, an opinionated " +
		"Fedora workstation with minimalist Niri aesthetics, pre-wired AI/MCP tooling, and " +
		"rootless Podman project sandboxes (veil box).",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.BoolVarP(&g.verbose, "verbose", "v", false, "verbose output")
	pf.BoolVar(&g.json, "json", false, "emit JSON output where supported")
	pf.StringVar(&g.config, "config", "", "path to a configuration file (reserved)")
	pf.StringVar(&g.stateDir, "state-dir", "", "state directory (overrides VEILBOX_STATE_DIR and the default)")
	pf.StringVar(&g.catalogDir, "catalog-dir", "", "catalog directory (overrides VEILBOX_CATALOG_DIR and the default)")
}

func newRootCmd() *cobra.Command {
	root := rootCmd
	root.CompletionOptions.DisableDefaultCmd = true
	registerCommands(root)
	return root
}
