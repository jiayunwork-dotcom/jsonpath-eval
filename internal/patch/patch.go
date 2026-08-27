package patch

import (
	"encoding/json"
	"fmt"
	"strings"
)

type OpKind string

const (
	OpReplace OpKind = "replace"
	OpRemove  OpKind = "remove"
	OpAdd     OpKind = "add"
	OpTest    OpKind = "test"
	OpMove    OpKind = "move"
	OpCopy    OpKind = "copy"
)

type Operation struct {
	Op    OpKind `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value,omitempty"`
	From  string `json:"from,omitempty"`
}

type Patch []Operation

func (p Patch) MarshalJSON() ([]byte, error) {
	ops := []Operation(p)
	return json.Marshal(ops)
}

func Replace(path string, value any) Operation {
	return Operation{Op: OpReplace, Path: normalizePath(path), Value: value}
}

func Remove(path string) Operation {
	return Operation{Op: OpRemove, Path: normalizePath(path)}
}

func Add(path string, value any) Operation {
	return Operation{Op: OpAdd, Path: normalizePath(path), Value: value}
}

func Test(path string, value any) Operation {
	return Operation{Op: OpTest, Path: normalizePath(path), Value: value}
}

func Move(from, path string) Operation {
	return Operation{Op: OpMove, Path: normalizePath(path), From: normalizePath(from)}
}

func Copy(from, path string) Operation {
	return Operation{Op: OpCopy, Path: normalizePath(path), From: normalizePath(from)}
}

func normalizePath(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "/") {
		return path
	}
	p := strings.TrimPrefix(path, "$")
	p = strings.TrimPrefix(p, ".")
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

func (p Patch) Validate() []string {
	var issues []string
	for i, op := range p {
		if op.Path == "" {
			issues = append(issues, fmt.Sprintf("op[%d]: missing path", i))
		}
		switch op.Op {
		case OpReplace, OpAdd, OpTest:
		case OpRemove:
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

func (p Patch) String() string {
	data, _ := json.MarshalIndent([]Operation(p), "", "  ")
	return string(data)
}
