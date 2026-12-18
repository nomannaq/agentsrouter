---
name: gortex-catalog-1-dirs-check
description: "Work in the catalog +1 dirs · check area — 45 symbols across 5 files (74% cohesion)"
---

# catalog +1 dirs · check

45 symbols | 5 files | 74% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/args.go`
- `internal/catalog/catalog.go`
- `internal/catalog/pricing.go`
- `internal/catalog/validate.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | RuneCountInString, utf8, Contains, bool, slices, ... |
| `internal/catalog/args.go` | b, ok, value, check, s, ... |
| `internal/catalog/catalog.go` | In, Min, Type, MaxLength, Enum, ... |
| `internal/catalog/pricing.go` | matches, w, args, ok, value |
| `internal/catalog/validate.go` | p, values, value, unique, seen, ... |

## Connected Communities

- **catalog +1 dirs · ParseArgs** (1 cross-edges)
- **catalog +3 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-46")
explore(operation:"context", task:"understand catalog +1 dirs · check", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
