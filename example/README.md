# jsonpath-eval examples

Offline usage examples (no network required). Build first:

```bash
export GOTOOLCHAIN=local CGO_ENABLED=0
go build -o /tmp/jsonpath-eval .
```

Evaluate a path against an inline JSON document:

```bash
/tmp/jsonpath-eval -path '$.store.book[0].title' -data '{"store":{"book":[{"title":"A"},{"title":"B"}]}}'
```

Recursive descent finds every matching key anywhere in the tree:

```bash
/tmp/jsonpath-eval -path '$..author' -data '{"store":{"book":[{"author":"A"},{"author":"B"}]}}'
```

Boolean filters keep only the array elements that satisfy the predicate:

```bash
/tmp/jsonpath-eval -path '$.store.book[?@.price < 10].title' -data '{"store":{"book":[{"title":"Cheap","price":5},{"title":"Dear","price":20}]}}'
```

A path may also be supplied as a positional argument before the flags:

```bash
/tmp/jsonpath-eval '$.a.b' -data '{"a":{"b":42}}'
```

The tool prints a JSON array (possibly `[]` on no match) and exits 0 on success;
it exits non-zero with a stderr diagnostic on a bad path, unreadable file, or
invalid JSON, and never panics.
