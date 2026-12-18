---
name: gortex-external-call-dep-go-laravel-com-4-dirs
description: "Work in the external-call::dep:go.laravel.com +4 dirs area — 21 symbols across 6 files (87% cohesion)"
---

# external-call::dep:go.laravel.com +4 dirs

21 symbols | 6 files | 87% cohesion

## When to Use

Use this skill when working on files in:
- `external-call::dep:go.laravel.com/model`
- `external-call::dep:go.laravel.com/validation`
- `external-call::dep:go.laravel.com/validation/rule`
- `handlers/passwords/passwords.go`
- `handlers/registrations/registrations.go`
- `handlers/sessions/sessions.go`

## Key Files

| File | Symbols |
|------|---------|
| `external-call::dep:go.laravel.com/model` | go.laravel.com/model |
| `external-call::dep:go.laravel.com/validation` | go.laravel.com/validation |
| `external-call::dep:go.laravel.com/validation/rule` | go.laravel.com/validation/rule |
| `handlers/passwords/passwords.go` | Rules, Password, Token, Rules, Email, ... |
| `handlers/registrations/registrations.go` | Name, Rules, SignUp, Email, Password |
| `handlers/sessions/sessions.go` | Login, Remember, Password, Rules, Email |

## Entry Points

- `handlers/registrations/registrations.go::SignUp.Rules`
- `handlers/passwords/passwords.go::NewPassword.Rules`
- `handlers/sessions/sessions.go::Login.Rules`
- `handlers/passwords/passwords.go::ForgotPassword.Rules`

## How to Explore

```
analyze(operation:"communities", id:"community-4")
explore(operation:"context", task:"understand external-call::dep:go.laravel.com +4 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"handlers/registrations/registrations.go::SignUp.Rules"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
