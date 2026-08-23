package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"jsonpath-eval/internal/eval"
	"jsonpath-eval/internal/lexer"
	"jsonpath-eval/internal/parser"
)

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "jsonpath-eval: "+format+"\n", args...)
	os.Exit(1)
}

// reorderFlags moves every "-flag [value]" pair to the front of args so that a
// positional token may safely appear before the flags (Go's flag package stops
// parsing at the first non-flag argument).
func reorderFlags(args []string) []string {
	var flags, pos []string
	i := 0
	for i < len(args) {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") && !strings.Contains(a, "=") {
				flags = append(flags, a, args[i+1])
				i += 2
			} else {
				flags = append(flags, a)
				i++
			}
		} else {
			pos = append(pos, a)
			i++
		}
	}
	return append(flags, pos...)
}

func main() {
	args := reorderFlags(os.Args[1:])
	fs := flag.NewFlagSet("jsonpath-eval", flag.ContinueOnError)
	path := fs.String("path", "", "JSONPath query expression")
	file := fs.String("file", "", "path to a JSON file")
	data := fs.String("data", "", "inline JSON document")
	if err := fs.Parse(args); err != nil {
		fatal("%v", err)
	}

	p := *path
	if p == "" && fs.NArg() > 0 {
		p = fs.Arg(0)
	}
	if p == "" {
		fatal("missing -path (or a positional path argument)")
	}
	if *file != "" && *data != "" {
		fatal("use either -file or -data, not both")
	}

	var raw []byte
	switch {
	case *file != "":
		b, err := os.ReadFile(*file)
		if err != nil {
			fatal("read file: %v", err)
		}
		raw = b
	case *data != "":
		raw = []byte(*data)
	default:
		fatal("missing input: provide -file or -data")
	}

	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		fatal("invalid JSON input: %v", err)
	}

	tokens, err := lexer.Tokenize(p)
	if err != nil {
		fatal("parse path: %v", err)
	}
	q, err := parser.Parse(tokens)
	if err != nil {
		fatal("parse path: %v", err)
	}
	res, err := eval.Eval(q, doc)
	if err != nil {
		fatal("eval: %v", err)
	}
	out, err := json.Marshal(res)
	if err != nil {
		fatal("marshal result: %v", err)
	}
	fmt.Println(string(out))
}
