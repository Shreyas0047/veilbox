package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/Shreyas0047/veilbox/v3/internal/cli"
	"github.com/spf13/cobra"
)

type doctorCheck struct {
	Category string `json:"category"`
	Name     string `json:"name"`
	Present  bool   `json:"present"`
	Detail   string `json:"detail,omitempty"`
}

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose the Veilbox desktop, runtimes, AI tools, and dotfiles",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDoctor(cmd)
		},
	}
}

func runDoctor(cmd *cobra.Command) error {
	var checks []doctorCheck

	binaries := []struct {
		cat  string
		name string
	}{
		{"Desktop", "niri"},
		{"Desktop", "waybar"},
		{"Desktop", "kitty"},
		{"Desktop", "rofi"},
		{"Desktop", "dunst"},
		{"Desktop", "yazi"},
		{"Desktop", "thunar"},
		{"Desktop", "fastfetch"},
		{"Editor/Browser", "code"},
		{"Editor/Browser", "nvim"},
		{"Runtimes", "python3"},
		{"Runtimes", "uv"},
		{"Runtimes", "node"},
		{"Runtimes", "pnpm"},
		{"Runtimes", "cargo"},
		{"Runtimes", "go"},
		{"Containers", "podman"},
		{"VCS", "git"},
		{"VCS", "gh"},
		{"VCS", "lazygit"},
		{"AI", "ollama"},
		{"AI", "claude"},
		{"AI", "codex"},
		{"AI", "opencode"},
	}

	for _, b := range binaries {
		path, err := exec.LookPath(b.name)
		checks = append(checks, doctorCheck{
			Category: b.cat,
			Name:     b.name,
			Present:  err == nil,
			Detail:   path,
		})
	}

	home, _ := os.UserHomeDir()
	configs := []string{
		".config/niri/config.kdl",
		".config/waybar/config.jsonc",
		".config/kitty/kitty.conf",
		".config/rofi/config.rasi",
		".config/dunst/dunstrc",
		".config/veilbox/mcp_servers.json",
	}
	for _, rel := range configs {
		full := filepath.Join(home, rel)
		_, err := os.Stat(full)
		checks = append(checks, doctorCheck{
			Category: "Dotfiles",
			Name:     rel,
			Present:  err == nil,
			Detail:   full,
		})
	}

	if g.json {
		p := cli.NewPrinter(cmd.OutOrStdout(), true)
		return p.PrintJSON(map[string]any{"checks": checks})
	}

	out := cmd.OutOrStdout()
	fmt.Fprintln(out, "Veilbox Doctor — System & Toolchain Health")
	fmt.Fprintln(out, "------------------------------------------")
	passed := 0
	for _, c := range checks {
		mark := "✗"
		if c.Present {
			mark = "✓"
			passed++
		}
		fmt.Fprintf(out, "  [%s] %-14s %-34s %s\n", mark, c.Category, c.Name, c.Detail)
	}
	fmt.Fprintf(out, "\nSummary: %d/%d checks present\n", passed, len(checks))
	return nil
}
