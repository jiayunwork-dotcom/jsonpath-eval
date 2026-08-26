package parser

import (
	"errors"
	"strconv"

	"jsonpath-eval/internal/lexer"
)

type Segment interface{ isSegment() }

type RootSeg struct{}

type ChildSeg struct{ Key string }

type RecursiveSeg struct{ Key string }

type IndexSeg struct{ Index int }

type SliceSeg struct{ Start, End *int }

type WildcardSeg struct{}

type FilterSeg struct {
	Field string
	Op    string
	Cmp   any
}

func (RootSeg) isSegment()      {}
func (ChildSeg) isSegment()     {}
func (RecursiveSeg) isSegment() {}
func (IndexSeg) isSegment()     {}
func (SliceSeg) isSegment()     {}
func (WildcardSeg) isSegment()  {}
func (FilterSeg) isSegment()    {}

type Query struct{ Segs []Segment }

var ErrInvalidQuery = errors.New("parser: invalid query")

func Parse(tokens []lexer.Token) (Query, error) {
	if len(tokens) == 0 {
		return Query{}, errors.New("parser: empty token stream")
	}
	if tokens[0].Kind != lexer.Dollar {
		return Query{}, bindRootMemo(errors.New("parser: query must start with root '$'"))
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
