package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Shreyas0047/veilbox/v3/internal/config"
	"github.com/Shreyas0047/veilbox/v3/internal/dnf"
	"github.com/Shreyas0047/veilbox/v3/internal/domain"
	"github.com/Shreyas0047/veilbox/v3/internal/hooks"
	"github.com/Shreyas0047/veilbox/v3/internal/plan"
	"github.com/Shreyas0047/veilbox/v3/internal/state"
	"github.com/spf13/cobra"
)

func newInstallCmd() *cobra.Command {
	var profileName string
	var dryRun bool
	var assumeYes bool

	cmd := &cobra.Command{
		Use:   "install [environment] [capabilities...]",
		Short: "Install environments and capabilities",
		Long: `Install a desktop environment and capabilities into Veilbox.
You can specify an environment, capabilities, or a profile (e.g. --profile vibe-coder).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInstall(cmd, args, profileName, dryRun, assumeYes)
		},
	}

	cmd.Flags().StringVarP(&profileName, "profile", "p", "", "apply recommended capabilities from a profile (e.g. vibe-coder, developer)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "simulate installation without modifying system or state")
	cmd.Flags().BoolVarP(&assumeYes, "yes", "y", false, "assume yes to installation prompts")

	return cmd
}

func runInstall(cmd *cobra.Command, args []string, profileName string, dryRun, assumeYes bool) error {
	cat, err := loadCatalog()
	if err != nil {
		return fmt.Errorf("load catalog: %w", err)
	}

	st, err := loadStateForPlan()
	if err != nil {
		return fmt.Errorf("load state: %w", err)
	}

	var envName string
	var caps []string

	if len(args) > 0 {
		// First argument could be environment or capability
		if _, ok := cat.Environments[args[0]]; ok {
			envName = args[0]
			caps = args[1:]
		} else if _, ok := cat.Capabilities[args[0]]; ok {
			// Argument is capability, use active environment or default
			if st.ActiveEnvironment != "" {
				envName = st.ActiveEnvironment
			} else {
				envName = "niri-desktop"
			}
			caps = args
		} else {
			return fmt.Errorf("unknown environment or capability %q", args[0])
		}
	} else {
		// No args provided, default to active environment or niri-desktop
		if st.ActiveEnvironment != "" {
			envName = st.ActiveEnvironment
		} else {
			envName = "niri-desktop"
		}
	}

	// If profile passed, inject recommended capabilities
	if profileName != "" {
		prof, ok := cat.Profiles[profileName]
		if !ok {
			return fmt.Errorf("unknown profile %q", profileName)
		}
		for _, c := range prof.Spec.RecommendedCapabilities {
			if !contains(caps, c) {
				caps = append(caps, c)
			}
		}
	}

	b := plan.NewBuilder(cat, st)
	pl, err := b.BuildInstall(envName, caps)
	if err != nil {
		return fmt.Errorf("build plan: %w", err)
	}

	if !pl.Compat.Valid {
		return fmt.Errorf("compatibility check failed:\n  %s", strings.Join(pl.Compat.Issues, "\n  "))
	}

	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "==> Installing Veilbox Environment: %s\n", envName)
	if len(caps) > 0 {
		fmt.Fprintf(out, "==> Capabilities: %s\n", strings.Join(caps, ", "))
	}

	// Collect RPM package names
	var pkgNames []string
	for _, p := range pl.Packages {
		pkgNames = append(pkgNames, p.Name)
	}
	if len(pkgNames) > 0 {
		fmt.Fprintf(out, "==> Packages to install (%d): %s\n", len(pkgNames), strings.Join(pkgNames, " "))
	}

	if dryRun {
		fmt.Fprintf(out, "==> Dotfiles to deploy: niri, waybar, kitty, rofi, dunst, fastfetch, matugen, mcp, skills\n")
		fmt.Fprintf(out, "\n[dry-run] Plan validated successfully. Zero system changes made.\n")
		return nil
	}

	// 1. Run pre-install hooks
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	for _, h := range pl.Hooks {
		if h.Phase == "pre-install" {
			fmt.Fprintf(out, "--> Running hook: %s\n", h.Command)
			res := hooks.Run(ctx, h, hooks.Options{Out: out, Err: cmd.ErrOrStderr()})
			if res.ExitCode != 0 {
				return fmt.Errorf("pre-install hook %s failed with code %d: %v", h.Command, res.ExitCode, res.Err)
			}
		}
	}

	// 2. Execute DNF transaction if packages exist
	if len(pkgNames) > 0 {
		fmt.Fprintf(out, "--> Executing package transaction via DNF...\n")
		transactor := dnf.NewSubprocess(dnf.Config{})
		res := transactor.Install(ctx, pkgNames)
		if !res.OK {
			return fmt.Errorf("dnf install failed (exit %d): %s", res.ExitCode, res.Stderr)
		}
	}

	// 3. Apply configuration actions & deploy Veilbox / AI dotfiles
	if len(pl.Config) > 0 {
		fmt.Fprintf(out, "--> Applying system configuration actions...\n")
		_, err := config.Apply(pl.Config, config.Options{})
		if err != nil {
			return fmt.Errorf("apply configuration: %w", err)
		}
	}
	if err := deployDotfiles(out); err != nil {
		return fmt.Errorf("deploy dotfiles: %w", err)
	}

	// 4. Run post-install hooks
	for _, h := range pl.Hooks {
		if h.Phase == "post-install" {
			fmt.Fprintf(out, "--> Running hook: %s\n", h.Command)
			res := hooks.Run(ctx, h, hooks.Options{Out: out, Err: cmd.ErrOrStderr()})
			if res.ExitCode != 0 {
				return fmt.Errorf("post-install hook %s failed with code %d: %v", h.Command, res.ExitCode, res.Err)
			}
		}
	}

	// 5. Update state atomically
	if !contains(st.InstalledEnvironments, envName) {
		st.InstalledEnvironments = append(st.InstalledEnvironments, envName)
	}
	st.ActiveEnvironment = envName
	st.EnvironmentActivatedAt = time.Now().UTC().Format(time.RFC3339)
	if st.SchemaVersion == 0 {
		st.SchemaVersion = domain.CurrentSchemaVersion
	}

	stateDir, err := resolveStateDir()
	if err != nil {
		return fmt.Errorf("resolve state dir: %w", err)
	}
	mgr := state.NewManager(stateDir)
	if err := mgr.Save(st); err != nil {
		return fmt.Errorf("save state: %w", err)
	}

	fmt.Fprintf(out, "\n✓ Successfully installed %s!\n", envName)
	return nil
}

func contains(slice []string, val string) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

// deployDotfiles copies bundled Veilbox, MCP, and skill assets into the user's home.
func deployDotfiles(out io.Writer) error {
	configsRoot := "configs"
	if _, err := os.Stat(configsRoot); err != nil {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	mappings := []struct {
		src string
		dst string
	}{
		{"niri", filepath.Join(home, ".config/niri")},
		{"waybar", filepath.Join(home, ".config/waybar")},
		{"kitty", filepath.Join(home, ".config/kitty")},
		{"rofi", filepath.Join(home, ".config/rofi")},
		{"dunst", filepath.Join(home, ".config/dunst")},
		{"fastfetch", filepath.Join(home, ".config/fastfetch")},
		{"matugen", filepath.Join(home, ".config/matugen")},
		{"btop", filepath.Join(home, ".config/btop/themes")},
		{"starship", filepath.Join(home, ".config")},
		{"mcp", filepath.Join(home, ".config/veilbox")},
		{"vscode", filepath.Join(home, ".config/Code/User")},
		{"skills", filepath.Join(home, ".agents/skills")},
		{"scripts", filepath.Join(home, ".local/bin")},
	}

	fmt.Fprintf(out, "--> Deploying Veilbox & AI dotfiles to %s...\n", home)
	for _, m := range mappings {
		srcDir := filepath.Join(configsRoot, m.src)
		if _, err := os.Stat(srcDir); err != nil {
			continue
		}
		if err := copyDir(srcDir, m.dst); err != nil {
			return err
		}
	}
	return nil
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode()&0o777)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}
