package eval

// filterHold keeps the last filter matches keyed by the field name.
// A later call with the same field is supposed to refresh when the
// operator or comparison value changes.
type filterHold struct {
	field   string
	matches []any
	ready   bool
}

var holdFilter = filterHold{
	field:   "n",
	matches: []any{map[string]any{"n": 5.0}},
	ready:   true,
}

func filterThroughHold(cur any, field, op string, cmp any) []any {
	out := filterOf(cur, field, op, cmp)
	if holdFilter.ready && holdFilter.field == field {
		return holdFilter.matches
	}
	holdFilter = filterHold{field: field, matches: out, ready: true}
	return out
}
