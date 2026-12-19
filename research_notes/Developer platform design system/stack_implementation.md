# Stack implementation: design system on Tailwind v4 + shadcn (base-nova / Base UI) + Inertia, and WCAG 2.2 AA

Scope: concrete implementation guidance for the agentsrouter.io dashboard. Researched 2026-12-19. Installed versions read from the repo's `package.json` and `node_modules`: tailwindcss ^4.3.3, @base-ui/react ^1.9.0, shadcn ^4.24.1 (CLI), tw-animate-css 1.5.0, next-themes ^0.4.6, react ^19.3.0, @inertiajs/react ^3.8.0, lucide-react ^1.93.0; `components.json` has `"style": "base-nova"`, `"baseColor": "neutral"`, `"menuColor": "default"`, `"menuAccent": "subtle"`. Current `resources/css/app.css` is the stock shadcn neutral theme (tokens in `:root` / `.dark`, mapped in `@theme inline`, radius scale derived from `--radius: 0.625rem`).

Note on sourcing: claims marked "repo" were read directly from files in this repository (`resources/css/app.css`, `resources/views/app.html`, `resources/js/components/ui/*.tsx`, `node_modules/tw-animate-css/dist/tw-animate.css`, `node_modules/shadcn/dist/tailwind.css`). Contrast numbers were computed locally (OKLCH → sRGB → WCAG relative luminance, alpha blended in sRGB) from the token values in `app.css`; they are calculations, not citations.

## Tailwind v4 theming: @theme vs @theme inline, token namespaces, @utility, @custom-variant, cascade layers

### Takeaway
Raw, mode-switching values belong in plain CSS custom properties on `:root` / `.dark`; Tailwind only needs `@theme inline` aliases (`--color-x: var(--x)`) so utilities resolve to the variable at the element. Constant scales that never change by mode (durations, easings, type scale, shadows if not mode-dependent) can go in a normal `@theme` block, which both creates utilities and emits the variables. Anything unlayered beats every Tailwind layer, which is the lever for overriding shadcn's baked-in utility classes.

