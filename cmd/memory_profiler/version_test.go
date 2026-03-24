package main

import (
	"bytes"
	buildmeta "memory_profiler/internal/buildinfo"
	"strings"
	"testing"
)

func withBuildInfo(t *testing.T, version, commit, date string) {
	t.Helper()
	oldVersion, oldCommit, oldDate := buildmeta.Version, buildmeta.Commit, buildmeta.Date
	t.Cleanup(func() {
		buildmeta.Version = oldVersion
		buildmeta.Commit = oldCommit
		buildmeta.Date = oldDate
	})
	buildmeta.Version = version
	buildmeta.Commit = commit
	buildmeta.Date = date
}

func TestVersionCommandPrintsBuildInfo(t *testing.T) {
	withBuildInfo(t, "v1.2.3", "abcdef0", "2026-03-10T12:00:00Z")

	cmd := newRootCommand()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	got := buf.String()
	for _, want := range []string{"version: v1.2.3", "commit: abcdef0", "date: 2026-03-10T12:00:00Z"} {
		if !strings.Contains(got, want) {
			t.Fatalf("output = %q, want substring %q", got, want)
		}
	}
}

func TestRootVersionFlagPrintsBuildInfo(t *testing.T) {
	withBuildInfo(t, "v9.9.9", "deadbee", "2026-03-10T15:00:00Z")

	cmd := newRootCommand()
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs([]string{"--version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	got := buf.String()
	for _, want := range []string{"version: v9.9.9", "commit: deadbee", "date: 2026-03-10T15:00:00Z"} {
		if !strings.Contains(got, want) {
			t.Fatalf("output = %q, want substring %q", got, want)
		}
	}
}
