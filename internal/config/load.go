package config

import (
	"fmt"
	"memory_profiler/internal/core"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// LoadAppConfig загружает AppConfig из файла. Если path пустой — возвращаются defaults.
// Поддерживаются форматы: YAML, JSON, TOML. Значения из файла мержатся с defaults.
func LoadAppConfig(path string) (AppConfig, error) {
	def := DefaultAppConfig()
	if path == "" {
		return def, nil
	}
	if err := ensureFileExists(path); err != nil {
		return def, err
	}
	v := viper.New()
	setAppDefaults(v)
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return def, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg AppConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return def, fmt.Errorf("unmarshal app config: %w", err)
	}
	// Viper не мержит вложенные нулевые значения — восстанавливаем file_path если только file в outputs
	if len(cfg.Log.Outputs) > 0 && cfg.Log.FilePath == "" {
		cfg.Log.FilePath = DefaultLogPath()
	}
	return cfg, nil
}

// LoadProfilerConfig загружает ProfilerConfig из файла. Если path пустой — возвращаются defaults.
// Поддерживаются форматы: YAML, JSON, TOML. Значения из файла мержатся с defaults.
func LoadProfilerConfig(path string) (ProfilerConfig, error) {
	def := DefaultProfilerConfig()
	if path == "" {
		return def, nil
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return def, err
	}
	if err := ensureFileExists(path); err != nil {
		return def, err
	}
	v := viper.New()
	setProfilerDefaults(v)
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		return def, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg ProfilerConfig
	if err := v.Unmarshal(&cfg); err != nil {
		return def, fmt.Errorf("unmarshal profiler config: %w", err)
	}
	configDir := filepath.Dir(absPath)
	cfg.InputFile = resolvePathFromConfigDir(cfg.InputFile, configDir)
	cfg.SourceRoot = resolvePathFromConfigDir(cfg.SourceRoot, configDir)
	cfg.MapFile = resolvePathFromConfigDir(cfg.MapFile, configDir)
	cfg.OutputFile = resolvePathFromConfigDir(cfg.OutputFile, configDir)
	if err := applyRangeFromMapFile(&cfg); err != nil {
		return def, err
	}
	return cfg, nil
}

func setAppDefaults(v *viper.Viper) {
	v.SetDefault("server.addr", ":8888")
	v.SetDefault("log.level", "info")
	v.SetDefault("log.outputs", []string{"file"})
	v.SetDefault("log.file_path", DefaultLogPath())
	v.SetDefault("log.max_size_mb", 10)
	v.SetDefault("log.max_backups", 5)
}

func setProfilerDefaults(v *viper.Viper) {
	v.SetDefault("input_file", "")
	v.SetDefault("source_root", "")
	v.SetDefault("map_file", "")
	v.SetDefault("heap_symbols", []string{"heap_main"})
	v.SetDefault("parser_format", core.ParserFormatMem)
	v.SetDefault("parse_tasks", true)
	v.SetDefault("output", []string{"console"})
	v.SetDefault("output_file", "profiler_result.json")
	v.SetDefault("error_checks", core.AllErrorTypes())
	v.SetDefault("params.left", uint64(0))
	v.SetDefault("params.right", uint64(0xFFFFFFFFFFFFFFFF))
}

func ensureFileExists(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("config file not found: %s", abs)
		}
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("config path is a directory: %s", abs)
	}
	return nil
}

func resolvePathFromConfigDir(pathValue string, configDir string) string {
	if pathValue == "" || filepath.IsAbs(pathValue) {
		return pathValue
	}
	return filepath.Join(configDir, pathValue)
}
