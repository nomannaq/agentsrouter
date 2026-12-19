# Design systems behind developer-platform dashboards (as of Dec 2026)

Scope note: research done 2026-12-19 with about 20 web calls. Official docs were used wherever they exist (Vercel Geist, Radix, Primer, Stripe Apps, Supabase, Clerk, Linear blog, Resend design.md). Raycast, PlanetScale, Stripe's own dashboard typography and Railway have **no official public design-system docs** that I could find. Anything about them comes from third-party "DESIGN.md" reconstructions and is labelled **secondary**. Values marked *(not published)* were looked for and not found; nothing below was filled in from memory.

## Q1. Per-company design systems: principles, type, mono, neutrals, accent, radius, elevation, density, dark mode

### Takeaway
The best-documented systems (Geist, Radix, Primer) share the same skeleton: a **numbered neutral scale where each step has a job** (backgrounds, then borders, then text), a few **semantic status hues** built on the same step logic, **one accent**, and type tokens named by **role and size** (`label-14`, `body-size-medium`) rather than by h1 to h6. The product dashboards (Linear, Resend, Stripe) add restraint on top: colour only for state, quieter chrome, and fewer borders.

### Cited Findings

**Vercel Geist: colour**
- Scales: backgrounds, gray, gray-alpha, blue, red, amber, green, teal, purple, pink. Every scale except backgrounds has 10 steps, 100 to 1000 — [Geist Colors](https://vercel.com/geist/colors)
- Each step has a fixed job: **100** "Default background", **200** "Hover background", **300** "Active background", **400** "Default border", **500** "Hover border", **600** "Active border", **700** "High contrast background", **800** "Hover high contrast background", **900** "Secondary text and icons", **1000** "Primary text and icons" — [Geist Colors](https://vercel.com/geist/colors)
- Backgrounds: `--ds-background-100` ("Default element background") and `--ds-background-200` ("Secondary background"). Use Background 1 in most cases, especially under coloured elements, and Background 2 sparingly for subtle differentiation — [Geist Colors](https://vercel.com/geist/colors)
- A `gray-alpha` scale sits next to the solid gray, so translucent neutrals can be placed over any surface — [Geist Colors](https://vercel.com/geist/colors)

**Vercel Geist: typography**
- Classes are named by role and size and "pre-set a combination of `font-size`, `line-height`, `letter-spacing`, and `font-weight`". The roles are:
  - Heading: `text-heading-72/64/56/48/40/32/24/20/16/14`
  - Button: `text-button-16/14/12`. 14 is the default; 12 is "only used when a tiny button is placed inside an input field".
  - Label, for single lines: `text-label-20/18/16/14/13/12`
  - Copy, for multi-line text: `text-copy-24/20/18/16/14/13`

  — [Geist Typography](https://vercel.com/geist/typography)
- Usage notes:
  - `text-label-14` is the "Most common text style of all. Used in many menus."
  - `text-copy-14` is the "Most commonly used text style."
  - `text-copy-13` is "For secondary text and views where space is a premium."
  - `text-label-12` is "for tertiary level text in busy views".

  — [Geist Typography](https://vercel.com/geist/typography)
- Monospace:
  - Mono variants exist for `text-label-14-mono`, `text-label-13-mono`, `text-label-12-mono` and `text-copy-13-mono`.
  - `text-label-13-mono` is "Used to pair with Label 14, as the smaller mono size looks better in that pairing." In other words, mono runs **one size smaller** than the sans it sits next to.
  - `text-copy-13-mono` is for "inline code mentions".

  — [Geist Typography](https://vercel.com/geist/typography)
- Tabular figures: `text-label-13` says "Tabular is used when conveying numbers for consistent spacing." — [Geist Typography](https://vercel.com/geist/typography)
- Weight: there is no separate bold token. Emphasis comes from a "Strong" modifier applied by nesting `<strong>` inside the class, and headings have a "Subtle" variant. The page does not publish numeric sizes, line heights or weights — [Geist Typography](https://vercel.com/geist/typography)

**Radix Colors and Radix Themes**
- 12-step scale semantics — [Radix: Understanding the scale](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale):
  - **1** App background
  - **2** Subtle background: cards, code blocks, sidebars, striped tables
  - **3** Component background, normal state (or the hover state of a component that is transparent by default)
  - **4** Hovered UI element background
  - **5** Pressed or selected UI element background
  - **6** Subtle borders on non-interactive elements: sidebars, headers, cards, alerts, separators
  - **7** Subtle borders on interactive components
  - **8** Stronger borders on interactive components, and focus rings
  - **9** Solid backgrounds, the purest step with the highest chroma
  - **10** Hovered solid background
  - **11** Low-contrast text, Lc 60 APCA on step 2
  - **12** High-contrast text, Lc 90 APCA on step 2
- Most step-9 colours take white text. Sky, Mint, Lime, Yellow and Amber take dark text on steps 9 and 10 — [Radix scale](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)
- Dark mode: white app background in light mode, step 1 or 2 of a gray scale in dark mode, through a mutable `AppBg` alias that maps to a different colour per mode — [Radix scale](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)
- Radix Themes type scale, sizes 1 to 9:

  | Size | Font size | Line height | Letter spacing |
  |---|---|---|---|
  | 1 | 12px | 16px | 0.0025em |
  | 2 | 14px | 20px | 0 |
  | 3 | 16px | 24px | 0 |
  | 4 | 18px | 26px | -0.0025em |
  | 5 | 20px | 28px | -0.005em |
  | 6 | 24px | 30px | -0.00625em |
  | 7 | 28px | 36px | -0.0075em |
  | 8 | 35px | 40px | -0.01em |
  | 9 | 60px | 60px | -0.025em |

  Letter spacing tightens as size grows — [Radix Themes Typography](https://www.radix-ui.com/themes/docs/theme/typography)
- Radix Themes weights: `--font-weight-light` 300, `--font-weight-regular` 400, `--font-weight-medium` 500, `--font-weight-bold` 700 — [Radix Themes Typography](https://www.radix-ui.com/themes/docs/theme/typography)
- Radix Themes font families: default `-apple-system, BlinkMacSystemFont…`; code `--code-font-family` 'Menlo', 'Consolas (Custom)', 'Bitstream Vera Sans Mono', monospace — [Radix Themes Typography](https://www.radix-ui.com/themes/docs/theme/typography)
- Radix Themes radius: tokens `--radius-1` to `--radius-6`, `--radius-full`, `--radius-thumb`, all driven by `--radius-factor`. Theme options are `none | small | medium | large | full`. Numeric values *(not published on that page)* — [Radix Themes Radius](https://www.radix-ui.com/themes/docs/theme/radius)

**GitHub Primer**
- Three token tiers — [Primer colour usage](https://primer.style/product/getting-started/foundations/color-usage):
  - **Base**, e.g. `color-scale-pink-5`. "Only to be used as a reference"; "should never be used directly in code or design". Base tokens don't respect colour modes.
  - **Functional**, e.g. `bgColor-default`, `bgColor-muted`, `fgColor-default`, `fgColor-onEmphasis`, `borderColor-accent-emphasis`. These respect colour modes.
  - **Component/pattern**, e.g. `focus-outlineColor`, `control-borderColor-danger`. These "are limited and functional tokens are preferred".
- Colour roles: `accent`, `success`, `attention`, `danger`, `open`, `closed`, `done`, `sponsors`. Each has fg, bg and border variants in `muted` and `emphasis` flavours. Emphasis backgrounds are "always combined with `fgColor-onEmphasis`" — [Primer colour usage](https://primer.style/product/getting-started/foundations/color-usage)
- Neutral scale 0 to 13 — [Primer colour usage](https://primer.style/product/getting-started/foundations/color-usage):
  - Steps 0 to 5 are backgrounds, 7 and 8 borders, 9 and 10 text and icons.
  - Light and dark scales run in opposite directions.
  - Step 8 is the minimum contrast for interactive control borders against `bgColor-muted`.
  - The system "supports both color modes across nine themes". High-contrast themes target at least 7:1.
- Typography tokens — [Primer typography primitives](https://primer.style/product/primitives/typography):
  - `--text-body-size-medium` 0.875rem (14px), line height 1.5
  - `--text-body-size-small` 0.75rem
  - `--text-body-size-large` 1rem
  - `--text-caption-size` 0.75rem, line height 1.25
  - `--text-title-size-large` 2rem, medium 1.25rem, small 1rem; title weight 600
  - `--text-display-size` 2.5rem, weight 500
  - `--text-codeBlock-size` 0.8125rem (13px), line height 1.5
  - `--text-codeInline-size` 0.9285em
- Weights: `--base-text-weight-normal` 400, `medium` 500, `semibold` 600. There is **no 700 token**: Primer tops out at semibold — [Primer typography primitives](https://primer.style/product/primitives/typography)
- Font stacks: sans `'Mona Sans VF', -apple-system, BlinkMacSystemFont…`; mono `--fontStack-monospace` `ui-monospace, SFMono-Regular, SF Mono, Menlo, Consolas, Liberation Mono, monospace` — [Primer typography primitives](https://primer.style/product/primitives/typography)
- Typography rules — [Primer typography foundations](https://primer.style/product/getting-started/foundations/typography):
  - "Refrain from utilizing color as a primary method of emphasis."
  - "Don't use arbitrary weight number values".
  - Use rem units.
  - Line heights are unitless and align to a 4px grid.
  - Keep lines to about 80 characters.

**Stripe (Stripe Apps UI toolkit; the dashboard's own system is not public)**
- Custom styling is "intentionally limited… we limit the colors you can use for each element because color contrast is an important aspect of accessible UI." The only free brand colour is the app indicator bar (`brandColor`, `brandIcon`) — [Stripe Apps: Design](https://docs.stripe.com/stripe-apps/design)
- Page archetypes: `OverviewPage` (metrics, charts, modules), `ListPage` (sortable records), `DetailPage` (single record with breadcrumbs), plus `FocusView` (a modal-like task view with a backdrop) and `SettingsView`. Stripe's guidance: build with these patterns "to keep your app consistent with the rest of the Dashboard" — [Stripe Apps: Design](https://docs.stripe.com/stripe-apps/design)
- Spacing tokens: `xxsmall` 2px, `xsmall` 4px, `small` 8px, `medium` 16px, `large` 24px, `xlarge` 32px, `xxlarge` 48px — [Stripe Apps: Style](https://docs.stripe.com/stripe-apps/style)
- Style tokens — [Stripe Apps: Style](https://docs.stripe.com/stripe-apps/style):
  - Borders use a custom `keyline` property (e.g. `keyline: 'neutral'`).
  - Backgrounds use tokens such as `container`.
  - Text uses tokens such as `primary` and `success`.
  - Fonts are a fixed set accessed through `font: 'heading'`; "you can't choose arbitrary font faces".
  - Layout is "stacks" (`stack: 'x' | 'y' | 'z'`, `gap`, `distribute`).
  - The full colour and font token lists render as tables that the fetch did not capture.
- Stripe's dashboard font: third-party reconstructions name Söhne (`sohne-var`) with weights 300 to 400. **Secondary, unverified** — [open-design.ai Stripe](https://open-design.ai/plugins/design-system-stripe/); [shadcn.io Stripe](https://www.shadcn.io/design/stripe)

**Linear**
- 2024 redesign (March 28, 2024; Karri Saarinen and others) — [Linear: How we redesigned the Linear UI](https://linear.app/now/how-we-redesigned-the-linear-ui):
  - Themes were rebuilt in **LCH** instead of HSL because LCH is perceptually uniform.
  - Each theme is now **three variables (base colour, accent colour, contrast)** instead of 98.
  - The contrast variable enables high-contrast themes.
  - LCH drives surface elevation (background, panels, dialogs, modals).
  - Headings use **Inter Display**; body text uses Inter.
  - Light and dark share one generation system.
  - Density of navigation was increased.
- 2026 refresh, "A calmer interface for a product in motion" (March 12, 2026; Charlie Aufmann and Maxime Heckel) — [Linear: Behind the latest design refresh](https://linear.app/now/behind-the-latest-design-refresh):
  - Principles: **"Don't compete for attention you haven't earned"** and **"Structure should be felt not seen"**.
  - The sidebar is dimmed "a few notches" so the main content wins.
  - Separators were reduced, edges rounded and contrast softened.
  - Icons were reduced and scaled down; coloured team-icon backgrounds were removed.
  - Gray moved from cool blue-leaning to a warmer, less saturated gray, with a warning that too warm "looks muddy".
  - Density was kept "without it feeling overwhelming". No numeric values were published.
- Changelog for the same refresh: [Linear changelog 2026-03-12](https://linear.app/changelog/2026-03-12-ui-refresh)

**Supabase**
- Token families — [Supabase design system: colour usage](https://supabase.com/design-system/docs/color-usage):
  - Text: `text-foreground`, `-light`, `-lighter`, `-muted`, `-contrast`, `-destructive`, `-warning`, `-primary`
  - Backgrounds: `bg`, `bg-200`, `bg-alternative`, `bg-surface-75` to `bg-surface-400`, `bg-overlay`, `bg-control`, `bg-dash-sidebar`, `bg-dash-canvas`, `bg-studio`
  - Borders: `border`, `border-muted`, `border-secondary`, `border-control`, `border-strong`, `border-stronger`, `border-button`, `border-button-hover`
  - Focus: `ring-ring`
- Surface layering — [Supabase colour usage](https://supabase.com/design-system/docs/color-usage):
  - Studio's app background is `bg-studio`, and panels step up through `bg-surface-100/200/300`.
  - Grid headers use `bg-surface-200`; rows use `bg-200`.
  - Empty grid space uses `bg-alternative` with `border-stronger`.
- Primary vs brand — [Supabase colour usage](https://supabase.com/design-system/docs/color-usage):
  - **Primary** follows a `--primary-hue` variable. **Brand** (the canonical Supabase green) is fixed and used "only where … required".
  - Use accent text colours (`text-destructive`, `text-warning`) "sparingly".
  - Dark-mode `primary-solid` is made deeper "so buttons don't read as lime".
  - The doc itself flags dark `brand-200` as "bad". The system is admitted to be a work in progress.

**Clerk (themeable auth components, not a full dashboard system)**
- Appearance variables: `colorPrimary`, `colorPrimaryForeground`, `colorBackground`, `colorForeground`, `colorMuted`, `colorMutedForeground`, `colorNeutral`, `colorBorder`, `colorInput`, `colorInputForeground`, `colorRing`, `colorShadow`, `colorDanger`, `colorSuccess`, `colorWarning`, `colorModalBackdrop`, `colorShimmer`, `fontFamily`, `fontFamilyButtons`, `fontFamilyMono`, `fontSize`, `fontWeight`, `spacing`, `borderRadius` — [Clerk appearance variables](https://clerk.com/docs/react/guides/customizing-clerk/appearance-prop/variables.md)
- Defaults — [Clerk appearance variables](https://clerk.com/docs/react/guides/customizing-clerk/appearance-prop/variables.md):
  - `borderRadius` **0.375rem (6px)**
  - `fontSize` **0.8125rem (13px)**
  - `fontWeight` {normal 400, medium 500, semibold 600, bold 700}
  - `spacing` 1rem
  - `fontFamilyMono` `ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace`
- Derived shades: `colorNeutral` generates all neutral shades (borders, hovers, dropdown options), and Clerk uses modern CSS "to automatically generate color variations from your base colors". The names were renamed to shadcn-style names (`colorForeground`, `colorMutedForeground`) in a deprecation dated 2025-07-15 — [Clerk appearance variables](https://clerk.com/docs/react/guides/customizing-clerk/appearance-prop/variables.md)

**Resend (official design.md)**
- Principles: "Dark-first design philosophy", "Sharp contrast between black and light", "Precision and focus over decoration", "**Accent colours communicate state, not style**", "Simple, stable, intentional forms" — [Resend design.md](https://resend.com/design.md)
- Fonts: Domaine Display Narrow for display only ("never in product UI"), Favorit for headings, Inter for body, **CommitMono for code**. "Never use monospace for titles or body copy." Use sentence case everywhere — [Resend design.md](https://resend.com/design.md)
- Body scale: large 18/28, medium 16/24 (Regular/Medium/Semi Bold), small 14/20, code CommitMono 14/20 — [Resend design.md](https://resend.com/design.md)
- Colour: core `#000000` and `#FDFDFD`. Semantic scales use **translucent backgrounds**: Gray `#16171AEB`/`#FDFEFFA6`, Red `#FF173F2D`/`#FF9592` (critical, irreversible), Amber `#FA820022`/`#FFCA16` (caution, pending), Green `#22FF991E`/`#46FEA5D4` (success), Blue `#0077FF3A`/`#70B8FF` (interactive, informational). Borders are white-alpha gradients (`rgba(255,255,255,0.10)` to `0.05`) — [Resend design.md](https://resend.com/design.md)
- Resend added a light mode to the dashboard "primarily for accessibility purposes"; dark stays the default — [Resend: Introducing Light Mode](https://www.resend.com/blog/introducing-light-mode); rebrand context in [Resend: Rebranding Resend](https://resend.com/blog/rebranding-resend)

**Raycast (secondary sources only)**
- Described as **dark-only**: near-black canvas (~`#07080a`) with a stepped surface ladder for elevation, **not drop shadows**. Inter with `ss03` enabled; JetBrains Mono for code and keycaps; white as the main CTA colour; saturated hues kept for illustration. Accent blue `#57C1FF` and Raycast Red `#FF6363` are reported. These are third-party reconstructions that disclaim accuracy — [open-design.ai Raycast](https://open-design.ai/systems/raycast/); [shadcn.io Raycast](https://www.shadcn.io/design/raycast); [webdesignhot Raycast](https://www.webdesignhot.com/design.md/raycast/)

**PlanetScale (secondary only)**
- The marketing site is reported as set almost entirely in a **system monospace stack** on near-black, with a red accent. Light mode exists for docs, blog, changelog and the app. A designer interview mentions a "text-heavy visual style" and notes that "monospace text is wider which makes having a sidebar tricky". A Hacker News thread was split on whether it works — [webdesignhot PlanetScale](https://www.webdesignhot.com/design.md/planetscale/); [Jason Long interview](https://anthonyhobday.com/sideprojects/interviews/jason-long); [HN thread](https://hn-reader-qhungg289.vercel.app/story/46276378)
- An npm package `@planetscale/core` describes itself as "PlanetScale Core: Design System". Not inspected — [npm @planetscale/core](https://npmjs.com/package/@planetscale/core)

### Inferences
- **Weights:** Primer and Clerk default to 400/500/600, and Primer publishes no 700. Geist hides weight behind "Strong". Radix publishes 700, but its components mostly use 500. Resend forbids faking bold. Linear relies on Inter Display rather than heavier weights. Pattern: product UI tops out at **semibold (600)** and uses medium (500) for labels; bold is effectively avoided.
- **Body size:** Clerk's 13px default, Geist's `label-14`/`copy-13`, Primer's 14px and 13px code, and Radix's size 2 (14/20) put the dense-dashboard sweet spot at **13 to 14px body, 12px tertiary, 13px mono**.
- **Mono pairing:** mono is one step smaller than the sans beside it (Geist says so explicitly; Primer's 13px code against 14px body matches). Mono is reserved for code, IDs and keys, never titles or body (Resend says so explicitly). PlanetScale's all-mono look is the outlier and draws mixed reactions.
- **Elevation:** Raycast (secondary), Linear's LCH elevation, Supabase's `bg-surface-*` and Radix steps 1 to 2 all express elevation mainly through **surface-lightness steps plus hairline borders**, not shadows, especially in dark mode. Linear's 2026 refresh goes further and removes borders where spacing suffices.

### Gaps
- Geist numeric sizes, weights and line heights are not published on the docs page. Fonts (Geist Sans and Geist Mono) are not named there either. Radius and shadow tokens were not fetched.
- Radix numeric radius values, the gray-flavour pairing guidance (gray/mauve/slate/sage/olive/sand) and the alpha scales were not captured; they are on other Radix pages.
- Stripe dashboard internal tokens (said to be called "Sail") have no official public source. Stripe Apps colour and font token tables did not render in the fetch.
- **Railway:** no official design-system docs found. Not researched further within the call budget.
- Table and log row heights: no system publishes them as tokens. Primer, Stripe and Geist give no px row heights.

## Q2. Common patterns, deliberate differences, and fit for a data-heavy, trust-sensitive B2B dev tool

### Takeaway
There is strong convergence on step-based neutrals, a single accent, semantic status colours, 13 to 14px type at 400 to 600 weight, mono for machine strings, and borders or surface steps instead of shadows. The deliberate differences are in **dark-first vs light-first**, **how much the brand colour shows**, and **how much structure (borders) is visible**. For money and security, Stripe's restraint (limited colour, fixed archetypes) and Primer/Resend's "colour = state" rule are the most relevant.

### Cited Findings
- **Colour means state, not decoration:**
  - Resend: "Accent colours communicate state, not style" — [Resend design.md](https://resend.com/design.md)
  - Primer: "Refrain from utilizing color as a primary method of emphasis" — [Primer typography](https://primer.style/product/getting-started/foundations/typography)
  - Supabase: use accent text colours "sparingly" — [Supabase colour usage](https://supabase.com/design-system/docs/color-usage)
  - Stripe limits colour per element for contrast — [Stripe Apps design](https://docs.stripe.com/stripe-apps/design)
- **Status-role vocabulary:**
  - Primer: accent, success, attention, danger, done — [Primer](https://primer.style/product/getting-started/foundations/color-usage)
  - Resend: gray, red = critical/irreversible, amber = caution/pending, green = success, blue = interactive/informational — [Resend design.md](https://resend.com/design.md)
  - Geist: blue, red, amber, green, plus teal, purple, pink — [Geist Colors](https://vercel.com/geist/colors)
- **Single accent, separate from brand:**
  - Supabase separates `primary` (themable hue) from `brand` (fixed green, used only when required) — [Supabase](https://supabase.com/design-system/docs/color-usage)
  - Linear exposes one accent variable — [Linear 2024](https://linear.app/now/how-we-redesigned-the-linear-ui)
  - Raycast reportedly uses white as the CTA colour (secondary) — [open-design.ai Raycast](https://open-design.ai/systems/raycast/)
- **Dark-first vs both:**
  - Resend is dark-first, and light mode was added for accessibility — [Resend light mode](https://www.resend.com/blog/introducing-light-mode)
  - Raycast is reportedly dark-only (secondary)
  - Linear generates light and dark from one system — [Linear 2024](https://linear.app/now/how-we-redesigned-the-linear-ui)
  - Primer runs nine themes across two modes, with mirrored neutral scales — [Primer](https://primer.style/product/getting-started/foundations/color-usage)
  - Radix swaps an `AppBg` alias per mode — [Radix](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)
- **Visible vs felt structure:**
  - Linear 2026 removes separators: "Structure should be felt not seen" — [Linear 2026](https://linear.app/now/behind-the-latest-design-refresh)
  - Supabase leans on explicit borders (`border-strong`/`border-stronger` around data grids) — [Supabase](https://supabase.com/design-system/docs/color-usage)
  - Stripe uses `keyline` borders as its main container device — [Stripe Apps style](https://docs.stripe.com/stripe-apps/style)
- **Chrome recedes, content leads:** Linear dims the sidebar "a few notches" and follows "Don't compete for attention you haven't earned" — [Linear 2026](https://linear.app/now/behind-the-latest-design-refresh)
- **Fixed page archetypes:** Stripe's Overview, List, Detail, Focus and Settings views map directly onto agentsrouter's pages — [Stripe Apps design](https://docs.stripe.com/stripe-apps/design)
- **Accessibility built into the scale:**
  - Radix ties steps 11 and 12 to APCA Lc 60 and 90 — [Radix](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)
  - Primer's high-contrast themes target 7:1, and step 8 is the minimum for control borders — [Primer](https://primer.style/product/getting-started/foundations/color-usage)
  - Linear has a contrast variable — [Linear 2024](https://linear.app/now/how-we-redesigned-the-linear-ui)

### Inferences
- For agentsrouter, the page set (overview, catalog, keys, activity, security, billing, members, audit, settings) maps cleanly onto Stripe's **Overview / List / Detail / Focus / Settings** archetypes. Activity, audit and keys are List pages; one call or one key is a Detail page; creating a key or topping up is a Focus flow.
- Trust-sensitive content (money, blocked calls, revoked keys) benefits from the **Resend/Primer rule: colour reserved for state**. Concretely: red only for blocked or irreversible (block action, revoke key), amber for pending or flagged (`annotate`/`redact` guard actions, low balance), green for settled or success, and blue or the single accent for interactive elements.
- Mono should be used for: API key prefixes (`ar_live_…`), request IDs, JSON paths of guard findings, and amounts in tables (or tabular-nums sans, per Geist `label-13`).
- The repo's current stack is shadcn/ui on Base UI with "base-nova" tokens (per project memory). It is closest to the **Clerk/shadcn naming** (`background`, `foreground`, `muted`, `muted-foreground`, `primary`, `border`, `ring`). The step semantics above (Radix 1 to 12 / Geist 100 to 1000) can sit underneath that naming as the base tier, in Primer's base-to-functional pattern, without re-styling `ui/` components.
- Dark-first suits dev-tool expectations (Resend, Raycast, PlanetScale). EU organisational buyers, finance users and accessibility concerns (Resend's own reason for adding light mode) argue for **shipping both modes generated from one system** (Linear, Radix), not dark-only.

### Gaps
- No published evidence on how these companies tested density or trust choices with users (no research data, only rationale).
- No official numbers for log or table row heights. Any recommendation, such as 32 to 36px rows at 13px, would be inference.

## Q3. Published token structures (names and organisation)

### Takeaway
Three token architectures are well documented:
- **Step-indexed scales with fixed per-step semantics**: Geist 100 to 1000, Radix 1 to 12, Primer neutral 0 to 13.
- **Tiered base → functional → component tokens**: Primer.
- **A few seed variables that generate everything**: Linear (base, accent, contrast in LCH) and Clerk (`colorNeutral`, `colorPrimary`).

### Cited Findings
- Geist: `--ds-background-100/200`, plus `gray`, `gray-alpha`, `blue`, `red`, `amber`, `green`, `teal`, `purple`, `pink` at 100 to 1000. The step → role mapping is in Q1. Type classes follow `text-{role}-{size}[-mono]` — [Geist Colors](https://vercel.com/geist/colors); [Geist Typography](https://vercel.com/geist/typography)
- Radix: 12 steps per hue, with semantic roles per step (Q1). Theme tokens `--font-weight-*`, `--radius-1..6`, `--radius-factor`, `--code-font-family`, `--default-font-family` — [Radix scale](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale); [Radix typography](https://www.radix-ui.com/themes/docs/theme/typography); [Radix radius](https://www.radix-ui.com/themes/docs/theme/radius)
- Primer: `{property}-{role}-{variant}` such as `bgColor-danger-emphasis`, `fgColor-onEmphasis` and `borderColor-accent-emphasis`; component tokens such as `control-borderColor-danger` and `focus-outlineColor`; type tokens `--text-{role}-{property}-{size}` such as `--text-body-size-medium` and `--text-title-lineHeight-large` — [Primer colour](https://primer.style/product/getting-started/foundations/color-usage); [Primer typography](https://primer.style/product/primitives/typography)
- Supabase: Tailwind-utility tokens `bg-surface-{75..400}`, `border-{muted|strong|stronger|control}`, `text-foreground-{light|lighter|muted}`, `bg-primary{-solid|-bright}`, `bg-brand-default` — [Supabase](https://supabase.com/design-system/docs/color-usage)
- Stripe Apps: t-shirt tokens (`xxsmall`…`xxlarge` = 2/4/8/16/24/32/48px), `keyline`, `font: 'heading'`, `backgroundColor: 'container'`, exposed through TypeScript for autocomplete — [Stripe Apps style](https://docs.stripe.com/stripe-apps/style)
- Clerk: shadcn-aligned seed variables (`colorPrimary`, `colorForeground`, `colorMuted`, `colorMutedForeground`, `colorRing`, `colorNeutral`), with derived shades — [Clerk variables](https://clerk.com/docs/react/guides/customizing-clerk/appearance-prop/variables.md)
- Linear: three theme inputs (base, accent, contrast) generated in LCH; 98 explicit variables were replaced — [Linear 2024](https://linear.app/now/how-we-redesigned-the-linear-ui)

### Inferences
- A pragmatic structure for agentsrouter:
  - **Base tier:** a 12-step (Radix-style) neutral plus one accent and four status hues, ideally in OKLCH to echo Linear's perceptual-uniformity argument.
  - **Functional tier:** shadcn names already in the repo, plus status roles `success`/`warning`/`danger`/`info` with `-muted` and `-emphasis` variants (Primer pattern).
  - **Type:** Geist-style role-and-size classes (`label-13`, `copy-14`, `label-13-mono`).
- Spacing on a 4px base (Stripe 2/4/8/16/24/32/48; Primer's 4px line-height grid) is the common denominator.

### Gaps
- Exact Geist and Radix radius and shadow token values were not retrieved. Clerk's 6px default is the only published radius value found.
- Linear's actual generated token names and values are not public.
