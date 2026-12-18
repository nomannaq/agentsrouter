---
name: gortex-feature-1-dirs
description: "Work in the feature +1 dirs area — 33 symbols across 4 files (91% cohesion)"
---

# feature +1 dirs

33 symbols | 4 files | 91% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `tests/feature/api_test.go`
- `tests/feature/auth_test.go`
- `tests/feature/pages_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | New, tests |
| `tests/feature/api_test.go` | client, t, TestHealth |
| `tests/feature/auth_test.go` | user, client, TestSignUpRefusesBadInput, name, TestLoginAndLogout, ... |
| `tests/feature/pages_test.go` | client, component, path, unverified, t, ... |

## Entry Points

- `tests/feature/auth_test.go::TestLoginAndLogout`
- `tests/feature/pages_test.go::TestDashboardPages`

## How to Explore

```
analyze(operation:"communities", id:"community-49")
explore(operation:"context", task:"understand feature +1 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"tests/feature/auth_test.go::TestLoginAndLogout"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
