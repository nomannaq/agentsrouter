---
name: gortex-catalog-1-dirs-load
description: "Work in the catalog +1 dirs · load area — 49 symbols across 3 files (79% cohesion)"
---

# catalog +1 dirs · load

49 symbols | 3 files | 79% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/load.go`
- `internal/catalog/validate_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | New, Cut, Contains, errors, Replace, ... |
| `internal/catalog/load.go` | now, load, ok, errs, err, ... |
| `internal/catalog/validate_test.go` | closure@115, tc, t, t, tc, ... |

## Entry Points

- `internal/catalog/validate_test.go::TestValidation`
- `internal/catalog/validate_test.go::TestLoadErrors`
- `internal/catalog/validate_test.go::TestPricingCoverage`

## Connected Communities

- **catalog +1 dirs · ParseArgs** (4 cross-edges)
- **catalog +3 dirs** (2 cross-edges)
- **catalog +1 dirs · readProvider** (1 cross-edges)
- **catalog +1 dirs · add** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-16")
explore(operation:"context", task:"understand catalog +1 dirs · load", format:"gcx")
relations(operation:"usages", target:{symbol:"internal/catalog/validate_test.go::TestValidation"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
