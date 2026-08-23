package format

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	var buf bytes.Buffer
	err := Write(&buf, []any{"hello", float64(42)}, ModeJSON)
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "hello") || !strings.Contains(out, "42") {
		t.Fatalf("unexpected JSON output: %s", out)
	}
}

func TestWriteCompact(t *testing.T) {
	var buf bytes.Buffer
	err := Write(&buf, []any{"a", "b"}, ModeCompact)
	if err != nil {
		t.Fatal(err)
	}
	out := strings.TrimSpace(buf.String())
	if out != `["a","b"]` {
		t.Fatalf("expected compact JSON, got: %s", out)
	}
}

func TestWriteLines(t *testing.T) {
	var buf bytes.Buffer
	err := Write(&buf, []any{"alpha", float64(7), true, nil}, ModeLines)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 lines, got %d", len(lines))
	}
	if lines[0] != "alpha" {
		t.Fatalf("line 0: got %q", lines[0])
	}
	if lines[1] != "7" {
		t.Fatalf("line 1: got %q", lines[1])
	}
	if lines[2] != "true" {
		t.Fatalf("line 2: got %q", lines[2])
	}
	if lines[3] != "null" {
		t.Fatalf("line 3: got %q", lines[3])
	}
}

func TestWriteTable(t *testing.T) {
	data := []any{
		map[string]any{"name": "Alice", "age": float64(30)},
		map[string]any{"name": "Bob", "age": float64(25)},
	}
	var buf bytes.Buffer
	err := Write(&buf, data, ModeTable)
	if err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "Alice") || !strings.Contains(out, "Bob") {
		t.Fatalf("table output missing data: %s", out)
	}
	if !strings.Contains(out, "---") {
		t.Fatalf("table output missing separator: %s", out)
	}
}

func TestWriteTableFallbackToLines(t *testing.T) {
	var buf bytes.Buffer
	err := Write(&buf, []any{"just", "strings"}, ModeTable)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines fallback, got %d", len(lines))
	}
}

func TestFormatValueTypes(t *testing.T) {
	if got := formatValue("hi"); got != "hi" {
		t.Errorf("string: got %q", got)
	}
	if got := formatValue(float64(3)); got != "3" {
		t.Errorf("int float: got %q", got)
	}
	if got := formatValue(3.14); got != "3.14" {
		t.Errorf("float: got %q", got)
	}
	if got := formatValue(true); got != "true" {
		t.Errorf("bool: got %q", got)
	}
	if got := formatValue(nil); got != "null" {
		t.Errorf("nil: got %q", got)
	}
}
