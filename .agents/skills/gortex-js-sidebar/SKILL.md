---
name: gortex-js-sidebar
description: "Work in the js · Sidebar area — 24 symbols across 4 files (85% cohesion)"
---

# js · Sidebar

24 symbols | 4 files | 85% cohesion

## When to Use

Use this skill when working on files in:
- `resources/js/components/ui/sheet.tsx`
- `resources/js/components/ui/sidebar.tsx`
- `resources/js/components/ui/tooltip.tsx`
- `resources/js/pages/Error.tsx`

## Key Files

| File | Symbols |
|------|---------|
| `resources/js/components/ui/sheet.tsx` | SheetTitle, SheetHeader, SheetDescription, Sheet |
| `resources/js/components/ui/sidebar.tsx` | state, Sidebar, isMobile, comp, openMobile, ... |
| `resources/js/components/ui/tooltip.tsx` | TooltipContent, Tooltip, TooltipTrigger |
| `resources/js/pages/Error.tsx` | Error |

## Entry Points

- `resources/js/components/ui/sidebar.tsx::SidebarMenuButton`
- `resources/js/components/ui/sidebar.tsx::Sidebar`
- `resources/js/components/ui/sidebar.tsx::SidebarTrigger`

## Connected Communities

- **. +2 dirs · SidebarProvider** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-38")
explore(operation:"context", task:"understand js · Sidebar", format:"gcx")
relations(operation:"usages", target:{symbol:"resources/js/components/ui/sidebar.tsx::SidebarMenuButton"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
