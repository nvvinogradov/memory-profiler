package main

import (
	buildmeta "memory_profiler/internal/buildinfo"

	"github.com/spf13/cobra"
)

func newRootCommand() *cobra.Command {
	var showVersion bool

	rootCmd := &cobra.Command{
		Use:           "memory_profiler",
		Short:         "Analyze memory allocation logs",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if showVersion {
				_, err := cmd.OutOrStdout().Write([]byte(buildmeta.String()))
				return err
			}
			return runServer(cmd.OutOrStdout(), "app.yaml", "", "", "")
		},
	}

	rootCmd.Flags().BoolVar(&showVersion, "version", false, "Print build version information")
	rootCmd.AddCommand(newCLICommand())
	rootCmd.AddCommand(newServerCommand())
	rootCmd.AddCommand(newVersionCommand())

	return rootCmd
}
