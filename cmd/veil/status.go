package main

import (
	"fmt"
	"sort"

	"github.com/Shreyas0047/veilbox/v3/internal/cli"
	"github.com/spf13/cobra"
)

// phase is the current implementation phase reported by `veil status`.
const phase = "1.0 (Vibe-Coder Workstation)"

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show an overview of the Veilbox platform and state",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := loadCatalog()
			if err != nil {
				return err
			}
			mgr, s, health := loadStateForStatus()
			p := cli.NewPrinter(cmd.OutOrStdout(), g.json)

			profileNames := sortedKeys(cat.Profiles)
			capNames := sortedKeys(cat.Capabilities)
			envNames := sortedKeys(cat.Environments)

			var planned []string
			for _, n := range capNames {
				if cat.Capabilities[n].IsPlanned() {
					planned = append(planned, n)
				}
			}

			installed := []string{}
			active := ""
			if s != nil {
				installed = s.InstalledEnvironments
				active = s.ActiveEnvironment
			}

			if g.json {
				return p.PrintJSON(map[string]any{
					"product":              "Veilbox v3",
					"platform":             "Fedora",
					"phase":                phase,
					"active_environment":   active,
					"installed_count":      len(installed),
					"installed":            installed,
					"profile_count":        len(profileNames),
					"profiles":             profileNames,
					"capability_count":     len(capNames),
					"capabilities":         capNames,
					"planned_capabilities": planned,
					"environment_count":    len(envNames),
					"environments":         envNames,
					"state_file":           mgr.Path,
					"state_health":         string(health),
				})
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Veilbox — Fedora AI-Native Workstation")
			fmt.Fprintf(cmd.OutOrStdout(), "Implementation Phase:   %s\n", phase)
			if active != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Active Environment:     %s\n", active)
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "Active Environment:     (none)")
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Installed Environments: %d\n", len(installed))
			fmt.Fprintf(cmd.OutOrStdout(), "Known Profiles:         %d (%s)\n", len(profileNames), join(profileNames))
			fmt.Fprintf(cmd.OutOrStdout(), "Known Capabilities:     %d (%s)\n", len(capNames), join(capNames))
			fmt.Fprintf(cmd.OutOrStdout(), "Known Environments:     %d (%s)\n", len(envNames), join(envNames))
			if len(planned) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "Planned Capabilities:   %s\n", join(planned))
			}
			fmt.Fprintf(cmd.OutOrStdout(), "State File:             %s\n", mgr.Path)
			fmt.Fprintf(cmd.OutOrStdout(), "State Health:           %s\n", health)
			return nil
		},
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func join(s []string) string {
	out := ""
	for i, v := range s {
		if i > 0 {
			out += ", "
		}
		out += v
	}
	return out
}
