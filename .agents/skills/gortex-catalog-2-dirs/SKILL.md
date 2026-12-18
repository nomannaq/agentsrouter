---
name: gortex-catalog-2-dirs
description: "Work in the catalog +2 dirs area — 21 symbols across 4 files (69% cohesion)"
---

# catalog +2 dirs

21 symbols | 4 files | 69% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/catalog_test.go`
- `internal/catalog/load.go`
- `services/services.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | panic, Sub, fs |
| `internal/catalog/catalog_test.go` | embedded, raw, c, args, t, ... |
| `internal/catalog/load.go` | Load, providers, err |
| `services/services.go` | tools, app, env, New, err |

## Entry Points

- `services/services.go::New`

## Connected Communities

- **catalog +1 dirs · ParseArgs** (2 cross-edges)
- **external-call::dep:go.laravel.com +7 dirs** (1 cross-edges)
- **catalog +1 dirs · load** (1 cross-edges)
- **catalog +1 dirs · TestParseArgs** (1 cross-edges)
- **catalog +1 dirs · TestCatalog** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-10")
explore(operation:"context", task:"understand catalog +2 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"services/services.go::New"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
