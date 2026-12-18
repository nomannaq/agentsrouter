---
name: gortex-components-ui-5-dirs
description: "Work in the components/ui +5 dirs area — 19 symbols across 8 files (92% cohesion)"
---

# components/ui +5 dirs

19 symbols | 8 files | 92% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `resources/js/app.tsx`
- `resources/js/components/site-header.tsx`
- `resources/js/components/ui/dropdown-menu.tsx`
- `resources/js/components/ui/separator.tsx`
- `resources/js/components/ui/sidebar.tsx`
- `resources/js/layouts/app-layout.tsx`
- `resources/js/lib/nav.ts`

## Key Files

| File | Symbols |
|------|---------|
| `` | find, flatMap, includes, startsWith, split |
| `resources/js/app.tsx` | layoutFor, name |
| `resources/js/components/site-header.tsx` | url, SiteHeader, title |
| `resources/js/components/ui/dropdown-menu.tsx` | DropdownMenuSeparator |
| `resources/js/components/ui/separator.tsx` | Separator |
| `resources/js/components/ui/sidebar.tsx` | SidebarInset, SidebarSeparator |
| `resources/js/layouts/app-layout.tsx` | AppLayout |
| `resources/js/lib/nav.ts` | url, isActive, path, itemUrl |

## Entry Points

- `resources/js/components/site-header.tsx::SiteHeader`
- `resources/js/app.tsx::layoutFor`

## How to Explore

```
analyze(operation:"communities", id:"community-41")
explore(operation:"context", task:"understand components/ui +5 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"resources/js/components/site-header.tsx::SiteHeader"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
