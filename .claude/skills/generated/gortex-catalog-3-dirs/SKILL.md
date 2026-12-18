---
name: gortex-catalog-3-dirs
description: "Work in the catalog +3 dirs area — 44 symbols across 5 files (72% cohesion)"
---

# catalog +3 dirs

44 symbols | 5 files | 72% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `external-call::dep:go.laravel.com/mailtest`
- `internal/catalog/load.go`
- `internal/catalog/validate_test.go`
- `tests/feature/auth_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | len, Date, Parse, url |
| `external-call::dep:go.laravel.com/mailtest` | go.laravel.com/mailtest |
| `internal/catalog/load.go` | ok, j, param, p, n, ... |
| `internal/catalog/validate_test.go` | err, now, p, TestVerifiedAtSlack, errs, ... |
| `tests/feature/auth_test.go` | link, TestSignUpCreatesAnUnverifiedUserAndSendsALink, closure@126, t, user, ... |

## Entry Points

- `tests/feature/auth_test.go::TestPasswordReset`
- `tests/feature/auth_test.go::TestSignUpCreatesAnUnverifiedUserAndSendsALink`
- `internal/catalog/validate_test.go::TestVerifiedAtSlack`

## Connected Communities

- **catalog +1 dirs · add** (2 cross-edges)
- **catalog +1 dirs · load** (2 cross-edges)
- **feature +1 dirs** (2 cross-edges)
- **external-call::dep:go.laravel.com +4 dirs** (1 cross-edges)
- **. +2 dirs · User** (1 cross-edges)
- **catalog +1 dirs · ParseArgs** (1 cross-edges)
- **catalog +1 dirs · readProvider** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-48")
explore(operation:"context", task:"understand catalog +3 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"tests/feature/auth_test.go::TestPasswordReset"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
