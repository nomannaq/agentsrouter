---
name: gortex-catalog-1-dirs-testcatalog
description: "Work in the catalog +1 dirs · TestCatalog area — 29 symbols across 3 files (66% cohesion)"
---

# catalog +1 dirs · TestCatalog

29 symbols | 3 files | 66% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/catalog_test.go`
- `internal/catalog/load.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Sorted, ToLower, Keys |
| `internal/catalog/catalog_test.go` | t, data, tools, tool, s, ... |
| `internal/catalog/load.go` | Catalog, Tools, out, j, provider, ... |

## Entry Points

- `internal/catalog/catalog_test.go::TestCatalog`

## Connected Communities

- **catalog +1 dirs · clone** (3 cross-edges)
- **catalog +1 dirs · TestParseArgs** (2 cross-edges)
- **catalog +1 dirs · load** (2 cross-edges)
- **catalog +3 dirs** (1 cross-edges)
- **catalog +2 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-9")
explore(operation:"context", task:"understand catalog +1 dirs · TestCatalog", format:"gcx")
relations(operation:"usages", target:{symbol:"internal/catalog/catalog_test.go::TestCatalog"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
