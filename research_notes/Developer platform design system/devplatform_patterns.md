# UI component patterns for developer platforms and API dashboards (2026), applied to agentsrouter.io

Labels used below: **[Observed]** = documented or visible product behaviour. **[Guidance]** = published design-system or research advice. **[Inference]** = my recommendation for agentsrouter, built on the cited facts.

## API key creation, reveal, copy and revoke

### Takeaway
The industry standard, followed by Stripe, Resend and OpenAI, has four parts. The secret is shown once in full at creation. After that the list shows only a name, a prefix or masked value, permissions and last-used data. Rotating a key is a separate action from deleting it, and Stripe adds a grace period to rotation. agentsrouter should create keys in a dialog (name, then optional scope or budget, then "Create"). After creation it shows a one-time reveal step that cannot be dismissed by accident. The list shows `ar_live_xxxx…` with last-used time and call count, and every row action sits in a "⋯" overflow menu.

### Cited Findings
- [Observed] Stripe's creation flow is a wizard: "Choose how you'll use this key" (including an option for giving an AI agent access), then permissions, then "Name and review your key" (a name plus an optional note), then "Create key". After that: "Click the key token to copy it… In live mode, you can't view the token again later without rotating your key." — [Stripe API keys docs](https://docs.stripe.com/keys)
- [Observed] In Stripe sandbox mode, secret keys "can always reveal" their tokens. Live keys are shown once. Publishable keys are shown by default because they aren't sensitive. — [Stripe](https://docs.stripe.com/keys)
- [Observed] Stripe prefixes encode the key type and mode: `pk_`, `sk_` (full access), `rk_` (restricted), `_test_` and `_live_`, and `sk_org_live_` for organisation keys. A key's scope can't be changed after creation. — [Stripe](https://docs.stripe.com/keys)
- [Observed] Stripe puts all row actions in a "⋯" overflow menu: Edit key (name and note), Expire key (a confirm dialog with "Expire key" and "Cancel"), Rotate key, Manage access policy, View request logs. — [Stripe](https://docs.stripe.com/keys)
- [Observed] Stripe rotation: the old and new keys both work for up to 7 days. An "Expiration" dropdown offers "Now" or a later time, and "the remaining time until the key expires displays below the key name". After rotating, an "Add a note" field asks where you saved the new key. — [Stripe](https://docs.stripe.com/keys)
- [Observed] Stripe flags "Elevated risk" permissions in the picker, and the summary screen highlights them before saving. — [Stripe](https://docs.stripe.com/keys)
- [Observed] Resend creates a key with a name, a permission and an optional domain restriction. "You cannot view or edit an API key value after it has been created." The list shows "the last time each key was used", colour indicators for active and inactive keys, and a request count that links to that key's logs. Resend recommends removing keys unused for 30 days. — [Resend API keys](https://resend.com/docs/dashboard/api-keys/introduction)
- [Observed] OpenAI's API returns a key's full value only once. Service-account keys are scoped to a project, and their permissions can be restricted later. — [OpenAI API keys guide](https://developers.openai.com/api/docs/guides/api-keys), [OpenAI help: key permissions](https://help.openai.com/en/articles/8867743)
- [Observed] GitHub fine-grained tokens require a name and an expiration. Organisations can enforce a maximum lifetime. Tokens can be "pending" until an admin approves them. Each user has a limit of 50. GitHub "automatically removes personal access tokens that haven't been used in a year." — [GitHub docs](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)

### Inferences
- **Creation dialog:** a Name field (required, for example "prod-research-agent") and an optional budget or spending limit chosen there and then, since budgets refer to keys by ID. Then a "Create key" button.
- **Reveal step:** the same dialog switches to a reveal state. It shows the full `ar_live_…` key in monospace inside a read-only field, with a Copy button. On click, the Copy icon changes to a Check icon and the label to "Copied" for about 2 seconds, and a polite live region announces it. Show a warning callout: "Copy this key now. You won't be able to see it again." The primary button reads "I've saved it" or "Done". Closing with Esc or a click outside should ask for confirmation, or be disabled, while the key has not been copied. This is my inference: none of the sources documents blocking the dismissal.
- **Key list columns:** Name, Key (`ar_live_AbC4…` prefix in monospace, never the full key), Created by, Created (relative time, with the absolute UTC time in a tooltip), Last used (relative time, or "Never"), Calls (a count linking to Activity filtered to that key, as Resend does), Status (Active or Revoked), and a ⋯ menu.
- **Revoking:** use an AlertDialog with a destructive button that repeats the verb: "Revoke key". State the consequence ("Agents using this key will get 401 immediately"). Typing the key name to confirm is only worth it when the key has been used recently. Revoked keys stay listed and greyed out, so the audit trail stays readable. This fits the existing `api_keys.revoked_at`.
- **Later, not v1:** rotation with an overlap window like Stripe's 7 days, and "unused for 30 days" nudges like Resend's.

### Gaps
- I didn't verify the exact current UI copy of the Anthropic Console, Vercel or Clerk key dialogs. I also found no primary documentation of GitHub's `github_pat_` prefix or its copy-once wording.
- No source documented copy-button timing (how long "Copied" stays) or whether dismissing the reveal dialog is blocked.

## Code snippets

### Takeaway
Docs and dashboards use language tabs (curl, JS, Python and others), a copy button, and highlighting that works in light and dark. The real key is never embedded by default. Stripe's docs use a placeholder (`<<YOUR_SECRET_KEY>>`) that is filled in only for a signed-in user. For agentsrouter: use Shiki with dual themes, use `$AR_API_KEY` (an environment variable) in snippets, and insert the real key only in the one-time reveal step.

### Cited Findings
- [Observed] Stripe's curl examples use `-u "<<YOUR_SECRET_KEY>>:"` as the placeholder, and its docs tell readers to keep keys in a vault or environment variables, never in code. — [Stripe](https://docs.stripe.com/keys)
- [Guidance] Shiki dual themes put one theme in inline `color` and the other in `--shiki-dark` and `--shiki-dark-bg` variables. You switch with `html.dark .shiki, html.dark .shiki span { color: var(--shiki-dark) !important; … }`. The docs' examples use the pairs `github-light`/`github-dark` and `min-light`/`nord`. `defaultColor: 'light-dark()'` is also supported. — [Shiki dual themes](https://shiki.style/guide/dual-themes)

### Inferences
- **Component:** `CodeBlock` with tabs for cURL, TypeScript (fetch), Python (requests or httpx) and, later, MCP config JSON. Remember the selected tab in localStorage, so every snippet on the dashboard follows the user's choice.
- **Size and shape:** 13px monospace (Geist Mono, JetBrains Mono or the project's mono token) with about 1.6 line height, horizontal scrolling and no soft wrap for commands. The Copy button sits top-right and is always visible, not only on hover, so it works on touch screens.
- **Keys in snippets:** default to `Authorization: Bearer $AR_API_KEY` plus a one-line `export AR_API_KEY=…` hint. Never server-render a real key into a page's HTML or props after the reveal step. That fits the "store the HMAC, never the key" rule: the server can't put it back anyway.
- **Highlighting:** highlight on the server, or once at build time, with Shiki. That avoids shipping a heavy highlighter to the client for a few snippets.

### Gaps
- I found no primary source comparing tab conventions across Vercel, Resend and Clerk docs, and none giving recommended monospace sizes. The sizes above are my convention, not sourced.

## Status badges and indicators

### Takeaway
Every source agrees: never rely on colour alone. Pair colour with an icon or shape and a text label. Use a small fixed set of statuses, keep each status's colour the same everywhere, and keep the badges non-interactive. Use a dot with a label in dense tables and a pill or lozenge for emphasis. Badges with numbers are for counts, not statuses.

### Cited Findings
- [Guidance] Carbon defines four kinds of indicator. Icon indicators (icon, colour and label) are for prominent status. Shape indicators (shape, colour and label) are for small spaces and scanning large data sets. Badges show counts or a dot. Differential indicators (+/− or an arrow) show change. — [Carbon status indicators](https://carbondesignsystem.com/patterns/status-indicator-pattern/)
- [Guidance] Carbon's colours: red for danger or error, orange for a serious warning, yellow for a warning, green for success, blue for passive notices or progress, grey for draft or not started, purple for outliers or undefined. Contrast should be at least 3:1. "Don't rely on color alone." Sizes: a 16px icon with 14pt text, or a 16px shape with 12–14pt text. Limit a view to about 5–6 indicators. If a status doesn't need action, use plain text. — [Carbon](https://carbondesignsystem.com/patterns/status-indicator-pattern/)
- [Guidance] GOV.UK tags: keep the set of statuses small. Don't rely on colour. Keep a status's colour the same everywhere. Tags must not be links or buttons. Name them with adjectives, not verbs. Put them in one status column, one per row. — [GOV.UK tag](https://design-system.service.gov.uk/components/tag/)
- [Guidance] Atlassian separates the lozenge (status) from the badge (numeric counts). — [Atlassian lozenge](https://atlassian.design/components/lozenge), [Atlassian badge](https://atlassian.design/components/badge/badge/usage)
- [Observed] Vercel logs mark 4xx with an amber "Warning" and 5xx with a red "Error". — [Vercel runtime logs](https://vercel.com/docs/logs/runtime)

### Inferences
Proposed status vocabulary, using lucide icon names:

| Domain | Value | Colour | Icon | Label |
|---|---|---|---|---|
| Call | success | green | `circle-check` | Success |
| Call | provider error (5xx/timeout) | red | `circle-x` | Error |
| Call | client error (4xx/validation) | amber | `triangle-alert` | Failed |
| Call | refused (balance/budget) | amber | `wallet` | Refused |
| Guard | pass/clean | none (plain text "Clean") or muted | `shield-check` | Clean |
| Guard | annotate | blue | `message-square-warning` | Annotated |
| Guard | redact | orange | `eye-off` | Redacted |
| Guard | block | red | `shield-x` | Blocked |
| Guard | unscanned (fail_open) | grey, dashed outline | `shield-off` | Unscanned |
| Key | active / revoked | green dot / grey | dot | Active / Revoked |

- In Activity tables, show call status as a dot or icon with a label. Show the guard action in its own column as a pill only when it isn't "clean". Most rows then stay quiet, which matches Carbon's "indicators only when significant".
- "Unscanned" must look different from "clean", because the security rules say never to pretend a scan happened. Grey with an outline makes it read as an unknown, not as a pass.
- Make one `StatusBadge` component, with each value mapped to its colour, icon and label in one table, so the colours can't drift between pages.

### Gaps
- I didn't fetch the detailed Atlassian lozenge colour and accessibility rules (the page content wasn't retrieved).

## Logs and activity tables

### Takeaway
Best-in-class logs (Vercel, OpenRouter, Better Stack, Stripe Workbench) share one pattern. A filterable table runs newest first. Above it sit a time-range preset picker, a "live" or "show new" control, and a histogram. Clicking a row opens a side panel with sections. Filters are reflected in a shareable URL. Times are in UTC, and IDs are in monospace.

### Cited Findings
- [Observed] Vercel Logs has filters in a left sidebar (Level, Route, Host, Deployment, Resource, Method, Path, Cache, Status, Environment, Branch) and a search bar with `field:value` syntax. Its timeline presets run from the past 30 minutes (the default) to 2 weeks, and a **Live mode** toggle follows logs in real time. A "Show New Logs" button loads newer rows. "All displayed dates and times are in UTC." — [Vercel runtime logs](https://vercel.com/docs/logs/runtime) (updated 2026-10-15)
- [Observed] Clicking a Vercel log opens details "in the right sidebar": method, path, time (UTC), status, request ID, region, function metadata, an events timeline, outgoing requests, and log messages in a bottom panel. The URL keeps `search`, `timeline`, `live=true` and `selectedLogId`, so you can share a link to one entry. — [Vercel](https://vercel.com/docs/logs/runtime)
- [Observed] OpenRouter's Activity dashboard (Aug 2026) has Overview (five headline metrics with sparklines and comparison to the previous period), Trends, Explore (group by up to 2 dimensions, rollups from a minute to a month, bar/line/dot charts) and **Guardrails** (blocked, redacted and flagged requests, with expandable cards). Clicking any chart segment opens logs filtered to it. Selecting a row opens a "Generation" panel with sections for cost, performance, routing, attribution and context (guardrail events, classifier tags, raw metadata). Data exports to CSV and PDF. When a range is too long, "Activity notifies you when it clamps your range." — [OpenRouter blog](https://openrouter.ai/blog/announcements/activity-dashboard/)
- [Observed] Better Stack Live tail has a histogram of log counts by level, saved presets top-left, configurable columns saved per source, and "Filter by similar pattern" or "Exclude this pattern" on hover. — [Better Stack changelog #2](https://betterstack.com/blog/live-tail-presets/), [changelog #5](https://betterstack.com/blog/chart-with-one-click/)
- [Observed] Stripe links each key to "View request logs" in Workbench. Resend links each key's request count to its logs. — [Stripe](https://docs.stripe.com/keys), [Resend](https://resend.com/docs/dashboard/api-keys/introduction)
- [Guidance] NN/g (2022): freeze headers on large tables. Use light borders, zebra stripes or hover highlights to help users track rows. Make filters discoverable and show clearly when they're active. The first column should be human-readable, not an auto-generated ID. A **nonmodal side panel** is the preferred way to show one row's detail, because it keeps the table visible. NN/g discourages modals for this. — [NN/g Data Tables](https://www.nngroup.com/articles/data-tables/)
- [Guidance] NN/g on empty and loading states: never show "No records" while loading. Tell apart loading, error and truly empty. — [NN/g empty states](https://www.nngroup.com/articles/empty-state-interface-design/)

### Inferences
- **Activity page layout:** across the top, a time-range preset (`15m · 1h · 24h · 7d · 30d · custom`), a search box, filter chips (Tool/Provider, Key, Status, Guard action, Cost > x), a "Live" toggle and an Export button. Below that, a small stacked bar histogram of calls per bucket coloured by status. Then the table.
- **Columns, in order:** Time (relative, such as "2m ago", with the absolute UTC time in a tooltip; switch to absolute timestamps in a `HH:mm:ss.SSS` monospace column when Live is on), Tool (provider logo and `exa/search`), Status, Guard, Latency (ms, right-aligned), Cost (right-aligned, tabular numbers), Key (name), Request ID (monospace, truncated, copyable). Following NN/g, Tool is the readable first data column, and the ID comes last.
- **Density:** rows about 32–36px tall, 13px text, `font-variant-numeric: tabular-nums` on numeric columns, a sticky header, and a hover highlight instead of zebra stripes. This matches the shadcn table defaults.
- **Row detail:** clicking a row opens a right-hand Sheet that is not modal for the table, with its selection in the URL (`?call=…`). Sections follow OpenRouter: Summary (status, tool, key, time), Cost (reserved, then settled, then released, with the price lines that were charged), Performance (provider latency, guard time), Security (guard score, action, scanned yes/no, detail rows with rule or detector and JSON path), and Request/response metadata as a collapsible JSON tree. Never show stored content: the rules say none is kept.
- **Live data:** the project rules say Inertia polling, not websockets. Poll every 2–5 seconds only while "Live" is on and the tab is visible. Otherwise show a "N new calls, click to load" pill, Vercel's "Show New Logs" pattern, so rows don't jump under the cursor.
- **Pagination:** use cursor pagination (newest first). Virtualise only if a page exceeds a few hundred rows. Not needed for v1.
- **States:** Skeleton rows while loading. The shared `empty-state.tsx` when there are no calls yet, with a "Make your first call" snippet. A separate "No calls match these filters" message with a "Clear filters" button. An inline error with "Retry".
- **Guard-blocked calls:** use the same table filtered to `guard != clean`, or a Security tab like OpenRouter's Guardrails view. Don't build a separate log system.

### Gaps
- No primary sources for Datadog, Axiom or Supabase log UIs were retrieved. I also found no published pixel row heights for any of these products. The 32–36px figure is my inference.

## Money display (sub-cent prices, balance, top-ups, budgets)

### Takeaway
Store and send integers (micro-USD), and format only at the edge. Formatting must keep significant digits for tiny amounts, because `Intl.NumberFormat` currency defaults round to 2 decimals and turn $0.0003 into "$0.00". Show the balance with 2 decimals, per-call costs with up to 4–6 significant decimals, and catalog prices per unit or per 1,000 calls. That way users never compare numbers of very different sizes side by side.

### Cited Findings
- [Guidance] For USD, `Intl.NumberFormat`'s currency style defaults to 2 fraction digits, so $0.0003 shows as "$0.00". Use `maximumSignificantDigits`, or raise `maximumFractionDigits` (up to 100). `roundingPriority: "morePrecision"` combines both limits. `roundingMode` options include `trunc` and `ceil`. `trailingZeroDisplay: "stripIfInteger"` removes ".00" from whole amounts. — [MDN Intl.NumberFormat](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/NumberFormat/NumberFormat)
- [Observed] OpenRouter's model catalog shows prices per million tokens, input and output separately ("$0.034/M tokens input, $0.60/M tokens output"), keeps up to 4 decimals ("$0.0458/M"), and labels free models "Free". — [OpenRouter models](https://openrouter.ai/models)
- [Observed] OpenRouter credits are prepaid deposits, topped up by hand or by auto top-up when the balance drops below a threshold. Auto top-up needs a payment method that can be charged offline. Card fees are 5.5% (minimum $0.80), "added on top of the credit amount you buy rather than deducted", for example "$5 purchase adds $5.00 to your balance and charges $5.80". Unused credits may expire after a year. — [OpenRouter FAQ](https://openrouter.ai/docs/faq)
- [Observed] OpenRouter's Activity Overview separates "OpenRouter credits versus BYOK spend". — [OpenRouter blog](https://openrouter.ai/blog/announcements/activity-dashboard/)
- [Observed] Anthropic Console: purchased credits are usable immediately, and the balance and usage are on the Billing page. Auto-reload has a trigger balance and a target balance ("Set up auto-reload" or "Manage auto-reload"), and turning it off needs a second "Turn off" confirmation. Credits expire one year after purchase. With no credits left, the API stops until you add more. Billing needs the Admin or Billing role. — [Claude support: API credits](https://support.claude.com/en/articles/8977456-api-credits)

### Inferences
- **One formatter** in `lib/money.ts` (planned), taking integer micro-USD:
  - `formatBalance(micro)`: 2 decimals, `$1,234.56`. Used for balance, top-ups and budget limits.
  - `formatCost(micro)`: 2 decimals if ≥ $0.01, otherwise up to 6 decimals with trailing zeros stripped (`$0.0003`, `$0.000025`). Show `$0` for exactly 0. This is an exact decimal render of the integer, never a float rounding. A string build (`micro / 1e6` integer part, plus zero-padded remainder) avoids float error completely. Only use `Intl` for grouping the whole-dollar part.
  - `formatUnitPrice(micro, per)`: for the catalog, "$5.00 / 1k calls" or "$0.005 / call". Prefer per-1k on cards, because a 4-decimal figure is hard to compare at a glance. OpenRouter normalises to /M tokens for the same reason.
- **Tabular numbers and right alignment** on every money column. Keep the currency symbol on the number. Never shorten the balance to "$1.2K" (compact notation).
- **Balance card:** the large "Available" balance is balance minus reserved. When something is reserved, a smaller line below it shows "$0.42 reserved by in-flight calls". That explains why "available" may dip briefly before a call settles. Add a "Top up" primary button and an "Auto top-up: on/off" status.
- **Top-up dialog:** preset amounts ($10, $25, $50, $100) plus a custom amount. If there's a fee, show "You pay $X · Balance +$Y" before checkout, as OpenRouter does. Then Stripe Checkout. On return, show a pending state until the webhook settles, then a success toast.
- **Budgets:** a progress bar (spent / limit) with a text label ("$42.10 of $100.00 · resets 1 Jan"). It turns amber at 80% and red at 100%, and at 100% shows "Calls refused" as text. Showing the amount and the reset date in text means the bar doesn't rely on colour.
- **Per-call cost vs balance:** never show them in the same visual style next to each other. In Activity, the per-call cost is a small monospace column. The balance lives only in the billing card and an optional top-bar chip. For BYOK calls, show "$0.00 · own key" with a key icon, since they count against budgets but aren't charged, so users don't read them as free mistakes.

### Gaps
- I didn't retrieve primary docs for the Twilio, AWS Cost Explorer or OpenAI billing UIs, or for Stripe's Dashboard handling of sub-cent amounts.

## Catalog and marketplace browsing

### Takeaway
Large AI and API catalogs (OpenRouter: 789 models) use a searchable, filterable list. A list or dense table beats a card grid there, because users compare prices. Filters sit in the URL. Prices are normalised to one unit. For hundreds of tools, use a list or table with a left filter rail and a ⌘K-friendly search. Keep cards for a small "featured" or category landing area.

### Cited Findings
- [Observed] OpenRouter models: filter by output modality with counts (text 479, image 76, video 35…). URL query parameters for search (`?q=`), `max_price=0` and `order=pricing-low-to-high`. Each entry shows a name, model ID, pricing (input/output per M), context length ("262.1K context"), modalities and a short description. — [OpenRouter models](https://openrouter.ai/models)

### Inferences
- **Catalog page:** a left rail with Category (search, scrape, enrich, data…) with counts, Data region (EU / US / Unknown, plus an "EU-only" toggle matching the catalog rule that an EU-only filter excludes all but `eu`), Price (Free / ≤ $1 per 1k / ≤ $10 per 1k), Auth (Our key / Bring your own key), and Guard (scanned / skip). A search box and a sort (Popular, Price low to high, Name). All of it lives in the URL.
- **Row or card content:** a provider logo (24px, on a neutral rounded square, so logos of different shapes and colours line up), the tool name and `provider/tool` slug in monospace, a one-line description, the price per 1k calls, a data-region chip, and a guard chip.
- **Tool detail page:** endpoint parameters, a price-lines table (the `when` and `units` lines rendered as human text), the source link and its `verified_at` date, the data region and its source link, and a CodeBlock example.
- **Logos:** keep them as data in the catalog (a logo path per provider). Show the provider's initials in a muted circle when there's no logo. Use the logos as given, without recolouring them in dark mode, but put them on a contrasting tile.

### Gaps
- I didn't retrieve primary sources for the RapidAPI, Zapier, Composio or Vercel Marketplace browsing UIs.

## Security and trust UI (blocked or redacted content, audit log)

### Takeaway
Guardrail products show detections as a filtered view of the normal request log ("Threats" at Lakera, "Guardrails" at OpenRouter). Each detail shows which detector fired, its score and category, and the mode. A monitor or detect-only mode records detections without blocking. For agentsrouter: a Security page with a summary of detections over time, plus the Activity table pre-filtered to non-clean guard actions. Detail shows the rule or detector, the score, the JSON path and the action taken, and never the content.

### Cited Findings
- [Observed] Lakera: an Analytics dashboard (detections and detection rates per project), a Logs page (every screening request with the checks run and their results), and a "Threats" tab showing only flagged requests "regardless of Project mode, so you can analyze data even when Enforce mode is off". Each request has a detail page. Detect mode logs detections without blocking, to set a baseline. — [Lakera platform docs](https://docs.lakera.ai/docs/platform), [Lakera policies](https://docs.lakera.ai/docs/policies)
- [Observed] Lakera verdicts are a flagged true/false with a breakdown per detector and category scores (for example, prompt_injection 0.999). — [LiteLLM Lakera docs](https://docs.litellm.ai/docs/proxy/guardrails/lakera_ai)
- [Observed] OpenRouter's Guardrails view lists blocked, redacted and flagged requests with expandable cards breaking down the detected patterns. The Generation panel's context section shows "guardrail events, classifier tags". — [OpenRouter blog](https://openrouter.ai/blog/announcements/activity-dashboard/)
- [Guidance] Carbon: errors and blocks need high-attention colour (red), and if several statuses are combined, the highest-attention colour wins. — [Carbon](https://carbondesignsystem.com/patterns/status-indicator-pattern/)

### Inferences
- **Security page:**
  - Across the top: the org's current policy (mode: monitor / annotate / redact / block; fail mode: open / closed), shown as plain settings text with an "Edit" link. Changing the mode needs a confirmation dialog that explains the impact ("Block mode will return 4xx to your agents for flagged results").
  - A stacked bar chart of calls by guard action over time, with Unscanned shown as its own series. It's the honest view of coverage.
  - A table of flagged calls.
- **Explaining a block (detail sheet):** for example "Blocked because detector `deberta-v3` scored 0.97 (threshold 0.85) on `$.results[3].text`, chars 120–410". Also list each detector's score, so disagreement shows. Add the content hash and a note: "Content isn't stored. Re-run the call to inspect it." That matches the no-content-storage rule.
- **Wording:** use "Blocked", "Redacted", "Annotated", "Unscanned (fail open)". Avoid alarming words like "Attack", because false positives happen.
- **Audit log of account changes, which already exists:** a plain table (When, Actor, Action as a verb phrase, Target, IP or "via API key"), filterable by actor and action, and exportable. No colour coding except for destructive actions.

### Gaps
- I found no public screenshots or docs of severity tiers in guardrail dashboards. Lakera's log schema documents scores and booleans, not a severity column.

## Command palette

### Takeaway
⌘K is standard in dev tools (Linear, Vercel, GitHub, PostHog). cmdk is the usual React primitive; it was built for Vercel's menu, and shadcn's `Command` wraps it. Include navigation, entity search (tools, keys, calls by ID), and a few global actions. Keep it under about 2–3k items, or turn off built-in filtering and search on the server.

### Cited Findings
- [Observed] cmdk is an unstyled React command menu and an accessible combobox. Its parts: `Command.Dialog`, `Input`, `List`, `Group`, `Item`, `Empty`, `Loading` and `Separator`. Items take `keywords` aliases. Nested "pages" are a stack popped with Esc or Backspace. Performance is fine up to about 2,000–3,000 items, and `shouldFilter={false}` lets you filter yourself for larger or async sets. The ⌘K binding is deliberately left to the app. Rauno built it in 2020 for Vercel's command menu. — [cmdk GitHub](https://github.com/pacocoursey/cmdk)
- [Observed] Linear: "The command menu is one of the core components of Linear and lets you execute any command with just a few keystrokes." In 2019 the menu became contextual, opening near the element it was invoked from. Other shortcuts: `?` shows all shortcuts. — [Linear changelog 2019-12-18](https://linear.app/changelog/2019-12-18-new-command-menu), [Linear changelog 2019-10-07](https://linear.app/changelog/2019-10-07-contextual-command-menu), [Linear shortcuts help 2021](https://linear.app/changelog/2021-03-25-keyboard-shortcuts-help)
- [Observed] GitHub and PostHog also ship ⌘K palettes. — [GitHub command palette](https://docs.github.com/en/get-started/accessibility/github-command-palette), [PostHog cmd-k](https://posthog.com/docs/cmd-k)

### Inferences
- **Groups:**
  - Navigation: every `lib/nav.ts` entry, generated from it so it can't drift.
  - Tools: catalog search, matching names, provider and category through `keywords`.
  - Actions: Create API key, Top up, Invite member, Switch organisation, Toggle theme, Copy org ID.
  - Docs: "Search docs for '…'" as a fallback.
- **Pasting an ID** (`call_…`, `ar_live_…` prefix) opens that call or key directly. This is the most useful dev-tool shortcut.
- **Keys:** ⌘K / Ctrl+K opens the palette, `/` focuses page search, `?` shows the shortcuts list. A few `g` then letter navigation shortcuts can come later.

### Gaps
- Vercel's command-menu docs page returned 404, so I couldn't confirm its current scope from a primary source.

## Toasts, notifications and confirmations

### Takeaway
Toasts are for passive confirmation of something the user just did ("Key revoked", "Copied"). Errors that need fixing go inline next to their cause. Conditions that persist across the app (low balance, budget reached, email not verified) are banners. Destructive or irreversible actions use a confirmation dialog. Sonner is the shadcn default.

### Cited Findings
- [Guidance] NN/g (Jan 2024): toasts suit passive notifications but are a poor choice for error messages, which users miss when they fade. Validations belong in context and require user action. Banners are passive and can be missed. Modals are for urgent, action-required events. — [NN/g indicators, validations, notifications](https://www.nngroup.com/articles/indicators-validations-notifications/)
- [Observed] Sonner: a `<Toaster />` at the app root and `toast()` / `toast.success|info|warning|error`. Promise and action toasts. `position` with six placements. `richColors`. `expand`. A close button option. — [Sonner](https://sonner.emilkowal.ski/)
- [Observed] Stripe confirms "Expire key" in a dialog whose button repeats the action, next to Cancel. Anthropic asks twice to turn off auto-reload. — [Stripe](https://docs.stripe.com/keys), [Claude support](https://support.claude.com/en/articles/8977456-api-credits)

### Inferences
- **Toasts** (bottom-right, about 4 seconds, an Undo action where it's possible): copied, saved, invited, key created (the reveal stays in the dialog, never in a toast), top-up succeeded.
- **Inline:** form validation, which Inertia `<Form>` errors already handle through `form-field.tsx`. Failed requests inside a panel.
- **Banner:** a persistent, app-wide banner above the content for low balance (below the auto-top-up threshold or about $1), budget at 100%, unverified email, and degraded service. It's dismissible per login session, except for hard blocks.
- **AlertDialog:** revoke key, remove member, change the guard mode to block or fail-closed, delete the org. The button is destructive and named for the action. A typed confirmation only for deleting the org.
- Existing `inertia.Flash(r, "status", …)` messages can show as Sonner toasts. Errors from flash should stay inline, following NN/g.

### Gaps
- Sonner's default duration and accessibility behaviour (aria-live, pause on hover) weren't on the page I fetched. Check them in the Sonner repo before documenting.

## Empty states and onboarding checklists

### Takeaway
An empty state should tell users what the area is for, how content appears there, and give one direct action. It must never be confused with loading. agentsrouter already has `empty-state.tsx` and an Overview checklist derived from what exists. Both match NN/g.

### Cited Findings
- [Guidance] NN/g (Kaplan, 2021): an empty state needs three things. (1) System status: whether it's loading, has errored, or is truly empty. (2) Learning cues: in-context hints, which beat forced tutorials. (3) Direct pathways: a CTA, a "Learn more" link, or sample data (Loggly offers demo data). Pitfalls: a blank area, "No records" shown while loading, vague guidance. — [NN/g empty states](https://www.nngroup.com/articles/empty-state-interface-design/)

### Inferences
- **Activity, empty:** "No calls yet. Calls your agents make with an API key show up here within seconds." Include a CodeBlock with a ready-to-run curl using `$AR_API_KEY` and a "Create API key" button.
- **Keys, empty:** "Create your first key", the button, and a one-line safety note.
- **Security, empty:** "No flagged results. Your org is in *monitor* mode", linking to the policy settings.
- **Checklist order** (each step derived from data): Create org, then Create API key, then Make the first call (when the first call row exists), then Add balance, then Invite a teammate, then Set a budget. Completed items show a check icon and stay visible until all are done.

### Gaps
- No 2024–2026 primary write-ups from Vercel, Supabase or PostHog on their onboarding checklists were retrieved.

## Charts for usage and spend

### Takeaway
OpenRouter's 2026 Activity dashboard is the closest comparable. It shows headline metrics with sparklines and comparison to the previous period, stacked bar charts for spend and requests by model, line charts for continuous metrics, and click-through from any chart segment to the filtered logs.

### Cited Findings
- [Observed] OpenRouter: five KPI tiles (spend, requests, tokens, cache hit rate, blended cost) with sparklines and change versus the previous period. Stacked bars for spend by model and requests by model. Explore offers bar, line or dot plots and rollups from a minute to a month. Minute rollups are limited to 3 hours, and some metrics to about 31 days. It tells the user when it clamps a range. Clicking a segment opens filtered logs. — [OpenRouter blog](https://openrouter.ai/blog/announcements/activity-dashboard/)
- [Observed] Better Stack shows a level histogram above the live tail. — [Better Stack](https://betterstack.com/blog/live-tail-presets/)

### Inferences
- **Spend and calls per period:** use bars. They are discrete sums per bucket, and bars stack cleanly by tool or by status. Use lines or areas only for rates or latency.
- **Time ranges:** 24h (hourly buckets), 7d (daily), 30d (daily), 90d (weekly). Bucket in UTC, and say so on the axis.
- **KPI tiles:** Spend (period), Calls, Error rate, Blocked / Redacted count, Avg cost per call, each with a change against the previous period.
- **Clicking a bar** opens Activity with matching filters, so there's one drill-down path.
- Charts use the `dataviz` skill's palette and rules when built. Charts from shadcn (Recharts) are already in the stack.

### Gaps
- I found no published guidance from Stripe or Vercel on bar versus area for billing charts. The recommendation above follows from discrete sums, not from a citation.

## Iconography

### Takeaway
Lucide icons are drawn on a 24×24 grid with a uniform 2px centred stroke and round caps and joins. Keep one stroke style across the app, and size icons by context: 16px inline and in buttons and tables, 20px in navigation and empty-state headers. Treat provider brand logos as images, not icons.

### Cited Findings
- [Guidance] Lucide: 24×24 canvas only, at least 1px padding, a 2px stroke throughout ("Don't mix widths"), centred strokes, round joins and caps, a corner radius of 2px (1px for shapes under 8px), at least 2px spacing between elements, aligned to the pixel grid. — [Lucide icon design guide](https://lucide.dev/guide/design/icon-design-guide)
- [Guidance] Carbon pairs a 16px icon with 14pt text and a 20px icon with 16pt text. Icon-only indicators need 3:1 contrast. — [Carbon](https://carbondesignsystem.com/patterns/status-indicator-pattern/)

### Inferences
- **Sizes:** 16px (`size-4`) in buttons, table cells, badges and menu items. 20px (`size-5`) in the sidebar nav. 24px or more only in empty states. Keep the default stroke of 2. At 16px, a 2px stroke on a 24px grid renders at about 1.33px, which looks consistent with shadcn. Use Lucide's `absoluteStrokeWidth` only if mixed sizes look uneven side by side. That's a Lucide prop not covered by the fetched page, so verify it.
- Follow the existing project rule: lucide icons through the `data-icon` attribute in shadcn components. Don't restyle `ui/`.
- **Provider logos:** SVG or PNG files in the catalog, rendered at 20–24px in a rounded neutral tile, with `alt` set to the provider name, and initials when no logo exists. Never recolour them.

### Gaps
- The Lucide guide doesn't address the 16px or 20px rendering sizes, or `absoluteStrokeWidth`.
