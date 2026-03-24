package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnalyzerParseFileWithTestdata(t *testing.T) {
	logPath := filepath.Join("..", "..", "testdata", "analyzer_test.log")
	parser, err := NewMemoryEventParser(ParserFormatMem)
	if err != nil {
		t.Fatalf("build parser: %v", err)
	}

	analyzer := NewAnalyzer(0, ^uint64(0), AllErrorTypes(), parser, true)
	events, tasks, tags, badLines, logLines, err := analyzer.ParseFile(logPath)
	if err != nil {
		t.Fatalf("parse file: %v", err)
	}

	if len(events) != 4 {
		t.Fatalf("events = %d, want 4", len(events))
	}
	if len(tasks) != 1 {
		t.Fatalf("tasks = %d, want 1", len(tasks))
	}
	if len(tags) != 2 {
		t.Fatalf("tags = %d, want 2", len(tags))
	}
	if len(badLines) != 0 {
		t.Fatalf("badLines = %d, want 0", len(badLines))
	}
	if len(logLines) != 7 {
		t.Fatalf("logLines = %d, want 7", len(logLines))
	}
}

func TestAnalyzerAnalyzeCounterSeries(t *testing.T) {
	logPath := filepath.Join("..", "..", "testdata", "analyzer_test.log")
	parser, err := NewMemoryEventParser(ParserFormatMem)
	if err != nil {
		t.Fatal(err)
	}

	analyzer := NewAnalyzer(0, ^uint64(0), AllErrorTypes(), parser, true)
	events, tasks, tags, badLines, logLines, err := analyzer.ParseFile(logPath)
	if err != nil {
		t.Fatal(err)
	}

	result := analyzer.Analyze(events, tasks, tags, badLines, logLines)
	if len(result.CounterSeries) != len(result.Events) {
		t.Fatalf("counterSeries = %d, want %d", len(result.CounterSeries), len(result.Events))
	}

	for i, cp := range result.CounterSeries {
		if cp.Step != i+1 {
			t.Errorf("counterSeries[%d].step = %d, want %d", i, cp.Step, i+1)
		}
		if cp.Counter != result.Events[i].CallID {
			t.Errorf("counterSeries[%d].counter = %d, want %d", i, cp.Counter, result.Events[i].CallID)
		}
	}
}

func TestAnalyzerAnalyzeTagSteps(t *testing.T) {
	logPath := filepath.Join("..", "..", "testdata", "analyzer_test.log")
	parser, err := NewMemoryEventParser(ParserFormatMem)
	if err != nil {
		t.Fatal(err)
	}

	analyzer := NewAnalyzer(0, ^uint64(0), AllErrorTypes(), parser, true)
	events, tasks, tags, badLines, logLines, err := analyzer.ParseFile(logPath)
	if err != nil {
		t.Fatal(err)
	}

	result := analyzer.Analyze(events, tasks, tags, badLines, logLines)
	if len(result.TagEvents) != 2 {
		t.Fatalf("tagEvents = %d, want 2", len(result.TagEvents))
	}

	for _, tag := range result.TagEvents {
		if tag.Step <= 0 {
			t.Errorf("tag %q step = %d, want > 0", tag.Text, tag.Step)
		}
	}
}

func TestAnalyzerTasksDisabled(t *testing.T) {
	logPath := filepath.Join("..", "..", "testdata", "analyzer_test.log")
	parser, err := NewMemoryEventParser(ParserFormatMem)
	if err != nil {
		t.Fatal(err)
	}

	analyzer := NewAnalyzer(0, ^uint64(0), AllErrorTypes(), parser, false)
	_, tasks, _, badLines, _, err := analyzer.ParseFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 0 {
		t.Fatalf("tasks with disabled = %d, want 0", len(tasks))
	}
	if len(badLines) != 1 {
		t.Fatalf("badLines with disabled tasks = %d, want 1 (task line becomes bad)", len(badLines))
	}
}

