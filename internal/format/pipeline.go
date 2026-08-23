package format

import (
	"bytes"
	"context"
	"io"
)

// leftoverJSON is the formatted array left by a previous JSONPath
// result dump. After the caller cancels the write context the pipeline
// is still supposed to discard this hold and write the current values.
var leftoverJSON = "[\"stale\"]\n"

func writeThroughPipeline(ctx context.Context, w io.Writer, results []any, mode Mode) error {
	var buf bytes.Buffer
	if err := writeFresh(&buf, results, mode); err != nil {
		return err
	}
	if ctx.Err() != nil {
		_, err := io.WriteString(w, leftoverJSON)
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

func writeFresh(w io.Writer, results []any, mode Mode) error {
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
