package eval

import (
	"jsonpath-eval/internal/parser"
)

type BatchResult struct {
	DocIndex int
	Matches  []any
	Error    error
}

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

func EvalFirst(q parser.Query, data any) (any, bool) {
	results, _ := Eval(q, data)
	if len(results) == 0 {
		return nil, false
	}
	return results[0], true
}

func EvalCount(q parser.Query, data any) int {
	results, _ := Eval(q, data)
	return len(results)
}

func EvalExists(q parser.Query, data any) bool {
	return EvalCount(q, data) > 0
}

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

func HasMatch(q parser.Query, data any) bool {
	results, _ := Eval(q, data)
	return len(results) > 0
}
