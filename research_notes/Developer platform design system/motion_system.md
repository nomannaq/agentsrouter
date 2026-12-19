# Motion system for agentsrouter.io (springs, morph and liquid/gooey effects in a developer dashboard)

Research date: 2026-12-19. Browser-support facts come from MDN browser-compat-data v8.1.14 (timestamp 2026-12-17), unless another source is named. At that date the current versions are Chrome 159 (2026-12-08), Firefox 162 (2026-12-08) and Safari 27.3 (2026-12-14).

## 1. How established systems define motion tokens

### Takeaway
Mature systems tokenise motion in two ways. Duration and cubic-bezier systems (Carbon, Fluent 2) split durations into a fast/moderate/slow ladder of roughly 50–700 ms. Spring systems (Material 3 Expressive, SwiftUI, Motion) use a small matrix of named springs. M3 splits its springs into **spatial** springs, which may overshoot and move position or size, and **effects** springs, which are critically damped and drive opacity and colour, at fast, default and slow speeds. Carbon's "productive vs expressive" split maps directly onto a dev tool: productive by default, expressive only for occasional, important moments.

### Cited Findings
**Material 3 (official Compose source code, the authoritative values; the m3.material.io page did not render for the fetch tool)**
- M3 **Standard** scheme, as dampingRatio / stiffness:
  - Spatial: fast 0.9 / 1400, default 0.9 / 700, slow 0.9 / 300.
  - Effects: fast 1.0 / 3800, default 1.0 / 1600, slow 1.0 / 800.
  - Source: [StandardMotionTokens.kt](https://github.com/androidx/androidx/blob/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/StandardMotionTokens.kt)
- M3 **Expressive** scheme:
  - Spatial: fast 0.6 / 800, default 0.8 / 380, slow 0.8 / 200.
  - Effects: identical to Standard (1.0 / 3800, 1600, 800). Expressiveness lives only in spatial springs; effects never bounce.
  - Source: [ExpressiveMotionTokens.kt](https://github.com/androidx/androidx/blob/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/ExpressiveMotionTokens.kt)
- Spatial tokens cover position, size and layout; effects tokens cover fade, scale and colour. Speed tokens are semantic (fast, default, slow) rather than milliseconds. These descriptions come from third-party sources only, so treat them as secondary — [expressive_m3 (pub.dev)](https://pub.dev/packages/expressive_m3); [community M3 motion skill](https://skills.sh/shelbeely/shelbeely-agent-skills/material-design-3-motion)

**IBM Carbon**
- **Productive** motion is efficient, responsive and subtle. Use it for task focus: button states, dropdowns, revealing information, rendering tables and visualisations — [Carbon motion](https://carbondesignsystem.com/elements/motion/overview/)
- **Expressive** motion is lively and highly visible. Reserve it for "occasional, important moments": opening a page, the primary action button, system alerts and notifications — [Carbon motion](https://carbondesignsystem.com/elements/motion/overview/)
- Durations: fast-01 70 ms (button and toggle micro-interactions), fast-02 110 ms (fades), moderate-01 150 ms (small expansion), moderate-02 240 ms (expansion, toast), slow-01 400 ms (large expansion, important notifications), slow-02 700 ms (background dimming) — [Carbon motion](https://carbondesignsystem.com/elements/motion/overview/)
- Curves:
  - Productive: standard (0.2, 0, 0.38, 0.9), entrance (0, 0, 0.38, 0.9), exit (0.2, 0, 1, 0.9).
  - Expressive: standard (0.4, 0.14, 0.3, 1), entrance (0, 0, 0.3, 1), exit (0.4, 0.14, 1, 1).
  - Duration should scale with distance and size, on a non-linear scale.
  - Source: [Carbon motion](https://carbondesignsystem.com/elements/motion/overview/)

**Microsoft Fluent 2** (token source code)
- Durations: ultraFast 50 ms, faster 100, fast 150, normal 200, gentle 250, slow 300, slower 400, ultraSlow 500 — [fluentui durations.ts](https://github.com/microsoft/fluentui/blob/master/packages/tokens/src/global/durations.ts)
- Curves — [fluentui curves.ts](https://github.com/microsoft/fluentui/blob/master/packages/tokens/src/global/curves.ts):
  - decelerateMax (0.1, 0.9, 0.2, 1), decelerateMid (0, 0, 0, 1), decelerateMin (0.33, 0, 0.1, 1)
  - accelerateMax (0.9, 0.1, 1, 0.2), accelerateMid (1, 0, 1, 1), accelerateMin (0.8, 0, 0.78, 1)
  - easyEaseMax (0.8, 0, 0.2, 1), easyEase (0.33, 0, 0.67, 1), linear
- Guidance — [Fluent 2 motion](https://fluent2.microsoft.design/motion):
  - Use a quick fade between top-level destinations rather than sliding large elements.
  - Constrain motion to the focused element.
  - Give larger elements and longer distances more time.
  - Linear easing is only for constant-rate motion such as rotation.
  - Stagger large sets, but skip staggering for very large groups.
  - Provide a "no motion" setting.

**Apple SwiftUI**
- `Spring(duration: 0.5, bounce: 0.0)` is the default.
  - `duration` "defines the pace of the spring… approximately equal to the settling duration, but for springs with very large bounce values, will be the duration of the period of oscillation".
  - `bounce` 0 is critically damped. Positive values up to 1.0 approach undamped oscillation; negative values down to -1.0 are overdamped.
  - Source: [Apple: Spring init(duration:bounce:)](https://developer.apple.com/documentation/swiftui/spring/init(duration:bounce:))
- SwiftUI also exposes `init(response:dampingRatio:)`, `init(mass:stiffness:damping:allowOverDamping:)` and `init(settlingDuration:dampingRatio:epsilon:)` — [Apple: Spring](https://developer.apple.com/documentation/swiftui/spring/init(duration:bounce:))

**Motion (motion.dev, the successor to Framer Motion)**
- Spring options — [motion.dev spring docs](https://motion.dev/docs/spring):
  - `visualDuration` "factors in the velocity of any animation it interrupts"; most of the motion completes by then and the bounce follows.
  - `bounce` ranges from -1 to 1; 0 is critically damped; negative values are overdamped but arrive at the same time.
  - Physics defaults: stiffness 100, damping 10, mass 1.
- Source defaults: duration 800 ms, bounce 0.3, visualDuration 0.3 s; minimum damping ratio 0.05 — [motion spring.ts](https://github.com/motiondivision/motion/blob/main/packages/motion-dom/src/animation/generators/spring.ts)

**Emil Kowalski** (author of Sonner and Vaul) — [Emil Kowalski: great animations](https://emilkowal.ski/ui/great-animations)
- Animations "should also usually be shorter than 300ms".
- Use `ease-out` for snappy responses.
- "never animate keyboard initiated actions". Raycast, which has no animations, is the example.
- Animate only where motion adds information, such as state changes or modal enter and exit.
- Animate `transform` and `opacity`; keep animations interruptible.
- The Sonner toast is a deliberate exception: slightly slower, using `ease`, for elegance.

**Nexvyn UI (given input) compared with liquid-gooey source**
- Nexvyn's `out` easing, cubic-bezier(0.22, 1, 0.36, 1), is exactly liquid-gooey's default ease for `{duration}` transitions. It is also liquid-gooey's non-overshooting fallback when `linear()` is unsupported. The overshooting fallback is cubic-bezier(0.34, 1.56, 0.64, 1) — [liquid-gooey spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)
- Nexvyn's `moderate` spring {300, 24, 1} is exactly liquid-gooey's default for a partial custom spring config — [liquid-gooey spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)
- liquid-gooey presets, confirmed in source: snappy {480, 34, 1}, smooth {190, 26, 1}, bouncy {320, 17, 1}. The default when no transition is given is `smooth` — [liquid-gooey spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)

### Inferences
- Nexvyn and liquid-gooey share easing and spring DNA, so adopting both causes no visual clash.
- Fluent's 50/100/150/200/300 ms ladder and Carbon's 70/110/150/240/400 ms ladder bracket Nexvyn's 50/120/200/320 ms. Nexvyn's values are mainstream, not exotic.
- M3's split is the most useful idea to copy: **effects springs never bounce; only spatial springs may**. That gives a built-in guard against bouncy opacity and colour.
- Carbon's productive/expressive split is the right framing for a B2B tool: productive by default, expressive only at named moments. This is the same idea as Nexvyn's "one signature moment per component".

### Gaps
- Vercel Geist, Linear, Stripe and Radix default motion values were not found in primary sources in this pass, so no numbers are given for them.
- Emil Kowalski's specific Vaul/Sonner curve values (for example, Vaul's drawer curve) were not verified. The fetched article gives no cubic-bezier values.
- The m3.material.io motion pages did not render for the fetch tool. M3 values come from the official androidx Compose source, which is primary but not the docs page.
- bencho.dev/blocks (the user's reference): the index page names no animation library, spring values or easings. It lists 43 React blocks grouped by interaction (Press 13, Hover 12, Drag 11, Select 3, Type 2, Slide 1, Swipe 1). The names suggest liquid or morph effects ("Liquid toggle", "Create menu", "Glass bubble", "Toast stack", "Rolling counter", "Slide to confirm"), but the page does not confirm the implementation — [bencho.dev/blocks](https://bencho.dev/blocks). Individual block sources were not inspected. Note that "Rolling counter" and "Slide to confirm" fall into the calm zones (money, confirmation) in section 3 and should not be copied into billing or destructive flows.

## 2. Duration/bounce compared with stiffness/damping: conversion and which to tokenise

### Takeaway
Tokenise springs as **duration + bounce** (perceptual, designer-readable) and store the derived stiffness/damping alongside them for libraries that need physics (liquid-gooey takes `{stiffness, damping, mass}`). The conversion is closed-form; Motion's source code defines it.

### Cited Findings
- Motion maps bounce to damping ratio "as SwiftUI does": ζ = 1 − bounce for bounce ≥ 0, with ζ floored at 0.05; for negative bounce, ζ = 1 / (1 + bounce) — [motion spring.ts](https://github.com/motiondivision/motion/blob/main/packages/motion-dom/src/animation/generators/spring.ts)
- Motion's `visualDuration` conversion (mass 1) — [motion spring.ts](https://github.com/motiondivision/motion/blob/main/packages/motion-dom/src/animation/generators/spring.ts):
  - ω₀ = 2π / (1.2 × visualDuration)
  - stiffness = ω₀²
  - damping = 2 × ζ × √stiffness
- Plain `duration` (not `visualDuration`) is solved numerically (`findSpring`, ported from Framer), assuming a start from rest — [motion spring.ts](https://github.com/motiondivision/motion/blob/main/packages/motion-dom/src/animation/generators/spring.ts)
- **Gotcha:** a Motion plan document says `visualDuration` passed **without** `bounce` was silently ignored from its release (PR #2912, Nov 2024), falling back to the default 100/10 physics. Current `main` computes `options.bounce || 0`, so it appears fixed on main. Released-version status is unverified — [motion plan 030](https://github.com/motiondivision/motion/blob/main/plans/030-spring-visual-duration-without-bounce.md)
- liquid-gooey simulates the spring at 240 Hz until |x−1| < 0.001 and |v| < 0.02 hold for 64 ms. It then samples 24–120 points into a CSS `linear()` string, and the duration is that settle time — [liquid-gooey spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)

### Inferences
Inverse conversion (mass m): ζ = c / (2√(k·m)); bounce = 1 − ζ; Motion `visualDuration` = 2π / (1.2·√(k/m)).

I computed the table below with those formulas plus a numerical simulation using liquid-gooey's settle criterion. It is derived, not quoted. Columns:
- **"Swift period"** is 2π/ω₀. It is a commonly used approximation of SwiftUI `duration`, and its exact equivalence is unverified (see Gaps).
- **t95** is the time to reach 95% of travel, roughly when the motion "looks done".
- **settle** is the liquid-gooey settle time, which becomes its CSS transition duration.

| Spring | k | c | m | ζ | bounce | Motion visualDuration | Swift period | t95 | settle (CSS duration) | overshoot |
|---|---|---|---|---|---|---|---|---|---|---|
| Nexvyn fast | 400 | 30 | 0.8 | 0.84 | 0.16 | 234 ms | 281 ms | 162 ms | 404 ms | 0.7% |
| Nexvyn press | 700 | 32 | 1 | 0.60 | 0.40 | 198 ms | 237 ms | 96 ms | 421 ms | 9.1% |
| Nexvyn moderate = LG default | 300 | 24 | 1 | 0.69 | 0.31 | 302 ms | 363 ms | 166 ms | 594 ms | 4.8% |
| Nexvyn settle | 260 | 26 | 1 | 0.81 | 0.19 | 325 ms | 390 ms | 213 ms | 544 ms | 1.3% |
| LG snappy | 480 | 34 | 1 | 0.78 | 0.22 | 239 ms | 287 ms | 149 ms | 408 ms | 2.0% |
| LG smooth | 190 | 26 | 1 | 0.94 | 0.06 | 380 ms | 456 ms | 314 ms | 550 ms | 0% |
| LG bouncy | 320 | 17 | 1 | 0.48 | 0.52 | 293 ms | 351 ms | 123 ms | 825 ms | 18.3% |
| M3 std fast spatial | 1400 | 67.3 | 1 | 0.90 | 0.10 | 140 ms | 168 ms | 108 ms | 215 ms | ~0.1% |
| M3 std default spatial | 700 | 47.6 | 1 | 0.90 | 0.10 | 198 ms | 237 ms | 152 ms | 309 ms | ~0.1% |
| M3 std slow spatial | 300 | 31.2 | 1 | 0.90 | 0.10 | 302 ms | 363 ms | 232 ms | 476 ms | ~0.1% |
| M3 fast effects | 3800 | 123.3 | 1 | 1.00 | 0 | 85 ms | 102 ms | 78 ms | 172 ms | 0% |
| M3 default effects | 1600 | 80 | 1 | 1.00 | 0 | 131 ms | 157 ms | 119 ms | 251 ms | 0% |
| M3 slow effects | 800 | 56.6 | 1 | 1.00 | 0 | 185 ms | 222 ms | 168 ms | 339 ms | 0% |
| M3 expr fast spatial | 800 | 33.9 | 1 | 0.60 | 0.40 | 185 ms | 222 ms | 90 ms | 394 ms | 9.4% |
| M3 expr default spatial | 380 | 31.2 | 1 | 0.80 | 0.20 | 269 ms | 322 ms | 174 ms | 458 ms | 1.5% |
| M3 expr slow spatial | 200 | 22.6 | 1 | 0.80 | 0.20 | 370 ms | 444 ms | 240 ms | 612 ms | 1.5% |

What the table shows:
- **A spring's CSS duration is much longer than its perceived duration.** liquid-gooey's snappy reaches 95% in about 150 ms but its `transition-duration` is 408 ms. Budget "under 300 ms" (Emil) against t95 or visualDuration, never against settle time.
- **Nexvyn "press" (ζ 0.60, 9% overshoot) is as bouncy as M3 *Expressive* fast spatial** (ζ 0.60, k 800). That is too lively for a press state seen hundreds of times a day. M3 Standard keeps every spatial spring at ζ 0.9.
- **LG bouncy (ζ 0.48, 18% overshoot, 825 ms settle) is far outside anything M3 ships.** Keep it for one marketing or celebration moment, if any.
- **Tokenisation advice:** store `{visualDuration, bounce}` as the source of truth, because a designer can reason about them, and generate `{stiffness, damping}` from them for liquid-gooey. Pass `bounce` explicitly to Motion because of the `visualDuration` gotcha above.

### Gaps
- Apple documents SwiftUI `duration` only as "approximately equal to the settling duration". I did not find Apple's exact closed-form duration → stiffness formula on the fetched page. The "Swift period" column (2π/ω₀) is the common approximation and is unverified against Apple's implementation.

## 3. Where expressive effects (morph, liquid, gooey) belong and where motion must stay calm

### Takeaway
Use productive motion everywhere by default. Allow expressive spring, morph and liquid effects only on low-frequency, high-meaning, reversible moments. Never use them on dense data (tables, logs, Activity), money values, destructive confirmations, keyboard-driven actions, or anything that updates on a polling loop.

### Cited Findings
- Carbon productive motion is for task focus, including "rendering tables and visualizations". Expressive motion is for "occasional, important moments" such as the primary action and system alerts — [Carbon motion](https://carbondesignsystem.com/elements/motion/overview/)
- "never animate keyboard initiated actions". Frequent actions would feel slow and disconnected; Raycast has no animations — [Emil Kowalski](https://emilkowal.ski/ui/great-animations)
- Fluent 2: use a quick fade for top-level navigation rather than sliding large elements, constrain motion to the focused element, and give important elements more prominent motion — [Fluent 2 motion](https://fluent2.microsoft.design/motion)
- M3: effects springs (opacity, colour) are always critically damped (ζ = 1.0) in both Standard and Expressive schemes — [ExpressiveMotionTokens.kt](https://github.com/androidx/androidx/blob/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/ExpressiveMotionTokens.kt)
- liquid-gooey's intended uses — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md):
  - Morph: blobs merge on contact, for example a plus-menu that "splits like droplets".
  - Move: a liquid trail behind an element you move, such as an indicator or slider.
- Project context: the dashboard uses Inertia polling every few seconds for live data — [AGENTS.md](../../AGENTS.md)

### Inferences (proposed usage map for agentsrouter.io)
**Allowed signature moments**, at most one per component:
- Sidebar or tab **active indicator**: liquid-gooey `Move` trail, `snappy`.
- Segmented controls in non-dangerous settings: `Move`.
- Org switcher or "New" plus-menu opening: `Morph` split.
- Copy-API-key button morphing to "Copied" (icon swap with a spring scale).
- Onboarding checklist step completion.
- Successful top-up confirmation.
- Command palette open (effects spring only, no bounce, because it is keyboard-triggered).

**Calm zones**, using effects or fade only, or no motion:
- **Activity and call tables and logs.** No row enter animations on poll refresh. A new row may use a single opacity or background highlight fade of 1–2 s at most, with no movement.
- **Money.** Balance, price lines, ledger, budgets and top-up amounts: no count-up tickers, springs or morphs. Numbers change instantly. Optional colour flash only.
- **Destructive actions.** Revoke key, delete org, remove member: dialog enter uses the effects spring or the `out` curve with no overshoot. Nothing bounces near a red button.
- **Security guard settings.** Monitor, annotate, redact, block and fail-open/closed have consequences. Use a plain indicator slide (ζ ≥ 0.9), not liquid.
- **Forms and validation.** No shake animation. Show errors with colour and text, plus at most a fade.
- **Keyboard actions** (⌘K items, shortcuts, arrow-key list navigation): instant.

**Frequency rule:**
- Seen 100+ times a day (hover, press, menu, tooltip, tab switch): ≤ 150 ms perceived, or instant.
- Seen a few times a day (dialog, sheet, org switch): 200–320 ms.
- Seen once (onboarding, first top-up): may use showcase timing.

### Gaps
- No primary source gives a quantitative "100×/day" threshold. That rule is a synthesis of Emil's keyboard and frequency guidance and Carbon's productive/expressive split.

## 4. CSS-only springs and platform features (linear(), @starting-style, allow-discrete, View Transitions, Base UI hooks)

### Takeaway
As of December 2026, all of these are supported in Chrome, Firefox and Safari:
- `linear()` easing
- `@starting-style`
- `transition-behavior: allow-discrete`
- same-document View Transitions

Cross-document View Transitions only just reached Firefox (162, Dec 2026). Inertia is a single-page app, so it needs only same-document `startViewTransition`, which it supports natively. Base UI's `data-starting-style` and `data-ending-style` cover most popup and menu motion with plain CSS transitions.

### Cited Findings
Browser support, from MDN BCD v8.1.14 (2026-12-17):

| Feature | Chrome | Firefox | Safari | Source |
|---|---|---|---|---|
| CSS `linear()` easing | 113 | 112 | 17.2 | [MDN linear()](https://developer.mozilla.org/en-US/docs/Web/CSS/easing-function/linear) |
| `@starting-style` | 117 | 129 | 17.5 | [MDN @starting-style](https://developer.mozilla.org/en-US/docs/Web/CSS/@starting-style) |
| `transition-behavior` (allow-discrete) | 117 | 129 | 17.4 | [MDN transition-behavior](https://developer.mozilla.org/en-US/docs/Web/CSS/transition-behavior) |
| `document.startViewTransition()` (same-document) | 111 | 144 | 18 | [MDN View Transition API](https://developer.mozilla.org/en-US/docs/Web/API/View_Transition_API) |
| `startViewTransition` options (types) | 125 | 147 | 18.2 | [MDN Document.startViewTransition](https://developer.mozilla.org/en-US/docs/Web/API/Document/startViewTransition) |
| `@view-transition` (cross-document) | 126 | 162 (released 2026-12-08) | 18.2 | [MDN @view-transition](https://developer.mozilla.org/en-US/docs/Web/CSS/@view-transition) |
| `interpolate-size` (animate to `height: auto`) | 129 | not supported | Technology Preview only | [MDN interpolate-size](https://developer.mozilla.org/en-US/docs/Web/CSS/interpolate-size) |
| `calc-size()` | 129 | not supported | not supported | [MDN calc-size()](https://developer.mozilla.org/en-US/docs/Web/CSS/calc-size) |

**Inertia (v3 docs)** — [Inertia view transitions](https://laravel.com/inertia/docs/v3/view-transitions)
- Enable per visit with `router.visit(url, { viewTransition: true })` or the `<Link viewTransition>` prop in React.
- Enable globally with `createInertiaApp({ defaults: { visitOptions: () => ({ viewTransition: true }) } })`.
- Browsers without support "gracefully fall back".
- The default is a cross-fade. Shared elements use matching `view-transition-name`.

**Base UI** — [Base UI animation handbook](https://base-ui.com/react/handbook/animation)
- Components expose `data-starting-style` and `data-ending-style`. Base UI recommends **CSS transitions over keyframes** because transitions can be cancelled midway and reverse smoothly.
- Exit animations are detected automatically:
  - CSS animations are always detected.
  - Motion animations are detected only if they animate `opacity`.
  - Otherwise use `eventDetails.preventUnmountOnClose()` plus `actionsRef.current.unmount()`.
- `--transform-origin` is provided so popups scale from their anchor.
- Motion integration works with `AnimatePresence`, `<Portal keepMounted>` and the `render` prop.

**liquid-gooey**
- Compiles springs to cached CSS `linear()` easings, so element and silhouette share one composited transition. It falls back to cubic-bezier where `linear()` is unsupported, detected with `CSS.supports('transition-timing-function','linear(0, 1)')` — [liquid-gooey spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)
- It also evaluates the `linear()` curve in JavaScript, so item motion can run on the same rAF clock that draws the silhouette. Otherwise, "in Safari, where SVG-filter work makes such stalls routine, the content visibly sailed away from its own liquid" — [liquid-gooey spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)

### Inferences
**Recommended stack for this repo:**
- **CSS transitions with `linear()` spring strings for 90% of motion.**
  - Base UI popups, menus, tooltips and dialogs via `[data-starting-style]` / `[data-ending-style]`.
  - Native `<dialog>` and popover via `@starting-style` + `transition-behavior: allow-discrete`.
- **No JS animation library needed for v1.**
- Add Motion only if a component needs velocity-preserving interruption (drag, gesture) or layout animation. CSS transitions reverse from the current value but do not carry velocity into a spring.
- **Generate spring easings at build time:** precompute `linear()` strings from the token table, as liquid-gooey does at runtime, and emit them as CSS custom properties. Fallback is unnecessary for the 2026 browser matrix (`linear()` has been in all engines since 2023).

**Page transitions:**
- Enable Inertia `viewTransition` globally with a short root cross-fade (~150–200 ms).
- Give the page `<main>` a `view-transition-name` so the sidebar and top bar do not fade.
- Do not slide whole pages (Fluent: top-level navigation should be a quick fade).
- Under reduced motion, keep the cross-fade, or set `::view-transition-group(*) { animation-duration: 0s }`.

**Height animation:**
- Do not rely on `interpolate-size` or `calc-size()` (Chrome-only in Dec 2026).
- Use Base UI's measured-height CSS variables for Collapsible and Accordion. They are not covered in the fetched page; verify the names in the Base UI Collapsible docs.

### Gaps
- I did not verify Base UI's exact height variable names (`--collapsible-panel-height`, `--accordion-panel-height`) or Tailwind v4's `starting:` variant in this pass.
- Whether Inertia's `viewTransition` interacts badly with Inertia polling or partial reloads is not documented. It is presumably opt-in per visit, so polling (`router.reload`) would not trigger transitions unless the global default applies to reloads too. This needs a quick test.

## 5. Gooey effect techniques, their costs, and how liquid-gooey avoids them

### Takeaway
The classic gooey effect (an SVG `feGaussianBlur` followed by an alpha-contrast `feColorMatrix`, applied to HTML through CSS `filter: url(#goo)`) blurs real text, kills shadows and is broken in WebKit. liquid-gooey instead filters only an SVG silhouette layer drawn *behind* crisp, unfiltered DOM, and keeps the filter cost bounded with a sleeping rAF loop.

### Cited Findings
- liquid-gooey on the classic approach — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md):
  - Running blur and alpha-contrast over real UI makes "text go soft, images smear, shadows become impossible (the contrast step eats them), and Safari renders it wrong".
  - "WebKit's CSS `url()` filters on HTML are broken anyway".
- The library's two-layer architecture — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md):
  - The silhouette is an SVG blob per item that mirrors geometry and carries the goo and shadow filter chain. Filters on SVG content "render identically in Chrome, Firefox and Safari".
  - The content layer is real, unfiltered DOM with transparent backgrounds, so focus rings, hit targets and ARIA are never filtered.
- Group defaults: blur 6, contrast 18, filterPadding 24 px, fill `#fff` — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md)
- Shadows are rebuilt in-filter using `feMorphology` (spread), `feOffset`, `feGaussianBlur`, `feFlood` and `feComposite`. The alpha is binarized once with matrix `0 0 0 60 -29.5` because "every full-region pass costs real milliseconds on WebKit's CPU rasterizer" — [liquid-gooey filter.tsx](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/filter.tsx)
- Performance — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md):
  - One rAF loop per group sleeps after ~0.5 s of stillness and wakes on MutationObserver, transition, ResizeObserver or pointer events, so idle cost is zero.
  - Dissolve renders only near contact.
- Caveats — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md):
  - `morph.shape` writes `filter: blur()` onto the element mid-morph.
  - Dissolve writes `mask-image` onto `<img>`.
  - Rotation is not mirrored (v1).
- Licence and packaging: MIT, ESM and CJS with types, `sideEffects: false`, React ≥ 18 peer dependency — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md)

### Inferences
- **Cost budget:** SVG filter regions are rasterised. On WebKit this happens on the CPU, according to the library's own comments, so cost scales with filter-region area × number of passes. Rules:
  - Keep liquid groups small (a nav rail, a segmented control, a plus-menu), never full-page or full-table.
  - Keep blur ≤ ~8.
  - Use few shadow layers inside a liquid group.
- **Theme fit:** `fill` defaults to `#fff`. For shadcn light and dark themes, pass `fill="var(--…)"`, or a resolved colour if SVG `floodColor` does not accept CSS variables in the target browsers (verify). Give content transparent backgrounds.
- **Visual conflicts:** do not combine liquid items with shadcn components that set their own `filter`, `mask` or background on the same element. Wrap the component instead. This is consistent with the "don't hand-edit components/ui" rule in AGENTS.md.
- **Single-source risk:** "WebKit CSS `url()` filters on HTML are broken" comes from the library author only. I did not find a WebKit bug link in this pass, so treat it as plausible rather than proven.

### Gaps
- I did not find independent benchmarks (frame time per filter region) for SVG goo filters on Safari compared with Chrome.
- I did not find a WebKit bug-tracker reference for CSS `filter: url()` on HTML elements.
- I did not check liquid-gooey's npm download and maintenance status, or its bundle size.

## 6. Accessibility (WCAG 2.2, prefers-reduced-motion, vestibular triggers)

### Takeaway
Reduced motion should **reduce, not remove** motion. Under `prefers-reduced-motion: reduce`, replace spatial motion (translate, scale, morph, liquid, parallax, page slides) with opacity or colour changes or instant changes, and keep short fades. WCAG counts opacity and colour changes as non-motion animation, but blur does count as motion under the latest errata.

### Cited Findings
- **SC 2.3.3 Animation from Interactions (AAA):** motion animation triggered by interaction "can be disabled, unless the animation is essential" — [W3C Understanding 2.3.3](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions.html)
- Definitions — [W3C Understanding 2.3.3](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions.html):
  - Motion animation is "addition of steps between conditions to create the illusion of movement or to give a sense of a smooth transition".
  - Colour and opacity changes are **not** motion animation unless they change perceived size, shape or position.
  - An errata amends the definition so blurring is no longer excluded, which means blur counts as motion.
- The cited vestibular triggers are non-essential scroll-linked movement and parallax scrolling. Sufficient techniques are C39 (CSS `prefers-reduced-motion`), SCR40 (the same query in JavaScript) and a user setting that prevents animation — [W3C Understanding 2.3.3](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions.html)
- **SC 2.2.2 Pause, Stop, Hide (Level A)** covers animation that starts automatically. It requires a way to pause, stop or hide moving, blinking or scrolling content that starts automatically, lasts more than 5 seconds and is shown in parallel with other content — [W3C Understanding 2.2.2](https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide.html). The 2.3.3 page confirms the scoping; I did not re-fetch the 5-second wording on the 2.2.2 page in this session.
- Fluent 2: provide a "no motion" setting, constrain motion to the focused element, and convey animated information through ARIA live regions too — [Fluent 2 motion](https://fluent2.microsoft.design/motion)
- Emil Kowalski: under `prefers-reduced-motion: reduce`, swap motion for a gentler effect "such as fading instead of bouncing" — [Emil Kowalski](https://emilkowal.ski/ui/great-animations)
- liquid-gooey:
  - Component-driven transitions "collapse to instant snaps" under reduced motion.
  - `resolveTransition(…, reducedMotion=true)` returns `{duration: 0, easing: 'linear'}`.
  - The content layer is real DOM, so focus and ARIA are unaffected.
  - Sources: [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md); [spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)

### Inferences
**Reduced-motion rules for agentsrouter:**
1. All spatial tokens resolve to `0ms` or to an opacity crossfade under `@media (prefers-reduced-motion: reduce)`.
2. Effects tokens (opacity, colour) stay, capped at the `fast` duration.
3. liquid-gooey groups snap. Its blur-based `morph.shape` and `contentBlur` must be off, because blur counts as motion.
4. Inertia view transitions become a plain fade or no transition.
5. No autoplaying loops longer than 5 s anywhere in the dashboard. Polling refreshes must not move content: no reordering animations and no sliding rows.

**In-app setting:** optionally add a "Reduce motion" toggle that sets a `data-motion="reduce"` attribute. It is cheap, and it goes beyond the AAA requirement. Not needed for v1.

Loading spinners and skeleton shimmer are informational. Skeleton shimmer is a sweep (motion), so under reduce, swap it for a static or pulsing-opacity skeleton.

### Gaps
- I found no authoritative quantitative thresholds for "large-scale motion" (for example, a percentage of viewport) in WCAG. Treat page-wide slides and zooms as triggers, by convention.

## 7. Performance

### Takeaway
Animate only `transform` and `opacity`, and `clip-path` with care. Use CSS transitions or WAAPI so motion survives main-thread stalls. Keep SVG filters (liquid) confined to small regions with idle sleep.

### Cited Findings
- `transform` and `opacity` trigger only compositing, while padding and margin trigger layout and paint. CSS and WAAPI stay smooth when the main thread is busy. The target is 60 fps — [Emil Kowalski](https://emilkowal.ski/ui/great-animations)
- The same article states that Framer Motion uses rAF and "is not hardware-accelerated". This may be dated for current Motion versions; I did not verify this pass — [Emil Kowalski](https://emilkowal.ski/ui/great-animations)
- liquid-gooey on compositing and stalls — [liquid-gooey README](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/README.md); [spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts):
  - It uses GPU-composited CSS transitions with "no per-frame JS".
  - It notes that a compositor-run transition keeps playing through main-thread stalls while JS-drawn content freezes. That is why it drives liquid items from one shared rAF clock.
- Nexvyn rule (given input): "animate only transform, opacity, clip-path, filter". By WCAG's errata, `filter: blur` is motion, so it must also be dropped under reduced motion — [W3C Understanding 2.3.3](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions.html)

### Inferences
- **Allow-list:** `transform`, `opacity`, `background-color`/`color` (effects only, short), and `clip-path` (sparingly). Allow `filter` only inside liquid-gooey or for small blur-in on popups. Never animate width, height, top, left or margin, except through Base UI measured-height variables on collapsibles.
- **Measure** with Chrome DevTools Performance (frames track, layout-shift and paint flashing) on a throttled-CPU profile (4×) and in Safari Web Inspector Timelines. Budget: no long frames over 16 ms during signature moments; liquid group idle CPU ≈ 0.
- **Never animate polling updates.** Inertia polling every few seconds would otherwise produce constant motion and constant work.

### Gaps
- I found no source-backed numbers for SVG filter cost compared with CSS filter cost per pixel. Recommend measuring locally on a Safari or M-series Mac and a mid-range Windows laptop.

## 8. Proposed token set and usage rules for agentsrouter.io

### Takeaway
Adopt Nexvyn's duration and easing ladder almost unchanged; it is mainstream and validated by Carbon and Fluent. Re-cut springs on M3's spatial/effects split, with low bounce for productive use. Reserve liquid-gooey's `snappy` for indicators and add one capped-bounce "signature" spring. Express every spring as both {visualDuration, bounce} and {stiffness, damping, mass}.

### Cited Findings
- The anchors for these values are cited in sections 1–2:
  - Carbon durations (70–700 ms) and the productive/expressive split — [Carbon](https://carbondesignsystem.com/elements/motion/overview/)
  - Fluent durations (50–500 ms) — [fluentui durations.ts](https://github.com/microsoft/fluentui/blob/master/packages/tokens/src/global/durations.ts)
  - M3 spring values — [Standard](https://github.com/androidx/androidx/blob/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/StandardMotionTokens.kt) / [Expressive](https://github.com/androidx/androidx/blob/androidx-main/compose/material3/material3/src/commonMain/kotlin/androidx/compose/material3/tokens/ExpressiveMotionTokens.kt)
  - liquid-gooey presets — [spring.ts](https://github.com/Jakubantalik/Libraries.dev/blob/main/packages/liquid-gooey/src/spring.ts)
  - Motion conversion formulas — [motion spring.ts](https://github.com/motiondivision/motion/blob/main/packages/motion-dom/src/animation/generators/spring.ts)
  - Chrome's view-transition example easings (0.4, 0, 1, 1) and (0, 0, 0.2, 1), as shown in the Inertia docs — [Inertia view transitions](https://laravel.com/inertia/docs/v3/view-transitions)

### Inferences (proposal)

**Durations** (for CSS transitions and keyframes):

| Token | Value | Use | Anchors |
|---|---|---|---|
| `--duration-instant` | 50 ms | hover colour, press feedback | Fluent ultraFast 50, Carbon fast-01 70 |
| `--duration-fast` | 120 ms | tooltip, small fades, menu exit | Fluent faster 100 / fast 150, Carbon fast-02 110 |
| `--duration-base` | 200 ms | popover and menu enter, page cross-fade, toast | Fluent normal 200, Carbon moderate-01 150 / -02 240 |
| `--duration-slow` | 320 ms | dialog and sheet enter, panel resize | Fluent slow 300, Carbon moderate-02 240 / slow-01 400 |
| `--duration-showcase` | 700 ms | onboarding or marketing only; never in daily flows | Carbon slow-02 700 |

- Exits are about 2/3 of the enter duration and use the `in` or `out` curve, never a spring with overshoot. This is a convention, not sourced.
- Drop Nexvyn's "ambient 1000 ms" from the dashboard (WCAG 2.2.2 risk if looping). Keep it for marketing only.

**Easings:**
- `--ease-out: cubic-bezier(0.22, 1, 0.36, 1)` — the default for enters. It matches Nexvyn and liquid-gooey; Emil's ease-out guidance; close to Fluent decelerateMin.
- `--ease-in-out: cubic-bezier(0.65, 0, 0.35, 1)` — on-screen movement from A to B. Nexvyn.
- `--ease-in: cubic-bezier(0.4, 0, 1, 1)` — exits and fade-outs. Chrome and Inertia view-transition example.
- `--ease-linear: linear` — spinners and progress only. Fluent.

**Springs.** Store {visualDuration, bounce} as the source; derive k/c with m = 1. Emit `--spring-*-easing: linear(...)` plus `--spring-*-duration: <settle ms>`.

| Token | visualDuration / bounce | stiffness / damping / mass | ζ | ≈ t95 / CSS settle | Overshoot | Use | Based on |
|---|---|---|---|---|---|---|---|
| `spring.effects` | 0.13 s / 0 | 1600 / 80 / 1 | 1.0 | 119 / 251 ms | 0 | opacity, colour, small scale-in (popover, tooltip, command palette) | M3 default effects |
| `spring.effects-fast` | 0.085 s / 0 | 3800 / 123 / 1 | 1.0 | 78 / 172 ms | 0 | press and release scale (0.97), checkbox tick | M3 fast effects |
| `spring.snappy` | 0.24 s / 0.22 | 480 / 34 / 1 | 0.78 | 149 / 408 ms | 2% | tab and sidebar indicator (liquid `Move`), toggles, segmented controls | liquid-gooey snappy ≈ Nexvyn fast |
| `spring.settle` | 0.20 s / 0.10 | 700 / 47.6 / 1 | 0.90 | 152 / 309 ms | ~0 | layout and spatial moves: sheet/drawer slide, list reorder (rarely), panel resize | M3 Standard default spatial |
| `spring.smooth` | 0.38 s / 0.06 | 190 / 26 / 1 | 0.94 | 314 / 550 ms | 0 | liquid `Morph` merges and splits (plus-menu, org switcher) | liquid-gooey smooth (its default) |
| `spring.signature` | 0.27 s / 0.20 | 380 / 31.2 / 1 | 0.80 | 174 / 458 ms | 1.5% | the one expressive moment per surface: copy-key "Copied" morph, onboarding step done, top-up success | M3 Expressive default spatial |

Not adopted for the dashboard:
- Nexvyn `press` {700, 32, 1}: ζ 0.6, 9% overshoot, as bouncy as M3 Expressive fast. Replace it with `spring.effects-fast` for presses.
- liquid-gooey `bouncy` {320, 17, 1}: 18% overshoot, 825 ms. Marketing site only.

**Usage rules** (proposed, to put in AGENTS.md and the design system):
1. **Productive by default.** Every component uses `effects` or `ease-out` + `fast`/`base`. Expressive (`signature`, liquid `Morph`) needs a named moment from the allowed list in section 3.
2. **One signature moment per component; at most one moving signature per screen at a time.**
3. **Effects never bounce.** Opacity, colour, blur and money never use a spring with bounce > 0.
4. **Frequency rule:**
   - 100+ times a day: ≤ `fast`, or instant.
   - Keyboard-initiated: instant or `effects-fast`.
   - Few times a day: `base`/`slow`/`settle`.
   - Once: `signature` or `showcase`.
5. **Calm zones**: tables, logs, Activity, money, destructive dialogs, guard and security settings, form errors, and polling updates are effects-only or no motion. No count-up numbers. No shake.
6. **Perceived ≤ 300 ms.** Budget against visualDuration and t95, not the CSS settle duration that springs emit.
7. **Compositor-only properties** (`transform`, `opacity`; `clip-path` sparingly; `filter` only inside liquid groups or popups).
8. **Interruptible**: prefer CSS transitions (Base UI `data-starting-style`/`data-ending-style`) over keyframes. Use Motion only when velocity must carry through an interruption (drag), and always pass `bounce` explicitly.
9. **Reduced motion**: spatial tokens become 0 ms or a crossfade, effects stay ≤ `fast`, liquid snaps (no blur-morph), and view transitions become a fade.
10. **Page navigation**: an Inertia `viewTransition` cross-fade on `<main>` only, `base` duration. No page slides.
11. **liquid-gooey scope**:
    - Small groups only: nav rail, segmented control, plus-menu.
    - blur ≤ 8.
    - Themed `fill`.
    - Transparent content backgrounds.
    - Never wrap tables or forms.
    - Wrap shadcn `ui/` components rather than editing them.

### Gaps
- Token values are a synthesis. They need visual validation in the real dashboard (light and dark, 60 Hz and 120 Hz screens, Safari) before they are frozen.
- I did not assess whether `linear()` strings with about 100 stops have measurable parse or perf cost when many are declared as custom properties. Likely negligible, but unmeasured.
