package config

import "memory_profiler/internal/core"

// ProfilerParams defines memory range boundaries for analysis.
type ProfilerParams struct {
	LeftRange  uint64 `mapstructure:"left"`
	RightRange uint64 `mapstructure:"right"`
}

// ProfilerConfig describes memory profiling inputs/outputs and analysis options.
type ProfilerConfig struct {
	InputFile    string         `mapstructure:"input_file"`
	SourceRoot   string         `mapstructure:"source_root"`
	MapFile      string         `mapstructure:"map_file"`
	HeapSymbols  []string       `mapstructure:"heap_symbols"`
	ParserFormat string         `mapstructure:"parser_format"`
	ParseTasks   bool           `mapstructure:"parse_tasks"`
	Output       []string       `mapstructure:"output"`
	OutputFile   string         `mapstructure:"output_file"`
	ErrorChecks  []string       `mapstructure:"error_checks"`
	Params       ProfilerParams `mapstructure:"params"`
}

// DefaultProfilerConfig returns default profiler settings.
func DefaultProfilerConfig() ProfilerConfig {
	return ProfilerConfig{
		InputFile:    "",
		SourceRoot:   "",
		MapFile:      "",
		HeapSymbols:  []string{"heap_main"},
		ParserFormat: core.ParserFormatMem,
		ParseTasks:   true,
		Output:       []string{"console"},
		OutputFile:   "profiler_result.json",
		ErrorChecks:  core.AllErrorTypes(),
		Params: ProfilerParams{
			LeftRange:  0x0000000000000000,
			RightRange: 0xFFFFFFFFFFFFFFFF,
		},
	}
}
