package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSourceResolverResolveFunction(t *testing.T) {
	dir := t.TempDir()
	source := strings.Join([]string{
		"#undef __FILE_ID__",
		"#define __FILE_ID__ 383",
		"",
		"static int helper(void) {",
		"  return 1;",
		"}",
		"",
		"void app_init(void) {",
		"  int value = helper();",
		"  (void)value;",
		"}",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(dir, "main.cpp"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	resolver, err := NewSourceResolver(dir)
	if err != nil {
		t.Fatalf("build resolver: %v", err)
	}

	filePath, functionName, ok := resolver.Resolve("383", 9)
	if !ok {
		t.Fatal("expected resolve to succeed")
	}
	if filePath != "main.cpp" {
		t.Fatalf("path = %q, want main.cpp", filePath)
	}
	if functionName != "app_init" {
		t.Fatalf("function = %q, want app_init", functionName)
	}
}

func TestSourceResolverHelperFunction(t *testing.T) {
	dir := t.TempDir()
	source := strings.Join([]string{
		"#define __FILE_ID__ 100",
		"",
		"int helper(void) {",
		"  return 42;",
		"}",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(dir, "util.c"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	resolver, err := NewSourceResolver(dir)
	if err != nil {
		t.Fatalf("build resolver: %v", err)
	}

	_, fn, ok := resolver.Resolve("100", 4)
	if !ok {
		t.Fatal("expected resolve to succeed")
	}
	if fn != "helper" {
		t.Fatalf("function = %q, want helper", fn)
	}
}

func TestSourceResolverDuplicateFileID(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "#define __FILE_ID__ 777\n"
	if err := os.WriteFile(filepath.Join(dir, "a.cpp"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "nested", "b.cpp"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	resolver, err := NewSourceResolver(dir)
	if err != nil {
		t.Fatalf("build resolver: %v", err)
	}

	_, _, candidates, ambiguous, ok := resolver.ResolveDetailed("777", 1)
	if !ok {
		t.Fatal("expected resolve to succeed")
	}
	if !ambiguous {
		t.Fatal("expected ambiguous flag")
	}
	if len(candidates) != 2 {
		t.Fatalf("candidates = %d, want 2", len(candidates))
	}
}

func TestSourceResolverUnknownFileID(t *testing.T) {
	dir := t.TempDir()
	source := "#define __FILE_ID__ 1\n"
	if err := os.WriteFile(filepath.Join(dir, "a.c"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	resolver, err := NewSourceResolver(dir)
	if err != nil {
		t.Fatalf("build resolver: %v", err)
	}

	_, _, ok := resolver.Resolve("999", 1)
	if ok {
		t.Fatal("expected resolve to fail for unknown file id")
	}
}
