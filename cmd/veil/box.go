package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Shreyas0047/veilbox/v3/internal/box"
	"github.com/spf13/cobra"
)

func newBoxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "box",
		Short: "Manage isolated Podman project sandboxes for AI agents",
		Long:  "Create, enter, list, and remove rootless Podman project sandboxes with your workspace mounted safely.",
	}
	cmd.AddCommand(
		newBoxCreateCmd(),
		newBoxEnterCmd(),
		newBoxListCmd(),
		newBoxRmCmd(),
	)
	return cmd
}

func newBoxCreateCmd() *cobra.Command {
	var image string
	var stack string
	var ports []string
	var workspace string
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "create [name]",
		Short: "Create an isolated project sandbox",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := ""
			if len(args) == 1 {
				name = args[0]
			}
			mgr := box.NewManager()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()

			out, cmdArgs, err := mgr.Create(ctx, box.CreateOptions{
				Name:      name,
				Workspace: workspace,
				Image:     image,
				Stack:     stack,
				Ports:     ports,
				DryRun:    dryRun,
			})
			if err != nil {
				return err
			}
			if dryRun {
				fmt.Fprintf(cmd.OutOrStdout(), "[dry-run] podman %s\n", strings.Join(cmdArgs, " "))
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created sandbox: %s\n", out)
			return nil
		},
	}

	cmd.Flags().StringVarP(&image, "image", "i", "", "custom container image (overrides --stack)")
	cmd.Flags().StringVarP(&stack, "stack", "s", "fedora", "stack preset (fedora, node, python-ai, rust, go)")
	cmd.Flags().StringSliceVarP(&ports, "port", "p", nil, "port mappings (e.g. 3000:3000)")
	cmd.Flags().StringVarP(&workspace, "workspace", "w", "", "host workspace directory (defaults to current directory)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the podman command without creating a container")
	return cmd
}

func newBoxEnterCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "enter <name>",
		Short: "Open an interactive shell inside a sandbox",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mgr := box.NewManager()
			return mgr.Enter(context.Background(), args[0])
		},
	}
}

func newBoxListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List managed Veilbox sandboxes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			mgr := box.NewManager()
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			out, err := mgr.List(ctx)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), out)
			return nil
		},
	}
}

func newBoxRmCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <name>",
		Short: "Remove a managed sandbox",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mgr := box.NewManager()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			out, err := mgr.Remove(ctx, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed sandbox: %s\n", out)
			return nil
		},
	}
}
