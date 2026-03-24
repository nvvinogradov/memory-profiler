// Package main подключает точки входа CLI для бинарника memory_profiler.
package main

import (
	"memory_profiler/internal/cli"
	"memory_profiler/internal/config"

	"github.com/spf13/cobra"
)

func newCLICommand() *cobra.Command {
	var profilerConfigPath string
	var inputFile string
	var sourceRoot string
	var output string
	var outputFile string
	var errorChecks string

	cmd := &cobra.Command{
		Use:   "cli",
		Short: "Run analysis in terminal mode",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.LoadProfilerConfig(profilerConfigPath)
			if err != nil {
				return err
			}
			if inputFile != "" {
				cfg.InputFile = inputFile
			}
			if sourceRoot != "" {
				cfg.SourceRoot = sourceRoot
			}
			if output != "" {
				cfg.Output = config.SplitCSV(output)
			}
			if outputFile != "" {
				cfg.OutputFile = outputFile
			}
			if errorChecks != "" {
				cfg.ErrorChecks = config.SplitCSV(errorChecks)
			}
			if err := config.ValidateProfilerConfig(&cfg, true); err != nil {
				return err
			}
			return cli.Run(&cfg)
		},
	}

	cmd.Flags().StringVar(&profilerConfigPath, "profiler-config", "", "Path to profiler config file (YAML/JSON/TOML)")
	cmd.Flags().StringVar(&inputFile, "input-file", "", "Path to memory allocation log (overrides config)")
	cmd.Flags().StringVar(&sourceRoot, "source-root", "", "Path to source tree used for FI/L resolving (overrides config)")
	cmd.Flags().StringVar(&output, "output", "", "Output targets: console, file, or console,file (overrides config)")
	cmd.Flags().StringVar(&outputFile, "output-file", "", "Path to JSON output file (overrides config)")
	cmd.Flags().StringVar(&errorChecks, "error-checks", "", "Comma-separated error checks to analyze (overrides config)")

	return cmd
}
