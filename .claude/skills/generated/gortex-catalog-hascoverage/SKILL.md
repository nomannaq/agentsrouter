---
name: gortex-catalog-hascoverage
description: "Work in the catalog · hasCoverage area — 25 symbols across 2 files (70% cohesion)"
---

# catalog · hasCoverage

25 symbols | 2 files | 70% cohesion

## When to Use

Use this skill when working on files in:
- `internal/catalog/catalog.go`
- `internal/catalog/validate.go`

## Key Files

| File | Symbols |
|------|---------|
| `internal/catalog/catalog.go` | PriceLine, Name, When, Units, AmountMicro |
| `internal/catalog/validate.go` | err, args, seen, u, enums, ... |

## Connected Communities

- **catalog +1 dirs · ParseArgs** (1 cross-edges)
- **catalog +1 dirs · load** (1 cross-edges)
- **catalog +3 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-14")
explore(operation:"context", task:"understand catalog · hasCoverage", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
