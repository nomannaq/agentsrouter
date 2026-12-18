---
name: gortex-js-components-3-dirs
description: "Work in the js/components +3 dirs area — 27 symbols across 8 files (88% cohesion)"
---

# js/components +3 dirs

27 symbols | 8 files | 88% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `resources/js/components/app-sidebar.tsx`
- `resources/js/components/nav-user.tsx`
- `resources/js/components/theme-toggle.tsx`
- `resources/js/components/ui/avatar.tsx`
- `resources/js/components/ui/dropdown-menu.tsx`
- `resources/js/components/ui/sidebar.tsx`
- `resources/js/pages/Settings.tsx`

## Key Files

| File | Symbols |
|------|---------|
| `` | slice, map, toUpperCase |
| `resources/js/components/app-sidebar.tsx` | AppSidebar, url, props |
| `resources/js/components/nav-user.tsx` | isMobile, logOut, NavUser |
| `resources/js/components/theme-toggle.tsx` | theme, setTheme, ThemeToggle |
| `resources/js/components/ui/avatar.tsx` | AvatarFallback, Avatar |
| `resources/js/components/ui/dropdown-menu.tsx` | DropdownMenuItem, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuSubContent, DropdownMenu |
| `resources/js/components/ui/sidebar.tsx` | SidebarHeader, SidebarMenuItem, SidebarMenu, SidebarGroupLabel, SidebarGroup, ... |
| `resources/js/pages/Settings.tsx` | Settings |

## Entry Points

- `resources/js/components/app-sidebar.tsx::AppSidebar`
- `resources/js/components/nav-user.tsx::NavUser`
- `resources/js/components/theme-toggle.tsx::ThemeToggle`
- `resources/js/components/ui/sidebar.tsx::SidebarGroupLabel`

## Connected Communities

- **components/ui +5 dirs** (1 cross-edges)
- **js · Sidebar** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-36")
explore(operation:"context", task:"understand js/components +3 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"resources/js/components/app-sidebar.tsx::AppSidebar"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
