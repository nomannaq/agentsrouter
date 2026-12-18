---
name: gortex-catalog-1-dirs-add
description: "Work in the catalog +1 dirs · add area — 61 symbols across 3 files (79% cohesion)"
---

# catalog +1 dirs · add

61 symbols | 3 files | 79% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/catalog.go`
- `internal/catalog/validate.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | TrimSpace, HasPrefix, Parse |
| `internal/catalog/catalog.go` | Pricing, Source, VerifiedAt, Price, Cost |
| `internal/catalog/validate.go` | params, kind, seen, params, line, ... |

## Entry Points

- `internal/catalog/validate.go::problems.param`

## Connected Communities

- **catalog +3 dirs** (5 cross-edges)
- **catalog +1 dirs · check** (4 cross-edges)
- **. +1 dirs · validBaseURL** (2 cross-edges)
- **catalog +1 dirs · load** (2 cross-edges)
- **catalog +1 dirs · ParseArgs** (2 cross-edges)
- **catalog +1 dirs · TestParseArgs** (1 cross-edges)
- **. +1 dirs · TestActualBound** (1 cross-edges)
- **catalog · hasCoverage** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-15")
explore(operation:"context", task:"understand catalog +1 dirs · add", format:"gcx")
relations(operation:"usages", target:{symbol:"internal/catalog/validate.go::problems.param"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
