# Build a calm, state-driven developer console

agentsrouter.io should adopt a **neutral-led, colour-means-state design system** built as a thin token layer over the shadcn base-nova theme it already has, not a new component library. Concretely: a slate-tinted 12-step neutral at hue 265, a single blue-indigo brand hue (`oklch(0.53 0.205 265)` light, `oklch(0.56 0.19 265)` dark) reserved for focus, links, selection and the active nav item, four semantic status colours (success, warning, destructive, info) that always ship with an icon and a text label, Geist at 13 to 14px with weights capped at 600, Geist Mono one size smaller for keys, IDs and code, and tabular numerals on every number. Motion is **productive by default and expressive only at named, low-frequency moments**: CSS transitions with precomputed `linear()` spring easings cover almost everything, and liquid-gooey morph and move effects are confined to small groups such as the sidebar indicator and a "New" plus-menu, never tables, logs, money, security settings or destructive dialogs. This matters because the product is trust-sensitive: it holds prepaid money, API keys and prompt-injection verdicts, so the convergent lesson from Vercel Geist, Radix, Primer, Resend, Stripe and Linear (restraint, colour only for state, chrome that recedes) maps directly onto its pages. The current theme also has two measurable WCAG 2.2 AA failures that the proposal fixes: light `muted-foreground` on `muted` measures about 4.35:1 against a 4.5:1 requirement, and the focus ring drawn at 50% alpha falls to roughly 1.5 to 1.9:1 against a 3:1 requirement. Everything below can be delivered through CSS variables, three small imported CSS files and a handful of wrapper components, without hand-editing `components/ui/`.

## Six principles borrowed from the systems developers already trust

