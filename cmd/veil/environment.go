package main

import (
	"fmt"
	"sort"

	"github.com/Shreyas0047/veilbox/v3/internal/catalog"
	"github.com/Shreyas0047/veilbox/v3/internal/cli"
	"github.com/Shreyas0047/veilbox/v3/internal/domain"
	"github.com/Shreyas0047/veilbox/v3/internal/state"
	"github.com/spf13/cobra"
)

func newEnvironmentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "environment",
		Short: "Inspect Veilbox environments",
		Long:  "Inspect catalog environments and state.",
	}
	cmd.AddCommand(newEnvironmentListCmd())
	cmd.AddCommand(newEnvironmentInfoCmd())
	cmd.AddCommand(newEnvironmentStatusCmd())
	return cmd
}

func loadCatalog() (*catalog.Catalog, error) {
	dir, err := resolveCatalogDir()
	if err != nil {
		return nil, err
	}
	cat, err := catalog.Load(dir)
	if err != nil {
		return nil, fmt.Errorf("loading catalog from %q: %w", dir, err)
	}
	return cat, nil
}

func newEnvironmentListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List environments from the catalog",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := loadCatalog()
			if err != nil {
				return err
			}
			p := cli.NewPrinter(cmd.OutOrStdout(), g.json)

			names := make([]string, 0, len(cat.Environments))
			for name := range cat.Environments {
				names = append(names, name)
			}
			sort.Strings(names)

			if g.json {
				rows := make([]map[string]string, 0, len(names))
				for _, n := range names {
					e := cat.Environments[n]
					rows = append(rows, map[string]string{
						"name":        e.Metadata.Name,
						"compositor":  e.Spec.Compositor,
						"shell":       e.Spec.Shell,
						"description": e.Metadata.Description,
					})
				}
				return p.PrintJSON(rows)
			}

			w := p.TabWriter(0, 2, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tCOMPOSITOR\tSHELL\tDESCRIPTION")
			for _, n := range names {
				e := cat.Environments[n]
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", e.Metadata.Name, e.Spec.Compositor, e.Spec.Shell, e.Metadata.Description)
			}
			return w.Flush()
		},
	}
}

func newEnvironmentInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "info <name>",
		Short: "Show declarative details for an environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cat, err := loadCatalog()
			if err != nil {
				return err
			}
			e, ok := cat.Environments[args[0]]
			if !ok {
				return fmt.Errorf("environment %q not found in catalog", args[0])
			}
			p := cli.NewPrinter(cmd.OutOrStdout(), g.json)

			if g.json {
				return p.PrintJSON(e)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Name:        %s\n", e.Metadata.Name)
			fmt.Fprintf(cmd.OutOrStdout(), "DisplayName: %s\n", e.Metadata.DisplayName)
			fmt.Fprintf(cmd.OutOrStdout(), "Description: %s\n", e.Metadata.Description)
			fmt.Fprintf(cmd.OutOrStdout(), "Compositor:  %s\n", e.Spec.Compositor)
			fmt.Fprintf(cmd.OutOrStdout(), "Shell:       %s\n", e.Spec.Shell)
			if e.Spec.SessionFile != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Session:     %s\n", e.Spec.SessionFile)
			}
			if e.Spec.RpmName != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "RPM:         %s\n", e.Spec.RpmName)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Provides:    %v\n", e.Spec.Provides)
			fmt.Fprintf(cmd.OutOrStdout(), "Requires:    %v\n", e.Spec.Requires)
			if len(e.Spec.Slots) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "Slots:       %v\n", e.Spec.Slots)
			}
			if len(e.Spec.IdentityAssets) > 0 {
				keys := make([]string, 0, len(e.Spec.IdentityAssets))
				for k := range e.Spec.IdentityAssets {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				fmt.Fprintf(cmd.OutOrStdout(), "Identity:    %v\n", keys)
			}
			return nil
		},
	}
}

// stateHealth describes the result of loading the state record.
type stateHealth string

const (
	stateOK         stateHealth = "OK"
	stateAbsent     stateHealth = "ABSENT"
	stateCorrupt    stateHealth = "CORRUPT"
	stateInvalid    stateHealth = "INVALID"
	stateUnreadable stateHealth = "UNREADABLE"
)

// loadStateForStatus loads the state record and returns a health indicator
// without treating absence or corruption as an unrecoverable error, so that
// read-only status commands can still report useful information.
func loadStateForStatus() (*state.Manager, *domain.State, stateHealth) {
	dir, err := resolveStateDir()
	if err != nil {
		return nil, nil, stateUnreadable
	}
	mgr := state.NewManager(dir)
	s, err := mgr.Load()
	if err != nil {
		if err == state.ErrNotFound {
			return mgr, nil, stateAbsent
		}
		return mgr, nil, stateInvalid
	}
	return mgr, s, stateOK
}

func newEnvironmentStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show environment state (read-only)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			mgr, s, health := loadStateForStatus()
			p := cli.NewPrinter(cmd.OutOrStdout(), g.json)

			installed := []string{}
			active := ""
			activatedAt := ""
			if s != nil {
				installed = s.InstalledEnvironments
				active = s.ActiveEnvironment
				activatedAt = s.EnvironmentActivatedAt
			}

			if g.json {
				return p.PrintJSON(map[string]any{
					"state_file":               mgr.Path,
					"state_health":             string(health),
					"installed_environments":   installed,
					"active_environment":       active,
					"environment_activated_at": activatedAt,
				})
			}

			fmt.Fprintf(cmd.OutOrStdout(), "State File:              %s\n", mgr.Path)
			fmt.Fprintf(cmd.OutOrStdout(), "State Health:            %s\n", health)
			fmt.Fprintf(cmd.OutOrStdout(), "Installed Environments:  %v\n", installed)
			if active != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Active Environment:      %s (activated %s)\n", active, activatedAt)
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "Active Environment:      (none)")
			}
			return nil
		},
	}
}
