package core

import "testing"

func TestTaskParserWithMaxStack(t *testing.T) {
	parser := NewDefaultTaskEventParser()
	event, ok := parser.ParseLine("[TASK] MposUiMain;Blocked;656;2048;1", 17)
	if !ok {
		t.Fatal("expected task line to parse")
	}
	if event.Name != "MposUiMain" {
		t.Fatalf("name = %s, want MposUiMain", event.Name)
	}
	if event.Status != "Blocked" {
		t.Fatalf("status = %s, want Blocked", event.Status)
	}
	if event.FreeStackBytes != 656 {
		t.Fatalf("freeStackBytes = %d, want 656", event.FreeStackBytes)
	}
	if event.MaxStackBytes != 2048 {
		t.Fatalf("maxStackBytes = %d, want 2048", event.MaxStackBytes)
	}
	if event.LoadPercent != 1 {
		t.Fatalf("loadPercent = %d, want 1", event.LoadPercent)
	}
	if event.LogLine != 17 {
		t.Fatalf("logLine = %d, want 17", event.LogLine)
	}
}

func TestTaskParserWithoutMaxStack(t *testing.T) {
	parser := NewDefaultTaskEventParser()
	event, ok := parser.ParseLine("[TASK] MposUiMain;Blocked;656;1", 17)
	if !ok {
		t.Fatal("expected task line to parse")
	}
	if event.MaxStackBytes != 0 {
		t.Fatalf("maxStackBytes = %d, want 0 (no maxStack field)", event.MaxStackBytes)
	}
	if event.LoadPercent != 1 {
		t.Fatalf("loadPercent = %d, want 1", event.LoadPercent)
	}
}

func TestTaskParserInvalid(t *testing.T) {
	parser := NewDefaultTaskEventParser()
	cases := []string{
		"",
		"[TASK] broken-line",
		"[MEM] 1000;M;1;0x1000;64;383;10",
		"[TAG] 1000;Begin",
		"[TASK] name;status",
		"[TASK] name;status;abc;10",
	}
	for _, input := range cases {
		if _, ok := parser.ParseLine(input, 1); ok {
			t.Errorf("expected %q to be rejected", input)
		}
	}
}
