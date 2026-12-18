---
name: gortex-external-call-dep-go-laravel-com-7-dirs
description: "Work in the external-call::dep:go.laravel.com +7 dirs area — 70 symbols across 14 files (93% cohesion)"
---

# external-call::dep:go.laravel.com +7 dirs

70 symbols | 14 files | 93% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `database/seeders/seeders.go`
- `external-call::dep:go.laravel.com/auth`
- `external-call::dep:go.laravel.com/hash`
- `external-call::dep:go.laravel.com/inertia`
- `external-call::dep:go.laravel.com/middleware`
- `external-call::dep:go.laravel.com/rate`
- `external-call::dep:go.laravel.com/web`
- `handlers/passwords/passwords.go`
- `handlers/registrations/registrations.go`
- `handlers/sessions/sessions.go`
- `handlers/verification/verification.go`
- `routes/api.go`
- `routes/web.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | models, CurrentUser, Is |
| `database/seeders/seeders.go` | closure@19, database, err, ctx |
| `external-call::dep:go.laravel.com/auth` | go.laravel.com/auth |
| `external-call::dep:go.laravel.com/hash` | go.laravel.com/hash |
| `external-call::dep:go.laravel.com/inertia` | go.laravel.com/inertia |
| `external-call::dep:go.laravel.com/middleware` | go.laravel.com/middleware |
| `external-call::dep:go.laravel.com/rate` | go.laravel.com/rate |
| `external-call::dep:go.laravel.com/web` | go.laravel.com/web |
| `handlers/passwords/passwords.go` | Create, r, err, r, form, ... |
| `handlers/registrations/registrations.go` | err, r, Store, r, Create, ... |
| `handlers/sessions/sessions.go` | r, r, Store, form, Create, ... |
| `handlers/verification/verification.go` | Show, r, r, err, Store, ... |
| `routes/api.go` | health |
| `routes/web.go` | closure@68, Web, route, component, closure@75, ... |

## Entry Points

- `routes/web.go::Web`
- `handlers/registrations/registrations.go::Store`
- `handlers/verification/verification.go::Store`
- `handlers/verification/verification.go::Update`
- `handlers/passwords/passwords.go::Store`

## Connected Communities

- **. +2 dirs · User** (2 cross-edges)
- **external-call::dep:go.laravel.com +4 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-5")
explore(operation:"context", task:"understand external-call::dep:go.laravel.com +7 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"routes/web.go::Web"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
