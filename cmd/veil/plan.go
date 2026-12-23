package main

import (
	"fmt"
	"sort"

	"github.com/Shreyas0047/veilbox/v3/internal/domain"
	"github.com/Shreyas0047/veilbox/v3/internal/plan"
	"github.com/Shreyas0047/veilbox/v3/internal/state"
	"github.com/spf13/cobra"
)

func newPlanCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Generate and inspect installation/removal plans",
		Long:  "Generate deterministic installation or removal plans without executing them.",
	}
	cmd.AddCommand(newPlanInstallCmd())
	cmd.AddCommand(newPlanRemoveCmd())
	return cmd
}

func newPlanInstallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install <environment> [capabilities...]",
		Short: "Generate an installation plan for an environment with optional capabilities",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			envName := args[0]
			caps := args[1:]

			return runPlanInstall(cmd, envName, caps)
		},
	}
	cmd.Flags().Bool("show-context", false, "Include state context in output")
	return cmd
}

func newPlanRemoveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <environment>",
		Short: "Generate a removal plan for an installed environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			envName := args[0]
			return runPlanRemove(cmd, envName)
		},
	}
	cmd.Flags().Bool("show-context", false, "Include state context in output")
	return cmd
}

func runPlanInstall(cmd *cobra.Command, envName string, caps []string) error {
	cat, err := loadCatalog()
	if err != nil {
		return err
	}

	st, err := loadStateForPlan()
	if err != nil {
		return err
	}

	b := plan.NewBuilder(cat, st)
	pl, err := b.BuildInstall(envName, caps)
	if err != nil {
		return err
	}

	return printPlan(cmd, pl)
}

func runPlanRemove(cmd *cobra.Command, envName string) error {
	cat, err := loadCatalog()
	if err != nil {
		return err
	}

	st, err := loadStateForPlan()
	if err != nil {
		return err
	}

	// Check if environment is installed
	if !isInstalled(st, envName) {
		return fmt.Errorf("plan: environment %q is not installed", envName)
	}

	b := plan.NewBuilder(cat, st)
	pl, err := b.BuildRemove(envName)
	if err != nil {
		return err
	}

	return printPlan(cmd, pl)
}

func isInstalled(st *domain.State, envName string) bool {
	if st == nil {
		return false
	}
	for _, e := range st.InstalledEnvironments {
		if e == envName {
			return true
		}
	}
	return false
}

func loadStateForPlan() (*domain.State, error) {
	dir, err := resolveStateDir()
	if err != nil {
		return nil, err
	}
	mgr := state.NewManager(dir)
	s, err := mgr.Load()
	if err != nil {
		if err == state.ErrNotFound {
			return &domain.State{}, nil
		}
		return nil, err
	}
	return s, nil
}

func printPlan(cmd *cobra.Command, pl *plan.PlanInstall) error {
	if g.json {
		data, err := plan.Encode(pl)
		if err != nil {
			return fmt.Errorf("encode plan: %w", err)
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return nil
	}

	// Human-readable output
	fmt.Fprintf(cmd.OutOrStdout(), "Plan: %s\n", pl.Phase)
	fmt.Fprintf(cmd.OutOrStdout(), "Environment: %s\n", pl.Selection.Environment)
	if len(pl.Selection.Capabilities) > 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "Capabilities: %v\n", pl.Selection.Capabilities)
	}
	if pl.Selection.Profile != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Profile: %s\n", pl.Selection.Profile)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "\nCompatibility: %v\n", pl.Compat.Valid)
	if !pl.Compat.Valid && len(pl.Compat.Issues) > 0 {
		for _, issue := range pl.Compat.Issues {
			fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", issue)
		}
	}

	fmt.Fprintf(cmd.OutOrStdout(), "\nPackages to %s:\n", pl.Phase)
	if len(pl.Packages) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "  (none)\n")
	} else {
		for _, p := range pl.Packages {
			fmt.Fprintf(cmd.OutOrStdout(), "  - %s (%s)\n", p.Name, p.Type)
		}
	}

	if len(pl.Hooks) > 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "\nHooks:\n")
		for _, h := range pl.Hooks {
			fmt.Fprintf(cmd.OutOrStdout(), "  %s: %s %v\n", h.Phase, h.Command, h.Args)
		}
	}

	if len(pl.Config) > 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "\nConfig Actions:\n")
		// Sort by Order
		sort.Slice(pl.Config, func(i, j int) bool { return pl.Config[i].Order < pl.Config[j].Order })
		for _, c := range pl.Config {
			fmt.Fprintf(cmd.OutOrStdout(), "  [%d] %s: %s <- %s\n", c.Order, c.Type, c.Target, c.ContentSource)
		}
	}

	if pl.Activation != nil {
		fmt.Fprintf(cmd.OutOrStdout(), "\nActivation: %s (deactivate=%v)\n", pl.Activation.Environment, pl.Activation.Deactivate)
	}

	showContext, _ := cmd.Flags().GetBool("show-context")
	if showContext {
		fmt.Fprintf(cmd.OutOrStdout(), "\nContext:\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  Installed: %v\n", pl.Context.Installed)
		fmt.Fprintf(cmd.OutOrStdout(), "  Active: %s\n", pl.Context.Active)
		fmt.Fprintf(cmd.OutOrStdout(), "  ActiveAt: %s\n", pl.Context.ActiveAt)
	}

	return nil
}
