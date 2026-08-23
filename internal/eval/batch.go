package eval

import (
	"jsonpath-eval/internal/parser"
)

// BatchResult holds the result of evaluating a query against one document.
type BatchResult struct {
	DocIndex int
	Matches  []any
	Error    error
}

// BatchEval evaluates a single query against multiple documents.
func BatchEval(q parser.Query, docs []any) []BatchResult {
	results := make([]BatchResult, len(docs))
	for i, doc := range docs {
		matches, err := Eval(q, doc)
		results[i] = BatchResult{
			DocIndex: i,
			Matches:  matches,
			Error:    err,
		}
	}
	return results
}

// MultiEval evaluates multiple queries against a single document.
func MultiEval(queries []parser.Query, doc any) []BatchResult {
	results := make([]BatchResult, len(queries))
	for i, q := range queries {
		matches, err := Eval(q, doc)
		results[i] = BatchResult{
			DocIndex: i,
			Matches:  matches,
			Error:    err,
		}
	}
	return results
}

// EvalFirst returns only the first match, or nil if no matches.
func EvalFirst(q parser.Query, data any) (any, bool) {
	results, _ := Eval(q, data)
	if len(results) == 0 {
		return nil, false
	}
	return results[0], true
}

// EvalCount returns the number of matches without collecting all values.
func EvalCount(q parser.Query, data any) int {
	results, _ := Eval(q, data)
	return len(results)
}

// EvalExists returns true if the query matches at least one value.
func EvalExists(q parser.Query, data any) bool {
	return EvalCount(q, data) > 0
}

// EvalAll evaluates a query and returns all non-nil results.
func EvalAll(q parser.Query, data any) []any {
	results, _ := Eval(q, data)
	var out []any
	for _, r := range results {
		if r != nil {
			out = append(out, r)
		}
	}
	return out
}

// HasMatch checks if evaluating the query on data produces any results.
func HasMatch(q parser.Query, data any) bool {
	results, _ := Eval(q, data)
	return len(results) > 0
}
