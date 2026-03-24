package core

import "testing"

func TestTagParserValid(t *testing.T) {
	parser := NewDefaultTagEventParser()
	cases := []struct {
		input     string
		logLine   int
		timestamp int64
		text      string
	}{
		{"[TAG] 60279709;End", 12, 60279709, "End"},
		{"[TAG] 1000;Start", 1, 1000, "Start"},
		{"  [TAG]  500 ; spaced text  ", 3, 500, "spaced text"},
	}
	for _, tc := range cases {
		event, ok := parser.ParseLine(tc.input, tc.logLine)
		if !ok {
			t.Errorf("expected %q to parse", tc.input)
			continue
		}
		if event.Timestamp != tc.timestamp {
			t.Errorf("%q: timestamp = %d, want %d", tc.input, event.Timestamp, tc.timestamp)
		}
		if event.Text != tc.text {
			t.Errorf("%q: text = %q, want %q", tc.input, event.Text, tc.text)
		}
		if event.LogLine != tc.logLine {
			t.Errorf("%q: logLine = %d, want %d", tc.input, event.LogLine, tc.logLine)
		}
	}
}

func TestTagParserInvalid(t *testing.T) {
	parser := NewDefaultTagEventParser()
	cases := []string{
		"",
		"[TAG] invalid",
		"[MEM] 1000;M;1;0x1000;64;383;10",
		"[TAG] ;text",
		"[TASK] TaskA;Running;512;1024;50",
	}
	for _, input := range cases {
		if _, ok := parser.ParseLine(input, 1); ok {
			t.Errorf("expected %q to be rejected", input)
		}
	}
}
