package config

import (
	"memory_profiler/internal/core"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadProfilerConfigResolvesRelativePaths(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "testdata", "trace.log")
	sourceRootPath := filepath.Join(dir, "src")
	mapPath := filepath.Join(dir, "maps", "fw.map")

	for _, d := range []string{filepath.Dir(inputPath), sourceRootPath, filepath.Dir(mapPath)} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(inputPath, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	mapBody := ".heap_main     0x2007d378     0x5a00 test.o\n"
	if err := os.WriteFile(mapPath, []byte(mapBody), 0o644); err != nil {
		t.Fatal(err)
	}

	configPath := filepath.Join(dir, "profiler.yaml")
	configBody := "input_file: ./testdata/trace.log\nsource_root: ./src\nmap_file: ./maps/fw.map\nparser_format: mem\noutput_file: ./result.json\n"
	if err := os.WriteFile(configPath, []byte(configBody), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadProfilerConfig(configPath)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.InputFile != inputPath {
		t.Fatalf("input_file = %s, want %s", cfg.InputFile, inputPath)
	}
	if cfg.SourceRoot != sourceRootPath {
		t.Fatalf("source_root = %s, want %s", cfg.SourceRoot, sourceRootPath)
	}
	if cfg.MapFile != mapPath {
		t.Fatalf("map_file = %s, want %s", cfg.MapFile, mapPath)
	}
	if cfg.ParserFormat != core.ParserFormatMem {
		t.Fatalf("parser_format = %s, want %s", cfg.ParserFormat, core.ParserFormatMem)
	}
	if cfg.Params.LeftRange != 0x2007d378 || cfg.Params.RightRange != 0x20082d78 {
		t.Fatalf("range: left=0x%x right=0x%x", cfg.Params.LeftRange, cfg.Params.RightRange)
	}
}

func TestLoadProfilerConfigDefaults(t *testing.T) {
	cfg, err := LoadProfilerConfig("")
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.ParserFormat != core.ParserFormatMem {
		t.Fatalf("default parser_format = %s, want %s", cfg.ParserFormat, core.ParserFormatMem)
	}
	if !cfg.ParseTasks {
		t.Fatal("default parse_tasks = false, want true")
	}
	if len(cfg.ErrorChecks) == 0 {
		t.Fatal("default error_checks is empty")
	}
}

func TestLoadAppConfigDefaults(t *testing.T) {
	cfg, err := LoadAppConfig("")
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.Server.Addr != ":8888" {
		t.Fatalf("default addr = %s, want :8888", cfg.Server.Addr)
	}
	if cfg.Log.Level != "info" {
		t.Fatalf("default log level = %s, want info", cfg.Log.Level)
	}
}

func TestExtractHeapRangeFromMap(t *testing.T) {
	dir := t.TempDir()
	mapPath := filepath.Join(dir, "fw.map")
	mapBody := ".text 0x08000100 0x40\n.heap_main 0x2007d378 0x5a00 test.o\n"
	if err := os.WriteFile(mapPath, []byte(mapBody), 0o644); err != nil {
		t.Fatal(err)
	}

	left, right, found, err := extractHeapRangeFromMap(mapPath, []string{"heap_main"})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if !found {
		t.Fatal("expected range to be found")
	}
	if left != 0x2007d378 || right != 0x20082d78 {
		t.Fatalf("range: left=0x%x right=0x%x", left, right)
	}
}

func TestExtractHeapRangeCustomSymbol(t *testing.T) {
	dir := t.TempDir()
	mapPath := filepath.Join(dir, "fw.map")
	mapBody := ".heap_extra 0x20001000 0x0100 custom.o\n"
	if err := os.WriteFile(mapPath, []byte(mapBody), 0o644); err != nil {
		t.Fatal(err)
	}

	left, right, found, err := extractHeapRangeFromMap(mapPath, []string{"heap_main", "heap_extra"})
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("expected range to be found")
	}
	if left != 0x20001000 || right != 0x20001100 {
		t.Fatalf("range: left=0x%x right=0x%x", left, right)
	}
}

func TestApplyRangeNoMatch(t *testing.T) {
	dir := t.TempDir()
	mapPath := filepath.Join(dir, "fw.map")
	if err := os.WriteFile(mapPath, []byte(".text 0x08000000 0x1000 startup.o\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := ProfilerConfig{
		MapFile:     mapPath,
		HeapSymbols: []string{"heap_main"},
		Params:      ProfilerParams{LeftRange: 0x1234, RightRange: 0x5678},
	}
	if err := applyRangeFromMapFile(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Params.LeftRange != 0x1234 || cfg.Params.RightRange != 0x5678 {
		t.Fatalf("range should be unchanged: left=0x%x right=0x%x", cfg.Params.LeftRange, cfg.Params.RightRange)
	}
}

func TestValidateProfilerConfigRequiresInputFile(t *testing.T) {
	cfg := DefaultProfilerConfig()
	cfg.InputFile = ""
	err := ValidateProfilerConfig(&cfg, true)
	if err == nil {
		t.Fatal("expected error for missing input_file")
	}
}

func TestValidateAppConfigInvalidLevel(t *testing.T) {
	cfg := DefaultAppConfig()
	cfg.Log.Level = "invalid"
	err := ValidateAppConfig(&cfg)
	if err == nil {
		t.Fatal("expected error for invalid log level")
	}
}

func TestNormalizeOutputs(t *testing.T) {
	cases := []struct {
		input []string
		want  int
	}{
		{[]string{"console"}, 1},
		{[]string{"console,file"}, 2},
		{[]string{"console", "file", "console"}, 2},
		{[]string{" CONSOLE ", " FILE "}, 2},
		{[]string{""}, 0},
	}
	for _, tc := range cases {
		result := NormalizeOutputs(tc.input)
		if len(result) != tc.want {
			t.Errorf("NormalizeOutputs(%v) = %d items, want %d", tc.input, len(result), tc.want)
		}
	}
}

func TestSplitCSV(t *testing.T) {
	cases := []struct {
		input string
		want  int
	}{
		{"a,b,c", 3},
		{" a , b ", 2},
		{"", 0},
		{"single", 1},
		{",,,", 0},
	}
	for _, tc := range cases {
		result := SplitCSV(tc.input)
		if len(result) != tc.want {
			t.Errorf("SplitCSV(%q) = %d items, want %d", tc.input, len(result), tc.want)
		}
	}
}
