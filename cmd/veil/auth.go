package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func newAuthCmd() *cobra.Command {
	var anthropicKey string
	var openaiKey string
	var geminiKey string
	var ollamaHost string

	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Configure AI provider keys and Ollama endpoint in ~/.config/veilbox/ai.env",
		Long:  "Store API keys and local Ollama settings in ~/.config/veilbox/ai.env (0600) so Claude Code, Codex, OpenCode, and VS Code share one configuration.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAuth(cmd, anthropicKey, openaiKey, geminiKey, ollamaHost)
		},
	}

	cmd.Flags().StringVar(&anthropicKey, "anthropic", "", "Anthropic API key (ANTHROPIC_API_KEY)")
	cmd.Flags().StringVar(&openaiKey, "openai", "", "OpenAI API key (OPENAI_API_KEY)")
	cmd.Flags().StringVar(&geminiKey, "gemini", "", "Gemini API key (GEMINI_API_KEY)")
	cmd.Flags().StringVar(&ollamaHost, "ollama-host", "http://127.0.0.1:11434", "Ollama server URL (OLLAMA_HOST)")
	return cmd
}

func runAuth(cmd *cobra.Command, anthropicKey, openaiKey, geminiKey, ollamaHost string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve home: %w", err)
	}

	envPath := filepath.Join(home, ".config", "veilbox", "ai.env")
	if err := os.MkdirAll(filepath.Dir(envPath), 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	// If no key flags were passed and stdin is interactive, prompt politely.
	if anthropicKey == "" && openaiKey == "" && geminiKey == "" {
		reader := bufio.NewReader(cmd.InOrStdin())
		out := cmd.OutOrStdout()
		fmt.Fprintln(out, "Veilbox AI Auth — configure ~/.config/veilbox/ai.env (leave blank to skip)")

		fmt.Fprint(out, "  ANTHROPIC_API_KEY: ")
		if line, err := reader.ReadString('\n'); err == nil {
			anthropicKey = strings.TrimSpace(line)
		}
		fmt.Fprint(out, "  OPENAI_API_KEY:    ")
		if line, err := reader.ReadString('\n'); err == nil {
			openaiKey = strings.TrimSpace(line)
		}
		fmt.Fprint(out, "  GEMINI_API_KEY:    ")
		if line, err := reader.ReadString('\n'); err == nil {
			geminiKey = strings.TrimSpace(line)
		}
	}

	var lines []string
	lines = append(lines, "# Veilbox AI Provider Environment (sourced by ~/.bashrc)")
	lines = append(lines, fmt.Sprintf("OLLAMA_HOST=%q", ollamaHost))
	if anthropicKey != "" {
		lines = append(lines, fmt.Sprintf("ANTHROPIC_API_KEY=%q", anthropicKey))
	}
	if openaiKey != "" {
		lines = append(lines, fmt.Sprintf("OPENAI_API_KEY=%q", openaiKey))
	}
	if geminiKey != "" {
		lines = append(lines, fmt.Sprintf("GEMINI_API_KEY=%q", geminiKey))
	}
	content := strings.Join(lines, "\n") + "\n"

	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", envPath, err)
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Saved AI configuration to %s (mode 0600)\n", envPath)
	return nil
}
