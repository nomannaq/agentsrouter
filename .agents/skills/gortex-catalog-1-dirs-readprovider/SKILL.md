---
name: gortex-catalog-1-dirs-readprovider
description: "Work in the catalog +1 dirs · readProvider area — 20 symbols across 3 files (74% cohesion)"
---

# catalog +1 dirs · readProvider

20 symbols | 3 files | 74% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/catalog.go`
- `internal/catalog/load.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | ReadFile, new |
| `internal/catalog/catalog.go` | Name, Auth, DataRegionSource, Tools, DataRegion, ... |
| `internal/catalog/load.go` | name, fsys, p, err, err, ... |

## Connected Communities

- **catalog +1 dirs · ParseArgs** (1 cross-edges)
- **external-call::dep:go.laravel.com +7 dirs** (1 cross-edges)
- **catalog +1 dirs · load** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-12")
explore(operation:"context", task:"understand catalog +1 dirs · readProvider", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