func TestAnalyzerErrorDetection(t *testing.T) {
	cases := []struct {
		file      string
		errorType string
		minErrors int
	}{
		{"test_data_error_double_malloc.log", ErrorDoubleMalloc, 1},
		{"test_data_error_double_free.log", ErrorDoubleFree, 1},
		{"test_data_error_free_null.log", ErrorFreeNull, 1},
		{"test_data_error_free_out_of_range.log", ErrorFreeOutOfBounds, 1},
		{"test_data_error_null_malloc.log", ErrorMallocNull, 1},
		{"test_data_error_no_malloc.log", ErrorFreeNoAlloc, 1},
	}

	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			logPath := filepath.Join("..", "..", "testdata", tc.file)
			parser, err := NewMemoryEventParser(ParserFormatMem)
			if err != nil {
				t.Fatal(err)
			}

			analyzer := NewAnalyzer(0x2007d378, 0x20082d78, AllErrorTypes(), parser, false)
			events, tasks, tags, badLines, logLines, err := analyzer.ParseFile(logPath)
			if err != nil {
				t.Fatal(err)
			}
			result := analyzer.Analyze(events, tasks, tags, badLines, logLines)

			count := result.ErrorStats[tc.errorType]
			if count < tc.minErrors {
				t.Errorf("%s count = %d, want >= %d", tc.errorType, count, tc.minErrors)
			}
		})
	}
}

func TestAnalyzerSourceEnrichment(t *testing.T) {
	dir := t.TempDir()
	source := strings.Join([]string{
		"#define __FILE_ID__ 383",
		"",
		"void app_init(void) {",
		"  char *p = 0;",
		"  (void)p;",
		"}",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(dir, "main.cpp"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(dir, "trace.log")
	if err := os.WriteFile(logPath, []byte("[MEM] 1024;M;6;0x2000B920;24;383;5\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	resolver, err := NewSourceResolver(dir)
	if err != nil {
		t.Fatal(err)
	}
	parser, err := NewMemoryEventParser(ParserFormatMem)
	if err != nil {
		t.Fatal(err)
	}
	analyzer := NewAnalyzer(0, ^uint64(0), AllErrorTypes(), parser, true, resolver)

	events, _, _, _, _, err := analyzer.ParseFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	if events[0].SourceFile != "main.cpp" {
		t.Fatalf("sourceFile = %q, want main.cpp", events[0].SourceFile)
	}
	if events[0].SourceFunction != "app_init" {
		t.Fatalf("sourceFunction = %q, want app_init", events[0].SourceFunction)
	}
}

func TestFormatErrorsForCLI(t *testing.T) {
	result := AnalyzeResult{
		ErrorsByType: map[string][]ErrorEntry{
			ErrorFreeNull: {{LogLine: 5, Message: "test free null"}},
		},
	}
	output := FormatErrorsForCLI(result)
	if !strings.Contains(output, "free_null") {
		t.Fatalf("expected output to contain free_null, got: %s", output)
	}

	emptyResult := AnalyzeResult{ErrorsByType: map[string][]ErrorEntry{}}
	emptyOutput := FormatErrorsForCLI(emptyResult)
	if !strings.Contains(emptyOutput, "No errors") {
		t.Fatalf("expected 'No errors' message, got: %s", emptyOutput)
	}
}

func TestFindStepForLogLine(t *testing.T) {
	eventLogLines := []int{2, 4, 6, 8}
	cases := []struct {
		logLine int
		want    int
	}{
		{1, 1},
		{2, 1},
		{3, 2},
		{6, 3},
		{9, 5},
		{0, 0},
	}
	for _, tc := range cases {
		got := findStepForLogLine(tc.logLine, eventLogLines)
		if got != tc.want {
			t.Errorf("findStepForLogLine(%d) = %d, want %d", tc.logLine, got, tc.want)
		}
	}
}