The best-documented developer-platform systems share one skeleton: **a numbered neutral scale where each step has a fixed job** (backgrounds, then borders, then text), a few semantic status hues built on the same step logic, one accent, and type named by role and size rather than h1 to h6. Geist assigns step 100 to the default background, 400 to the default border, 900 to secondary text and 1000 to primary text ([Geist Colors](https://vercel.com/geist/colors)); Radix assigns step 1 to the app background, 6 to subtle borders, 8 to focus rings, 9 to solid fills and 11 and 12 to text ([Radix: Understanding the scale](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)); Primer layers base tokens under functional tokens such as `bgColor-danger-emphasis` and forbids using base tokens directly ([Primer colour usage](https://primer.style/product/getting-started/foundations/color-usage)). The product dashboards add restraint on top. Resend's own design file states that "**accent colours communicate state, not style**" ([Resend design.md](https://resend.com/design.md)), Primer tells designers to "refrain from utilizing color as a primary method of emphasis" ([Primer typography](https://primer.style/product/getting-started/foundations/typography)), Stripe deliberately limits the colours third-party apps may use because contrast matters ([Stripe Apps: Design](https://docs.stripe.com/stripe-apps/design)), and Linear's March 2026 refresh was organised around "Don't compete for attention you haven't earned" and "Structure should be felt not seen", dimming the sidebar and removing separators ([Linear: Behind the latest design refresh](https://linear.app/now/behind-the-latest-design-refresh)).

From that evidence, agentsrouter.io should commit to six principles. **First, colour means state.** Red appears only for blocked, failed or irreversible things, amber for pending, flagged or near-limit things, green for settled or clean things, and the brand blue for "this is where focus or selection is". **Second, content leads and chrome recedes**: the sidebar and top bar sit on quieter surfaces than the page, and borders are used only where spacing cannot do the job. **Third, machine strings look like machine strings**: keys, request IDs, JSON paths and code are always monospace, and every number uses tabular figures. **Fourth, honesty over reassurance**: the UI never makes an unscanned result look clean, never rounds a sub-cent charge to "$0.00", and never hides what a destructive action will do. **Fifth, productive motion**: motion confirms cause and effect and then gets out of the way, and expressive motion is spent on a short, named list of moments. **Sixth, both modes from one system**: light and dark are generated from the same token set and tuned separately, which is how Linear ([Linear 2024 redesign](https://linear.app/now/how-we-redesigned-the-linear-ui)) and Radix work, and the light mode is not an afterthought. Resend, a dark-first brand, added light mode to its dashboard "primarily for accessibility purposes" ([Resend: Introducing Light Mode](https://www.resend.com/blog/introducing-light-mode)).

Stripe's page archetypes give the information architecture a shared vocabulary: `OverviewPage` for metrics, `ListPage` for sortable records, `DetailPage` for one record, `FocusView` for a modal task and `SettingsView` ([Stripe Apps: Design](https://docs.stripe.com/stripe-apps/design)). Mapped onto this dashboard, Overview is an Overview page; Catalog, API keys, Activity, Members and Audit log are List pages; one call, one tool or one key is a Detail view (a side sheet for calls); creating a key, topping up and inviting a member are Focus flows in a dialog; and Security, Billing settings and Settings are Settings views. Every new page should declare which archetype it is, because that choice fixes its layout, density and motion budget.

## One blue, four states and a slate neutral pass WCAG in both modes

The colour proposal below comes from the research team's own computation, not from a published palette. Each OKLCH value was converted to 8-bit sRGB with Björn Ottosson's OKLab matrices, fitted inside the sRGB gamut by reducing chroma, and checked with the WCAG 2.x relative-luminance formula, with APCA as a secondary check; sanity checks reproduced Tailwind's published hex values for neutral-500, red-500 and blue-600. **All 112 checked pairs pass their WCAG 2.2 AA target.** OKLCH was chosen because its L channel tracks perceived lightness, which makes contrast predictable, though Evil Martians warns that out-of-gamut values get clipped with visible hue shifts and that "Just OKLCH is not enough" for contrast, which is why every value was gamut-fitted and measured ([Evil Martians: OKLCH in CSS](https://evilmartians.com/chronicles/oklch-in-css-why-quit-rgb-hsl)). The values have not yet been checked visually in a browser.

### A slate neutral with each step doing one job

The neutral carries the brand hue at very low chroma (0.002 to 0.014), the "natural pairing" Radix recommends for an accent and its gray ([Radix: Composing a palette](https://www.radix-ui.com/colors/docs/palette-composition/composing-a-palette)). shadcn's variables map onto the Radix steps: `--background` is step 1, `--muted` and `--sidebar` step 2, `--secondary` and `--accent` steps 3 and 4, `--border` step 6, `--input` step 7, `--primary` and `--foreground` step 12, `--muted-foreground` step 11. One correction to Radix is needed: its step 8 "strong border" reaches only about 2:1, so a new `--border-strong` sits nearer step 9 to reach 3:1.

| Step | Job | Light OKLCH (L C, H 265) | Hex | Dark OKLCH | Hex |
|---|---|---|---|---|---|
| 1 | App background | 0.991 0.002 | #fbfcfd | 0.160 0.005 | #0c0d0f |
| 2 | Subtle background (sidebar, code, cards) | 0.979 0.003 | #f7f8fa | 0.185 0.006 | #111315 |
| 3 | Component background | 0.956 0.004 | #eff0f3 | 0.215 0.007 | #18191d |
| 4 | Hover | 0.935 0.005 | #e8e9ed | 0.240 0.008 | #1d1f23 |
| 5 | Active / selected | 0.912 0.006 | #e0e2e6 | 0.265 0.009 | #23252a |
| 6 | Subtle border | 0.885 0.007 | #d7d9de | 0.295 0.010 | #2a2d32 |
| 7 | Interactive border | 0.845 0.008 | #c9ccd1 | 0.340 0.011 | #35383e |
| 8 | Strong border (decorative) | 0.765 0.011 | #afb3ba | 0.430 0.013 | #4c5057 |
| 9 | Solid | 0.600 0.014 | #7c8089 | 0.560 0.014 | #70747d |
| 10 | Solid hover | 0.560 0.014 | #70747d | 0.610 0.014 | #7f838c |
| 11 | Low-contrast text | 0.510 0.014 | #62666e | 0.740 0.012 | #a7abb3 |
| 12 | High-contrast text | 0.210 0.010 | #16181d | 0.950 0.003 | #edeef0 |

### The brand blue is rare by design

The accent is **H 265, a blue leaning slightly toward indigo**, between Tailwind blue-600/700 and indigo ([Tailwind colors](https://tailwindcss.com/docs/colors)). It sits far from danger red (H 27), warning amber (H 60 to 80) and success green (H 155), so status colours stay unambiguous, and it is the hue shadcn's own dark `--sidebar-primary` already uses ([shadcn theming](https://ui.shadcn.com/docs/theming)). The evidence that blue reads as "trust" is weak: it rests on an Adobe consumer survey in which 54% named blue the most trusted brand colour ([Adobe](https://www.adobe.com/express/learn/blog/best-color-combinations-that-build-trust)), not on research about developer tools. The stronger argument is functional: Primer uses one family for "links, selected, active, and focus states, and neutral information" ([Primer colour usage](https://primer.style/product/getting-started/foundations/color-usage/)), and a single hue doing that job teaches users where their attention is.

A critical naming trap: in shadcn, `accent` means the **neutral hover and active fill**, not a brand colour ([shadcn theming](https://ui.shadcn.com/docs/theming)). The brand hue therefore gets its own `--brand` family. `--primary` stays near-black in light mode and near-white in dark mode, as in Vercel's dashboard, so ordinary primary buttons are neutral, and the brand appears in `--ring`, `--sidebar-primary`, links, selected rows and tabs, `--info`, `--chart-1`, and at most one brand-coloured call to action per screen through a wrapper button. If the product later wants to look more colourful, setting `--primary` to `--brand` also passes: white on brand measures 5.39:1 light and 4.70:1 dark.

### Status colours carry an icon and a word, never hue alone

Each status gets four tokens, following Primer's muted/emphasis pattern and the Radix 3/6/11 badge triplet: `--{s}` for text, icon and solid fill; `--{s}-foreground` for text on the solid fill; `--{s}-subtle` for a tinted background; and `--{s}-border` for a decorative tinted border. In light mode every `--{s}` sits at L 0.52 to 0.55, so a single value works as text on white (5.0 to 5.9:1), as text on its own subtle tint (4.6 to 5.3:1) and as a solid fill under white text (4.9 to 5.7:1). Warning text must be a dark amber-brown (`oklch(0.55 0.129 60)`, #a75c00), because yellow text fails; Radix designs its amber and yellow solids for dark text for the same reason ([Radix scale](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)). In dark mode the polarity flips: status colours become light (L 0.74 to 0.80) with near-black text on solids, the same flip shadcn uses for `--primary`.

The rule that status is never conveyed by hue alone is not optional. Under a Machado-2009 deuteranopia simulation, **light warning and danger were essentially identical (OKLab ΔE 0.015)**, and dark success and danger nearly so (ΔE 0.020). Okabe and Ito's guidance is to show differences "BOTH in color and shape" ([Okabe & Ito](https://jfly.uni-koeln.de/color/)), and Carbon, GOV.UK and Atlassian all say the same ([Carbon status indicators](https://carbondesignsystem.com/patterns/status-indicator-pattern/); [GOV.UK tag](https://design-system.service.gov.uk/components/tag/)). One more dark-mode caution: dark red text passes WCAG at 7.9:1 but scores only APCA Lc about −54, consistent with APCA's claim that WCAG 2 flatters dark pairs ([APCA in a Nutshell](https://git.apcacontrast.com/documentation/APCA_in_a_Nutshell)), so dark red belongs on icons, badges and short labels, not paragraphs. Money amounts stay in neutral `--foreground`; a negative amount carries a minus sign or arrow, never just red.

### Five chart colours that survive colour blindness

Raw Okabe-Ito colours fail 3:1 on white for several entries (orange 2.25, sky blue 2.31, yellow 1.32), so the chart palette was found by a brute-force search over lightness from hues seeded by Okabe-Ito, maximising worst-case simulated-CVD distance while holding at least 3:1 against background and card, which WCAG 1.4.11 requires for chart lines and meaningful graphics ([W3C Understanding 1.4.11](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)). The result beats canonical Okabe-Ito on every vision type under the same metric (worst-case deutan ΔE 0.130 light and 0.135 dark, against 0.076 for Okabe-Ito).

| Slot | Role | Light | Hex | vs bg | Dark | Hex | vs bg |
|---|---|---|---|---|---|---|---|
| chart-1 | brand blue | oklch(0.50 0.17 265) | #325ac2 | 6.22 | oklch(0.68 0.15 265) | #6a94f4 | 6.62 |
| chart-2 | teal | oklch(0.65 0.114 185) | #04a598 | 3.07 | oklch(0.80 0.141 185) | #00daca | 11.00 |
| chart-3 | orange | oklch(0.65 0.145 65) | #ca7904 | 3.36 | oklch(0.74 0.15 65) | #ea942f | 8.12 |
| chart-4 | magenta | oklch(0.50 0.17 345) | #a12d79 | 6.63 | oklch(0.62 0.15 345) | #c35c9b | 4.93 |
| chart-5 | olive | oklch(0.45 0.095 105) | #5d5801 | 7.34 | oklch(0.90 0.15 105) | #ede361 | 14.59 |

Use the slots in order, single-series charts use chart-1 only, more than five categories collapse into "Other", stacked segments get a 1 to 2px gap in the background colour, and lines beyond two series add dashes. **Status charts (success, blocked, error) use the status tokens, not the categorical ones**, so "red" means the same thing in a chart as in a badge. Okabe and Ito also recommend labelling series on the chart rather than relying on a colour key ([Okabe & Ito](https://jfly.uni-koeln.de/color/)).

### Key contrast results

| Pair | Light | Dark | Target |
|---|---|---|---|
| foreground / background | 18.76 | 17.36 | 4.5 |
| muted-foreground / muted | 5.19 | 7.34 | 4.5 |
| muted-foreground / background | 5.76 | 8.44 | 4.5 |
| brand-foreground / brand (button) | 5.39 | 4.70 | 4.5 |
| brand-text / background (links) | 5.53 | 8.96 | 4.5 |
| ring / background (full opacity) | 4.07 | 6.62 | 3 |
| ring at 50% alpha / background | **1.90 fail** | **2.46 fail** | 3 |
| border-strong / background | 3.37 | 3.24 | 3 |
| border, input / background | 1.31, 1.48 | 1.35, 1.59 | decorative |
| success, warning, destructive, info / background | 5.15, 5.03, 5.89, 5.53 | 9.66, 10.31, 7.90, 8.96 | 4.5 |
| each status / its subtle tint | 4.71, 4.61, 5.28, 5.01 | 8.09, 8.54, 6.64, 7.42 | 4.5 |

Two caveats remain. The light background is pure white and the sidebar is L 0.985, which may leave cards too flat; if so, move the page to step 2 and keep cards white. And shadcn's base-nova destructive button uses an alpha composite (`bg-destructive/10`) whose contrast depends on what is underneath; the `--destructive-subtle` token replaces it in our own components, and the composite should be checked in the browser where it remains.

## Geist at 13 to 14 pixels, mono one size smaller, weights capped at 600

Dense developer dashboards converge on **13 to 14px body, 12px tertiary and 13px mono**. Geist names `text-label-14` "the most common text style of all" and `text-copy-13` the choice "for secondary text and views where space is a premium" ([Geist Typography](https://vercel.com/geist/typography)); Primer's body is 14px with 13px code blocks ([Primer typography primitives](https://primer.style/product/primitives/typography)); Radix Themes' size 2 is 14/20 ([Radix Themes Typography](https://www.radix-ui.com/themes/docs/theme/typography)); Clerk's default font size is 13px ([Clerk appearance variables](https://clerk.com/docs/react/guides/customizing-clerk/appearance-prop/variables.md)). Geist pairs mono **one size smaller** than the sans beside it, saying `text-label-13-mono` "looks better" next to Label 14 ([Geist Typography](https://vercel.com/geist/typography)). On weight, Primer tops out at semibold 600 with no 700 token ([Primer typography primitives](https://primer.style/product/primitives/typography)) and forbids "arbitrary weight number values" ([Primer typography](https://primer.style/product/getting-started/foundations/typography)), and Resend forbids monospace "for titles or body copy" ([Resend design.md](https://resend.com/design.md)).

The proposal keeps Tailwind's default size utilities intact, because base-nova components are written against `text-sm` and `text-xs` and redefining them would silently restyle every shadcn component. It adds one size, 13px, for dense tables, logs and mono.

| Role | Size / line height | Weight | Utility |
|---|---|---|---|
| Balance and KPI figures | 24 / 32 | 600, tabular | `text-2xl font-semibold tabular-nums` |
| Top-bar page title (the `h1` from `lib/nav.ts`) | 16 / 24 | 600 | `text-base font-semibold` |
| Section and card titles | 14 / 20 | 600 | `text-sm font-semibold` |
| Default UI text, labels, buttons | 14 / 20 | 400 body, 500 labels | `text-sm`, `font-medium` |
| Table cells, log rows, helper text | 13 / 20 | 400 | `text-13` (new) |
| Mono: keys, IDs, JSON paths, code, latency | 13 / 20 next to 14, 12 / 16 next to 13 | 400 | `font-mono text-13` |
| Tertiary metadata, timestamps in busy rows | 12 / 16 | 400 | `text-xs text-muted-foreground` |

Every money value, count, latency and numeric column uses `tabular-nums` and is right-aligned; Geist states that "Tabular is used when conveying numbers for consistent spacing" ([Geist Typography](https://vercel.com/geist/typography)). Keys, request IDs and org IDs add `slashed-zero` alongside `font-mono`; whether Geist Mono ships the `zero` OpenType feature was not verified and should be checked once. The scale is a fixed rem scale, not fluid `clamp()` type: dashboards must survive 200% and 400% zoom under WCAG 1.4.4 and 1.4.10, and rem sizes scale with zoom by construction. Fluid type belongs on the separate marketing site.

Fonts should be self-hosted. The repo currently loads Geist 400/500/600 and Geist Mono 400 from `fonts.bunny.net` through two `<link>` tags in `resources/views/app.html`, which costs a cross-origin request, a CSP allowance and a fixed set of weights. `@fontsource-variable/geist` and `@fontsource-variable/geist-mono` (OFL-1.1, variable weight axis) are imported from the Vite entry instead, with the family names in `@theme inline` changed to `'Geist Variable'` and the mono equivalent ([Fontsource docs](https://fontsource.org/docs/getting-started/introduction)); confirm the mono package's exact family name in its CSS.

## Spacing, radius, elevation and density stay deliberately plain

**Spacing** stays on Tailwind's default 4px grid, which already matches Stripe's published 2/4/8/16/24/32/48px tokens ([Stripe Apps: Style](https://docs.stripe.com/stripe-apps/style)) and Primer's 4px line-height grid ([Primer typography](https://primer.style/product/getting-started/foundations/typography)); no spacing tokens need adding. Page padding is 24px on desktop and 16px on mobile, gaps inside cards are 12 to 16px, and gaps between form fields are 16px.

**Radius** is one variable. shadcn derives its whole scale from `--radius` ([shadcn theming](https://ui.shadcn.com/docs/theming)), currently `0.625rem` (10px) in `app.css`, which makes base-nova's `rounded-lg` buttons fairly soft for a 32px-tall control. The recommendation, a judgment rather than a sourced value, is **`--radius: 0.5rem` (8px)**, landing near Clerk's 6px default ([Clerk appearance variables](https://clerk.com/docs/react/guides/customizing-clerk/appearance-prop/variables.md)) for controls while keeping dialogs and cards gently rounded. CSS `corner-shape: squircle` exists as a progressive enhancement, but MDN lists it as "not Baseline" ([MDN: corner-shape](https://developer.mozilla.org/en-US/docs/Web/CSS/corner-shape)); skip it until it ships everywhere.

**Elevation** comes from surface lightness and hairline borders, not shadows. Linear drives elevation through LCH surface steps ([Linear 2024 redesign](https://linear.app/now/how-we-redesigned-the-linear-ui)), Supabase steps panels through `bg-surface-100/200/300` ([Supabase colour usage](https://supabase.com/design-system/docs/color-usage)), and Material recommends lighter surfaces rather than shadows for raised elements in dark mode ([Material Design 2: Dark theme](https://m2.material.io/design/color/dark-theme)). In this system cards get a `--border` hairline and no shadow; popovers, menus and dialogs keep base-nova's existing `ring-1 ring-foreground/10` plus `shadow-md`/`shadow-lg`; and in dark mode the surfaces step up by lightness (background 0.16, sidebar 0.18, card 0.19, popover 0.215, muted 0.23, hover 0.25 to 0.26). No new shadow tokens are needed.

**Density** follows Linear's goal of keeping density "without it feeling overwhelming" ([Linear 2026 refresh](https://linear.app/now/behind-the-latest-design-refresh)). No surveyed system publishes row heights, so the targets below are inference: **32 to 36px table and log rows at 13px**, a sticky header, a hover highlight rather than zebra stripes, numeric columns right-aligned with tabular figures, and a human-readable first column (tool name, key name) with machine IDs last, as NN/g recommends ([NN/g Data Tables](https://www.nngroup.com/articles/data-tables/)). Base-nova's default control height is 32px (`h-8`), which already fits. A user-selectable compact mode is not needed for v1.

## Springs are tokens, liquid is a privilege

### The duration and easing ladder

Mature systems tokenise motion as a short duration ladder plus a few curves. Carbon runs 70, 110, 150, 240, 400 and 700ms and splits motion into **productive** ("efficient, responsive and subtle", for "rendering tables and visualizations") and **expressive** (for "occasional, important moments") ([Carbon motion](https://carbondesignsystem.com/elements/motion/overview/)); Fluent 2 runs 50 to 500ms ([fluentui durations.ts](https://github.com/microsoft/fluentui/blob/master/packages/tokens/src/global/durations.ts)). The Nexvyn UI ladder the team supplied (50, 120, 200, 320ms) sits inside both, and its `out` easing, `cubic-bezier(0.22, 1, 0.36, 1)`, is exactly liquid-gooey's default easing ([liquid-gooey spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)), so the two references share DNA and can be adopted together without visual clash. Emil Kowalski, author of Sonner, adds that animations "should also usually be shorter than 300ms" and that one should "never animate keyboard initiated actions" ([Emil Kowalski: great animations](https://emilkowal.ski/ui/great-animations)).

| Token | Value | Use |
|---|---|---|
| `--duration-instant` | 50ms | hover colour, press feedback |
| `--duration-fast` | 120ms | tooltip, small fades, menu exit |
| `--duration-base` | 200ms | popover and menu enter, page cross-fade, toast |
| `--duration-slow` | 320ms | dialog and sheet enter |
| `--duration-showcase` | 700ms | onboarding only, never daily flows |
| `--ease-out` | cubic-bezier(0.22, 1, 0.36, 1) | default for enters |
| `--ease-in-out` | cubic-bezier(0.65, 0, 0.35, 1) | on-screen movement A to B |
| `--ease-in` | cubic-bezier(0.4, 0, 1, 1) | exits and fade-outs |

Exits run at about two-thirds of the enter duration and never overshoot. Nexvyn's 1000ms "ambient" token is dropped from the dashboard, because looping ambient motion lasting over five seconds triggers WCAG 2.2.2 Pause, Stop, Hide ([W3C Understanding 2.2.2](https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide.html)).

### Springs split into effects that never bounce and spatial moves that may

The most useful idea to copy is Material 3's split. Its official Compose tokens define **spatial** springs for position and size and **effects** springs for opacity and colour; in both the Standard and Expressive schemes the effects springs are critically damped (damping ratio 1.0), and only spatial springs may overshoot ([StandardMotionTokens.kt](https://github.com/androidx/androidx/blob/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/StandardMotionTokens.kt); [ExpressiveMotionTokens.kt](https://github.com/androidx/androidx/blob/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/ExpressiveMotionTokens.kt)). That gives a built-in guard: nothing that fades or changes colour ever wobbles.

Springs should be specified as **visual duration plus bounce**, which designers can reason about, with stiffness and damping derived for libraries that need physics. Motion's source defines the conversion: damping ratio ζ = 1 − bounce, ω₀ = 2π / (1.2 × visualDuration), stiffness = ω₀², damping = 2ζ√stiffness ([motion spring.ts](https://github.com/motiondivision/motion/blob/main/packages/motion-dom/src/animation/generators/spring.ts)). One trap: a spring's CSS duration is much longer than its perceived duration. liquid-gooey's `snappy` reaches 95% of its travel in about 150ms but its emitted transition lasts about 400ms, so the "under 300ms" budget applies to visual duration or the 95% point, never to settle time.

| Token | Visual duration / bounce | Stiffness / damping / mass | ζ | Overshoot | Use | Based on |
|---|---|---|---|---|---|---|
| effects | 0.13s / 0 | 1600 / 80 / 1 | 1.0 | 0 | opacity, colour, popover scale-in | M3 default effects |
| effects-fast | 0.085s / 0 | 3800 / 123 / 1 | 1.0 | 0 | press scale (0.97), checkbox tick | M3 fast effects |
| snappy | 0.24s / 0.22 | 480 / 34 / 1 | 0.78 | ~1 to 2% | nav and tab indicator, toggles, segmented controls | liquid-gooey `snappy` |
| settle | 0.20s / 0.10 | 700 / 47.6 / 1 | 0.90 | ~0 | sheet slide, panel resize | M3 Standard spatial |
| smooth | 0.38s / 0.06 | 190 / 26 / 1 | 0.94 | 0 | liquid Morph merges and splits | liquid-gooey `smooth` |
| signature | 0.27s / 0.20 | 380 / 31.2 / 1 | 0.80 | ~1 to 1.5% | the one expressive moment per surface | M3 Expressive spatial |

Two supplied springs are rejected for the dashboard. Nexvyn's `press` (700/32/1) has damping ratio 0.6 and about 9% overshoot, as bouncy as M3's *Expressive* fast spring, which is too lively for something seen hundreds of times a day; presses use `effects-fast`. liquid-gooey's `bouncy` (320/17/1) overshoots about 18% and takes around 825ms to settle ([liquid-gooey spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)); it belongs on the marketing site at most.

### Where liquid, gooey and morph effects are allowed

liquid-gooey (MIT, v0.2.2, React ≥18 peer, no runtime dependencies) is the right tool for the effects the team liked on [bencho.dev/blocks](https://bencho.dev/blocks), and it is safer than the classic gooey technique. The classic approach runs `feGaussianBlur` plus an alpha-contrast `feColorMatrix` over real HTML, which makes "text go soft, images smear, shadows become impossible … and Safari renders it wrong"; liquid-gooey instead filters only an SVG silhouette layer behind crisp, unfiltered DOM, so "focus rings, hit targets, ARIA and handlers" stay intact, compiles springs to GPU-composited CSS `linear()` easings, sleeps its measurement loop when nothing moves, and collapses transitions to instant snaps under reduced motion ([liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md)). Two caveats: the claim that WebKit's CSS `url()` filters on HTML are broken comes only from the library author, and the bencho.dev index names no animation library or spring values, so "they use morphing springs and gooey effects" is inferred from block names such as "Liquid toggle" and "Glass bubble", not confirmed. The package is also pre-1.0 with a single maintainer, so pin the exact version and isolate it behind one wrapper in `components/`.

The usage map follows Carbon's productive/expressive split and a frequency rule synthesised from Kowalski and Carbon (no source gives a numeric threshold): anything seen a hundred or more times a day gets 150ms perceived or less, or nothing; keyboard-triggered actions are instant; things seen a few times a day get `base`, `slow` or `settle`; things seen once may use `signature`.

| Allowed signature moments (one per component, one moving at a time per screen) | Calm zones (effects-only fade or no motion) |
|---|---|
| Sidebar and tab active indicator: liquid `Move`, `snappy` | Activity, call logs and audit tables: no row-enter animation on poll refresh; a new row may get a single 1 to 2s background highlight fade |
| Segmented controls in non-dangerous settings: `Move` | Money: balance, price lines, budgets, top-up amounts change instantly; no count-up tickers, rolling counters or springs |
| "New" plus-menu and org switcher opening: liquid `Morph` split, `smooth` | Destructive dialogs (revoke key, remove member, delete org): `ease-out` fade and scale, nothing bounces near a red button |
| Key-reveal copy button morphing to "Copied": `signature` | Guard settings (monitor, annotate, redact, block, fail open/closed): plain indicator slide with ζ ≥ 0.9, never liquid |
| Onboarding checklist step completion and successful first top-up: `signature` | Form validation: colour and text only, no shake |
| Command palette open: `effects` only, because it is keyboard-triggered | Keyboard navigation and shortcuts: instant |

Two blocks from bencho.dev, "Rolling counter" and "Slide to confirm", fall squarely into the calm zones and should not be copied into billing or destructive flows. Generic copy buttons on request IDs, which are used constantly, get `effects-fast`, not the signature morph reserved for the one-time key reveal. liquid groups stay small (a nav rail, a segmented control, a plus-menu), with blur at 8 or less, a themed `fill="var(--sidebar-accent)"` rather than the default `#fff`, transparent content backgrounds and `contentBlur: 0` on anything with readable text; they never wrap tables or forms, and they wrap shadcn components instead of editing them.

### The platform does most of the work

As of December 2026 `linear()` easing, `@starting-style`, `transition-behavior: allow-discrete` and same-document View Transitions are supported in current Chrome, Firefox and Safari ([MDN linear()](https://developer.mozilla.org/en-US/docs/Web/CSS/easing-function/linear); [MDN @starting-style](https://developer.mozilla.org/en-US/docs/Web/CSS/@starting-style); [MDN View Transition API](https://developer.mozilla.org/en-US/docs/Web/API/View_Transition_API)), while `interpolate-size` and `calc-size()` remain Chrome-only ([MDN interpolate-size](https://developer.mozilla.org/en-US/docs/Web/CSS/interpolate-size)). Base UI marks popup lifecycles with `data-starting-style`/`data-ending-style` and `data-open`/`data-closed`, waits for exit animations before unmounting, and recommends CSS transitions because they "can be smoothly cancelled midway" ([Base UI animation handbook](https://base-ui.com/react/handbook/animation)). Inertia 3 supports view transitions per visit or globally through `createInertiaApp({ defaults: { visitOptions: () => ({ viewTransition: true }) } })`, with a cross-fade default and graceful fallback ([Inertia view transitions](https://laravel.com/inertia/docs/v3/view-transitions)). The consequence: **no JavaScript animation library is needed for v1.** Springs become precomputed `linear()` strings in CSS; Base UI popups are retuned through custom properties; page navigation is a 200ms cross-fade on `<main>` only, with no page slides, following Fluent 2's advice to use "a quick fade between top-level destinations" ([Fluent 2 motion](https://fluent2.microsoft.design/motion)). Add `motion` only if a component needs velocity carried through an interruption (drag, gesture) or layout animation, and then wrap the app in `<MotionConfig reducedMotion="user">`, because Motion's default is `"never"` ([Motion: MotionConfig](https://motion.dev/docs/react-motion-config)), and always pass `bounce` explicitly. Animate only `transform` and `opacity`, with `clip-path` sparingly and `filter` only inside liquid groups. Whether Inertia's global `viewTransition` default also fires on polling reloads is undocumented and needs a quick test before enabling it globally.

### Reduced motion reduces, it does not remove

WCAG 2.3.3 Animation from Interactions (AAA) treats colour and opacity changes as non-motion, but an erratum now counts **blur as motion** ([W3C Understanding 2.3.3](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions.html)). Under `prefers-reduced-motion: reduce`, every spatial token resolves to an opacity cross-fade or 0ms; effects stay but are capped at `fast`; liquid groups snap with blur-based shape morphing and content blur off; view transitions become a plain fade; skeleton shimmer becomes a static or opacity-pulsing skeleton; and nothing in the dashboard loops for more than five seconds. One implementation detail matters: tw-animate's `--tw-enter-*` properties are registered with `inherits: false`, so reduced-motion overrides must target the popup elements themselves (`[data-slot$="-content"]`), not `:root`.

## Dev-platform patterns turn the tokens into trust

### API keys are shown once and then only by prefix

Stripe, Resend and OpenAI converge on one flow: show the full secret once at creation, then only a name, prefix, last-used time and usage. Stripe warns that "in live mode, you can't view the token again later without rotating your key", puts every row action in a "⋯" menu, and confirms "Expire key" in a dialog whose button repeats the verb ([Stripe API keys](https://docs.stripe.com/keys)); Resend shows "the last time each key was used" and a request count linking to that key's logs ([Resend API keys](https://resend.com/docs/dashboard/api-keys/introduction)). For agentsrouter.io, creation is a dialog (name, optional budget, "Create key") that switches in place to a reveal state: the full `ar_live_…` key in Geist Mono inside a read-only field, a Copy button whose icon morphs to a check and label to "Copied" for about two seconds while a polite live region announces it, a warning callout ("Copy this key now. You won't be able to see it again."), and a primary "I've saved it" button. Dismissing by Esc or a click outside before the key has been copied asks for confirmation; none of the sources documents this, but it fits the HMAC-only storage rule, because the server cannot show the key again. The list shows Name, Key prefix in mono, Created by, Created (relative, with absolute UTC in a tooltip), Last used or "Never", Calls (linking to Activity filtered to the key), Status and a ⋯ menu. Revoking uses an AlertDialog with a destructive "Revoke key" button and the consequence spelled out ("Agents using this key will get 401 immediately"); revoked keys stay listed and greyed, matching `api_keys.revoked_at`. Rotation with an overlap window, as Stripe offers for up to seven days, is later work.

### Code snippets never contain a real key

Stripe's curl examples use a `<<YOUR_SECRET_KEY>>` placeholder and tell readers to keep keys in environment variables ([Stripe API keys](https://docs.stripe.com/keys)). Snippets here default to `Authorization: Bearer $AR_API_KEY` with a one-line `export AR_API_KEY=…` hint, and the real key appears only inside the one-time reveal step. A `CodeBlock` wrapper offers cURL, TypeScript and Python tabs (MCP config later), remembers the chosen tab in localStorage, renders 13px Geist Mono at about 1.6 line height with horizontal scrolling, and keeps the Copy button always visible rather than on hover so it works on touch screens. Syntax highlighting is not needed for v1; when it is, Shiki's dual-theme mode switches through `--shiki-dark` variables under `html.dark` ([Shiki dual themes](https://shiki.style/guide/dual-themes)) and should be lazy-loaded only on pages with code.

### One status badge component owns every status

Carbon recommends icon indicators for prominent status and shape (dot) indicators for "scanning large data sets", says "don't rely on color alone", and caps a view at about five or six indicators ([Carbon status indicators](https://carbondesignsystem.com/patterns/status-indicator-pattern/)); GOV.UK says tags must not be links or buttons and should use adjectives ([GOV.UK tag](https://design-system.service.gov.uk/components/tag/)); Vercel marks 4xx logs amber and 5xx red ([Vercel runtime logs](https://vercel.com/docs/logs/runtime)). A single `components/status-badge.tsx` wraps shadcn's `Badge` and maps each value to colour, Lucide icon and label in one table, so colours cannot drift between pages.

| Domain | Value | Token | Icon | Label |
|---|---|---|---|---|
| Call | success | success | `circle-check` | Success |
| Call | provider error (5xx, timeout) | destructive | `circle-x` | Error |
| Call | client error (4xx, validation) | warning | `triangle-alert` | Failed |
| Call | refused (balance or budget) | warning | `wallet` | Refused |
| Guard | clean | none, plain muted text | `shield-check` | Clean |
| Guard | annotate | info | `message-square-warning` | Annotated |
| Guard | redact | warning | `eye-off` | Redacted |
| Guard | block | destructive | `shield-x` | Blocked |
| Guard | unscanned (fail open) | neutral with dashed `--border-strong` outline | `shield-off` | Unscanned |
| Key | active / revoked | success dot / muted | dot | Active / Revoked |

"Unscanned" must look like an unknown rather than a pass, because the security rules forbid pretending a scan happened. In dense tables, call status is a dot or icon plus label, and the guard column shows a pill only when the action is not "clean", so most rows stay quiet. The wording avoids "Attack", because false positives happen.

### Money is formatted from integers, at the edge, with enough digits

`Intl.NumberFormat` in currency style defaults to two fraction digits for USD, so $0.0003 renders as "$0.00" ([MDN Intl.NumberFormat](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/NumberFormat/NumberFormat)), which for a per-call product would be a lie. The planned `lib/money.ts` takes integer micro-USD and exposes three functions: `formatBalance` (two decimals, `$1,234.56`, for balance, top-ups and budget limits), `formatCost` (two decimals at $0.01 or more, otherwise up to six with trailing zeros stripped, `$0.0003`, built by string from the integer quotient and zero-padded remainder so no float ever rounds it, with `Intl` used only to group the whole-dollar part), and `formatUnitPrice` ("$5.00 / 1k calls"), because normalised units are easier to compare, as OpenRouter's per-million pricing shows ([OpenRouter models](https://openrouter.ai/models)). Money columns are right-aligned, tabular and never abbreviated to "$1.2K". The balance card shows "Available" (balance minus reserved) large, with "$0.42 reserved by in-flight calls" beneath when relevant, a Top up button and auto top-up status. Budgets are a progress bar with the amounts and reset date in text ("$42.10 of $100.00 · resets 1 Jan"), turning warning at 80% and destructive at 100% with "Calls refused" in words. Calls made with an org's own provider key show "$0 · own key" with a key icon, since they count against budgets but are not charged. If a top-up has a fee, show "You pay $X · Balance +$Y" before checkout, as OpenRouter does ([OpenRouter FAQ](https://openrouter.ai/docs/faq)).

### Activity is a filterable table with a non-modal detail sheet

Vercel Logs keeps filters, time range, `live=true` and the selected log in the URL, shows details in a right sidebar, and displays all times in UTC ([Vercel runtime logs](https://vercel.com/docs/logs/runtime)); OpenRouter's 2026 Activity dashboard adds a Guardrails view of blocked, redacted and flagged requests and opens filtered logs when any chart segment is clicked ([OpenRouter Activity dashboard](https://openrouter.ai/blog/announcements/activity-dashboard/)); NN/g prefers a non-modal side panel for row detail because it keeps the table visible ([NN/g Data Tables](https://www.nngroup.com/articles/data-tables/)). Activity therefore gets a time-range preset (15m, 1h, 24h, 7d, 30d, custom), search, filter chips (tool, key, status, guard action), a Live toggle, export, and a small stacked bar histogram coloured by status tokens above the table. Columns run Time, Tool (logo plus `provider/tool` in mono), Status, Guard, Latency, Cost, Key and Request ID last. A row opens a right-hand `Sheet` with `?call=…` in the URL and sections for Summary, Cost (reserved, settled, released, with the price lines charged), Performance, Security (score, action, scanned yes/no, detector and JSON path) and metadata; it never shows content, because none is stored. A block explanation reads, for example, "Blocked because detector `deberta-v3` scored 0.97 (threshold 0.85) on `$.results[3].text`", listing each detector's score so disagreement is visible. Live mode polls only while toggled on and the tab is visible; otherwise an "N new calls" pill loads new rows so nothing jumps under the cursor. Loading uses `Skeleton` rows, never "No calls" (NN/g warns against showing "No records" while loading ([NN/g empty states](https://www.nngroup.com/articles/empty-state-interface-design/))); a filtered-empty result gets a "Clear filters" action distinct from the true empty state. The Security page reuses this table pre-filtered to non-clean guard actions, plus a policy summary and a stacked chart in which Unscanned is its own series, rather than building a second log system.

### Command palette, toasts and empty states

A ⌘K palette is standard in Linear, GitHub and PostHog; cmdk, which shadcn's `Command` wraps, handles about 2,000 to 3,000 items before `shouldFilter={false}` and server search are needed, and leaves the key binding to the app ([cmdk](https://github.com/pacocoursey/cmdk)). Its groups are Navigation generated from `lib/nav.ts` so it cannot drift, Tools from the catalog, Actions (create key, top up, invite member, switch organisation, toggle theme, copy org ID), and a docs fallback; pasting a `call_…` ID or `ar_live_` prefix jumps straight to that call or key. `/` focuses page search and `?` lists shortcuts. Toasts follow NN/g's finding that they suit passive confirmations but fail for errors, which users miss when they fade ([NN/g notifications](https://www.nngroup.com/articles/indicators-validations-notifications/)): Sonner toasts at the bottom right for "Copied", "Saved", "Invited" and "Top-up received", fed from existing `inertia.Flash(r, "status", …)` messages; validation stays inline through `form-field.tsx`; persistent conditions (low balance, budget at 100%, unverified email) are banners above content; destructive or irreversible changes use AlertDialog with a button that repeats the verb. A key reveal never goes in a toast. Every empty state keeps using `components/empty-state.tsx` and NN/g's three ingredients, system status, a learning cue and one direct path ([NN/g empty states](https://www.nngroup.com/articles/empty-state-interface-design/)): empty Activity shows a ready-to-run curl with `$AR_API_KEY` and a "Create API key" button; empty Security says "No flagged results. Your org is in monitor mode" with a link to the policy.

The catalog, with hundreds of tools, is a dense list with a left filter rail (category with counts, data region with an EU-only toggle, price band, auth, guard), search and sort, all in the URL, because users compare prices; OpenRouter's 789-model catalog works the same way ([OpenRouter models](https://openrouter.ai/models)). Cards are kept for a small featured area.

### Icons are Lucide at two sizes, logos are images

Lucide draws on a 24×24 grid with a uniform 2px centred stroke and round caps, and says "Don't mix widths" ([Lucide icon design guide](https://lucide.dev/guide/design/icon-design-guide)). Icons are 16px (`size-4`) in buttons, table cells, badges and menus, 20px in the sidebar, and 24px or more only in empty states, following Carbon's pairing of 16px icons with 14px text ([Carbon status indicators](https://carbondesignsystem.com/patterns/status-indicator-pattern/)), placed through the `data-icon` attribute base-nova components already expect. Icon-only status indicators need 3:1 contrast. Provider logos are catalog data, rendered at 20 to 24px on a neutral rounded tile with the provider name as `alt` and initials as fallback, and never recoloured for dark mode.

## Three CSS files and a few wrappers implement it without touching components/ui

### Dark mode stays system-first and flash-free

The repo already has the right foundation: a CSP-nonced inline script in `resources/views/app.html` sets `.dark` before first paint, and `app.tsx` wraps the app in `<ThemeProvider attribute="class" defaultTheme="system" enableSystem>`. Keep `system` as the default rather than going dark-first; developers who want dark get it from their OS, and the organisational and finance users who also sign in get the mode they chose. Three small changes complete it. Add `color-scheme: light` and `dark` in CSS so native controls and scrollbars match before hydration, since next-themes only sets it from JavaScript after mount ([next-themes README](https://github.com/pacocoursey/next-themes)). Set `disableTransitionOnChange` on the provider, because base-nova buttons use `transition-all` and every surface would otherwise animate colour on theme switch. And update the hard-coded `html.dark { background-color: oklch(0.145 0 0) }` in `app.html` to the new dark background, `oklch(0.16 0.005 265)`, since it duplicates `--background`.

### Where each token lives

shadcn's supported customisation surface is CSS variables plus `@theme inline` aliases, and its documented recipe for a new colour (define under `:root` and `.dark`, alias in `@theme inline`, use `bg-warning`) is exactly what this system does ([shadcn theming](https://ui.shadcn.com/docs/theming)). Tailwind's rule is that mode-switching values must be aliased with `@theme inline` so utilities resolve to the variable at the element, while literal, mode-independent scales such as easings and font sizes can sit in a normal `@theme` block, which generates utilities like `ease-out` and `text-13` ([Tailwind: Theme variables](https://tailwindcss.com/docs/theme)). Because the shadcn CLI writes new variables into the file named in `components.json` (`resources/css/app.css`), our additions live in imported files so CLI writes and our edits do not collide.

```
resources/css/
  app.css      @import 'tailwindcss'; 'tw-animate-css'; 'shadcn/tailwind.css';
               './tokens.css'; './motion.css'; './slots.css';
               shadcn-owned :root / .dark / @theme inline blocks, same shape, new values
  tokens.css   brand, status and border-strong tokens + their @theme inline aliases,
               text-13 size, color-scheme
  motion.css   @theme easings and spring linear() strings; duration variables;
               reduced-motion rules
  slots.css    UNLAYERED [data-slot] overrides only, every rule commented
resources/js/components/   status-badge.tsx, copy-button.tsx, code-block.tsx,
                           key-reveal-dialog.tsx, liquid.tsx (when first used)
resources/js/lib/money.ts  formatBalance, formatCost, formatUnitPrice (with billing)
```

The shadcn-owned blocks in `app.css` keep their shape with these values:

```css
:root {
  --radius: 0.5rem;
  --background: oklch(1 0 0);
  --foreground: oklch(0.18 0.008 265);
  --card: oklch(1 0 0);                       --card-foreground: oklch(0.18 0.008 265);
  --popover: oklch(1 0 0);                    --popover-foreground: oklch(0.18 0.008 265);
  --primary: oklch(0.21 0.008 265);           --primary-foreground: oklch(0.985 0.002 265);
  --secondary: oklch(0.96 0.004 265);         --secondary-foreground: oklch(0.21 0.008 265);
  --muted: oklch(0.965 0.003 265);            --muted-foreground: oklch(0.51 0.014 265);
  --accent: oklch(0.955 0.004 265);           --accent-foreground: oklch(0.21 0.008 265);
  --destructive: oklch(0.53 0.21 27);
  --border: oklch(0.91 0.006 265);
  --input: oklch(0.87 0.008 265);
  --ring: oklch(0.6 0.18 265);
  --chart-1: oklch(0.5 0.17 265);   --chart-2: oklch(0.65 0.114 185);  --chart-3: oklch(0.65 0.145 65);
  --chart-4: oklch(0.5 0.17 345);   --chart-5: oklch(0.45 0.095 105);
  --sidebar: oklch(0.985 0.002 265);          --sidebar-foreground: oklch(0.18 0.008 265);
  --sidebar-primary: oklch(0.53 0.205 265);   --sidebar-primary-foreground: oklch(0.99 0.003 265);
  --sidebar-accent: oklch(0.945 0.005 265);   --sidebar-accent-foreground: oklch(0.21 0.008 265);
  --sidebar-border: oklch(0.91 0.006 265);    --sidebar-ring: oklch(0.6 0.18 265);
}
.dark {
  --background: oklch(0.16 0.005 265);
  --foreground: oklch(0.96 0.003 265);
  --card: oklch(0.19 0.006 265);              --card-foreground: oklch(0.96 0.003 265);
  --popover: oklch(0.215 0.007 265);          --popover-foreground: oklch(0.96 0.003 265);
  --primary: oklch(0.94 0.004 265);           --primary-foreground: oklch(0.19 0.006 265);
  --secondary: oklch(0.25 0.008 265);         --secondary-foreground: oklch(0.96 0.003 265);
  --muted: oklch(0.23 0.007 265);             --muted-foreground: oklch(0.74 0.012 265);
  --accent: oklch(0.26 0.008 265);            --accent-foreground: oklch(0.96 0.003 265);
  --destructive: oklch(0.74 0.158 22);
  --border: oklch(0.285 0.009 265);
  --input: oklch(0.33 0.01 265);
  --ring: oklch(0.68 0.15 265);
  --chart-1: oklch(0.68 0.15 265);  --chart-2: oklch(0.8 0.141 185);   --chart-3: oklch(0.74 0.15 65);
  --chart-4: oklch(0.62 0.15 345);  --chart-5: oklch(0.9 0.15 105);
  --sidebar: oklch(0.18 0.006 265);           --sidebar-foreground: oklch(0.96 0.003 265);
  --sidebar-primary: oklch(0.56 0.19 265);    --sidebar-primary-foreground: oklch(0.99 0.003 265);
  --sidebar-accent: oklch(0.25 0.008 265);    --sidebar-accent-foreground: oklch(0.96 0.003 265);
  --sidebar-border: oklch(0.27 0.008 265);    --sidebar-ring: oklch(0.68 0.15 265);
}
```

`tokens.css` adds the families shadcn does not have. `info` reuses the brand values, following Primer.

```css
:root {
  color-scheme: light;
  --border-strong: oklch(0.64 0.014 265);
  --brand: oklch(0.53 0.205 265);        --brand-foreground: oklch(0.99 0.003 265);
  --brand-subtle: oklch(0.965 0.016 265); --brand-border: oklch(0.85 0.07 265);
  --brand-text: oklch(0.53 0.205 265);
  --success: oklch(0.52 0.128 155);      --success-foreground: oklch(0.99 0.01 155);
  --success-subtle: oklch(0.965 0.03 155); --success-border: oklch(0.86 0.08 155);
  --warning: oklch(0.55 0.129 60);       --warning-foreground: oklch(0.99 0.01 85);
  --warning-subtle: oklch(0.97 0.031 85); --warning-border: oklch(0.86 0.1 80);
  --destructive-foreground: oklch(0.99 0.004 27);
  --destructive-subtle: oklch(0.965 0.017 20); --destructive-border: oklch(0.86 0.07 20);
  --info: var(--brand);                  --info-foreground: var(--brand-foreground);
  --info-subtle: var(--brand-subtle);    --info-border: var(--brand-border);
}
.dark {
  color-scheme: dark;
  --border-strong: oklch(0.5 0.013 265);
  --brand: oklch(0.56 0.19 265);         --brand-foreground: oklch(0.99 0.003 265);
  --brand-subtle: oklch(0.25 0.06 265);  --brand-border: oklch(0.4 0.11 265);
  --brand-text: oklch(0.76 0.12 265);
  --success: oklch(0.76 0.15 155);       --success-foreground: oklch(0.2 0.04 155);
  --success-subtle: oklch(0.24 0.045 155); --success-border: oklch(0.4 0.08 155);
  --warning: oklch(0.8 0.14 80);         --warning-foreground: oklch(0.22 0.04 70);
  --warning-subtle: oklch(0.25 0.045 75); --warning-border: oklch(0.42 0.08 75);
  --destructive-foreground: oklch(0.2 0.04 22);
  --destructive-subtle: oklch(0.25 0.06 22); --destructive-border: oklch(0.42 0.11 22);
  --info: oklch(0.76 0.12 265);          --info-foreground: oklch(0.2 0.04 265);
  --info-subtle: var(--brand-subtle);    --info-border: var(--brand-border);
}
@theme inline {
  --color-border-strong: var(--border-strong);
  --color-brand: var(--brand);  --color-brand-foreground: var(--brand-foreground);
  --color-brand-subtle: var(--brand-subtle);  --color-brand-border: var(--brand-border);
  --color-brand-text: var(--brand-text);
  /* same four aliases (base, -foreground, -subtle, -border) for warning and info;
     destructive needs only -foreground, -subtle, -border (shadcn already aliases --color-destructive) */
  --color-success: var(--success);  --color-success-foreground: var(--success-foreground);
  --color-success-subtle: var(--success-subtle);  --color-success-border: var(--success-border);
}
@theme {
  --text-13: 0.8125rem;  --text-13--line-height: 1.25rem;
}
```

The dark `--info-border` above reuses `--brand-border` (L 0.40); the colour research specified `oklch(0.4 0.11 265)` for both, so the alias is exact. Badges then read `bg-warning-subtle text-warning border-warning-border`, solid buttons `bg-success text-success-foreground`, and icons `text-destructive`.

`motion.css` holds the motion tokens. The `linear()` strings below were computed for this report by simulating each spring at 240Hz with liquid-gooey's settle criterion and sampling 31 points; regenerate them only if a spring changes, and keep the physics in the comment.

```css
@theme {
  --ease-out: cubic-bezier(0.22, 1, 0.36, 1);
  --ease-in-out: cubic-bezier(0.65, 0, 0.35, 1);
  --ease-in: cubic-bezier(0.4, 0, 1, 1);
  /* snappy: k480 c34 m1, ~400ms */
  --ease-spring-snappy: linear(0, 0.045, 0.135, 0.288, 0.407, 0.521, 0.624, 0.713, 0.81, 0.867, 0.911, 0.945, 0.97, 0.992, 1.003, 1.009, 1.012, 1.014, 1.014, 1.013, 1.011, 1.009, 1.008, 1.006, 1.004, 1.003, 1.002, 1.002, 1.001, 1.001, 1);
  /* settle: k700 c47.6 m1, ~300ms */
  --ease-spring-settle: linear(0, 0.034, 0.137, 0.222, 0.31, 0.439, 0.518, 0.623, 0.683, 0.736, 0.801, 0.837, 0.867, 0.903, 0.922, 0.944, 0.955, 0.965, 0.976, 0.981, 0.985, 0.99, 0.993, 0.994, 0.996, 0.997, 0.998, 0.999, 0.999, 1, 1);
  /* signature: k380 c31.2 m1, ~450ms */
  --ease-spring-signature: linear(0, 0.057, 0.14, 0.273, 0.377, 0.511, 0.601, 0.705, 0.791, 0.842, 0.897, 0.928, 0.959, 0.976, 0.991, 1.001, 1.005, 1.009, 1.009, 1.01, 1.009, 1.008, 1.007, 1.006, 1.004, 1.003, 1.003, 1.002, 1.001, 1.001, 1);
}
:root {
  --duration-instant: 50ms; --duration-fast: 120ms; --duration-base: 200ms;
  --duration-slow: 320ms;   --duration-showcase: 700ms;
  --duration-spring-snappy: 400ms; --duration-spring-settle: 300ms; --duration-spring-signature: 450ms;
}
@media (prefers-reduced-motion: reduce) {
  [data-slot$="-content"] {   /* tw-animate's --tw-enter-* do not inherit: target popups directly */
    --tw-enter-scale: 1; --tw-exit-scale: 1;
    --tw-enter-translate-x: 0; --tw-enter-translate-y: 0;
    --tw-exit-translate-x: 0;  --tw-exit-translate-y: 0;
  }
  ::view-transition-group(*) { animation-duration: 0s; }
}
```

`slots.css` is the only place that reaches into shadcn's generated classes, and it is **deliberately unlayered**, because unlayered styles beat every cascade layer ([MDN: @layer](https://developer.mozilla.org/en-US/docs/Web/CSS/@layer)) and therefore beat base-nova's `duration-100` and `outline-none` utilities. tw-animate's `animate-in` reads `var(--tw-animation-duration, var(--tw-duration, .15s))` and `var(--tw-ease, ease)` from the element (verified in the installed `tw-animate-css` 1.5.0), so setting those custom properties retunes every popup without editing a component. The cost is that a per-instance `className="duration-300"` on these slots silently loses, so the file must stay short, every rule commented, and re-checked in DevTools after each `npx shadcn add`, since slot names are not a documented stable API.

```css
/* Unlayered on purpose: beats @layer utilities. Keep short; comment every rule. */
:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px; }   /* WCAG 1.4.11 / 2.4.7 */
[data-slot="dropdown-menu-content"], [data-slot="select-content"], [data-slot="tooltip-content"] {
  --tw-duration: var(--duration-fast); --tw-ease: var(--ease-out);
}
[data-slot="dialog-content"], [data-slot="sheet-content"], [data-slot="alert-dialog-content"] {
  --tw-duration: var(--duration-base); --tw-ease: var(--ease-out);
}
[data-slot$="-content"][data-closed] { --tw-ease: var(--ease-in); }
[data-slot="table-cell"] { font-variant-numeric: tabular-nums; }
```

Dialogs deliberately use `--ease-out` rather than a spring, so nothing bounces near an AlertDialog's destructive button; springs are applied in our own wrappers (the indicator, the copy morph) where they are wanted. In `app.css`'s base layer, `outline-ring/50` becomes `outline-ring`. Wrapper components in `components/` are the second customisation tier: `cn()` merges their classes through tailwind-merge, so a wrapper's choices override base-nova's cleanly. A private shadcn registry of forked components is heavier and not justified yet.

The components the patterns need but the repo lacks (`sonner`, `command`, `tabs`, `chart`, `switch`, `progress`, `popover`) are added with `npx shadcn@latest add <name>` when their first page is built, not before.

## WCAG 2.2 AA is the bar, and the current theme misses it twice

The European Accessibility Act has applied since 28 June 2025; its harmonised standard EN 301 549 v3.2.1 references WCAG 2.1 AA, and an update aligned with WCAG 2.2 has been reported but not confirmed in the Official Journal ([Level Access](https://www.levelaccess.com/topics/laws-and-standards/european-union/european-accessibility-act)). Sources disagree on whether a B2B developer platform is in scope: iubenda says closed B2B SaaS is generally outside it ([iubenda](https://www.iubenda.com/en/help/181280-european-accessibility-act-b2b-guide)), while others argue public-sector and enterprise contexts still carry obligations ([Karl Groves](https://karlgroves.com/the-european-accessibility-act-and-b2b-software-what-internal-platforms-must-comply-with/)). Because self-serve card top-ups are open to sole traders and EU procurement routinely asks for EN 301 549 conformance reports, **WCAG 2.2 AA is the defensible target**; this is not legal advice.

The current theme fails two criteria outright. **1.4.3 Contrast (Minimum)**: light `--muted-foreground` `oklch(0.556 0 0)` on `--muted` `oklch(0.97 0 0)` measures about 4.35:1 against the required 4.5:1 ([WCAG 2.2](https://www.w3.org/TR/WCAG22/)); the new `oklch(0.51 0.014 265)` measures 5.19:1. **1.4.11 Non-text Contrast and 2.4.7 Focus Visible**: the focus indicator is drawn at 50% alpha (`ring-ring/50` in base-nova components and `outline-ring/50` in `app.css`), giving about 1.5:1 in light mode with the current grey ring and still only 1.9:1 with the new blue one, and the current light ring fails 3:1 even when solid (2.59:1). The fix is the unlayered 2px solid `:focus-visible` outline at full `--ring` opacity with a 2px offset, which reaches 4.07:1 light and 6.62:1 dark; an outline also survives Windows forced-colours mode, where box-shadow rings disappear. WCAG's own guidance calls a solid outline at least 2px thick "the easiest and most common way" to meet the AAA Focus Appearance criterion ([W3C Understanding 2.4.13](https://www.w3.org/WAI/WCAG22/Understanding/focus-appearance.html)), so this goes beyond AA at no extra cost.

Several further requirements need attention as pages are built. Input borders at 1.48:1 are acceptable under 1.4.11 only where a visible label identifies the field; unlabelled search boxes, inline table filters, checkbox and radio outlines and switch tracks must use `--border-strong` at 3.37:1 light and 3.24:1 dark ([W3C Understanding 1.4.11](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)). **2.5.8 Target Size (Minimum)** requires 24×24px unless spacing gives each smaller target a clear 24px circle ([W3C Understanding 2.5.8](https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html)); base-nova's smallest `xs` and `icon-xs` sizes are exactly 24px and pass, but anything smaller, such as a dialog close icon or a dense row action, needs a larger hit area or spacing. **2.4.11 Focus Not Obscured** means the sticky top bar and toasts must not hide a focused row; `scroll-padding-top` set to the header height on `html` handles it natively. **1.4.10 Reflow** allows data tables to scroll horizontally but requires the chrome to reflow at 320px, which the existing mobile sidebar sheet does. **1.4.12 Text Spacing** argues against fixed heights on multi-line containers. **1.4.13** requires tooltips to be dismissible, hoverable and persistent, which Base UI's tooltip should be checked against. **3.3.8 Accessible Authentication** requires that login and verification fields allow paste and password managers (`autocomplete="current-password"` and `one-time-code`) and rules out text or maths CAPTCHAs ([W3C Understanding 3.3.8](https://www.w3.org/WAI/WCAG22/Understanding/accessible-authentication-minimum.html)). Status meaning must always come from icon and label, as the CVD results above require, and dark `--muted-foreground` (APCA Lc about −56) is reserved for metadata rather than body copy. Copy buttons announce "Copied" through a polite live region, as Fluent 2 recommends conveying animated information through ARIA live regions too ([Fluent 2 motion](https://fluent2.microsoft.design/motion)). Motion obligations (reduced motion, no auto-playing loops over five seconds) are covered in the motion section.

The contrast checks that produced these numbers lived in a temporary script. A small committed version, run from `make check`, would stop a later token change from quietly reintroducing a failure.

### Phased rollout

| Phase | Scope | Done when |
|---|---|---|
| 1. Tokens and fixes | New `:root`/`.dark` values, `tokens.css`, `--radius: 0.5rem`, focus outline and `outline-ring` fix, `color-scheme`, `disableTransitionOnChange`, dark `html` background in `app.html`, self-hosted Geist via Fontsource, bunny.net links and CSP allowance removed, colour rules added to AGENTS.md's Frontend section | Both AA failures gone in light and dark; `npm run check` and `make check` pass; contrast check committed |
| 2. Motion foundation | `motion.css`, `slots.css`, reduced-motion rules, Inertia view-transition cross-fade on `<main>` after testing it does not fire on polling reloads | Popups use the ladder; reduced motion removes all spatial movement |
| 3. Pattern components | `status-badge`, `copy-button`, `code-block`, key-reveal dialog on the existing API keys page, `sonner` for flash messages, ⌘K `command` palette from `lib/nav.ts`, `lib/money.ts` with its first billing code | Keys flow matches the reveal/copy/revoke spec; every status rendered through one component |
| 4. Data pages | Activity table with non-modal sheet, filters in the URL and Live polling; Security view; catalog list with filter rail; `chart` with the five-slot palette and status-coloured histograms | Rows 32 to 36px, tabular numbers, no motion on poll refresh |
| 5. Signature moments | liquid-gooey pinned behind `components/liquid.tsx`: sidebar indicator (`Move`, snappy), plus-menu (`Morph`, smooth), copy-key and onboarding `signature` moments | Profiled in Chrome at 4× CPU throttle and in Safari, no frames over 16ms, idle CPU near zero, reduced motion snaps |

## Conclusion

The most important design decision here is subtractive. A developer platform that holds money, keys and security verdicts earns trust by making colour, motion and emphasis scarce, so that when something turns red, moves or springs, it means something. That reframes the request for gooey, morphing motion: the effect is worth adopting precisely because it is fenced into half a dozen low-frequency moments, while the surfaces users stare at all day (Activity, billing, guard settings) stay still and exact. The same logic explains why the system is mostly configuration rather than components: shadcn base-nova and Base UI already supply structure and accessibility primitives, and the real gaps were a status vocabulary, honest money formatting, a focus ring people can see, and a motion budget.

Two uncertainties should shape the next steps. None of the colour or motion values has yet been judged by eye in the running dashboard, on Safari or on a 120Hz screen, so Phases 1 and 2 should end with a visual review before anything is frozen; the numbers guarantee accessibility, not taste. And liquid-gooey is a single-maintainer 0.x package whose most important claims about WebKit come from its author alone, which is exactly why it enters last, behind one wrapper, as a removable enhancement rather than a foundation.
