---
name: gortex-2-dirs-sidebarprovider
description: "Work in the . +2 dirs · SidebarProvider area — 23 symbols across 5 files (97% cohesion)"
---

# . +2 dirs · SidebarProvider

23 symbols | 5 files | 97% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `external-call::stdlib:react`
- `resources/js/components/ui/sidebar.tsx`
- `resources/js/components/ui/skeleton.tsx`
- `resources/js/hooks/use-mobile.ts`

## Key Files

| File | Symbols |
|------|---------|
| `` | removeEventListener, addEventListener |
| `external-call::stdlib:react` | react |
| `resources/js/components/ui/sidebar.tsx` | isMobile, setOpen, SidebarProvider, openMobile, open, ... |
| `resources/js/components/ui/skeleton.tsx` | Skeleton |
| `resources/js/hooks/use-mobile.ts` | useIsMobile, subscribe, onChange, mql |

## Entry Points

- `resources/js/components/ui/sidebar.tsx::SidebarProvider`
- `resources/js/components/ui/sidebar.tsx::SidebarMenuSkeleton`
- `resources/js/components/ui/sidebar.tsx::handleKeyDown`
- `resources/js/hooks/use-mobile.ts::subscribe`

## How to Explore

```
analyze(operation:"communities", id:"community-39")
explore(operation:"context", task:"understand . +2 dirs · SidebarProvider", format:"gcx")
relations(operation:"usages", target:{symbol:"resources/js/components/ui/sidebar.tsx::SidebarProvider"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
