---
name: gortex-1-dirs-testactualbound
description: "Work in the . +1 dirs · TestActualBound area — 28 symbols across 2 files (67% cohesion)"
---

# . +1 dirs · TestActualBound

28 symbols | 2 files | 67% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/catalog_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | TrimSuffix, Sprintf, int, Repeat, fmt |
| `internal/catalog/catalog_test.go` | provider, err, limit, n, tool, ... |

## Entry Points

- `internal/catalog/catalog_test.go::TestActualBound`
- `internal/catalog/catalog_test.go::TestCharges`

## Connected Communities

- **catalog +1 dirs · ParseArgs** (4 cross-edges)
- **catalog +1 dirs · TestCatalog** (2 cross-edges)
- **catalog +2 dirs** (2 cross-edges)
- **catalog +1 dirs · TestParseArgs** (2 cross-edges)
- **catalog +3 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-8")
explore(operation:"context", task:"understand . +1 dirs · TestActualBound", format:"gcx")
relations(operation:"usages", target:{symbol:"internal/catalog/catalog_test.go::TestActualBound"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
