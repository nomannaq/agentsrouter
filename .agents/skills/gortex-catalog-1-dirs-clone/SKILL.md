---
name: gortex-catalog-1-dirs-clone
description: "Work in the catalog +1 dirs · clone area — 28 symbols across 3 files (83% cohesion)"
---

# catalog +1 dirs · clone

28 symbols | 3 files | 83% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/catalog.go`
- `internal/catalog/load.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Clone, maps, Clone |
| `internal/catalog/catalog.go` | Name, Params, Path, Description, Timeout, ... |
| `internal/catalog/load.go` | out, i, v, cloneLines, T, ... |

## How to Explore

```
analyze(operation:"communities", id:"community-11")
explore(operation:"context", task:"understand catalog +1 dirs · clone", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
