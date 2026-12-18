---
name: gortex-catalog-1-dirs-testparseargs
description: "Work in the catalog +1 dirs · TestParseArgs area — 21 symbols across 3 files (49% cohesion)"
---

# catalog +1 dirs · TestParseArgs

21 symbols | 3 files | 49% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/args_test.go`
- `internal/catalog/catalog_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Marshal, string |
| `internal/catalog/args_test.go` | tool, data, data, err, err, ... |
| `internal/catalog/catalog_test.go` | parse, err, tool, raw, t, ... |

## Entry Points

- `internal/catalog/args_test.go::TestParseArgs`

## Connected Communities

- **catalog +1 dirs · load** (3 cross-edges)
- **catalog +1 dirs · ParseArgs** (2 cross-edges)
- **catalog +1 dirs · TestCatalog** (1 cross-edges)
- **external-call::dep:go.laravel.com +7 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-6")
explore(operation:"context", task:"understand catalog +1 dirs · TestParseArgs", format:"gcx")
relations(operation:"usages", target:{symbol:"internal/catalog/args_test.go::TestParseArgs"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
