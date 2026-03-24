// Package config содержит загрузку, значения по умолчанию, валидацию и настройку конфигов приложения.
package config

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// LogConfig задает уровень логирования, цели вывода и параметры ротации файла.
type LogConfig struct {
	Level      string   `mapstructure:"level"`
	Outputs    []string `mapstructure:"outputs"`
	FilePath   string   `mapstructure:"file_path"`
	MaxSizeMB  int      `mapstructure:"max_size_mb"`
	MaxBackups int      `mapstructure:"max_backups"`
}

// ServerConfig задает сетевые настройки HTTP-сервера.
type ServerConfig struct {
	Addr string `mapstructure:"addr"`
}

// AppConfig содержит всю runtime-конфигурацию веб-приложения.
type AppConfig struct {
	Server ServerConfig `mapstructure:"server"`
	Log    LogConfig    `mapstructure:"log"`
}

// DefaultLogPath возвращает путь лога по умолчанию с учетом ОС.
func DefaultLogPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "memory_profiler.log"
	}
	switch runtime.GOOS {
	case "windows":
		if v := os.Getenv("LOCALAPPDATA"); v != "" {
			return filepath.Join(v, "MemoryProfiler", "memory_profiler.log")
		}
		return filepath.Join(home, "AppData", "Local", "MemoryProfiler", "memory_profiler.log")
	case "darwin":
		return filepath.Join(home, "Library", "Logs", "memory_profiler.log")
	default:
		return filepath.Join(home, ".local", "share", "memory_profiler.log")
	}
}

// DefaultAppConfig возвращает конфигурацию приложения по умолчанию.
func DefaultAppConfig() AppConfig {
	return AppConfig{
		Server: ServerConfig{Addr: ":8888"},
		Log: LogConfig{
			Level:      "info",
			Outputs:    []string{"file"},
			FilePath:   DefaultLogPath(),
			MaxSizeMB:  10,
			MaxBackups: 5,
		},
	}
}

// SetupLogging настраивает стандартный логгер согласно LogConfig.
func SetupLogging(cfg LogConfig) error {
	var writers []io.Writer
	outputs := NormalizeOutputs(cfg.Outputs)

	for _, out := range outputs {
		switch out {
		case "console":
			writers = append(writers, os.Stderr)
		case "file":
			if cfg.FilePath == "" {
				cfg.FilePath = DefaultLogPath()
			}
			if err := os.MkdirAll(filepath.Dir(cfg.FilePath), 0o755); err != nil && !os.IsExist(err) {
				return err
			}
			f, err := os.OpenFile(cfg.FilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
			if err != nil {
				return err
			}
			writers = append(writers, f)
		}
	}

	if len(writers) == 0 {
		return nil
	}
	log.SetOutput(io.MultiWriter(writers...))
	return nil
}

// NormalizeOutputs удаляет дубликаты и приводит имена выходов к нижнему регистру.
// Каждый элемент может содержать значения, разделенные запятыми.
func NormalizeOutputs(outputs []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, s := range outputs {
		for _, part := range strings.Split(s, ",") {
			part = strings.TrimSpace(strings.ToLower(part))
			if part != "" && !seen[part] {
				seen[part] = true
				out = append(out, part)
			}
		}
	}
	return out
}

// SplitCSV разбивает строку CSV на непустые элементы с обрезкой пробелов.
func SplitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			result = append(result, s)
		}
	}
	return result
}
