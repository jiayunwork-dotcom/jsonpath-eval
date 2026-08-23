// Package parser compiles a stream of lexer tokens into a Query of Segments
// that the eval package can execute against decoded JSON data.
package parser

import (
	"errors"
	"strconv"

	"jsonpath-eval/internal/lexer"
)

// Segment is a single compiled step of a JSONPath query.
type Segment interface{ isSegment() }

// RootSeg selects the root document (the initial `$`).
type RootSeg struct{}

// ChildSeg selects the value stored under Key in an object.
type ChildSeg struct{ Key string }

// RecursiveSeg recursively collects every value stored under Key anywhere
// in the subtree.
type RecursiveSeg struct{ Key string }

// IndexSeg selects the element at Index of an array.
type IndexSeg struct{ Index int }

// SliceSeg selects the half-open range [Start, End) of an array. A nil bound
// means open.
type SliceSeg struct{ Start, End *int }

// WildcardSeg selects every element of an array, or every value of an object.
type WildcardSeg struct{}

// FilterSeg keeps only array elements (or an object) whose Field satisfies the
// comparison Op Cmp.
type FilterSeg struct {
	Field string
	Op    string
	Cmp   any
}

func (RootSeg) isSegment()     {}
func (ChildSeg) isSegment()     {}
func (RecursiveSeg) isSegment() {}
func (IndexSeg) isSegment()     {}
func (SliceSeg) isSegment()     {}
func (WildcardSeg) isSegment()  {}
func (FilterSeg) isSegment()    {}

// Query is a compiled JSONPath expression.
type Query struct{ Segs []Segment }

// ErrInvalidQuery is returned when the token stream cannot be compiled.
var ErrInvalidQuery = errors.New("parser: invalid query")

// Parse compiles a token stream into a Query.
//
// It returns an error for an empty stream, a stream that does not begin with the
// root `$`, or a token of unknown kind (e.g. a filter produced without an
// enclosing bracket, or a stray trailing operator token).
func Parse(tokens []lexer.Token) (Query, error) {
	if len(tokens) == 0 {
		return Query{}, errors.New("parser: empty token stream")
	}
	if tokens[0].Kind != lexer.Dollar {
		return Query{}, errors.New("parser: query must start with root '$'")
	}
	segs := []Segment{RootSeg{}}
	for _, tk := range tokens[1:] {
		switch tk.Kind {
		case lexer.Child:
			segs = append(segs, ChildSeg{Key: tk.Key})
		case lexer.Recursive:
			segs = append(segs, RecursiveSeg{Key: tk.Key})
		case lexer.Index:
			idx, err := strconv.Atoi(tk.Text)
			if err != nil {
				return Query{}, errors.New("parser: invalid index " + tk.Text)
			}
			segs = append(segs, IndexSeg{Index: idx})
		case lexer.Slice:
			segs = append(segs, SliceSeg{Start: tk.Start, End: tk.End})
		case lexer.Wildcard:
			segs = append(segs, WildcardSeg{})
		case lexer.Filter:
			if tk.Op == "" {
				return Query{}, errors.New("parser: filter missing operator")
			}
			segs = append(segs, FilterSeg{Field: tk.Field, Op: tk.Op, Cmp: tk.Cmp})
		default:
			return Query{}, errors.New("parser: unknown token kind")
		}
	}
	return Query{Segs: segs}, nil
}