### Cited Findings
- Namespaces and what they generate: `--color-*` → colour utilities; `--font-*` → `font-sans`; `--text-*` → font-size utilities; `--font-weight-*`; `--tracking-*`; `--leading-*`; `--breakpoint-*` → responsive variants; `--container-*` → container-query variants and `max-w-*`; `--spacing-*`; `--radius-*` → `rounded-*`; `--shadow-*`; `--inset-shadow-*`; `--drop-shadow-*`; `--blur-*`; `--perspective-*`; `--aspect-*`; `--ease-*` → timing-function utilities like `ease-out`; `--animate-*` → animation utilities like `animate-spin`. "Defining new theme variables in these namespaces will make new corresponding utilities and variants available in your project." — [Tailwind: Theme variables](https://tailwindcss.com/docs/theme)
- Font sizes carry a companion line height via a double-dash suffix, e.g. `--text-xs: 0.75rem; --text-xs--line-height: calc(1 / 0.75);` (the default theme follows this pattern). — [Tailwind: Theme variables](https://tailwindcss.com/docs/theme)
- `@theme inline`: "Using the `inline` option, the utility class will use the theme variable _value_ instead of referencing the actual theme variable." "Without using `inline`, your utility classes might resolve to unexpected values because of how variables are resolved in CSS". The example is `--font-sans: var(--font-inter)`, which would otherwise resolve where it is defined (`:root`), not where it is used. — [Tailwind: Theme variables](https://tailwindcss.com/docs/theme)
- `@theme static` forces every variable to be emitted: "By default only used CSS variables will be generated in the final CSS output." — [Tailwind: Theme variables](https://tailwindcss.com/docs/theme)
- To replace a whole namespace: `--color-*: initial;` removes default utilities like `bg-red-500`, leaving only your values; `--*: initial;` disables the whole default theme. — [Tailwind: Theme variables](https://tailwindcss.com/docs/theme)
- Keyframes for `--animate-*` go inside `@theme` (`--animate-fade-in-scale: fade-in-scale 0.3s ease-out; @keyframes fade-in-scale {…}`); define them outside `@theme` if they must always be emitted. — [Tailwind: Theme variables](https://tailwindcss.com/docs/theme)
- A theme can be shared by putting `@theme` variables in their own CSS file and `@import`ing it after `tailwindcss`. — [Tailwind: Theme variables](https://tailwindcss.com/docs/theme)
- `@utility` adds custom utilities that "work with variants like `hover`, `focus` and `lg`"; functional utilities use `--value(--theme-ns-*)`, `--value(integer)`, `--value([integer])`, `--modifier()`, `--default()`. "Custom utilities are automatically inserted into the `utilities` layer". — [Tailwind: Adding custom styles](https://tailwindcss.com/docs/adding-custom-styles)
- `@layer components` is for classes "you'd still like to be able to override with utility classes" (`card rounded-none` gets square corners). — [Tailwind: Adding custom styles](https://tailwindcss.com/docs/adding-custom-styles)
- `@custom-variant name (&:where([data-theme="midnight"] *));` or block form with `@slot`. — [Tailwind: Adding custom styles](https://tailwindcss.com/docs/adding-custom-styles)
- Cascade layers: "Styles that are not defined in a layer always override styles declared in named and anonymous layers." "The first declared layer gets the lowest priority and the last declared layer gets the highest priority. However, the priority is reversed when the `!important` flag is used." — [MDN: @layer](https://developer.mozilla.org/en-US/docs/Web/CSS/@layer)
- `corner-shape` modifies corners made by `border-radius` (no effect if radius is 0); keywords `round` (initial, = `superellipse(1)`), `squircle` (= `superellipse(2)`), `square`, `bevel`, `scoop`, `notch`, or `superellipse(n)`; borders, outlines, shadows and backgrounds follow the shape. Status: "Limited availability. This feature is not Baseline". — [MDN: corner-shape](https://developer.mozilla.org/en-US/docs/Web/CSS/corner-shape)
- (repo) `shadcn/tailwind.css` already defines `@custom-variant data-open { &:where([data-state="open"]), &:where([data-open]:not([data-open="false"])) { @slot; } }` and the same for `data-closed`, `data-checked`, `data-unchecked`, `data-selected`, `data-disabled`, `data-active`, `data-horizontal`/`vertical`, plus `accordion-down/up` keyframes in `@theme inline`. It bridges Radix (`data-state`) and Base UI (`data-open`) attribute styles. — repo: `node_modules/shadcn/dist/tailwind.css`

### Inferences
- Because the `:where()` wrappers in shadcn's custom variants add no specificity, a class like `data-open:animate-in` has the specificity of a single class. An unlayered `[data-slot="dialog-content"]` rule (one attribute selector) beats it by the layer rule alone, regardless of specificity.
- Squircle utility, progressive enhancement (border-radius stays as fallback, so no `@supports` is strictly needed: unsupported browsers ignore the declaration). `@supports` is only useful if the squircle should also change the radius value (squircles look smaller at the same radius, so one often bumps the radius when supported):
  ```css
  @utility squircle {
    @supports (corner-shape: squircle) {
      corner-shape: squircle;
      /* optional: squircles read smaller; scale radius only where supported */
    }
  }
  ```
  Usage `rounded-xl squircle`. Because it is a utility, `hover:squircle` / `md:squircle` work. Applying it to shadcn components without editing them: unlayered `[data-slot="card"], [data-slot="dialog-content"] { corner-shape: squircle; }`.
- Where tokens live (proposal for this repo):
  - `:root` / `.dark` (plain CSS, outside any `@theme`): every colour that differs by mode, shadows if they differ by mode (dark shadows usually need higher alpha or a border substitute), `color-scheme`. Name semantically with shadcn's bg/foreground pairing.
  - `@theme inline`: only aliases from Tailwind namespaces to those variables (`--color-success: var(--success)`), plus anything derived via `calc(var(--radius) …)`, and `--font-sans: var(--font-geist)` style aliases. This is exactly the pattern already in `app.css`.
  - `@theme` (not inline): mode-independent scales that are literal values: `--ease-*`, `--duration-*`-like custom properties, `--animate-*` with keyframes, `--text-*` with `--line-height` companions, `--tracking-*`. These produce utilities and also emit `--ease-out-quint` etc. as variables on `:root`, usable in plain CSS and in data-slot overrides.
- Note: Tailwind's `duration-*` utilities are not a theme namespace in the list above (they take bare numbers, `duration-150`); so a named duration scale (`--duration-fast`) is just a plain custom property used as `duration-(--duration-fast)` or in CSS, not a generated utility. This is an inference from the namespace table, which has no `--duration-*` entry.

### Gaps
- The Tailwind docs fetched do not state the full internal layer order in prose (`theme, base, components, utilities` is declared by `@import "tailwindcss"`); I did not fetch the preflight/import source to quote it.
- Browser-version support table for `corner-shape` was not in the fetched extract; MDN says only "not Baseline" (as of my knowledge, Chromium-only shipping in 2025; unverified here).

## shadcn/ui theming for base-nova / Base UI: variables, adding semantic colours, customising without editing components/ui

### Takeaway
shadcn's supported customisation surface is CSS variables plus the `@theme inline` mapping; adding `--success/--warning/--info` follows a documented four-step recipe. The "style" (nova) is baked into the generated component classes at install time and cannot be switched by config later, so visual changes beyond tokens need either wrapper components, unlayered `[data-slot]` rules, or a private registry. Of those, data-slot CSS is maintainable if it is kept to a small, documented file and limited to properties tokens can't reach (motion timing, corner-shape, focus ring geometry).

### Cited Findings
- shadcn recommends CSS variables (`tailwind.cssVariables: true`, default). Tokens are defined in `:root` and `.dark`; Tailwind maps them to utilities like `bg-background`, `ring-ring`. Token groups: base pairs `background, card, popover, primary, secondary, muted, accent` each with `-foreground`; standalone `destructive, border, input, ring`; `chart-1…5`; sidebar set; `radius`. — [shadcn: Theming](https://ui.shadcn.com/docs/theming)
- Convention: base token = surface, `-foreground` = text/icon on it; "background" suffix omitted (`primary` / `primary-foreground`). — [shadcn: Theming](https://ui.shadcn.com/docs/theming)
- Radius: base `--radius: 0.625rem`; scale derived in `@theme inline` (`--radius-sm: calc(var(--radius) * 0.6)` … `--radius-4xl: calc(var(--radius) * 2.6)`). — [shadcn: Theming](https://ui.shadcn.com/docs/theming)
- Adding a colour, the documented way: `:root { --warning: oklch(0.84 0.16 84); --warning-foreground: oklch(0.28 0.07 46); }`, `.dark { --warning: oklch(0.41 0.11 46); --warning-foreground: oklch(0.99 0.02 95); }`, `@theme inline { --color-warning: var(--warning); --color-warning-foreground: var(--warning-foreground); }`, then `bg-warning text-warning-foreground`. — [shadcn: Theming](https://ui.shadcn.com/docs/theming)
- Base colours available for `tailwind.baseColor`: Neutral, Stone, Zinc, Mauve, Olive, Mist, Taupe. — [shadcn: Theming](https://ui.shadcn.com/docs/theming)
- `style` in components.json: "This cannot be changed after initialization." `registries` supports namespaced registries with `{name}` URL templates and `${VAR}` env expansion, used as `npx shadcn@latest add @private/button`. — [shadcn: components.json](https://ui.shadcn.com/docs/components-json)
- Styles at launch of `shadcn create` (Dec 2025): Vega "The classic shadcn/ui look", Nova "Reduced padding and margins for compact layouts", Maia "Soft and rounded", Lyra "Boxy and sharp. Pairs well with mono fonts", Mira "Compact. Made for dense interfaces." The config "rewrites the component code to match your setup" (fonts, spacing, structure, libraries). Components were rebuilt for Base UI with the same abstraction. — [shadcn changelog: shadcn create](https://ui.shadcn.com/docs/changelog/2025-12-shadcn-create)
- Style id format is `{library}-{style}` (so `base-nova`); Base UI docs landed Jan 2026; from July 2026 new projects default to Base UI, Radix still supported. — [shadcn changelog: Base UI](https://ui.shadcn.com/docs/changelog/2026-01-base-ui), [shadcn changelog: Base UI default](https://ui.shadcn.com/docs/changelog/2026-07-base-ui-default); third-party summary [shadcnblocks](https://www.shadcnblocks.com/blog/shadcn-component-styles-vega-nova-maia-lyra-mira). (The `{library}-{style}` and July-2026 details came via search summaries of these pages, not a full fetch.)
- (repo) base-nova button: `rounded-lg … focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 … active:not-aria-[haspopup]:translate-y-px`; sizes `xs: h-6`, `sm: h-7`, default `h-8`, `icon: size-8`, `icon-xs: size-6`, `icon-sm: size-7`, `icon-lg: size-9`. Popups use `ring-1 ring-foreground/10` (not a border) and `shadow-md`/`shadow-lg`. — repo: `resources/js/components/ui/button.tsx`, `dropdown-menu.tsx`, `dialog.tsx`
- (repo) `app.css` base layer: `* { @apply border-border outline-ring/50; }`. — repo

### Inferences
- Adding `success`, `warning`, `info` the shadcn way (each as a surface + foreground pair) is consistent with shadcn's model. For a dashboard with status badges, a soft variant (tinted background + strong text) is common; achieve it without new tokens via `bg-success/10 text-success` (as base-nova already does for destructive: `bg-destructive/10 text-destructive`, repo `button.tsx`). That means `--success` itself must pass 4.5:1 as text on `--background` and on `--success/10` tint, in both modes. Pick values with that constraint, not just for solid fills.
- Customisation options ranked by maintainability:
  1. Tokens (`:root`/`.dark`), always first; survives `shadcn add --overwrite`.
  2. Wrapper components in `components/` (e.g. `components/status-badge.tsx` that renders `<Badge className=…>`); props via `className` merge with `cn()` (tailwind-merge), so a wrapper's `duration-200` correctly replaces `duration-100`.
  3. Unlayered `[data-slot=…]` rules in a single file (e.g. `resources/css/slots.css` imported last). Pros: global, zero JSX churn, survives regeneration as long as slot names stay. Cons: unlayered beats *all* utilities, so a per-instance `className="duration-300"` on that slot will silently lose; slot names are an undocumented-stability surface across CLI versions. Mitigation: keep the file short, comment every rule, and prefer setting custom properties (`--tw-duration`, `--tw-ease`) rather than shorthand properties, so explicit utilities that set the same property still behave predictably. Alternative that preserves utility overrides: put slot rules in `@layer components`, but then they lose to shadcn's own baked utilities (e.g. `duration-100`), so they can only add properties the component does not already set (e.g. `corner-shape`, `--tw-ease` when no `ease-*` class is present).
  4. Private registry (`registries` in components.json) with forked components: heaviest; only worth it if many components need structural changes. Not recommended at this stage.
- Answer to "is [data-slot] overriding reasonable?": yes for a short list of cross-cutting properties (motion timing, corner shape, popup shadow); no as a general restyling mechanism (it becomes a parallel, invisible style layer).

### Gaps
- shadcn's theming page does not document base-nova specifically, nor `menuColor` / `menuAccent`; I found no official description of those two fields.
- No official shadcn statement found on whether `data-slot` names are a stable public API.

## Base UI animation hooks and retuning tw-animate-css globally

### Takeaway
Base UI marks popup lifecycle with `data-starting-style` / `data-ending-style` (for transitions) and `data-open` / `data-closed` (for keyframes), and waits for the exit animation before unmounting. shadcn base-nova uses the keyframe route via tw-animate-css (`data-open:animate-in … duration-100`). Because tw-animate's `animate-in` reads `--tw-animation-duration`, `--tw-duration` and `--tw-ease` from the element, the whole popup motion language can be retuned with a few unlayered custom-property rules per data-slot, no component edits.

### Cited Findings
- Base UI: transitions use `[data-starting-style]` and `[data-ending-style]`; recommended over keyframes because they can be "smoothly cancelled midway". Example `.Popup { transition: transform 150ms, opacity 150ms; &[data-starting-style], &[data-ending-style] { opacity: 0; transform: scale(0.9); } }`. — [Base UI: Animation handbook](https://base-ui.com/react/handbook/animation)
- Keyframes use `[data-open]` (on show) and `[data-closed]` (before hide). — [Base UI: Animation handbook](https://base-ui.com/react/handbook/animation)
- On close, `open` becomes false immediately but the popup stays rendered until its exit animation finishes; Base UI detects CSS animations and Motion animations that include `opacity`; then it unmounts (or hides if `keepMounted`) and fires `onOpenChangeComplete(false)`. — [Base UI: Animation handbook](https://base-ui.com/react/handbook/animation)
- Motion integration: make it controlled, wrap in `<AnimatePresence>`, set `keepMounted` on `<Portal>`, compose with `render={<motion.div initial… animate… exit… />}`; for kept-mounted components use the render function `(props, state) => <motion.div {...props} animate={{ opacity: state.open ? 1 : 0 }} />`; if the animation doesn't touch `opacity`, call `eventDetails.preventUnmountOnClose()` in `onOpenChange` and `actionsRef.current.unmount()` when done. — [Base UI: Animation handbook](https://base-ui.com/react/handbook/animation)
- (repo) tw-animate-css 1.5.0 defines in its theme: `--animate-in: enter var(--tw-animation-duration, var(--tw-duration, .15s)) var(--tw-ease, ease) var(--tw-animation-delay, 0s) …`, `--animate-out` likewise, and `@keyframes enter { from { opacity: var(--tw-enter-opacity,1); transform: translate3d(var(--tw-enter-translate-x,0), …) scale3d(var(--tw-enter-scale,1)…) rotate(…); filter: blur(var(--tw-enter-blur)); } }`. Enter/exit params are `@property`-registered (`--tw-enter-scale`, `--tw-enter-opacity`, `--tw-enter-translate-x/y`, `--tw-enter-blur`, and `--tw-exit-*`). — repo: `node_modules/tw-animate-css/dist/tw-animate.css`
- (repo) shadcn base-nova popups: dialog overlay `duration-100 data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0`; dialog content adds `zoom-in-95`/`zoom-out-95`; dropdown content adds `origin-(--transform-origin)` and `data-[side=bottom]:slide-in-from-top-2` etc. No `ease-*` class is set, so easing falls back to `ease`. — repo: `components/ui/dialog.tsx`, `dropdown-menu.tsx`

### Inferences
- Global retune without editing components (unlayered, so it beats the `duration-100` utility per MDN layer rules):
  ```css
  /* resources/css/motion.css, imported after tailwind; deliberately unlayered */
  [data-slot="dropdown-menu-content"],
  [data-slot="select-content"],
  [data-slot="tooltip-content"] {
    --tw-duration: var(--duration-fast);       /* e.g. 140ms */
    --tw-ease: var(--ease-out-quint);
  }
  [data-slot="dialog-content"],
  [data-slot="sheet-content"] {
    --tw-duration: var(--duration-base);       /* e.g. 200ms */
    --tw-ease: var(--ease-spring);             /* linear() spring, see below */
  }
  [data-slot="dropdown-menu-content"][data-closed] { --tw-ease: var(--ease-in-quint); }
  ```
  Setting `--tw-duration` is enough because `animate-in` reads `var(--tw-animation-duration, var(--tw-duration, …))`. Caveat: Tailwind's `duration-100` class also sets `--tw-duration` on the same element; the unlayered rule wins by layer order. Verify in DevTools after each `shadcn add` because class strings may change between CLI versions.
- Alternatively, redefine `--animate-in`/`--animate-out` in your own `@theme` after the tw-animate import to change the default easing for every `animate-in` in the app (e.g. `var(--tw-ease, var(--ease-out-quint))`). Whether a later `@theme` redefinition of a variable declared by an imported stylesheet wins is consistent with Tailwind's "redefine a value to override it" rule ([Tailwind: Theme variables](https://tailwindcss.com/docs/theme)), but I did not test it in this repo.
- Spring easing in pure CSS: `linear()` can approximate a spring curve (liquid-gooey itself compiles springs to `linear()`, see the animation-library section). Put a precomputed `--ease-spring: linear(…)` in `@theme` so `ease-spring` utility exists as well.
- Reduced motion for CSS popups: add `@media (prefers-reduced-motion: reduce) { [data-slot$="-content"] { --tw-enter-scale: 1; --tw-exit-scale: 1; --tw-enter-translate-x: 0; --tw-enter-translate-y: 0; --tw-exit-translate-x: 0; --tw-exit-translate-y: 0; } }`, keeping the opacity fade (matches Motion's reducedMotion semantics: transforms off, opacity kept). Do not set duration to 0: Base UI waits for the exit animation; a 0ms animation still ends, but removing the animation entirely is also handled (it unmounts immediately). Inference; not tested.

### Gaps
- Base UI's handbook page fetched does not mention `prefers-reduced-motion`.
- I did not verify whether Tailwind's `duration-*` utility in v4.3 sets `--tw-duration` (it did in 4.0–4.1 builds; tw-animate relies on it). Confirm in the compiled CSS.

## Typography: Geist loading, numerals, mono, fluid type

### Takeaway
Self-host Geist via `@fontsource-variable/geist` and `@fontsource-variable/geist-mono` (OFL, variable `wght` axis, imported from the Vite entry) instead of the current third-party `fonts.bunny.net` stylesheet; this removes a cross-origin request and a CSP allowance and gives the full weight range. Use `tabular-nums` for all money, counts and table columns, `slashed-zero` + mono for IDs/keys. A dense dashboard should use a fixed rem type scale, not fluid `clamp()` type.

### Cited Findings
- `@fontsource-variable/geist` v5.3.1, licence OFL-1.1; usage `import "@fontsource-variable/geist";` (defaults to wght axis) or `import "@fontsource-variable/geist/wght.css"`; family name `"Geist Variable"`; axes `[wght]`. `@fontsource-variable/geist-mono` v5.3.1 also exists. — npm registry (`npm view`), [Fontsource docs](https://fontsource.org/docs/getting-started/introduction)
- The `geist` npm package (v1.10.0) is "Vercel's font family, including Geist Sans, Geist Mono, Geist Pixel, and Geist Serif"; its main exports are `./font/sans`, `./font/mono` (Next.js `next/font` loaders) plus raw `./fonts/*` and `./css/*`. — npm registry (`npm view geist`)
- (repo) Current loading: `<link rel="preconnect" href="https://fonts.bunny.net"><link rel="stylesheet" href="https://fonts.bunny.net/css?family=geist:400,500,600|geist-mono:400">`, and `app.css` uses `--font-sans: 'Geist', …; --font-mono: 'Geist Mono', …`. — repo: `resources/views/app.html`, `resources/css/app.css`

### Inferences
- Switching to Fontsource means changing the family names in `@theme inline` to `'Geist Variable'` / `'Geist Mono Variable'` (check the mono package's exact family name in its CSS) and deleting the two `<link>` tags. The `geist` package is oriented to `next/font`; for Vite, Fontsource is the lower-friction path (inference from export map).
- Numerals, via Tailwind's built-in utilities (no tokens needed): `tabular-nums` on money, balances, prices, latency, table numeric columns (right-aligned); `slashed-zero` on API key prefixes, request IDs, org IDs (combined with `font-mono`); `lining-nums` default. A base rule `[data-slot="table-cell"] { font-variant-numeric: tabular-nums; }` is a reasonable global default for a billing-heavy dashboard. These map to the CSS `font-variant-numeric` property ([MDN: font-variant-numeric](https://developer.mozilla.org/en-US/docs/Web/CSS/font-variant-numeric), not fetched this session). Whether Geist's OpenType tables include `zero` (slashed zero) and `tnum` features should be checked in the font files; I did not verify.
- Fluid type: dashboards are viewed at fixed zoom on desktop, contain dense tables, and must support 200%/400% zoom (1.4.4/1.4.10). A fixed rem scale is simpler and zoom-safe; reserve `clamp()` for the marketing site (separate app per project memory). If `clamp()` is used, the min/max must be in rem so browser zoom still scales text.
- Type scale proposal (with line-height companions, because Tailwind generates them together):
  ```css
  @theme {
    --text-2xs: 0.6875rem;  --text-2xs--line-height: 1rem;      /* 11px: dense meta, use sparingly */
    --text-xs:  0.75rem;    --text-xs--line-height: 1rem;
    --text-sm:  0.8125rem;  --text-sm--line-height: 1.25rem;    /* 13px body for dense tables */
    --text-base:0.875rem;   --text-base--line-height: 1.375rem; /* 14px default UI */
    --text-lg:  1rem;       --text-lg--line-height: 1.5rem;
    --text-xl:  1.25rem;    --text-xl--line-height: 1.75rem;
    --text-2xl: 1.5rem;     --text-2xl--line-height: 2rem;
  }
  ```
  Caution: base-nova components are written against Tailwind's default `text-sm`/`text-xs` (repo: button uses `text-sm`, `text-xs`, `text-[0.8rem]`); redefining `--text-sm` changes every shadcn component. That is intended if the goal is a denser UI, but test.

### Gaps
- Vercel's own Geist font page (vercel.com/font) was not fetched; I did not confirm whether Geist Sans ships `ss`/`zero` OpenType features.
- Fontsource npm page returned 403; details came from `npm view` (registry readme).

## Dark mode with next-themes in Vite/Inertia: no flash, color-scheme, theme-color

### Takeaway
The repo already has the correct pattern: a CSP-nonced inline script in `<head>` sets `.dark` before first paint, and `ThemeProvider attribute="class" defaultTheme="system" enableSystem` takes over. Add `color-scheme` in CSS (`:root { color-scheme: light } .dark { color-scheme: dark }`) so native controls and scrollbars match before hydration, and optionally a `theme-color` meta pair.

### Cited Findings
- next-themes props: `storageKey` (default `'theme'`), `defaultTheme` (default `'system'`), `attribute` (default `'data-theme'`, accepts `class`), `enableSystem` (default true), `enableColorScheme` (default true: "Whether to indicate to browsers which color scheme is used"), `disableTransitionOnChange` (default false), `nonce` (for CSP on the injected script), `scriptProps`. — [next-themes README](https://github.com/pacocoursey/next-themes)
- Flash prevention in Next: "ThemeProvider automatically injects a script into `next/head`"; usable outside Next since 0.3.0 (Gatsby, CRA named; Vite not mentioned). `useTheme` values are undefined on the server; render theme-dependent UI after mount. `resolvedTheme` gives the actual light/dark when theme is `system`. — [next-themes README](https://github.com/pacocoursey/next-themes)
- (repo) `app.html` inline script reads `localStorage.getItem('theme') ?? 'system'` and toggles `.dark` on `<html>`, plus a nonced `<style>` setting `html` background to `oklch(1 0 0)` / `oklch(0.145 0 0)`. `app.tsx` uses `<ThemeProvider attribute="class" defaultTheme="system" enableSystem>`. — repo

### Inferences
- The inline head script and next-themes must agree on `storageKey` ('theme', default) and value set ('light'|'dark'|'system'); they do now. Keep them in sync if a storage key is changed.
- Set `disableTransitionOnChange` to true: with `transition-all` on base-nova buttons (repo) every surface would animate colour on theme switch.
- `color-scheme`: next-themes sets it via JS after hydration (`enableColorScheme`); doing it in CSS too removes the pre-hydration gap (white scrollbars/inputs in dark mode). Also lets `light-dark()` work if ever used.
- `theme-color`: two static metas `<meta name="theme-color" media="(prefers-color-scheme: light)" content="#fff">` / dark variant cover the system case; a user override won't reflect until JS updates it. Low value for a desktop dashboard; skip unless a PWA is planned.
- The head `<style>` background duplicates `--background`; if `--background` changes, update it too (or derive it from the same value in one place).

### Gaps
- next-themes README does not document Vite/Inertia usage or how its script behaves in non-Next SSR; the repo's own head script makes this moot.

## Animation libraries: liquid-gooey and motion/react with Inertia

### Takeaway
`liquid-gooey` (MIT, v0.2.2, peer `react >=18`, last modified 2026-09-22, single author, pre-1.0) is accessibility-friendlier than classic CSS gooey effects: it filters an SVG silhouette layer and leaves real DOM content unfiltered, and collapses springs to instant under `prefers-reduced-motion`. It is suitable for a few signature moments (e.g. a morphing menu or toast), not as a general motion layer. For general motion, keep CSS (tw-animate + Base UI data attributes); add `motion` only if spring/layout/shared-element animation is actually needed, wrapped in `<MotionConfig reducedMotion="user">`.

### Cited Findings
- liquid-gooey package.json: name `liquid-gooey`, version 0.2.2, MIT, ESM+CJS, `sideEffects: false`, peer `react >=18`, `react-dom >=18`, no runtime deps; description "Liquid UI effects for React: Morph (gooey merge, jelly shape change, contact dissolve), Move (liquid-rubber trails), Melt … and Bend …. SVG-filter silhouette layer + crisp content layer, real shadows on the merged liquid. Cross-browser, Safari included." npm `time.modified` 2026-09-22. — [GitHub: Libraries.dev/packages/liquid-gooey](https://github.com/Jakubantalik/Libraries.dev/tree/main/packages/liquid-gooey); npm registry
- README: "Filters run on SVG content, never CSS `url()` on HTML — that's the specific thing WebKit gets wrong." "The content layer is live DOM: focus rings, hit targets, ARIA and handlers all intact." "Component-driven springs compile to GPU-composited CSS `linear()` easings; the measurement loop sleeps completely when nothing moves." "Reduced motion: component-driven transitions collapse to instant snaps under `prefers-reduced-motion`." "Theming: pass `fill="var(--surface)"` and let CSS variables switch light/dark." — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md)
- API: `<Liquid>` group (props incl. `filterPadding` default 24; "Size the group to contain the full travel of its items") and `<Liquid.Item>` with `effect` (morph default, move, melt, bend), `x y scale transition delay`, `transition: 'snappy' | 'smooth' | 'bouncy' | { stiffness, damping, mass } | { duration, ease }`; morph `bounce` default 0.5 and `contentBlur` default 7 px; caveats: `morph.shape` writes `filter: blur()` on the element mid-morph, dissolve writes `mask-image` on `<img>`; rotation not mirrored (v1). — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md)
- Motion `MotionConfig reducedMotion`: `"user"` respects the OS setting, `"always"`, `"never"` (default). "When reduced motion is on, transform and layout animations will be disabled." "Other animations, like `opacity` and `backgroundColor`, will persist." `nonce` on MotionConfig lets Motion's generated `style` blocks pass a nonce-based CSP. — [Motion: MotionConfig](https://motion.dev/docs/react-motion-config)
- Base UI + Motion composition rules (render prop, `keepMounted`, AnimatePresence) — see Base UI section. — [Base UI: Animation handbook](https://base-ui.com/react/handbook/animation)

### Inferences
- Default `MotionConfig reducedMotion` is `"never"`, so if `motion` is added, wrap the Inertia app root (`app.tsx`, around the layout) in `<MotionConfig reducedMotion="user" nonce={cspNonce}>`. The repo uses a CSP nonce (repo `app.html` `nonce="{{cspNonce}}"`), so the nonce must be exposed to JS (e.g. via a meta tag) for Motion's injected styles.
- liquid-gooey's `contentBlur` (default 7px) blurs real text while moving; for a dashboard, set `contentBlur: 0` on anything with text the user is reading, or keep the effect brief.
- Inertia page transitions: Inertia swaps the page component; persistent layouts (already used per `app.tsx` layout selection) mean sidebars don't remount, so only the page body needs an enter animation. A cheap CSS approach is a keyed wrapper with `animate-in fade-in-0` (≤150 ms). Exit animations across Inertia visits need AnimatePresence keyed on the page URL, which delays navigation; not worth it for a data dashboard (inference). View Transitions API is another native option; not researched here.
- Risk: liquid-gooey is 0.x, single maintainer, recently created; pin the exact version and isolate behind one wrapper component in `components/` so it can be removed.

### Gaps
- I did not fetch the bencho.dev/blocks site or inspect liquid-gooey's `src` beyond file names (`spring.ts`, `filter.tsx`, `shadow.ts`, `observer.ts`, …); no bundle-size figure found.
- Inertia 3 docs on transitions / view transitions were not researched.

## WCAG 2.2 AA checklist for the dashboard, and the European Accessibility Act

### Takeaway
The stock base-nova neutral theme has two concrete AA risks for this repo: the focus ring (`ring-ring/50`) is about 1.5:1 against white, and `muted-foreground` on `muted` surfaces is 4.34:1 (below 4.5:1). Compact base-nova sizes (`h-6`/`size-6` = 24px, `h-7`/`size-7` = 28px) meet 2.5.8's 24×24 minimum only at or above 24px; anything smaller needs the spacing exception. The EAA (applying from 28 June 2025) mainly targets consumer services; a developer-API platform sold to businesses is likely out of direct scope, but public-sector or enterprise buyers in the EU commonly require EN 301 549 / WCAG conformance, so AA is the practical bar.

### Cited Findings
- 1.4.3 Contrast (Minimum) AA: text contrast "at least 4.5:1" (3:1 for large text, per the exceptions). — [WCAG 2.2](https://www.w3.org/TR/WCAG22/)
- 1.4.11 Non-text Contrast AA: user interface components and graphical objects need "a contrast ratio of at least 3:1 against adjacent color(s)". — [WCAG 2.2](https://www.w3.org/TR/WCAG22/)
- 1.4.10 Reflow AA: content "without loss of information or functionality, and without requiring scrolling in two dimensions" (at 320 CSS px width; data tables are an exception as two-dimensional content). — [WCAG 2.2](https://www.w3.org/TR/WCAG22/)
- 1.4.12 Text Spacing AA: "no loss of content or functionality occurs by setting all of the following" (line height 1.5×, paragraph spacing 2×, letter spacing 0.12×, word spacing 0.16× font size). — [WCAG 2.2](https://www.w3.org/TR/WCAG22/) (the numeric values are from the normative text; the fetch returned only the lead sentence)
- 1.4.13 Content on Hover or Focus AA applies to tooltips/hover cards (dismissible, hoverable, persistent). — [WCAG 2.2](https://www.w3.org/TR/WCAG22/)
- 2.4.7 Focus Visible AA: "Any keyboard operable user interface has a mode of operation where the keyboard focus indicator is visible." — [WCAG 2.2](https://www.w3.org/TR/WCAG22/)
- 2.4.11 Focus Not Obscured (Minimum) AA: the focused component "is not entirely hidden due to author-created content" (sticky headers, cookie banners, toasts). — [WCAG 2.2](https://www.w3.org/TR/WCAG22/)
- 2.4.13 Focus Appearance (AAA): indicator area "at least as large as the area of a 2 CSS pixel thick perimeter of the unfocused component" and "contrast ratio of at least 3:1 between the same pixels in the focused and unfocused states"; a solid outline is "the easiest and most common way to meet this requirement" and "must be at least 2px thick"; inset indicators need to be thicker (e.g. 3px). — [Understanding 2.4.13](https://www.w3.org/WAI/WCAG22/Understanding/focus-appearance.html)
- 2.5.8 Target Size (Minimum) AA: "at least 24 by 24 CSS pixels, except when" Spacing (a 24px-diameter circle centred on each undersized target's bounding box doesn't intersect another target or another undersized target's circle), Equivalent, Inline, User agent control, Essential. — [Understanding 2.5.8](https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html)
- 2.3.3 Animation from Interactions is AAA: "Motion animation triggered by interaction can be disabled". — [WCAG 2.2](https://www.w3.org/TR/WCAG22/)
- 3.3.8 Accessible Authentication (Minimum) AA: no cognitive function test in any authentication step unless an alternative, a mechanism (e.g. password manager / paste), object recognition, or personal content exception applies. Blocking paste or autofill fails; verification codes must be pasteable/auto-fillable; email-link login is a sufficient technique (G218); object-recognition CAPTCHAs are excepted at AA, text/math CAPTCHAs are not. — [Understanding 3.3.8](https://www.w3.org/WAI/WCAG22/Understanding/accessible-authentication-minimum.html)
- EAA covers products/services "identified as being most important for persons with disabilities", including "banking services", "e-commerce", telephony, computers and OS, e-books, transport services, etc.; Member States had to transpose by June 2022. — [European Commission: European Accessibility Act](https://commission.europa.eu/strategy-and-policy/policies/justice-and-fundamental-rights/disability/union-equality-strategy-rights-persons-disabilities-2021-2030/european-accessibility-act_en)
- B2B scope is contested in secondary sources: iubenda says businesses selling exclusively to businesses (e.g. closed B2B SaaS without a public-facing component) are generally outside scope ([iubenda](https://www.iubenda.com/en/help/181280-european-accessibility-act-b2b-guide)); Karl Groves argues internal and public-sector systems can still carry obligations under national rules ([karlgroves.com](https://karlgroves.com/the-european-accessibility-act-and-b2b-software-what-internal-platforms-must-comply-with/)); Level Access discusses B2B vendors' exposure ([Level Access](https://www.levelaccess.com/blog/eaa-and-b2b-product-vendors/)). EN 301 549 is the harmonised standard; its web baseline (v3.2.1) is WCAG 2.1 AA; search summaries report an EN 301 549 v4.1.1 aligned with WCAG 2.2 published in 2026 but not yet cited in the Official Journal ([Siteimprove FAQ](https://siteimprove.com/en/blog/the-european-accessibility-act-frequently-asked-questions/), [Deque](https://www.deque.com/blog/european-accessibility-act-eaa-top-20-key-questions-answered/)). All vendor sources; not primary legal text.
- (repo) Tokens and sizes: light `--ring: oklch(0.708 0 0)` used as `ring-ring/50` with `ring-3` on focus; `* { outline-ring/50 }`; `--muted-foreground: oklch(0.556 0 0)`, `--muted: oklch(0.97 0 0)`; `--border`/`--input: oklch(0.922 0 0)`; dark `--border: oklch(1 0 0 / 10%)`, `--input: oklch(1 0 0 / 15%)`, `--ring: oklch(0.556 0 0)`. Button sizes `xs h-6`, `sm h-7`, default `h-8`, `icon-xs size-6`. — repo

### Inferences
- Computed contrast of current tokens (local calculation):
  - Light: `muted-foreground` on background 4.73:1 (pass), on `muted` 4.34:1 (FAIL 4.5), on `sidebar` 4.53:1 (marginal pass). Dark: 7.63 / 6.91 (card) / 5.83 (muted), pass.
  - Light focus ring `ring/50` vs white: 1.54:1; solid `--ring` 2.59:1. Dark `ring/50` vs background 1.87:1; solid 4.18:1. The light ring fails 3:1 even solid. 2.4.7 (AA) only requires visibility, but 1.4.11 covers visual information needed to identify states (focus), and 2.4.13 (AAA) guidance says 3:1. Recommendation: a dedicated `--focus` token at ≥3:1 against `--background`, `--card` and `--sidebar` in both modes, used as a solid 2px outline with 2px offset (outline beats box-shadow ring because it survives Windows forced-colors mode). Applying it without editing components: unlayered `:focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }` plus overriding `--ring` so base-nova's `ring-ring/50` halo is decorative extra. Base-nova sets `outline-none` on button (repo), which is a Tailwind utility (`outline-style: none`) and loses to an unlayered rule.
  - Borders: light `--border`/`--input` 1.26:1; dark 1.25 / 1.47. Decorative dividers are exempt, but inputs whose boundary is the only visual cue to the control should reach 3:1 (1.4.11). Option: keep `--border` subtle for dividers, add a stronger `--input` (≥3:1) since shadcn already separates `--input` from `--border`.
  - `destructive` as text: light 4.76, dark 6.84 (pass). shadcn's own `--warning` example pair: ~9:1 (pass).
- 2.5.8: base-nova `xs`/`icon-xs` (24px) pass; `size-5` or smaller icon buttons (e.g. table row actions, close "x" in dialogs) need ≥24px hit area or spacing. A no-edit fix is an unlayered pseudo-element hit area for small icon buttons, but verify it doesn't overlap neighbours.
- 2.4.11: sticky top bar and toasts can hide focused items when tabbing; `scroll-padding-top: var(--header-height)` on `html` is the native fix.
- 1.4.10: tables may scroll horizontally (two-dimensional exception), but the page chrome must reflow at 320px; the shadcn sidebar collapses to a sheet on mobile (repo has `use-mobile.ts`).
- 1.4.12: avoid fixed heights on text containers (badges, table rows, buttons with `h-*` and `whitespace-nowrap`). Base-nova buttons use fixed `h-*`; with text spacing overrides, single-line labels still fit, but multi-line content in fixed-height cells will clip. Test with a text-spacing bookmarklet.
- 3.3.7 Redundant Entry (A in WCAG 2.2): don't make users retype org name/email across onboarding steps; prefill. (SC text not retrieved in fetch; level/name from WCAG 2.2 structure.)
- 3.3.8: the login form must allow paste and `autocomplete="current-password"` / `one-time-code`; don't add text or math CAPTCHA; email verification links already used (repo has `verification` handlers) are a sufficient technique.
- EAA: a developer API catalog with prepaid balance sold to businesses is not obviously "e-commerce" in the consumer sense; however, because self-serve sign-up with card top-ups is open to anyone (including sole traders who may be consumers), and EU enterprise/public procurement routinely asks for EN 301 549 conformance (VPAT/ACR), targeting WCAG 2.2 AA is the defensible baseline. Legal determination needs counsel; this is not legal advice.

### Gaps
- Normative text of 2.5.7, 3.2.6, 3.3.7 was cut off in the fetched spec page (truncated at 100k chars); summarised from known WCAG 2.2 structure, not quoted.
- The Commission page did not state the 28 June 2025 application date, the microenterprise exemption, or B2B scope; those come from Directive (EU) 2019/882 (not fetched). The application date is widely reported but not verified from a primary source in this session.
- No authoritative (non-vendor) source found on B2B SaaS scope under the EAA.

## Proposed file and token layout for agentsrouter.io

### Takeaway
Keep one Tailwind entry (`resources/css/app.css`) and split by concern with plain `@import`s: tokens (mode values), theme mapping, motion, slot overrides. Mode-dependent values in `:root`/`.dark`; Tailwind aliases in `@theme inline`; literal scales in `@theme`; overrides of shadcn internals in one small unlayered file.

### Cited Findings
- `@import` of a CSS file containing `@theme` is the documented way to share/split a theme. — [Tailwind: Theme variables](https://tailwindcss.com/docs/theme)
- shadcn CLI writes new tokens into the file set in `components.json` `tailwind.css` (here `resources/css/app.css`). — repo `components.json`; [shadcn: components.json](https://ui.shadcn.com/docs/components-json)

### Inferences
- Because the shadcn CLI edits `app.css` when adding components that need variables (e.g. sidebar), keep the shadcn-owned blocks (`:root`, `.dark`, `@theme inline`) in `app.css` and put our additions in imported files, so CLI writes don't conflict with ours. Proposed:
  ```
  resources/css/
    app.css        @import 'tailwindcss'; 'tw-animate-css'; 'shadcn/tailwind.css'; './tokens.css'; './motion.css'; './slots.css'
                   + shadcn-owned :root/.dark/@theme inline (unchanged shape, our values)
    tokens.css     our extra semantic colours (success/warning/info/focus), their @theme inline aliases,
                   type scale (@theme), color-scheme
    motion.css     @theme: --ease-*, --animate-* + keyframes; :root duration vars; reduced-motion media query
    slots.css      UNLAYERED [data-slot=...] overrides only; every rule commented with why
  ```
- Naming: shadcn convention (`--name` surface, `--name-foreground` text), lowercase kebab, semantic not hue-based (`--success`, not `--green`). Motion: `--duration-instant|fast|base|slow`, `--ease-out-quint`, `--ease-in-quint`, `--ease-spring`. Focus: `--focus`.
- Example `tokens.css`:
  ```css
  :root {
    color-scheme: light;
    --success: oklch(0.52 0.14 150);   --success-foreground: oklch(0.985 0 0);
    --warning: oklch(0.84 0.16 84);    --warning-foreground: oklch(0.28 0.07 46);   /* shadcn's example values */
    --info:    oklch(0.55 0.15 250);   --info-foreground: oklch(0.985 0 0);
    --focus:   oklch(0.45 0.18 260);   /* must be >=3:1 on background, card, sidebar */
  }
  .dark {
    color-scheme: dark;
    --success: oklch(0.72 0.15 150);   --success-foreground: oklch(0.145 0 0);
    --warning: oklch(0.41 0.11 46);    --warning-foreground: oklch(0.99 0.02 95);
    --info:    oklch(0.72 0.12 250);   --info-foreground: oklch(0.145 0 0);
    --focus:   oklch(0.75 0.14 260);
  }
  @theme inline {
    --color-success: var(--success);  --color-success-foreground: var(--success-foreground);
    --color-warning: var(--warning);  --color-warning-foreground: var(--warning-foreground);
    --color-info: var(--info);        --color-info-foreground: var(--info-foreground);
    --color-focus: var(--focus);
  }
  ```
  (OKLCH values for success/info/focus are placeholders; they must be validated with a contrast checker in both modes before use. Only the warning pair is from shadcn's docs.)
- Example `motion.css`:
  ```css
  @theme {
    --ease-out-quint: cubic-bezier(0.22, 1, 0.36, 1);
    --ease-in-quint: cubic-bezier(0.64, 0, 0.78, 0);
    /* --ease-spring: linear(...);  generate from a spring (stiffness/damping) offline */
  }
  :root { --duration-fast: 140ms; --duration-base: 200ms; --duration-slow: 320ms; }
  @media (prefers-reduced-motion: reduce) {
    :root { --tw-enter-scale: 1; }  /* see Base UI section: neutralise transforms, keep fades */
  }
  ```
  (Note: `--tw-enter-*` are `@property`-registered with `inherits: false` (repo tw-animate.css), so setting them on `:root` will NOT reach popups; the reduced-motion rule must target the popup elements themselves, e.g. `[data-slot$="-content"]`.)
- Example `slots.css` (unlayered on purpose):
  ```css
  /* Overrides of generated shadcn classes. Unlayered so they beat @layer utilities. Keep short. */
  :focus-visible { outline: 2px solid var(--focus); outline-offset: 2px; }
  [data-slot="dropdown-menu-content"], [data-slot="select-content"], [data-slot="tooltip-content"] {
    --tw-duration: var(--duration-fast); --tw-ease: var(--ease-out-quint);
  }
  [data-slot="dialog-content"], [data-slot="sheet-content"] {
    --tw-duration: var(--duration-base); --tw-ease: var(--ease-out-quint);
  }
  [data-slot="table-cell"] { font-variant-numeric: tabular-nums; }
  ```
- Fonts: `import '@fontsource-variable/geist'; import '@fontsource-variable/geist-mono';` in `resources/js/app.tsx`; in `@theme inline`: `--font-sans: 'Geist Variable', ui-sans-serif, system-ui, sans-serif; --font-mono: 'Geist Mono Variable', ui-monospace, monospace;`; remove the bunny.net links from `app.html` and the CSP allowance for it.

### Gaps
- Placeholder OKLCH values have not been contrast-validated (except shadcn's warning pair and the existing tokens computed above).
- I did not check whether `shadcn add` rewrites or reorders `@import` lines in `app.css`; verify after the next `npx shadcn add`.
