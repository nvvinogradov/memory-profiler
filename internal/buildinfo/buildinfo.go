// Package buildmeta содержит метаданные сборки, внедряемые во время компиляции.
package buildmeta

import "fmt"

var (
	// Version хранит человекочитаемую версию сборки.
	Version = "dev"
	// Commit хранит полный git-хеш коммита, из которого собран бинарник.
	Commit = "none"
	// Date хранит время сборки в RFC3339-совместимом формате.
	Date = "unknown"
)

// Info представляет метаданные сборки в виде JSON-совместимой структуры.
type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"date"`
}

// Current возвращает текущий снимок метаданных сборки.
func Current() Info {
	return Info{
		Version: Version,
		Commit:  Commit,
		Date:    Date,
	}
}

// String форматирует метаданные сборки для вывода в CLI.
func String() string {
	info := Current()
	return fmt.Sprintf("version: %s\ncommit: %s\ndate: %s\n", info.Version, info.Commit, info.Date)
}
