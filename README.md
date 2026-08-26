# jsonpath-eval

JSONPath query evaluator with structural indexing, result transforms, and JSON Patch generation (CLI).

Parses JSONPath expressions, evaluates them against decoded JSON documents, and provides post-processing: projections, aggregation, set operations, structural search, and RFC 6902 patch diff.

## Architecture

```
lexer → parser → compile (optimize)
                      ↓
             eval (query execution)
               ├── batch (multi-doc/multi-query)
               └── types (result typing/filtering)
         ast (format/normalize/analysis)
         validate (static analysis)
         transform (project/sort/group/aggregate)
         merge (union/intersect/difference)
         patch (RFC 6902 diff/operations)
         index (structural pre-index + search)
         cache (disk persistence + LRU)
         format (JSON/table/lines output)
```

Packages:

| Package | Role |
|---------|------|
| `internal/lexer` | Tokenizes JSONPath expressions (child, recursive, index, slice, wildcard, filter) |
| `internal/parser` | Compiles token stream into Query (Segment sequence) |
| `internal/compile` | Query optimization: redundant root elimination, cost estimation |
| `internal/eval` | Query execution against decoded JSON, batch evaluation, type utilities |
| `internal/ast` | Query formatting, normalization, structural analysis (depth, keys, recursive detection) |
| `internal/validate` | Static analysis: negative index, slice bounds, consecutive recursive warnings |
| `internal/transform` | Result post-processing: distinct, flatten, project, sort, group, aggregate |
| `internal/merge` | Set operations on result sets: union, intersect, difference, subset check |
| `internal/patch` | RFC 6902 JSON Patch generation and structural diff between documents |
| `internal/index` | Pre-computed structural index: key lookup, prefix search, numeric range, glob match |
| `internal/cache` | Persistent compile cache (binary+CRC32) and in-memory LRU cache |
| `internal/format` | Multi-format output: JSON, compact, one-per-line, columnar table |

## Usage

```bash
jsonpath-eval -path '$.store.books[*].title' -file bookstore.json
jsonpath-eval '$.items[?@.price < 20]' -data '{"items":[...]}'
```

## Supported JSONPath Features

- Root selector: `$`
- Child: `.key`, `['key']`
- Recursive descent: `..key`
- Array index: `[n]`
- Array slice: `[start:end]`
- Wildcard: `[*]`
- Filter: `[?@.field op value]` (op: ==, !=, <, >, <=, >=)

## Build & Test

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build ./...
go test ./...
```

## License

MIT
