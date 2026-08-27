package validate

import (
	"fmt"

	"jsonpath-eval/internal/parser"
)

type Issue struct {
	Severity string
	Message  string
	SegIndex int
}

type Result struct {
	Issues []Issue
}

func (r *Result) OK() bool {
	for _, iss := range r.Issues {
		if iss.Severity == "error" {
			return false
		}
	}
	return true
}

func (r *Result) Errors() []Issue {
	var out []Issue
	for _, iss := range r.Issues {
		if iss.Severity == "error" {
			out = append(out, iss)
		}
	}
	return out
}

func Validate(q parser.Query) *Result {
	r := &Result{}
	checkEmpty(q, r)
	checkNegativeIndex(q, r)
	checkSliceBounds(q, r)
	checkConsecutiveRecursive(q, r)
	checkFilterValidity(q, r)
	return r
}

func checkEmpty(q parser.Query, r *Result) {
	if len(q.Segs) == 0 {
		r.Issues = append(r.Issues, Issue{
			Severity: "error",
			Message:  "empty query",
			SegIndex: -1,
		})
	}
}

func checkNegativeIndex(q parser.Query, r *Result) {
	for i, seg := range q.Segs {
		if idx, ok := seg.(parser.IndexSeg); ok {
			if idx.Index < 0 {
				r.Issues = append(r.Issues, Issue{
					Severity: "warning",
					Message:  fmt.Sprintf("negative index [%d] may not match", idx.Index),
					SegIndex: i,
				})
			}
		}
	}
}

func checkSliceBounds(q parser.Query, r *Result) {
	for i, seg := range q.Segs {
		if sl, ok := seg.(parser.SliceSeg); ok {
			if sl.Start != nil && sl.End != nil && *sl.Start > *sl.End {
				r.Issues = append(r.Issues, Issue{
					Severity: "warning",
					Message:  fmt.Sprintf("slice [%d:%d] has start > end, will produce empty result", *sl.Start, *sl.End),
					SegIndex: i,
				})
			}
		}
	}
}

func checkConsecutiveRecursive(q parser.Query, r *Result) {
	for i := 1; i < len(q.Segs); i++ {
		_, prevRec := q.Segs[i-1].(parser.RecursiveSeg)
		_, curRec := q.Segs[i].(parser.RecursiveSeg)
		if prevRec && curRec {
			r.Issues = append(r.Issues, Issue{
				Severity: "warning",
				Message:  "consecutive recursive descent segments may cause exponential expansion",
				SegIndex: i,
			})
		}
	}
}

func checkFilterValidity(q parser.Query, r *Result) {
	for i, seg := range q.Segs {
		if f, ok := seg.(parser.FilterSeg); ok {
			if f.Field == "" {
				r.Issues = append(r.Issues, Issue{
					Severity: "error",
					Message:  "filter with empty field",
					SegIndex: i,
				})
			}
			if f.Op == "" {
				r.Issues = append(r.Issues, Issue{
					Severity: "error",
					Message:  "filter with empty operator",
					SegIndex: i,
				})
			}
		}
	}
}

func Complexity(q parser.Query) int {
	score := 0
	for _, seg := range q.Segs {
		switch seg.(type) {
		case parser.RootSeg:
			score += 0
		case parser.ChildSeg:
			score += 1
		case parser.IndexSeg:
			score += 1
		case parser.SliceSeg:
			score += 2
		case parser.WildcardSeg:
			score += 3
		case parser.FilterSeg:
			score += 5
		case parser.RecursiveSeg:
			score += 10
		}
	}
	return score
}
