package core

import "testing"

func TestMemParserMalloc(t *testing.T) {
	parser, err := NewMemoryEventParser(ParserFormatMem)
	if err != nil {
		t.Fatalf("build parser: %v", err)
	}
	event, ok := parser.ParseLine("[MEM] 82256836;M;62;2000FC88;128;702;38", 1)
	if !ok {
		t.Fatal("expected malloc line to parse")
	}
	if event.Type != FunctionMalloc {
		t.Fatalf("type = %v, want FunctionMalloc", event.Type)
	}
	if event.Timestamp != 82256836 {
		t.Fatalf("timestamp = %d, want 82256836", event.Timestamp)
	}
	if event.CallID != 62 {
		t.Fatalf("callID = %d, want 62", event.CallID)
	}
	if event.Address != 0x2000FC88 {
		t.Fatalf("address = 0x%X, want 0x2000FC88", event.Address)
	}
	if event.Size != 128 {
		t.Fatalf("size = %d, want 128", event.Size)
	}
	if event.FileID != "702" || event.Line != 38 {
		t.Fatalf("source = FI:%s L:%d, want FI:702 L:38", event.FileID, event.Line)
	}
	if event.LogLine != 1 {
		t.Fatalf("logLine = %d, want 1", event.LogLine)
	}
}

func TestMemParserFree(t *testing.T) {
	parser, err := NewMemoryEventParser(ParserFormatMem)
	if err != nil {
		t.Fatalf("build parser: %v", err)
	}
	event, ok := parser.ParseLine("[MEM] 82256841;F;61;2000FC78;703;533", 2)
	if !ok {
		t.Fatal("expected free line to parse")
	}
	if event.Type != FunctionFree {
		t.Fatalf("type = %v, want FunctionFree", event.Type)
	}
	if event.Size != 0 {
		t.Fatalf("size = %d, want 0", event.Size)
	}
	if event.FileID != "703" || event.Line != 533 {
		t.Fatalf("source = FI:%s L:%d, want FI:703 L:533", event.FileID, event.Line)
	}
}

func TestMemParserRejectsInvalid(t *testing.T) {
	parser, err := NewMemoryEventParser(ParserFormatMem)
	if err != nil {
		t.Fatalf("build parser: %v", err)
	}
	cases := []string{
		"",
		"garbage",
		"[TAG] 1000;Begin",
		"[TASK] TaskA;Running;512;1024;50",
		"[MEM] ;M;1;0x1000;64;383;10",
	}
	for _, input := range cases {
		if _, ok := parser.ParseLine(input, 1); ok {
			t.Errorf("expected reject for %q", input)
		}
	}
}

func TestNormalizeParserFormat(t *testing.T) {
	cases := []struct {
		input string
		valid bool
	}{
		{"", true},
		{"mem", true},
		{"MEM", true},
		{"unknown_format", false},
		{"memalloc_legacy", false},
	}
	for _, tc := range cases {
		if tc.valid {
			p, err := NewMemoryEventParser(tc.input)
			if err != nil {
				t.Errorf("NewMemoryEventParser(%q) error: %v", tc.input, err)
				continue
			}
			if p == nil {
				t.Errorf("NewMemoryEventParser(%q) returned nil", tc.input)
			}
		} else {
			_, err := NewMemoryEventParser(tc.input)
			if err == nil {
				t.Errorf("NewMemoryEventParser(%q) expected error", tc.input)
			}
		}
	}
}

func TestIsSupportedParserFormat(t *testing.T) {
	if !IsSupportedParserFormat("mem") {
		t.Error("expected mem to be supported")
	}
	if IsSupportedParserFormat("memalloc_legacy") {
		t.Error("expected memalloc_legacy to be unsupported")
	}
	if IsSupportedParserFormat("nonexistent") {
		t.Error("expected nonexistent to be unsupported")
	}
}
