package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/yunkon-kim/agent-parkour/pkg/checker"
	"github.com/yunkon-kim/agent-parkour/pkg/config"
	"github.com/yunkon-kim/agent-parkour/pkg/parser"
	"github.com/yunkon-kim/agent-parkour/pkg/prompter"
	"github.com/yunkon-kim/agent-parkour/pkg/spec"
)

const version = "v0.1.0"

func main() {
	reg, err := spec.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading embedded specs: %v\n", err)
		os.Exit(1)
	}

	rootCmd := &cobra.Command{
		Use:          "parkour",
		Aliases:      []string{"pk", "agent-parkour"},
		Short:        "Zero-cost AI context linter, drift guard, and fix-prompt generator",
		Long:         "agent-parkour (parkour / pk) is a 100% read-only, zero-cost linter and drift guard for AI coding agent contexts across Google Antigravity, GitHub Copilot, Claude Code, and Cursor AI.",
		SilenceUsage: true,
		SilenceErrors: true,
	}

	// 1. version
	versionCmd := &cobra.Command{
		Use:   "version",
		Short: "Print CLI version and embedded specification verification date",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("agent-parkour %s (spec v%s, verified %s)\n", version, reg.SpecVersion, reg.LastVerified)
		},
	}
	rootCmd.AddCommand(versionCmd)

	// 2. spec
	var specFormat string
	var initConfig bool
	specCmd := &cobra.Command{
		Use:   "spec",
		Short: "Display embedded cross-agent context specifications or print a starter parkour.yaml",
		RunE: func(cmd *cobra.Command, args []string) error {
			if initConfig {
				fmt.Print(spec.DefaultConfigYAML())
				return nil
			}
			switch specFormat {
			case "json":
				out, err := reg.FormatJSON()
				if err != nil {
					return err
				}
				fmt.Print(out)
			case "markdown":
				fmt.Print(reg.FormatMarkdown())
			case "table", "":
				fmt.Print(reg.FormatTable())
			default:
				return fmt.Errorf("unsupported format %q (expected: table, markdown, json)", specFormat)
			}
			return nil
		},
	}
	specCmd.Flags().StringVar(&specFormat, "format", "table", "Output format: table, markdown, json")
	specCmd.Flags().BoolVar(&initConfig, "init-config", false, "Print a minimal starter parkour.yaml v2 configuration to stdout")
	rootCmd.AddCommand(specCmd)

	// 3. check (alias: lint)
	var strict bool
	var formatStr string
	var promptOnly bool
	var configPath string
	checkCmd := &cobra.Command{
		Use:     "check [path]",
		Aliases: []string{"lint"},
		Short:   "Lint AI agent context files and detect cross-agent drift",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := "."
			if len(args) == 1 {
				root = args[0]
			}
			cfg, hasConfig, err := config.Load(root, configPath)
			if err != nil {
				return err
			}
			snap, err := parser.ScanWorkspace(root, cfg, hasConfig)
			if err != nil {
				return err
			}
			report := checker.Check(snap, reg)
			effectiveStrict := strict || cfg.Check.FailOnWarn

			if promptOnly {
				fmt.Print(prompter.BuildFixPrompt(report, reg))
				if code := report.ExitCode(effectiveStrict); code != 0 {
					os.Exit(code)
				}
				return nil
			}

			var fixPrompt string
			if checker.OutputFormat(formatStr) == checker.FormatPRComment {
				fixPrompt = prompter.BuildFixPrompt(report, reg)
			}

			out, err := checker.FormatReport(report, checker.OutputFormat(formatStr), fixPrompt)
			if err != nil {
				return err
			}
			fmt.Print(out)

			if code := report.ExitCode(effectiveStrict); code != 0 {
				os.Exit(code)
			}
			return nil
		},
	}
	checkCmd.Flags().BoolVar(&strict, "strict", false, "Exit non-zero on warnings as well as errors")
	checkCmd.Flags().StringVar(&formatStr, "format", "table", "Output format: table, json, markdown, github-annotations, pr-comment")
	checkCmd.Flags().BoolVar(&promptOnly, "prompt", false, "Output a lightweight AI agent fix prompt for detected issues")
	checkCmd.Flags().StringVar(&configPath, "config", "", "Explicit path to parkour.yaml")
	rootCmd.AddCommand(checkCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
