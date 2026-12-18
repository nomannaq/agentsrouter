---
name: gortex-catalog-1-dirs-parseargs
description: "Work in the catalog +1 dirs · ParseArgs area — 84 symbols across 4 files (81% cohesion)"
---

# catalog +1 dirs · ParseArgs

84 symbols | 4 files | 81% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `internal/catalog/args.go`
- `internal/catalog/catalog.go`
- `internal/catalog/pricing.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | IndexFunc, int64, Join, error, Trim, ... |
| `internal/catalog/args.go` | err, ok, MarshalJSON, err, tok, ... |
| `internal/catalog/catalog.go` | Param, Response, Micro, Free, Per, ... |
| `internal/catalog/pricing.go` | total, count, root, blocks, response, ... |

## Connected Communities

- **catalog +3 dirs** (3 cross-edges)
- **catalog +1 dirs · check** (2 cross-edges)
- **catalog +1 dirs · TestParseArgs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-13")
explore(operation:"context", task:"understand catalog +1 dirs · ParseArgs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
