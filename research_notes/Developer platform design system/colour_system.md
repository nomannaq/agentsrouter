# Accessible OKLCH colour system for agentsrouter.io (light + dark), as of Dec 2026

Provenance labels used throughout:
- **[copied]**: the value is taken from the cited source.
- **[computed]**: I derived or checked the value myself with the script described under "Contrast", in `/tmp/colourcheck/` (cc.py, cvd.py, tokens.py, report.py). The script was not committed.
- **[proposed]**: my design choice. It is not taken from any source.

The current theme is `resources/css/app.css`. It holds the shadcn Neutral defaults and already has `@theme inline` mappings for every shadcn variable.

## 1. Methodology: scales (Radix, Geist, Tailwind, Primer) and why OKLCH

### Takeaway
Every mature system splits colour into a scale of steps, each with a defined job: backgrounds, then interactive fills, then borders, then solids, then text. Each mode gets its own tuned set of values. OKLCH fits this well because L tracks perceived lightness, which makes contrast predictable from L. Its pitfalls are out-of-gamut values that get clipped (shifting the hue) and the fact that OKLCH alone does not compute contrast.

### Cited Findings
- **Radix 12-step jobs:** 1 is the app background. 2 is the subtle background (striped tables, code blocks, cards, sidebars). 3, 4 and 5 are the component background in normal, hover and pressed/selected states. 6 is the subtle border on non-interactive components. 7 is the subtle border on interactive ones. 8 is the stronger border and focus ring. 9 is the solid background with the highest chroma. 10 is the hovered solid. 11 is low-contrast text. 12 is high-contrast text. — [Radix: Understanding the scale](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)
- Radix says steps 11 and 12 are "guaranteed to Lc 60 and Lc 90 APCA contrast ratio on top of a step 2 background from the same scale". — [Radix](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)
- Radix says "Most step 9 colors are designed for white foreground text". The exceptions are Sky, Mint, Lime, Yellow and Amber, which take dark text. — [Radix](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)
- **Geist:** 10 scales (gray, gray-alpha, blue, red, amber, green, teal, purple, pink), each with steps 100 to 1000. 100, 200 and 300 are the component background at default, hover and active. 400, 500 and 600 are the border at default, hover and active. 700 and 800 are the high-contrast background and its hover. 900 is secondary text and icons; 1000 is primary text and icons. Geist adds two page backgrounds, Background 1 and 2. It says to use solid gray by default and gray-alpha only when the background must show through. "P3 colors are used on supported browsers and displays." — [Vercel Geist colors](https://vercel.com/geist/colors)
- **Primer:** the neutral scale runs 0 to 13. Steps 0 to 5 are backgrounds, 7 and 8 are borders, 9 and 10 are text. The functional roles are accent ("Links, selected, active, and focus states, and neutral information"), success, attention ("Warning states, active processes"), danger and done. Each role has a *muted* bg/border pair for subtle emphasis and an *emphasis* bg that is "always combined with fgColor-onEmphasis". — [Primer color usage](https://primer.style/product/getting-started/foundations/color-usage/)
- **Tailwind v4 palette, in OKLCH [copied]:** neutral-500 `oklch(55.6% 0 0)`, zinc-500 `oklch(55.2% 0.016 285.938)`, blue-600 `oklch(54.6% 0.245 262.881)`, blue-700 `oklch(48.8% 0.243 264.376)`, red-600 `oklch(57.7% 0.245 27.325)`, amber-700 `oklch(55.5% 0.163 48.998)`, green-600 `oklch(62.7% 0.194 149.214)`, emerald-600 `oklch(59.6% 0.145 163.225)`. The docs page does not explain why Tailwind chose OKLCH. — [Tailwind colors](https://tailwindcss.com/docs/colors)
- Note: shadcn's current defaults reuse Tailwind's neutral values. Its light `--destructive` is red-600 and its dark `--sidebar-primary` `oklch(0.488 0.243 264.376)` is blue-700 [copied, from comparing the two sources above]. — [shadcn theming](https://ui.shadcn.com/docs/theming)
- **Why OKLCH:** its L is "perceived", unlike HSL's L. With predictable L you can choose text colours from lightness alone ("All backgrounds with L≥87% have good contrast with black text"). It can express P3 colours. Unlike LCH, it avoids the hue shift in blues when you change L or C. — [Evil Martians: OKLCH in CSS](https://evilmartians.com/chronicles/oklch-in-css-why-quit-rgb-hsl)
- **OKLCH pitfalls:** "not all combinations of L, C, and H will result in colors that are supported by every monitor". Chrome and Safari use "fast, but inaccurate, clipping", which can visibly change the hue. The recommendation is an sRGB value plus a P3 override inside `@media (color-gamut: p3)`. Also: "Developers should use APCA to detect contrast. Just OKLCH is not enough." — [Evil Martians](https://evilmartians.com/chronicles/oklch-in-css-why-quit-rgb-hsl)

### Inferences
- shadcn's variables already map onto the Radix steps:
  - `--background` is step 1 and `--sidebar`/`--muted` are step 2.
  - `--secondary` and `--accent` are steps 3 and 4.
  - `--border` is step 6 and `--input` is step 7.
  - `--ring` or a new `--border-strong` is step 8.
  - `--primary` is step 9 or 12.
  - `--muted-foreground` is step 11 and `--foreground` is step 12.

  I built the neutral scale below on that mapping.
- To avoid clipping, every proposed value is fitted inside sRGB: chroma is reduced until the colour is in gamut ([computed], see the table). A P3 layer can be added later in `@media (color-gamut: p3)`. Holding the sRGB values guarantees that the contrast figures are the ones users actually see.

### Gaps
- I did not verify current browser gamut-mapping behaviour (CSS Color 4 gamut mapping vs clipping) as of Dec 2026. The Evil Martians article's dates are mixed (2024 and 2025).
- Radix's own OKLCH values are not published on the pages I read; Radix publishes hex and P3. I did not copy Radix values.

## 2. Dark mode: tuned palette, elevation, no pure black or white, lower chroma

### Takeaway
Tune a separate dark palette; do not invert lightness. Use a dark grey, not black, for the base. Show elevation by making raised surfaces lighter, because shadows barely show in dark mode. Lower chroma on large surfaces, and use lighter, less saturated tones for coloured text.

### Cited Findings
- Material's dark theme recommends #121212, not pure black, as the surface. Higher surfaces get lighter through a semi-transparent white overlay. It prefers desaturated colours in dark mode. — [Material Design 2: Dark theme](https://m2.material.io/design/color/dark-theme). The page did not render for my fetch tool; this summary came from search-result snippets, so the exact overlay percentages and contrast numbers were **not** verified.
- Atlassian and other systems also use lighter surfaces for raised elevations and pair them with shadows. — [Atlassian elevation](https://atlassian.design/foundations/elevation) (search snippet only)
- Radix warns: "be careful when using saturated grays for your app background, especially in dark mode." — [Radix: Composing a palette](https://www.radix-ui.com/colors/docs/palette-composition/composing-a-palette)
- Okabe and Ito advise: "Avoid using red characters on dark background." — [Okabe & Ito, Color Universal Design](https://jfly.uni-koeln.de/color/)
- APCA says WCAG 2.x overstates contrast for dark colours. — [APCA in a Nutshell](https://git.apcacontrast.com/documentation/APCA_in_a_Nutshell)
- shadcn's default dark theme already layers surfaces: background L 0.145, card and popover L 0.205, secondary/muted/accent L 0.269. Borders use `oklch(1 0 0 / 10%)`. [copied] — [shadcn theming](https://ui.shadcn.com/docs/theming)

### Inferences
- The dark values proposed below [proposed/computed]:
  - Background is L 0.16 (#0c0d0f), not black.
  - Elevation steps by L: background 0.16, sidebar 0.18, card 0.19, popover 0.215, muted 0.23, secondary/hover 0.25 to 0.26.
  - Foreground is L 0.96, not pure white, which cuts glare.
- Status colours change *role* between modes. In light mode they are dark-ish (L≈0.52 to 0.55) with white text on them. In dark mode they are light (L≈0.74 to 0.80) with near-black text on them. This is the same polarity flip shadcn uses for `--primary` and `--destructive`.
- Dark red text gave only APCA Lc −50 to −54, although WCAG is 7.4:1 or more. This matches APCA's claim that WCAG flatters dark-mode pairs. Use dark red for icons, short labels and badges, not for paragraphs.
- I used solid colours rather than alpha for the dark borders, so their contrast can be computed exactly. Alpha borders (shadcn's `/10%`) also work, but their contrast depends on whatever is underneath.

### Gaps
- I could not verify Material's exact overlay table (the 1dp-to-24dp percentages) or its text-opacity figures because the page did not render.

## 3. Accent choice for a trustworthy B2B dev/security/money product, and where it goes

### Takeaway
Keep the UI neutral-led. `--primary` stays near-black in light mode and near-white in dark mode (shadcn default, Vercel-style). A single cool blue-indigo brand hue (H≈265) is reserved for focus, links, the active nav item, selection, info and chart-1. Important: shadcn's `--accent` is **not** a brand colour. It is the neutral hover and active fill, so the brand hue needs its own new token (`--brand`).

### Cited Findings
- In shadcn, `accent` means "Hover, focus, and active states"; `primary` means "High-emphasis actions and brand surfaces"; `muted` means "Subtle surfaces and helper or placeholder text". — [shadcn theming](https://ui.shadcn.com/docs/theming)
- Primer's accent role covers "Links, selected, active, and focus states, and neutral information". In other words, accent and info share one colour family. — [Primer](https://primer.style/product/getting-started/foundations/color-usage/)
- Radix pairs each accent with a gray tinted toward its hue, for example Slate with blue. — [Radix: Composing a palette](https://www.radix-ui.com/colors/docs/palette-composition/composing-a-palette)
- An Adobe consumer survey found 54% of respondents named blue the most trusted brand colour (black came next at 44%). This is self-reported survey data, not a peer-reviewed study. — [Adobe](https://www.adobe.com/express/learn/blog/best-color-combinations-that-build-trust) (via search summary)
- The meaning of blue varies by culture. In Europe and North America it reads as trust and power. — [Progress: colours for fintech](https://www.progress.com/blogs/how-choose-right-colors-fintech) (design blog, weak evidence)
- shadcn's own default dark `--sidebar-primary` is already blue, `oklch(0.488 0.243 264.376)`. — [shadcn theming](https://ui.shadcn.com/docs/theming)

### Inferences
- Choice [proposed]: brand hue **H 265**, a blue leaning slightly toward indigo. It sits between Tailwind blue-600/700 (H 263 to 264) and indigo (H 277). The reasons:
  - It is far from danger red (H 27), warning amber (H 60 to 80) and success green (H 155), so status colours stay unambiguous.
  - It reads as calm and trustworthy for money and security.
  - It is the hue shadcn already uses for its sidebar-primary.

  Neutrals carry the same hue at very low chroma (0.002 to 0.014), giving a "slate-ish" grey. This is the Radix "natural pairing" approach.
- Green or teal accents are a poor fit because they would collide with success. Red, orange and purple carry alarm or "AI-hype" connotations. (The last point is my opinion, not sourced.)
- Where the brand colour goes [proposed]:
  - `--ring` and `--sidebar-ring`.
  - `--sidebar-primary`, the active nav indicator.
  - Links and selected rows or tabs.
  - `--info`.
  - `--chart-1`.
  - At most one brand-coloured CTA per screen, through a `brand` button variant. Ordinary primary buttons stay neutral.

  This keeps the brand colour rare enough to signal "this is where focus or selection is".
- Option B, if the user wants a more colourful product: set `--primary` to `--brand`. The light value works directly because white text on it is 5.39:1. In dark mode, white on brand is 4.70:1, which also passes. Both figures are [computed].

### Gaps
- I found no rigorous study of colour and trust specific to developer tools. The evidence that blue means trust comes from consumer surveys and design blogs.

## 4. Semantic status colours (success, warning, danger, info)

### Takeaway
Each status gets four tokens:
- `--s`: text, icon, and solid fill.
- `--s-foreground`: text on the solid fill.
- `--s-subtle`: tinted background.
- `--s-border`: subtle tinted border.

That gives the Primer muted/emphasis pattern and the Radix 3/6/11 badge triplet. Warning text must be a dark amber-brown in light mode; yellow text fails. Status must never be shown by hue alone: in a deuteranopia simulation, light warning and danger become almost identical.

### Cited Findings
- shadcn's documented way to add a colour is to define it under `:root` and `.dark` and expose it with `@theme inline`. Its own example is a warning colour: `--warning: oklch(0.84 0.16 84); --warning-foreground: oklch(0.28 0.07 46)` in light and `--warning: oklch(0.41 0.11 46); --warning-foreground: oklch(0.99 0.02 95)` in dark. That example uses the yellow fill with dark text in light mode. [copied] — [shadcn theming](https://ui.shadcn.com/docs/theming)
- Radix's semantic pairings are: error with red, ruby, tomato or crimson; success with green, teal, jade, grass or mint; warning with yellow, amber or orange; info with blue, indigo, sky or cyan. — [Radix: Composing a palette](https://www.radix-ui.com/colors/docs/palette-composition/composing-a-palette)
- Radix's amber and yellow step-9 colours are designed for *dark* text. — [Radix](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale)
- Okabe and Ito: "Do not convey information in color only"; show differences "BOTH in color and shape"; avoid "colors that have the same brightness but different only in hue". — [Okabe & Ito](https://jfly.uni-koeln.de/color/)
- Tailwind amber-700 `oklch(55.5% 0.163 48.998)` is the usual "readable warning text" shade. [copied] — [Tailwind colors](https://tailwindcss.com/docs/colors)

### Inferences
- Hues [proposed]: success H 155 (between green and emerald), warning H 60 for text and H 80 to 85 for its subtle background and border, danger H 27 (shadcn and Tailwind red-600 use 27.3), info H 265 (the brand hue, following Primer).
- In light mode every `--s` value is placed at L 0.52 to 0.55. One value then serves as body text on white (5.0 to 5.9:1), as text on its own subtle background (4.6 to 5.3:1), and as a solid fill under white text (4.9 to 5.7:1). All figures [computed]. That lets one token cover badges, alerts, icons and solid buttons.
- Warning in light mode is therefore amber-brown `oklch(0.55 0.129 60)`, #a75c00. If a bright yellow warning *fill* is wanted, use the shadcn pattern instead: a yellow background with dark brown text.
- CVD check [computed]: minimum pairwise OKLab ΔE after Machado-2009 simulation (method under "Contrast").
  - Light, deutan: warning vs danger ΔE 0.015, essentially identical.
  - Dark, deutan: success vs danger ΔE 0.020.
  - Light, protan: success vs warning 0.062.
  - Tritan: success vs info about 0.056 to 0.059.

  Rule [proposed]: every status badge or alert carries an icon (check, triangle, octagon or x, info "i") **and** a text label. The colour only reinforces them.
- Usage pattern [proposed]:
  - **Badge or alert:** `bg-{s}-subtle text-{s} border-{s}-border`.
  - **Solid button:** `bg-{s} text-{s}-foreground`.
  - **Icon on a surface:** `text-{s}`.

  The subtle border is decorative, about 1.4:1 light and 1.8:1 dark [computed]. That is acceptable because the text and icon, not the border, carry the meaning.
- Mapping to this product [proposed]:
  - **danger:** blocked calls, prompt injection detected, low balance or overdraft, key revoked.
  - **warning:** budget near its limit, `unscanned` results, provider degraded.
  - **success:** settled, scanned clean.
  - **info:** annotated results, neutral notices.

  Money amounts stay in neutral `--foreground`. Colouring positive and negative amounts green and red alone fails "don't rely on hue"; add a sign or arrow.

### Gaps
- No source gives a numeric ΔE threshold for "distinguishable under CVD". The ΔE figures are a relative comparison only; for reference, the canonical Okabe-Ito 7 colours score 0.076 minimum under deutan with the same metric.

## 5. Chart palette (categorical, light and dark, CVD-aware)

### Takeaway
Five slots match shadcn's `--chart-1..5`. That is enough for a dashboard: tools, providers, or the outcomes of a call. Above five, group the rest into "Other" or use direct labels. The proposed palette was found by a brute-force search over hues seeded from Okabe-Ito. Its lightness varies widely so it survives colour-blindness and greyscale. Every colour has at least 3:1 contrast against both the background and the card, in both modes.

### Cited Findings
- **Okabe-Ito / Wong palette [copied]:** orange #E69F00, sky blue #56B4E9, bluish green #009E73, yellow #F0E442, blue #0072B2, vermillion #D55E00, reddish purple #CC79A7, black #000000. Cite Okabe & Ito (2008) or Wong (2011). — [R `see` docs](https://search.r-project.org/CRAN/refmans/see/html/okabeito_colors.html); [conceptviz reference](https://conceptviz.app/blog/okabe-ito-palette-hex-codes-complete-reference) (search summary)
- Okabe and Ito advise: "label elements of the graph on the graph itself rather than making a separate color-coded key", and vary shape or pattern as well as colour (solid vs dotted lines, symbols, hatching). — [Okabe & Ito](https://jfly.uni-koeln.de/color/)
- **IBM Carbon categorical sequence [copied]:** Purple 70 #6929c4, Cyan 50 #1192e8, Teal 70 #005d5d, Magenta 70 #9f1853, Red 50 #fa4d56, Red 90 #570408, Green 60 #198038, Blue 80 #002d9c, Magenta 50 #ee538b, Yellow 50 #b28600, Teal 50 #009d9a, Cyan 90 #012749, Orange 70 #8a3800, Purple 50 #a56eff. Carbon says to apply these "in sequence strictly"; the order "maximize[s] contrast between neighboring colors". This is Carbon's light-theme sequence; I could not separate out a dark-theme list from the page. — [Carbon data-vis palettes](https://carbondesignsystem.com/data-visualization/color-palettes/)
- **WCAG 1.4.11 on graphs:** "Parts of graphics required to understand the content" need 3:1 against adjacent colours. Chart lines need 3:1 against the background. Pie slices must be distinguishable unless their values are also shown as text. — [W3C Understanding 1.4.11](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)

### Inferences
- **Okabe-Ito raw on white fails 3:1 for several colours [computed]:** orange 2.25, sky blue 2.31, yellow 1.32, reddish purple 3.06, bluish green 3.42, vermillion 3.87, blue 5.19. On the dark background #0c0d0f, blue drops to 3.75. So the palette needs a lighter or darker version per mode.
- **Proposed chart palette [computed].** Hues are brand 265, teal 185, orange 65, magenta 345 and olive/yellow 105. Lightness was searched to maximise the worst-case CVD ΔE with 3:1 or more against the background:

  | slot | role | light | hex | vs bg | dark | hex | vs bg |
  |---|---|---|---|---|---|---|---|
  | chart-1 | brand blue | oklch(0.50 0.17 265) | #325ac2 | 6.22 | oklch(0.68 0.15 265) | #6a94f4 | 6.62 |
  | chart-2 | teal | oklch(0.65 0.114 185) | #04a598 | 3.07 | oklch(0.80 0.141 185) | #00daca | 11.00 |
  | chart-3 | orange | oklch(0.65 0.145 65) | #ca7904 | 3.36 | oklch(0.74 0.15 65) | #ea942f | 8.12 |
  | chart-4 | magenta | oklch(0.50 0.17 345) | #a12d79 | 6.63 | oklch(0.62 0.15 345) | #c35c9b | 4.93 |
  | chart-5 | olive / yellow | oklch(0.45 0.095 105) | #5d5801 | 7.34 | oklch(0.90 0.15 105) | #ede361 | 14.59 |

  Worst-case pairwise OKLab ΔE [computed]:

  | mode | normal | protan | deutan | tritan |
  |---|---|---|---|---|
  | light | 0.218 | 0.126 | 0.130 | 0.132 |
  | dark | 0.190 | 0.156 | 0.135 | 0.127 |

  Every figure in that table is better than Okabe-Ito's own (0.156 normal, 0.095 protan, 0.076 deutan, 0.085 tritan) under the same metric. My first hand-picked draft scored only 0.004 under protan, for blue vs magenta. That is why I searched for lightness values instead of choosing them by eye.
- Rules [proposed]:
  - Use the colours in order.
  - Put a 1 to 2px gap in the background colour between stacked segments.
  - Label directly or show values in a tooltip and a table.
  - Use dashed or dotted lines when more than two series are plotted as lines.
  - Status charts (success, blocked, error) use the status tokens, not the categorical ones.
  - Single-series charts use chart-1 only.
- Sequential and diverging scales (spend heatmaps) are out of scope. If needed, a sequential ramp can be the brand hue from L 0.95 to L 0.45.

### Gaps
- I did not fetch Tableau 10 values, so it was not compared.
- Carbon's dark-theme categorical sequence was not extracted. Whether Carbon checks CVD was not stated on the page I read.

## 6. Contrast: thresholds, method, and results

### Takeaway
The bar is WCAG 2.2 AA: 4.5:1 for normal text, 3:1 for large text, and 3:1 for UI component boundaries, states, focus indicators and meaningful graphics. APCA is a secondary check. All 112 checked pairs in the proposed set pass their WCAG target. Two shadcn defaults fail and should be fixed:
- Light `--muted-foreground` on `--muted` is 4.35:1.
- The focus ring rendered at `ring/50` is about 2:1.

### Cited Findings
- **1.4.11:** "a contrast ratio of at least 3:1 against adjacent color(s)" for "visual information required to identify user interface components and states" and graphics. An input border must meet 3:1 only if it is the only cue that identifies the field. Hover styles are supplemental. Disabled controls are exempt. — [W3C Understanding 1.4.11](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)
- **The formula:** contrast = (L1 + 0.05) / (L2 + 0.05). L = 0.2126R + 0.7152G + 0.0722B, with each channel linearised (≤0.04045 → /12.92, else ((c+0.055)/1.055)^2.4). Results must not be rounded up ("2.999:1 … would not meet 3:1"). — [W3C Understanding 1.4.11](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)
- **2.4.13 Focus Appearance is Level AAA:** the indicator must be at least a 2 CSS px perimeter and show 3:1 between its focused and unfocused pixels. So it is aspirational, not the AA bar. At AA, the focus indicator is covered by 2.4.7 together with 1.4.11. — [W3C Understanding 2.4.13](https://www.w3.org/WAI/WCAG22/Understanding/focus-appearance.html); [1.4.11](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html)
- **APCA Lc guide:** Lc 90 is preferred for body text. Lc 75 is the minimum for columns of body text. Lc 60 is the minimum for other content text. Lc 45 is for large or heavy text (36px normal, 24px bold). Lc 30 is the absolute minimum for any text, such as placeholder or disabled. Lc 15 is the minimum for discernible non-text. APCA is "the candidate contrast method for the future WCAG 3" and is not yet normative. — [APCA in a Nutshell](https://git.apcacontrast.com/documentation/APCA_in_a_Nutshell)
- **EAA:** the European Accessibility Act has applied since 28 June 2025. EN 301 549 v3.2.1 references WCAG 2.1 AA, and a v4.x that references WCAG 2.2 AA was reported for 2026, which I have not verified. Sites that sell exclusively B2B are reportedly outside the EAA, but mixed B2B and B2C sites are in. EN 301 549 conformance is increasingly asked for in B2B and public tenders. — [Level Access](https://www.levelaccess.com/topics/laws-and-standards/european-union/european-accessibility-act); [Siteimprove: EAA for B2B](https://www.siteimprove.com/blog/what-eaa-means-for-b2b/); [Bureau Veritas](https://www.cps.bureauveritas.com/needs/en-301-549-and-european-accessibility-act-compliance-solution). These are secondary sources, not legal advice.

### Inferences
- **Method [computed].** I wrote a Python script in `/tmp/colourcheck/` with no third-party libraries:
  1. Convert OKLCH to linear sRGB with Björn Ottosson's published OKLab matrices.
  2. Check gamut: every channel must be in [0,1].
  3. Encode to 8-bit sRGB, which is what the browser shows. Fitting reduces C in steps of 0.001 until the colour is in gamut.
  4. WCAG ratio: the formula quoted above, applied to the 8-bit values.
  5. APCA: SAPC 0.0.98G-4g constants (exponents 0.56/0.57 and 0.65/0.62, scale 1.14, offset 0.027, black clamp 0.022^1.414). Positive Lc means dark text on light; negative means light text on dark.
  6. CVD: Machado et al. 2009 severity-1.0 matrices, applied in linear RGB, then Euclidean ΔE in OKLab.

  Sanity checks passed: black on white = 21:1 and Lc 106.04; white on black Lc −107.88; neutral-500 → #737373; red-500 → #fb2c36; blue-600 → #155dfc. The last three match Tailwind's published hex values.
- **shadcn defaults, measured [computed]:**
  - Light `--muted-foreground` 0.556 on `--muted` 0.97 is **4.35:1, which fails AA** (it passes on white at 4.74).
  - Light `--ring` 0.708 on white is 2.58:1.
  - Light `--input` 0.922 on white is 1.26:1.
  - The proposed set fixes the muted-foreground and ring failures; the input-border question is handled below.
- **Focus ring caveat [computed].** shadcn components draw focus as `ring-ring/50` (and `outline-ring/50` in `app.css`). A ring at 50% alpha drops to **1.90:1 in light and 2.46:1 in dark**, even with the proposed ring (4.07 and 6.62 at full opacity). No hue at 50% over white reaches 3:1 except near-black. Fix [proposed]: add a base-layer rule in `app.css`, for example `:focus-visible { outline: 2px solid var(--ring); outline-offset: 2px }`, or change the existing `outline-ring/50` to `outline-ring`. Do not hand-edit `components/ui/`, which AGENTS.md forbids.
- **Input borders:** the proposed `--input` (1.48 light, 1.59 dark) is decorative. That is acceptable under 1.4.11 when a visible label and the layout identify the field. A new `--border-strong` (3.37 light, 3.24 dark) is available for fields with no label (search boxes, inline table filters), for checkbox and radio outlines, and for switch tracks. Those controls are identified only by their border, so they must use it.
- **APCA notes [computed]:**
  - Light `--muted-foreground` is Lc 78.8 on white and 71.7 on muted. That is fine for secondary text at 14px or more.
  - Dark `--muted-foreground` is Lc −56 (WCAG 8.4). It sits slightly below APCA's Lc 60 for content text, so keep it for helper and metadata text, not body copy.
  - Dark ring is Lc −46. Dark `border-strong` is Lc −21.5 even though WCAG gives it 3.24.
  - APCA is consistently stricter in dark mode, as its documentation says.

### Gaps
- APCA has no official non-text threshold beyond "Lc 15 discernible", so dark border and ring APCA figures cannot be graded pass or fail.
- The proposal does not compute contrast for alpha overlays such as `bg-destructive/10`, which shadcn's base-nova destructive button uses. I recommend replacing that composite with `--destructive-subtle` where possible. If kept, it should be checked in the browser.

## 7. Proposed complete token set (light + dark)

### Takeaway
Below is a drop-in replacement for the `:root` and `.dark` blocks in `resources/css/app.css`, plus the additions for `@theme inline`. Every value fits in sRGB, and every pair with a target passes WCAG 2.2 AA.

### Cited Findings
- Variable semantics and the method for adding a colour come from [shadcn theming](https://ui.shadcn.com/docs/theming). The step roles come from [Radix](https://www.radix-ui.com/colors/docs/palette-composition/understanding-the-scale) and [Primer](https://primer.style/product/getting-started/foundations/color-usage/).

### Inferences
All values below are **[proposed] and [computed]**, after gamut fitting. Hex values are the sRGB 8-bit results, for reference.

```css
:root {
  --radius: 0.625rem;
  --background: oklch(1 0 0);                 /* #ffffff */
  --foreground: oklch(0.18 0.008 265);        /* #101215 */
  --card: oklch(1 0 0);
  --card-foreground: oklch(0.18 0.008 265);
  --popover: oklch(1 0 0);
  --popover-foreground: oklch(0.18 0.008 265);
  --primary: oklch(0.21 0.008 265);           /* #16181c, neutral primary */
  --primary-foreground: oklch(0.985 0.002 265);
  --secondary: oklch(0.96 0.004 265);         /* #f0f2f4 */
  --secondary-foreground: oklch(0.21 0.008 265);
  --muted: oklch(0.965 0.003 265);            /* #f2f3f5 */
  --muted-foreground: oklch(0.51 0.014 265);  /* #62666e */
  --accent: oklch(0.955 0.004 265);           /* neutral hover, NOT brand */
  --accent-foreground: oklch(0.21 0.008 265);
  --border: oklch(0.91 0.006 265);            /* #dfe1e5 decorative */
  --border-strong: oklch(0.64 0.014 265);     /* #888c95, 3:1 */
  --input: oklch(0.87 0.008 265);             /* #d2d4da */
  --ring: oklch(0.6 0.18 265);                /* #4a78ea, use at full opacity */
  --brand: oklch(0.53 0.205 265);             /* #2f5ee0 */
  --brand-foreground: oklch(0.99 0.003 265);
  --brand-subtle: oklch(0.965 0.016 265);     /* #eef4ff */
  --brand-border: oklch(0.85 0.07 265);
  --brand-text: oklch(0.53 0.205 265);
  --success: oklch(0.52 0.128 155);           /* #027e47 */
  --success-foreground: oklch(0.99 0.01 155);
  --success-subtle: oklch(0.965 0.03 155);
  --success-border: oklch(0.86 0.08 155);
  --warning: oklch(0.55 0.129 60);            /* #a75c00 */
  --warning-foreground: oklch(0.99 0.01 85);
  --warning-subtle: oklch(0.97 0.031 85);
  --warning-border: oklch(0.86 0.1 80);
  --destructive: oklch(0.53 0.21 27);         /* #c90f1a */
  --destructive-foreground: oklch(0.99 0.004 27);
  --destructive-subtle: oklch(0.965 0.017 20);
  --destructive-border: oklch(0.86 0.07 20);
  --info: oklch(0.53 0.205 265);
  --info-foreground: oklch(0.99 0.003 265);
  --info-subtle: oklch(0.965 0.016 265);
  --info-border: oklch(0.85 0.07 265);
  --chart-1: oklch(0.5 0.17 265);
  --chart-2: oklch(0.65 0.114 185);
  --chart-3: oklch(0.65 0.145 65);
  --chart-4: oklch(0.5 0.17 345);
  --chart-5: oklch(0.45 0.095 105);
  --sidebar: oklch(0.985 0.002 265);
  --sidebar-foreground: oklch(0.18 0.008 265);
  --sidebar-primary: oklch(0.53 0.205 265);   /* brand: active nav */
  --sidebar-primary-foreground: oklch(0.99 0.003 265);
  --sidebar-accent: oklch(0.945 0.005 265);
  --sidebar-accent-foreground: oklch(0.21 0.008 265);
  --sidebar-border: oklch(0.91 0.006 265);
  --sidebar-ring: oklch(0.6 0.18 265);
}

.dark {
  --background: oklch(0.16 0.005 265);        /* #0c0d0f */
  --foreground: oklch(0.96 0.003 265);        /* #f1f2f4 */
  --card: oklch(0.19 0.006 265);              /* #121417 */
  --card-foreground: oklch(0.96 0.003 265);
  --popover: oklch(0.215 0.007 265);          /* #18191d */
  --popover-foreground: oklch(0.96 0.003 265);
  --primary: oklch(0.94 0.004 265);
  --primary-foreground: oklch(0.19 0.006 265);
  --secondary: oklch(0.25 0.008 265);
  --secondary-foreground: oklch(0.96 0.003 265);
  --muted: oklch(0.23 0.007 265);
  --muted-foreground: oklch(0.74 0.012 265);  /* #a7abb3 */
  --accent: oklch(0.26 0.008 265);
  --accent-foreground: oklch(0.96 0.003 265);
  --border: oklch(0.285 0.009 265);
  --border-strong: oklch(0.5 0.013 265);      /* #60636b, 3:1 */
  --input: oklch(0.33 0.01 265);
  --ring: oklch(0.68 0.15 265);               /* #6a94f4 */
  --brand: oklch(0.56 0.19 265);              /* #3c6ae2 */
  --brand-foreground: oklch(0.99 0.003 265);
  --brand-subtle: oklch(0.25 0.06 265);
  --brand-border: oklch(0.4 0.11 265);
  --brand-text: oklch(0.76 0.12 265);         /* #8caffe, links in dark */
  --success: oklch(0.76 0.15 155);            /* #52cd86 */
  --success-foreground: oklch(0.2 0.04 155);
  --success-subtle: oklch(0.24 0.045 155);
  --success-border: oklch(0.4 0.08 155);
  --warning: oklch(0.8 0.14 80);              /* #edb345 */
  --warning-foreground: oklch(0.22 0.04 70);
  --warning-subtle: oklch(0.25 0.045 75);
  --warning-border: oklch(0.42 0.08 75);
  --destructive: oklch(0.74 0.158 22);        /* #ff7e7d */
  --destructive-foreground: oklch(0.2 0.04 22);
  --destructive-subtle: oklch(0.25 0.06 22);
  --destructive-border: oklch(0.42 0.11 22);
  --info: oklch(0.76 0.12 265);
  --info-foreground: oklch(0.2 0.04 265);
  --info-subtle: oklch(0.25 0.06 265);
  --info-border: oklch(0.4 0.11 265);
  --chart-1: oklch(0.68 0.15 265);
  --chart-2: oklch(0.8 0.141 185);
  --chart-3: oklch(0.74 0.15 65);
  --chart-4: oklch(0.62 0.15 345);
  --chart-5: oklch(0.9 0.15 105);
  --sidebar: oklch(0.18 0.006 265);
  --sidebar-foreground: oklch(0.96 0.003 265);
  --sidebar-primary: oklch(0.56 0.19 265);
  --sidebar-primary-foreground: oklch(0.99 0.003 265);
  --sidebar-accent: oklch(0.25 0.008 265);
  --sidebar-accent-foreground: oklch(0.96 0.003 265);
  --sidebar-border: oklch(0.27 0.008 265);
  --sidebar-ring: oklch(0.68 0.15 265);
}
/* @theme inline additions: --color-border-strong, --color-brand(-foreground|-subtle|-border|-text),
   --color-{success,warning,destructive,info}(-foreground|-subtle|-border) -> var(--...) */
```

**12-step neutral reference scale [proposed/computed].** H 265; the WCAG and APCA columns are measured against step 2. The tokens above draw on these steps.

| step | Radix role | light oklch | hex | WCAG vs 2 | APCA | dark oklch | hex | WCAG vs 2 | APCA |
|---|---|---|---|---|---|---|---|---|---|
| 1 | app bg | 0.991 0.002 | #fbfcfd | 1.03 | 0 | 0.160 0.005 | #0c0d0f | 1.04 | 0 |
| 2 | subtle bg | 0.979 0.003 | #f7f8fa | 1.00 | 0 | 0.185 0.006 | #111315 | 1.00 | 0 |
| 3 | component bg | 0.956 0.004 | #eff0f3 | 1.07 | 0 | 0.215 0.007 | #18191d | 1.06 | 0 |
| 4 | hover | 0.935 0.005 | #e8e9ed | 1.14 | 0 | 0.240 0.008 | #1d1f23 | 1.13 | 0 |
| 5 | active / selected | 0.912 0.006 | #e0e2e6 | 1.22 | 10.5 | 0.265 0.009 | #23252a | 1.21 | 0 |
| 6 | subtle border | 0.885 0.007 | #d7d9de | 1.33 | 15.7 | 0.295 0.010 | #2a2d32 | 1.35 | 0 |
| 7 | interactive border | 0.845 0.008 | #c9ccd1 | 1.52 | 23.2 | 0.340 0.011 | #35383e | 1.58 | 0 |
| 8 | strong border | 0.765 0.011 | #afb3ba | 1.98 | 37.0 | 0.430 0.013 | #4c5057 | 2.30 | −13.5 |
| 9 | solid | 0.600 0.014 | #7c8089 | 3.72 | 62.7 | 0.560 0.014 | #70747d | 3.98 | −28.5 |
| 10 | solid hover | 0.560 0.014 | #70747d | 4.41 | 68.3 | 0.610 0.014 | #7f838c | 4.90 | −35.5 |
| 11 | low-contrast text | 0.510 0.014 | #62666e | 5.42 | 74.6 | 0.740 0.012 | #a7abb3 | 8.09 | −56.0 |
| 12 | high-contrast text | 0.210 0.010 | #16181d | 16.71 | 100.3 | 0.950 0.003 | #edeef0 | 16.04 | −96.1 |

Note: Radix's step 8 ("strong border") does not reach 3:1. That is why `--border-strong` uses L 0.64 in light and L 0.50 in dark, nearer step 9.

**Key contrast results [computed].** WCAG ratio, with APCA Lc in brackets.

| pair | light | dark | target |
|---|---|---|---|
| foreground / background | 18.76 (105.3) | 17.36 (−99.0) | 4.5 |
| foreground / popover | 18.76 | 15.68 | 4.5 |
| muted-fg / background | 5.76 (78.8) | 8.44 (−56.4) | 4.5 |
| muted-fg / muted | 5.19 (71.7) | 7.34 (−55.0) | 4.5 |
| muted-fg / sidebar | 5.51 | 8.15 | 4.5 |
| primary-fg / primary | 17.01 | 15.48 | 4.5 |
| foreground / accent (hover) | 16.46 | 13.88 | 4.5 |
| brand-fg / brand (white on brand button) | 5.39 (−80.3) | 4.70 (−76.4) | 4.5 |
| brand(-text) / background (links) | 5.53 | 8.96 | 4.5 |
| ring / background (full opacity) | 4.07 | 6.62 | 3 |
| ring/50 / background (shadcn default alpha) | **1.90 (fails)** | **2.46 (fails)** | 3 |
| border-strong / background | 3.37 | 3.24 | 3 |
| border-strong / card | 3.37 | 3.07 | 3 |
| border / background | 1.31 | 1.35 | decorative |
| input / background | 1.48 | 1.59 | decorative (labelled fields) |
| success / background | 5.15 | 9.66 | 4.5 |
| success / success-subtle | 4.71 | 8.09 | 4.5 |
| success-fg / success | 5.03 | 8.92 | 4.5 |
| warning / background | 5.03 | 10.31 | 4.5 |
| warning / warning-subtle | 4.61 | 8.54 | 4.5 |
| warning-fg / warning | 4.88 | 9.23 | 4.5 |
| destructive / background | 5.89 | 7.90 (−53.9) | 4.5 |
| destructive / destructive-subtle | 5.28 | 6.64 | 4.5 |
| destructive-fg / destructive | 5.72 | 7.43 | 4.5 |
| info / background | 5.53 | 8.96 | 4.5 |
| info / info-subtle | 5.01 | 7.42 | 4.5 |
| info-fg / info | 5.39 | 8.38 | 4.5 |
| chart-1..5 / background | 6.22, 3.07, 3.36, 6.63, 7.34 | 6.62, 11.00, 8.12, 4.93, 14.59 | 3 |
| chart-1..5 / card | same as background | 6.29, 10.44, 7.71, 4.68, 13.85 | 3 |

The full per-pair table, 112 rows including the card variants, is reproducible with `python3 -I /tmp/colourcheck/report.py`.

### Gaps
- I have not checked these values visually in the browser. In particular, the light background is pure white `oklch(1 0 0)` while the sidebar is 0.985. If cards need to stand out on the page, swap to background step 2 (0.979) with cards at white.
- No P3 variants are proposed. Brand and status chroma could rise by about 0.02 to 0.04 inside `@media (color-gamut: p3)`, but that would need its own contrast pass.
- The `/tmp/colourcheck` script is temporary. To keep the checks, a small version should be committed, for example as a `npm run check:colors` script or a Go test. It has not been.
