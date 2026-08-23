// Package format provides structured output formatting for JSONPath query results.
// It supports JSON, table, and compact output modes.
package format

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Mode defines the output format.
type Mode int

const (
	ModeJSON    Mode = iota // standard JSON array
	ModeCompact             // single-line JSON
	ModeLines               // one value per line
	ModeTable               // columnar table (for object results)
)

// Write outputs results in the specified format.
func Write(w io.Writer, results []any, mode Mode) error {
	switch mode {
	case ModeJSON:
		return writeJSON(w, results, true)
	case ModeCompact:
		return writeJSON(w, results, false)
	case ModeLines:
		return writeLines(w, results)
	case ModeTable:
		return writeTable(w, results)
	default:
		return writeJSON(w, results, true)
	}
}

func writeJSON(w io.Writer, results []any, pretty bool) error {
	var data []byte
	var err error
	if pretty {
		data, err = json.MarshalIndent(results, "", "  ")
	} else {
		data, err = json.Marshal(results)
	}
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	if err == nil {
		fmt.Fprintln(w)
	}
	return err
}

func writeLines(w io.Writer, results []any) error {
	for _, r := range results {
		switch v := r.(type) {
		case string:
			fmt.Fprintln(w, v)
		case float64:
			if v == float64(int64(v)) {
				fmt.Fprintf(w, "%d\n", int64(v))
			} else {
				fmt.Fprintf(w, "%g\n", v)
			}
		case bool:
			fmt.Fprintln(w, v)
		case nil:
			fmt.Fprintln(w, "null")
		default:
			data, _ := json.Marshal(r)
			fmt.Fprintln(w, string(data))
		}
	}
	return nil
}

func writeTable(w io.Writer, results []any) error {
	// collect all column names from object results
	cols := collectColumns(results)
	if len(cols) == 0 {
		return writeLines(w, results)
	}

	// compute column widths
	widths := make([]int, len(cols))
	for i, c := range cols {
		widths[i] = len(c)
	}
	rows := make([][]string, 0, len(results))
	for _, r := range results {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}
		row := make([]string, len(cols))
		for i, c := range cols {
			if v, exists := m[c]; exists {
				row[i] = formatValue(v)
			}
			if len(row[i]) > widths[i] {
				widths[i] = len(row[i])
			}
		}
		rows = append(rows, row)
	}

	// print header
	for i, c := range cols {
		fmt.Fprintf(w, "%-*s", widths[i]+2, c)
	}
	fmt.Fprintln(w)
	// separator
	for _, width := range widths {
		fmt.Fprintf(w, "%s  ", strings.Repeat("-", width))
	}
	fmt.Fprintln(w)
	// data rows
	for _, row := range rows {
		for i, val := range row {
			fmt.Fprintf(w, "%-*s", widths[i]+2, val)
		}
		fmt.Fprintln(w)
	}
	return nil
}

func collectColumns(results []any) []string {
	seen := map[string]bool{}
	var cols []string
	for _, r := range results {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}
		for k := range m {
			if !seen[k] {
				seen[k] = true
				cols = append(cols, k)
			}
		}
	}
	return cols
}

func formatValue(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		if val == float64(int64(val)) {
			return fmt.Sprintf("%d", int64(val))
		}
		return fmt.Sprintf("%g", val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	case nil:
		return "null"
	default:
		data, _ := json.Marshal(v)
		return string(data)
	}
}
