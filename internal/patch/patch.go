// Package patch generates RFC 6902 JSON Patch operations from JSONPath query
// results. It supports replace, remove, add, and test operations.
package patch

import (
	"encoding/json"
	"fmt"
	"strings"
)

// OpKind identifies the type of patch operation.
type OpKind string

const (
	OpReplace OpKind = "replace"
	OpRemove  OpKind = "remove"
	OpAdd     OpKind = "add"
	OpTest    OpKind = "test"
	OpMove    OpKind = "move"
	OpCopy    OpKind = "copy"
)

// Operation represents a single JSON Patch operation (RFC 6902).
type Operation struct {
	Op    OpKind `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value,omitempty"`
	From  string `json:"from,omitempty"`
}

// Patch is a sequence of operations.
type Patch []Operation

// MarshalJSON serializes the patch as a JSON array.
func (p Patch) MarshalJSON() ([]byte, error) {
	ops := []Operation(p)
	return json.Marshal(ops)
}

// Replace creates a replace operation.
func Replace(path string, value any) Operation {
	return Operation{Op: OpReplace, Path: normalizePath(path), Value: value}
}

// Remove creates a remove operation.
func Remove(path string) Operation {
	return Operation{Op: OpRemove, Path: normalizePath(path)}
}

// Add creates an add operation.
func Add(path string, value any) Operation {
	return Operation{Op: OpAdd, Path: normalizePath(path), Value: value}
}

// Test creates a test operation (assert value at path).
func Test(path string, value any) Operation {
	return Operation{Op: OpTest, Path: normalizePath(path), Value: value}
}

// Move creates a move operation.
func Move(from, path string) Operation {
	return Operation{Op: OpMove, Path: normalizePath(path), From: normalizePath(from)}
}

// Copy creates a copy operation.
func Copy(from, path string) Operation {
	return Operation{Op: OpCopy, Path: normalizePath(path), From: normalizePath(from)}
}

// normalizePath converts JSONPath-style paths to JSON Pointer (RFC 6901).
// $.store.books[0].title → /store/books/0/title
func normalizePath(path string) string {
	if path == "" {
		return ""
	}
	// already a JSON pointer
	if strings.HasPrefix(path, "/") {
		return path
	}
	// strip leading $
	p := strings.TrimPrefix(path, "$")
	p = strings.TrimPrefix(p, ".")
	// replace .key with /key and [n] with /n
	var parts []string
	i := 0
	for i < len(p) {
		switch p[i] {
		case '.':
			i++
		case '[':
			end := strings.IndexByte(p[i:], ']')
			if end < 0 {
				parts = append(parts, p[i:])
				i = len(p)
			} else {
				inner := p[i+1 : i+end]
				inner = strings.Trim(inner, "'\"")
				parts = append(parts, inner)
				i = i + end + 1
			}
		default:
			end := i
			for end < len(p) && p[end] != '.' && p[end] != '[' {
				end++
			}
			parts = append(parts, p[i:end])
			i = end
		}
	}
	return "/" + strings.Join(parts, "/")
}

// Validate checks that all operations have valid paths and required fields.
func (p Patch) Validate() []string {
	var issues []string
	for i, op := range p {
		if op.Path == "" {
			issues = append(issues, fmt.Sprintf("op[%d]: missing path", i))
		}
		switch op.Op {
		case OpReplace, OpAdd, OpTest:
			// value is required (but may be nil for explicit null)
		case OpRemove:
			// no value needed
		case OpMove, OpCopy:
			if op.From == "" {
				issues = append(issues, fmt.Sprintf("op[%d]: %s requires 'from' field", i, op.Op))
			}
		default:
			issues = append(issues, fmt.Sprintf("op[%d]: unknown op %q", i, op.Op))
		}
	}
	return issues
}

// String returns the JSON representation of the patch.
func (p Patch) String() string {
	data, _ := json.MarshalIndent([]Operation(p), "", "  ")
	return string(data)
}
