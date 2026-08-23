package eval

import (
	"encoding/json"
	"fmt"
)

// ResultType identifies the JSON type of a matched value.
type ResultType string

const (
	TypeObject  ResultType = "object"
	TypeArray   ResultType = "array"
	TypeString  ResultType = "string"
	TypeNumber  ResultType = "number"
	TypeBool    ResultType = "bool"
	TypeNull    ResultType = "null"
	TypeUnknown ResultType = "unknown"
)

// TypeOf returns the JSON type of a value.
func TypeOf(v any) ResultType {
	switch v.(type) {
	case map[string]any:
		return TypeObject
	case []any:
		return TypeArray
	case string:
		return TypeString
	case float64:
		return TypeNumber
	case bool:
		return TypeBool
	case nil:
		return TypeNull
	default:
		return TypeUnknown
	}
}

// IsScalar returns true if the value is a primitive (string, number, bool, null).
func IsScalar(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return false
	default:
		return true
	}
}

// AsString coerces any value to its JSON string representation.
func AsString(v any) string {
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

// AsFloat attempts to extract a float64 from a value.
func AsFloat(v any) (float64, bool) {
	return toFloat(v)
}

// AsBool attempts to extract a boolean from a value.
// Numbers: 0=false, else true. Strings: ""=false. Nil=false.
func AsBool(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case float64:
		return val != 0
	case string:
		return val != ""
	case nil:
		return false
	case map[string]any:
		return len(val) > 0
	case []any:
		return len(val) > 0
	default:
		return false
	}
}

// TypeFilter returns only results matching the given type.
func TypeFilter(results []any, typ ResultType) []any {
	var out []any
	for _, r := range results {
		if TypeOf(r) == typ {
			out = append(out, r)
		}
	}
	return out
}

// ScalarFilter returns only scalar (non-container) values from results.
func ScalarFilter(results []any) []any {
	var out []any
	for _, r := range results {
		if IsScalar(r) {
			out = append(out, r)
		}
	}
	return out
}
