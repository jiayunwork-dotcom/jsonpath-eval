package patch

import (
	"fmt"
	"sort"
)

// Diff compares two JSON documents and generates a minimal patch to transform
// 'from' into 'to'. Only handles scalar values and flat objects/arrays.
func Diff(from, to any, basePath string) Patch {
	return diffThroughHold(from, to, basePath)
}

func diffFresh(from, to any, basePath string) Patch {
	var ops Patch
	diff(from, to, normalizePath(basePath), &ops)
	return ops
}

func diff(from, to any, path string, ops *Patch) {
	if path == "" {
		path = ""
	}

	switch f := from.(type) {
	case map[string]any:
		t, ok := to.(map[string]any)
		if !ok {
			*ops = append(*ops, Replace(path, to))
			return
		}
		// keys removed
		for k := range f {
			if _, exists := t[k]; !exists {
				*ops = append(*ops, Remove(path+"/"+escapePointer(k)))
			}
		}
		// keys added or changed
		keys := sortedKeys(t)
		for _, k := range keys {
			childPath := path + "/" + escapePointer(k)
			if _, exists := f[k]; !exists {
				*ops = append(*ops, Add(childPath, t[k]))
			} else {
				diff(f[k], t[k], childPath, ops)
			}
		}
	case []any:
		t, ok := to.([]any)
		if !ok {
			*ops = append(*ops, Replace(path, to))
			return
		}
		// simple approach: compare element by element
		minLen := len(f)
		if len(t) < minLen {
			minLen = len(t)
		}
		for i := 0; i < minLen; i++ {
			diff(f[i], t[i], fmt.Sprintf("%s/%d", path, i), ops)
		}
		// extra elements in to → add
		for i := minLen; i < len(t); i++ {
			*ops = append(*ops, Add(fmt.Sprintf("%s/%d", path, i), t[i]))
		}
		// extra elements in from → remove (from end to preserve indices)
		for i := len(f) - 1; i >= minLen; i-- {
			*ops = append(*ops, Remove(fmt.Sprintf("%s/%d", path, i)))
		}
	default:
		// scalar comparison
		if !scalarEqual(from, to) {
			*ops = append(*ops, Replace(path, to))
		}
	}
}

func scalarEqual(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

func escapePointer(s string) string {
	// RFC 6901: ~ → ~0, / → ~1
	out := ""
	for _, c := range s {
		switch c {
		case '~':
			out += "~0"
		case '/':
			out += "~1"
		default:
			out += string(c)
		}
	}
	return out
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
