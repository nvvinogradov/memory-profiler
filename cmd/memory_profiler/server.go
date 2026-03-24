package main

import (
	"fmt"
	"io"
	"memory_profiler/internal/config"
	"memory_profiler/internal/server"
	"strings"

	"github.com/spf13/cobra"
)

func newServerCommand() *cobra.Command {
	var appConfigPath string
	var addr string
	var logLevel string
	var logOutputs string

	cmd := &cobra.Command{
		Use:   "server",
		Short: "Run web server with GUI",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runServer(cmd.OutOrStdout(), appConfigPath, addr, logLevel, logOutputs)
		},
	}

	cmd.Flags().StringVar(&appConfigPath, "app-config", "", "Path to app config file (YAML/JSON/TOML)")
	cmd.Flags().StringVar(&addr, "addr", "", "Override server address (e.g. :9090)")
	cmd.Flags().StringVar(&logLevel, "log-level", "", "Override log level (debug, info, warn, error)")
	cmd.Flags().StringVar(&logOutputs, "log-outputs", "", "Override log outputs (e.g. console,file)")

	return cmd
}

func runServer(out io.Writer, appConfigPath string, addr string, logLevel string, logOutputs string) error {
	cfg, err := config.LoadAppConfig(appConfigPath)
	if err != nil {
		return err
	}
	if addr != "" {
		cfg.Server.Addr = addr
	}
	if logLevel != "" {
		cfg.Log.Level = logLevel
	}
	if logOutputs != "" {
		cfg.Log.Outputs = config.SplitCSV(logOutputs)
	}
	if err := config.ValidateAppConfig(&cfg); err != nil {
		return err
	}
	if out != nil {
		_, _ = fmt.Fprintf(out, "Open %s in browser\n", httpURLForAddr(cfg.Server.Addr))
	}
	if err := config.SetupLogging(cfg.Log); err != nil {
		return err
	}
	s := server.New(cfg)
	return s.Run()
}

func httpURLForAddr(addr string) string {
	trimmed := strings.TrimSpace(addr)
	if trimmed == "" {
		return "http://localhost:8888"
	}
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		return trimmed
	}
	if strings.HasPrefix(trimmed, ":") {
		return "http://localhost" + trimmed
	}
	if strings.HasPrefix(trimmed, "0.0.0.0:") {
		return "http://localhost:" + strings.TrimPrefix(trimmed, "0.0.0.0:")
	}
	return "http://" + trimmed
}
