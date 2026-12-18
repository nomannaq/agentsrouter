---
name: gortex-2-dirs-user
description: "Work in the . +2 dirs · User area — 21 symbols across 3 files (77% cohesion)"
---

# . +2 dirs · User

21 symbols | 3 files | 77% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `database/factories/user.go`
- `models/user.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | strconv, FormatInt |
| `database/factories/user.go` | Unverified, user |
| `models/user.go` | CreatedAt, EmailForVerification, AuthPassword, Password, CurrentUser, ... |

## Connected Communities

- **external-call::dep:go.laravel.com +7 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-17")
explore(operation:"context", task:"understand . +2 dirs · User", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
