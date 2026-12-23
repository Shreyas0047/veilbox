package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

func newOnboardCmd() *cobra.Command {
	var profileName string
	var envName string
	var dryRun bool
	var assumeYes bool

	cmd := &cobra.Command{
		Use:   "onboard",
		Short: "Onboard system to Veilbox (profile, environment, capabilities)",
		Long: `Run the Veilbox onboarding workflow to configure your AI-native workstation.
Selects an engineer profile and desktop environment, validates compatibility, and provisions toolchains.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runOnboard(cmd, profileName, envName, dryRun, assumeYes)
		},
	}

	cmd.Flags().StringVarP(&profileName, "profile", "p", "vibe-coder", "target profile (vibe-coder, developer, platform-engineer, cloud-engineer, sre)")
	cmd.Flags().StringVarP(&envName, "environment", "e", "niri-desktop", "desktop environment to activate")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "simulate onboarding without modifying system or state")
	cmd.Flags().BoolVarP(&assumeYes, "yes", "y", false, "assume yes to confirmation prompts")

	return cmd
}

func runOnboard(cmd *cobra.Command, profileName, envName string, dryRun, assumeYes bool) error {
	cat, err := loadCatalog()
	if err != nil {
		return fmt.Errorf("load catalog: %w", err)
	}

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "╔════════════════════════════════════════════════════════════════╗\n")
	fmt.Fprintf(out, "║         Veilbox — AI-Native & Vibe-Coder Workstation           ║\n")
	fmt.Fprintf(out, "╚════════════════════════════════════════════════════════════════╝\n\n")

	fmt.Fprintf(out, "Available Engineering Profiles:\n")
	var profileKeys []string
	for k := range cat.Profiles {
		profileKeys = append(profileKeys, k)
	}
	sort.Strings(profileKeys)

	for _, k := range profileKeys {
		p := cat.Profiles[k]
		marker := " "
		if k == profileName {
			marker = "▶"
		}
		fmt.Fprintf(out, "  %s %-18s — %s\n", marker, p.Metadata.Name, p.Metadata.Description)
	}
	fmt.Fprintln(out)

	prof, ok := cat.Profiles[profileName]
	if !ok {
		return fmt.Errorf("selected profile %q not found in catalog", profileName)
	}

	fmt.Fprintf(out, "Configuring Profile: %s (%s)\n", prof.Metadata.DisplayName, prof.Metadata.Name)
	fmt.Fprintf(out, "Recommended Capabilities: %s\n", strings.Join(prof.Spec.RecommendedCapabilities, ", "))
	fmt.Fprintf(out, "Target Desktop Environment: %s\n\n", envName)

	return runInstall(cmd, []string{envName}, profileName, dryRun, assumeYes)
}
