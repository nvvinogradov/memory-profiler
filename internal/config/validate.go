package config

import (
	"errors"
	"fmt"
	"memory_profiler/internal/core"
	"os"
	"path/filepath"
	"strings"
)

// ValidateAppConfig валидирует настройки веб-приложения и проверяет доступность путей для записи.
func ValidateAppConfig(cfg *AppConfig) error {
	validLevels := map[string]bool{"debug": true, "info": true, "warn": true, "error": true}
	if !validLevels[strings.ToLower(cfg.Log.Level)] {
		return fmt.Errorf("invalid log level: %q", cfg.Log.Level)
	}
	for _, out := range cfg.Log.Outputs {
		o := strings.TrimSpace(strings.ToLower(out))
		if o != "file" && o != "console" {
			return fmt.Errorf("invalid log output: %q", out)
		}
	}
	if containsOutput(cfg.Log.Outputs, "file") && cfg.Log.FilePath != "" {
		dir := filepath.Dir(cfg.Log.FilePath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("log directory: %w", err)
		}
	}
	return nil
}

// ValidateProfilerConfig валидирует настройки анализатора и нормализует значения конфига.
func ValidateProfilerConfig(cfg *ProfilerConfig, requireInputFile bool) error {
	if requireInputFile && cfg.InputFile == "" {
		return errors.New("input_file is required (use --input-file or set it in profiler config)")
	}
	if cfg.InputFile != "" {
		if _, err := os.Stat(cfg.InputFile); err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("input file not found: %s", cfg.InputFile)
			}
			return fmt.Errorf("input file: %w", err)
		}
	}
	if cfg.SourceRoot != "" {
		info, err := os.Stat(cfg.SourceRoot)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("source_root not found: %s", cfg.SourceRoot)
			}
			return fmt.Errorf("source_root: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("source_root must be a directory: %s", cfg.SourceRoot)
		}
	}
	if cfg.MapFile != "" {
		info, err := os.Stat(cfg.MapFile)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("map_file not found: %s", cfg.MapFile)
			}
			return fmt.Errorf("map_file: %w", err)
		}
		if info.IsDir() {
			return fmt.Errorf("map_file must be a file: %s", cfg.MapFile)
		}
	}
	if cfg.ParserFormat == "" {
		cfg.ParserFormat = core.ParserFormatMem
	}
	if !core.IsSupportedParserFormat(cfg.ParserFormat) {
		return fmt.Errorf("invalid parser_format: %q", cfg.ParserFormat)
	}
	if cfg.Params.LeftRange > cfg.Params.RightRange {
		return fmt.Errorf("params: left range (0x%x) must be <= right range (0x%x)", cfg.Params.LeftRange, cfg.Params.RightRange)
	}

	supportedChecks := make(map[string]bool)
	for _, key := range core.AllErrorTypes() {
		supportedChecks[key] = true
	}
	normalizedChecks := make([]string, 0, len(cfg.ErrorChecks))
	seenChecks := make(map[string]bool)
	for _, check := range cfg.ErrorChecks {
		key := strings.TrimSpace(strings.ToLower(check))
		if key == "" {
			continue
		}
		if !supportedChecks[key] {
			return fmt.Errorf("invalid error check: %q", check)
		}
		if !seenChecks[key] {
			seenChecks[key] = true
			normalizedChecks = append(normalizedChecks, key)
		}
	}
	cfg.ErrorChecks = normalizedChecks
	cfg.HeapSymbols = normalizeHeapSymbols(cfg.HeapSymbols)

	if containsOutput(cfg.Output, "file") && cfg.OutputFile != "" {
		dir := filepath.Dir(cfg.OutputFile)
		if dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return fmt.Errorf("output file directory: %w", err)
			}
		}
	}
	return nil
}

func containsOutput(outputs []string, target string) bool {
	for _, o := range outputs {
		if strings.TrimSpace(strings.ToLower(o)) == target {
			return true
		}
	}
	return false
}
