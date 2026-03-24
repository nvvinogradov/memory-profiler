// Package cli запускает анализ профиля памяти в терминальном режиме.
package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"memory_profiler/internal/config"
	"memory_profiler/internal/core"
)

// Run выполняет анализ по конфигурации профайлера и пишет выбранные выходы.
func Run(cfg *config.ProfilerConfig) error {
	var (
		resolver *core.SourceResolver
		err      error
	)
	if cfg.SourceRoot != "" {
		resolver, err = core.NewSourceResolver(cfg.SourceRoot)
		if err != nil {
			return err
		}
	}
	parser, err := core.NewMemoryEventParser(cfg.ParserFormat)
	if err != nil {
		return err
	}
	analyzer := core.NewAnalyzer(cfg.Params.LeftRange, cfg.Params.RightRange, cfg.ErrorChecks, parser, cfg.ParseTasks, resolver)
	events, taskEvents, tagEvents, badLines, logLines, err := analyzer.ParseFile(cfg.InputFile)
	if err != nil {
		return err
	}

	result := analyzer.Analyze(events, taskEvents, tagEvents, badLines, logLines)
	outputs := config.NormalizeOutputs(cfg.Output)

	for _, out := range outputs {
		switch out {
		case "console":
			fmt.Printf("Total events: %d\n", len(result.Events))
			fmt.Printf("Error types: %d\n", len(result.ErrorStats))
			keys := make([]string, 0, len(result.ErrorStats))
			for k := range result.ErrorStats {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Printf("- %s: %d\n", k, result.ErrorStats[k])
			}
			fmt.Print(core.FormatErrorsForCLI(result))
		case "file":
			if cfg.OutputFile == "" {
				cfg.OutputFile = "profiler_result.json"
			}
			if err := writeJSON(cfg.OutputFile, result); err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "JSON saved: %s\n", cfg.OutputFile)
		}
	}
	return nil
}

func writeJSON(path string, result core.AnalyzeResult) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil && !os.IsExist(err) {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}

	defer func() {
		if cerr := file.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}
