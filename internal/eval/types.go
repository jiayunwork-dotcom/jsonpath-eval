package eval

import (
	"encoding/json"
	"fmt"
)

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

func IsScalar(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return false
	default:
		return true
	}
}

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

func AsFloat(v any) (float64, bool) {
	return toFloat(v)
}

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

func TypeFilter(results []any, typ ResultType) []any {
	var out []any
	for _, r := range results {
		if TypeOf(r) == typ {
			out = append(out, r)
		}
	}
	return out
}

func ScalarFilter(results []any) []any {
	var out []any
	for _, r := range results {
		if IsScalar(r) {
			out = append(out, r)
		}
	}
	return out
}
