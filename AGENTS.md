# AGENTS.md

Instructions for anyone, human or agent, writing code in this repo. Keep this file short and true. Change it in the same PR that changes a rule.

## What this is

agentsrouter.io is one API for agent tools: a catalog of hundreds of third-party tools (search, scraping, enrichment, data APIs and more) that agents or humans call with one key and one prepaid balance, paying per call. It is a Treg-style relay with one addition at its core: **every tool result can be screened before it reaches the agent**, for secrets and for instructions written to trick the agent (prompt injection).

What v1 does:
- **Catalog:** tools, endpoints, prices and auth described as data (`internal/catalog/tools/*.yaml`), not code.
- **Relay:** resolves the tool, picks a credential (customer's own key first, then ours), injects it server-side, forwards the call, meters it.
- **Billing:** prepaid balance in micro-units (millionths of the currency), reserve before the call, settle after. Top-ups and budgets (spending limits).
- **Security:** refuses calls with a secret in their input, removes secrets from tool results, and warns the agent when one may hold instructions to it; redacting or blocking those per org *(planned)*.
- Per-call audit log, EU-only hosting.

Later, not v1: long-running sandbox and browser sessions (leases), cross-vendor failover, and a circuit breaker per provider (after repeated failures, stop calling it for a while and answer at once with an error). Don't build for them until they're scheduled.

Architecture: a **modular monolith** on Laravel Go: one Go module, one program, one Postgres, EU-only hosting. The same binary serves the dashboard (Inertia, React) and the API for agents (`/v1`), and runs the queue worker and the schedule.

**Status:** the health endpoint, catalog, dashboard accounts and API keys, and stored provider keys are built. The relay checks provider keys and forwards and records BYOK calls. Agents find tools with `GET /v1/tools` and call them through `POST /v1/tools/{provider}/{tool}`, or do both over MCP at `/v1/mcp`, with an API key or by signing in (OAuth); people browse them and connect providers on the Tools page, and find out how to connect an agent on the Agents tab of Keys & Agents. On the Apps tab people sign in to their own GitHub account, so that the keys and connected apps they pick can read it. Activity shows every call by provider, whether it worked and what it cost, and includes the calls refused for want of a provider key or budget, or because the key may not use the tool or send data to that site, or an input held a secret. No other refusal is recorded (bad arguments, limits, unknown tools): a broken agent could fill the table. A key refused for its address is on the Security page instead, as are secrets found in calls and results, and results flagged for prompt injection. Home shows how to get to a first call, and after it what needs attention, this month's numbers and the latest calls. Its banner links to the playground, which is only a placeholder page. Monthly budgets limit those calls; balance, ledger and top-ups are not built. This file describes the target. Items marked *(planned)* don't exist yet; remove the mark in the PR that adds them.

## Words

- **Workspace:** the customer-facing name for an org. Use “workspace” in product copy.
- **Provider:** the outside company (Exa). Not "vendor".
- **Tool:** one thing a provider offers. **Catalog:** the whole collection. Use “Tools” for it in product copy: the page is Tools, at `/tools`, which lists the providers with their tools and the workspace's keys for them, with a tab for apps such as GitHub, at `/tools/apps`.
- **Provider key:** the workspace's own key for a provider. In code too, not "connection".
- **Agent:** what calls our tools. In product copy also the name for one that signs in, such as Claude or ChatGPT: the Agents tab of the page Keys & Agents, at `/keys/agents`. In `accounts` and OAuth it is a connected app (`kind = 'app'`). In product copy “app” means what agents read, such as GitHub.
- **Linked account:** a person's own account at an app they signed in to (GitHub). Product copy says "your account" and "connected".
- **Call:** one request and one answer. v1 has only calls; the dashboard lists them under Activity.
- **Run** (later): a label grouping the calls of one agent task. **Job** (later): background work you start and check on. **Session** (later): a browser or sandbox that stays open.
- Say "login session" for a person being signed in.

## Commands

| Command | Does |
|---|---|
| `make up` / `make down` | Start / stop Postgres (dev on 5435, test on 5436), Redis (6379, for the queue) and Mailpit (SMTP 1025, inbox at http://localhost:8025). `make up` also creates the `app` role |
| `make migrate` | Apply the migrations (`laravel migrate --database owner`) |
| `make migrate:fresh` / `make migrate:status` / `make db:seed` | Drop everything, migrate and seed; list migrations; seed. Use these, not `laravel ...`: migrations need `--database owner` |
| `make dev` | Dashboard and API (`/v1`) on :8000, with the queue worker, the scheduler and Vite (`laravel dev`, as `app`) |
| `make test` | Build the frontend (feature tests render its manifest), then `go test -race -count=1 ./...` (needs `make up`) |
| `make lint` | golangci-lint, including the boundary rules. Needs v2.16 or newer built with Go 1.27 or newer: `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest` (older builds fail on Go 1.27 export data). |
| `npm run check` / `npm run check:fix` | Format, lint and type-check the frontend |
| `make check` | All of the above checks, then fail on any unstaged change. Stage your work, then run it before every commit. |
| `make detector` | Build and start the prompt-injection detector on :8090. The first time it downloads the 1.2 GB model. It takes 2 GB of memory, and up to 4 with the worst texts, so `make up` leaves it out. The app uses it when `DETECTOR_URL` is `http://localhost:8090` |
| `make test-detector` | Test the detector with the real model, in Docker |
| `make eval-security` | Measure the detector on about 650 texts, in about 25 minutes (15 with a second detector in `DETECTOR_URL`, separated by a comma). Needs `make detector`. Required for changes to how `internal/security/` reads a text and to `detector/` |

There is no CI yet, so these checks only run when you run them.

## Layout

The module is called `app`, so imports look like `app/internal/billing`. Packages marked *(planned)* don't exist yet: create each one with its first real code, not before.

```
main.go             the program
bootstrap/app.go    lists everything the app uses
routes/             web.go: pages. api.go: endpoints for agents, under /v1.
handlers/           one package per resource. Thin: check the role, call a domain, show the result.
models/ jobs/ commands/
services/           builds the domains and connects them
database/           migrations, factories, seeders
api/                openapi.yaml: the public contract for agents, kept in step with routes/api.go by hand
docs/               architecture.md and its diagram
detector/           the prompt-injection detector: a Go program of its own, in its own container
resources/css/      Tailwind and theme
resources/js/       pages/, layouts/, components/ (ui/ is shadcn), hooks/, lib/
resources/views/    the root HTML page
tests/              feature tests
internal/
  catalog/          loads and validates catalog YAML; tool lookup, search, prices
    tools/          one YAML file per provider. Data, reviewed in PRs.
  money/            the amount type (`Micro`) and `Currency`, shared by every domain
  orgdb/            runs a domain's queries as one org, under row-level security
  accounts/         orgs, members, roles, API keys, connected apps (OAuth), stored provider keys
  relay/            provider key checks, BYOK forwarding, call records and what Activity shows of them
  billing/          budgets and reservations (reserve / settle / release / expire); (planned) balance, ledger, Stripe top-ups
  security/         finds secrets in the input of calls, removes secrets and hidden characters from tool results, asks the detector about prompt injection, and keeps each org's choices about both
  linking/          signs people in to apps such as GitHub, and refreshes and cancels that access. No database
  oauth/            checks an app that signs someone in: its public details, return address, PKCE. No database
  injectors/        credential shapes (header, query param, bearer, HTTP Basic, OAuth refresh), chosen per catalog entry
```

Add `internal/adapters/` (providers the generic relay can't handle) only when needed.

## Boundaries

`.golangci.yml` (depguard) enforces the import rules. Reviewers enforce the rest. When you add a package, add it to the rules in the same PR.

- If a bug could lose money, leak a key or let an attack through, it goes in `internal/`. Handlers check the person's role, call one domain method and show the result. They never query or write a domain's tables.
- Domains that do I/O (`accounts`, `relay`, `billing`, `security`) may use Laravel Go's `db` package. `catalog`, `money`, `injectors`, `linking` and `oauth` never import `go.laravel.com` (linted): they decide, they don't store.
- The app connects as the ordinary role `app`, and migrations run as the owner through the `owner` connection, which application code never uses. Production gives `DB_OWNER_URL` only to the migrate step, and tests act as `app` with `set local role app` in `tests.New`.
- Organisations, members and roles all belong to `accounts`, in the same database as `users`, with foreign keys.
- Laravel pushes a job after the transaction commits, so a crash in between loses it. Never rely on a job alone for money or state: write the state in the transaction, and let a scheduled sweep find unfinished work. Make every job safe to run twice. Give a unique job `UniqueFor`, never `Unique: true`: a lost job would hold that lock forever.
- Domains never import `handlers`, `routes` or `services`. `money` imports no domain.
- Only `relay` (through its interfaces), `jobs` and `billing` move money. `catalog`, `injectors`, `adapters` and `security` never touch `billing`.
- Balance, ledger, budgets and top-ups are one domain, `billing`, because `Reserve` must check the balance and the budgets in one transaction. Budgets refer to orgs and API keys by ID; those stay in `accounts`. The dashboard shows it all on one page, `/billing`.
- Providers are data first. A provider gets code in `adapters/<provider>/` only when its catalog entry can't express it; its quirks stay there.
- `security` sees content, never credentials. `injectors` see credentials, never content.
- `relay` imports neither `security` nor `billing`. It declares the small interfaces it needs (`Screener`, `Reserver`, `Settler`) **and the types in their signatures** in `relay/ports.go`. `security` and `billing` don't import `relay` either: small adapters in `services` convert between the types and connect them.
- `relay` exposes its own request/response types (`Forward(ctx, ForwardRequest)`), not `http.Request`. The HTTP handler for it lives in `handlers/`.
- Each domain owns its tables. No domain reads another's tables: `security` keeps guard settings in `org_guard_settings`, and `billing` keeps balances in its own table, not on `orgs`.
- Jobs are thin: a job calls one domain method. Logic lives in the domain, not in `jobs/`.
- Modules talk through Go interfaces and direct calls. No RPC inside the binary.
- Define an interface where it is **used**, not where it is implemented.

## Domain package shape

```
internal/<domain>/
  <domain>.go   package doc, exported types, Service, New()
  *.go          methods that do I/O (the shell)
  pure files    decisions with no ctx, DB or clock (the core): pricing, scoring, transitions, rules
  errors.go     sentinel errors
  *_test.go
```

Create a file when it has something in it.

## Go conventions

These apply to `internal/`. Elsewhere, follow Laravel Go's own style first.

- `context.Context` is the first parameter of anything that does I/O.
- No globals, no `init()` side effects, no service locators. Dependencies are struct fields set in `services.New`.
- Export as little as possible.
- Errors: wrap with the package name, `fmt.Errorf("billing: reserve: %w", err)`. Callers use `errors.Is`/`errors.As` on sentinels. API errors map to a stable `code` string; never change a published code.
- Enums: `type X string` + constants, checked when read from outside (database, YAML, request) and backed by a `CHECK` in Postgres. List every value in each `switch`; `default` is only for invalid values. The linter enforces this.
- Guard clauses and early returns. No `else` after a `return`, no deep nesting; split the function instead.
- Logging: `log/slog` with `org_id`, `key_id`, `request_id` where known. Never log secrets, vendor keys or scanned content.
- HTTP clients to providers: one `http.Transport` per provider (a slow provider must not starve the others), explicit timeouts from the catalog, always close bodies, always pass ctx. Never follow redirects (Go sends custom key headers such as `X-Api-Key` on to another host), set `Proxy: nil`, and pass every `Client.Do` error through `injectors.Redact` (its text carries the URL, and query keys with it).
- The relay is a faithful proxy: it changes only hop-by-hop headers, our control headers, the injected credential, the fixed catalog headers and parameters it adds, the request arguments (it forwards the validated, defaulted `catalog.Args`, never the caller's raw bytes), and the response body (with its length and encoding headers) when the guard redacts, annotates or blocks. Our own auth header is stripped before forwarding.

## State machines

Anything with a lifecycle (reservations, top-ups, later jobs and sessions) has an explicit state machine in its own domain, in `internal/<domain>/state.go`. No shared state machine library.

- Only a domain with a lifecycle has a `state.go`: something that moves through stages, where some moves are forbidden. All of a domain's state machines go in that one file, each with its own type and table.
- `state.go` says what is allowed; the other files do it. The SQL that changes a state sits with its action (`Settle` in `ledger.go`). Ordinary enums, such as a budget's period, aren't states: keep them with the code that uses them.
- For each state machine, `state.go` holds the state type, its constants, `Parse<X>State`, and one transition table: `map[State][]State`, from each state to the states it may move to. Every state is a key; a final state has an empty list. The linter fails if one is missing.
- A change is one statement: `UPDATE ... SET state = $to WHERE id = $id AND state = ANY($from)`, with `$from` taken from the table, in the same transaction as its side effects. Never load, check, then save.
- Zero rows updated: read the row again. Already in the target state is success (a retry); anything else is an illegal-transition error.
- Postgres backs it up: a `CHECK` on the allowed values, and `CHECK`s for fields that depend on the state, such as `settled` requiring `settled_at`.
- Only the owning domain changes its state. Others call a method (`billing.Settle`), never write the column.
- No implicit states: never work out a lifecycle from a mix of booleans and nullable dates. A single one-way date, such as `oauth_grants.revoked_at`, is fine. So is a date that decides by itself when something ends, such as `api_keys.expires_at`: nothing has to happen at that moment, so no sweep and no state.
- Tests: every pair of states, allowed and refused; the Go constants match the Postgres `CHECK`; two concurrent transitions, where exactly one wins.

## Auth

- People sign in to the dashboard with Laravel Go's session login: `handlers/sessions`, `registrations`, `passwords` and `verification`, on `models.User`. No social login for now. Don't hand-roll tokens, hashing or session checks; use the `auth` package.
- Routes in `routes/web.go` are in three groups: guests only, logged in, and the dashboard (logged in with a verified email). Every new dashboard page goes in the third.
- Emails are lowercased with `transform:"lowercase"` on every form that takes one, because Postgres compares text exactly.
- `share()` in `bootstrap/app.go` sends only the user's name and email to the browser. Forms that can be abused have a throttle with its own bucket.
- Sign-up creates no org. A person without one is sent to onboarding to create it, unless they join one through an invitation. After it come two optional steps, inviting people and connecting an app (or creating an API key); skipped steps stay on the checklist on Home, with connecting a provider and making a first call, which is worked out from what exists, never from an "onboarded" flag.
- Agents use our API keys (`ar_live_` + random + checksum): store the display prefix and an HMAC-SHA256 hash keyed with `API_KEY_SECRET`, never the key. The app refuses to start without that secret.
- A connected app (OAuth) is a row in `api_keys` with `kind = 'app'` and no key, so budgets, limits, calls and removing a member treat it like a key. `internal/accounts/oauth.go` owns its sign-ins, codes and tokens, stored as hashes like keys. A code works once within a minute, an access token for an hour, and a refresh token until it is replaced or unused for 30 days. Using a code or a replaced refresh token again ends that sign-in, except a refresh token in its first minute. Its access tokens work only on `/v1/mcp`.
- Apps sign people in on the dashboard's host (`api.Issuer`, from `APP_URL`), because the login session is there: the consent page is `handlers/authorizations`, the endpoints for apps `handlers/api/oauth`. The issuer and the MCP address are compared letter by letter by the apps, so always build them with `api.Issuer` and `api.URL`. An app's ID is the address of its public details, which `internal/oauth` reads from public addresses only (never fetch an address someone gave us with another client). Send a person or a code only to a return address that `oauth.Client.Allows`; show a page for everything else.
- Everyone who uses Claude or ChatGPT reaches us from the same few addresses. So never limit what apps call (`/v1/mcp`, the token endpoint) per network: one person could lock out all the others. Limit per key or app.
- Stored provider keys are sealed with AES-256-GCM using `PROVIDER_KEYS` (never `APP_KEY`), bound to their org, provider and row; the app refuses to start without it.
- A linked account (`internal/accounts/linked_accounts.go`) belongs to one person in one workspace, and its tokens are sealed the same way. Only API keys and connected apps that person made can use it, and only those they chose: check both on every call. Owners and admins see that it exists and can disconnect it, never use it. It goes when the person leaves.
- **Key rules** (`internal/accounts/key_rules.go`): a key or connected app can use every tool, or only chosen categories (`api_keys.tool_categories`, null for all). One that may read a linked account can't use a tool marked `exit`, which could carry the data out, until the account's owner allows it for that key (`linked_account_keys.may_send_out`). `KeyRules.Check` decides, for calls, search and tool details alike. The relay asks before it looks up a key or reserves budget, and refuses when it can't read the rules. An empty choice is an error, never "all".
- **Allowed sites** (`internal/accounts/key_sites.go`): a key or connected app can be limited to sites it may send data to (`api_keys.allowed_sites`, null for every site). It counts only for tools marked `exit`. `Tool.Sites` reads the sites from the inputs marked `address`, and `example.com` includes `docs.example.com` (`Covers`), but not a name that anyone can get, such as a bucket under `amazonaws.com`. A call is refused (`site_not_allowed`) when one site isn't on the list, can't be read for sure, or when there is none. Keep the reading strict: the provider may understand an odd address in another way than we do. The error names the site, but we never store it: it could carry data. It doesn't see where a provider is redirected to, nor data in a search query or in a page address on an allowed site, so never say that data can't get out.
- An API key is active, disabled or revoked (`KeyState`), and stops working by itself after `expires_at`, which is chosen at creation and never changes. Disabling can be undone, revoking can't, and an expired key can only be deleted. `Key.Status` is what people see. Product copy says “delete” for a revoked key and “disconnect” for an app: the row stays, for calls and the audit log, but the page doesn't list it. Connected apps can't be disabled.
- An API key can also be limited to IP addresses and ranges (`api_keys.allowed_addresses`, null for anywhere; `internal/accounts/key_addresses.go`). `Authenticate` checks them, so nothing else has to. Connected apps can't have a list. It is only as good as `TRUSTED_PROXIES` (see Laravel Go). Where a key was refused is kept in `refused_key_uses` for 90 days, for owners and admins: one row per key and network, written at most once a minute and for about 100 networks, so that a thief can't fill it. Changing the key's list deletes the networks it now allows. The page shows the latest 10 of each key. Changes to a key's tools, addresses or sites keep the list before and after in the audit log (`recordList`).
- A refresh token works once, so one caller refreshes and the others wait. The refresh finishes even when the agent hangs up. Only the app saying the refresh token is dead ends an account (`linking.ErrRefused`); any other failure is temporary.
- Someone who comes back from an app must match the sign-in stored in their login session: same person, workspace and state, within 10 minutes, once (`handlers/apps/signin.go`).
- Links to the dashboard in API answers are built from `APP_URL` (`config.From(r).App.URL`): inside a request, Laravel's `urls` uses the request's host, which is the API's. They carry `?workspace=<org id>` (build them with `dashboardURL`), and the layout asks before it switches (`linked_workspace`); a link never switches by itself. The other way round, dashboard pages show the API's address with `api.URL`, built from `API_URL` (`APP_URL` when empty).
- Every query for customer data is scoped by the `org_id` from the verified credential or login session, never one taken from the request. Dashboard pages also send the workspace they show in `X-Workspace`. `orgs.Shown` only compares it, and refuses a change when the person has switched in another tab.

## Money and state rules (do not break)

- Money is `money.Micro`, an `int64` of millionths of a currency unit, and always travels with its `money.Currency`. Never cents (most prices are a fraction of one), never `float64`. Amount columns and JSON fields end in `_micro`. Only Stripe takes cents: convert there. Round once, at settle time, in one function.
- Every catalog price has a `currency` (`USD` or `EUR` for now): a provider is priced in the currency it publishes, never converted by hand. We will run a multi-currency system and settle currencies through Stripe; until that exists, never add amounts of different currencies together.
- `ledger_entries` is append-only. Corrections are new entries.
- Balance changes are a single conditional `UPDATE ... WHERE balance_micro - reserved_micro - $amt >= floor_micro`. Never load, modify, save.
- Every money mutation carries an idempotency key with a unique index. Insert with `ON CONFLICT DO NOTHING RETURNING`; never "try and catch the error" (it aborts the transaction).
- Reserve the catalog's maximum price before forwarding; settle the actual price after; release the rest. A tool with no published price is refused, never served free, unless its entry says `free: true` with a source.
- Reserve and settle are durable database writes. Never settle from an in-memory queue: a crash would lose the charge. A scheduled sweep ends reservations left behind by a crash as `expired`, which counts the maximum: we reserve just before sending, so most of those calls reached the provider.
- Every call row stores what it counted against budgets (`counted_micro`, null only for old rows) and the price lines it was charged with, not just a catalog version. Prices change with each deploy, and old invoices must stay explainable.
- A response that can't be priced is not charged to the balance (budgets still count it, see below): release the reservation and record an `unpriced` entry.
- Budgets count what a call may have cost: the actual price when known, the maximum when the request was sent but the answer is missing, unreadable or unpriced, and nothing when it was never sent. A 401, 403, 429 or 503 costs nothing. Only `actualCharge` and `budgetCharge` in `relay/forward.go` decide this.
- Usage rows are always locked in the same order: reservation, API key, workspace. Another order deadlocks.
- When an org uses its own provider key, the call isn't charged to the balance, but it still counts against budgets.
- A call the guard blocks counts against budgets at the catalog price, but is not charged to the balance.
- State changes follow "State machines" above.

## Catalog rules

- One file per provider, `internal/catalog/tools/<provider>.yaml`, validated strictly by the test and again at startup, in `services.New`. `exa.yaml` is the reference example.
- Each tool has one `category`, chosen by what the tool does, from the list in `catalog.go` (`Category.Label` names each one). A provider's categories are those of its tools. Add a category only when no existing one fits a tool. People limit keys by category (see Key rules), so moving a tool to another one changes who can use it: say so in the PR. Keys store the category's name: never rename or remove one without a migration that changes it there too.
- `key_check` is a call the provider documents as free that tells a working key from a bad one (`KeyCheck.Result`). Cite that page in `source` and require an account-specific JSON field on HTTP 200. For any provider, a completed call answered with 2xx marks an unverified key verified. A 401 marks a usable key rejected. List it in `TestKeyChecks`.
- Each provider's `approval` says whether we may serve it on our key (`resale`) and with a customer's own key (`byok`). Both are off unless set, with evidence and `reviewed_at`; `TestApprovals` lists every approved provider.
- Only tools approved for a customer's own key are listed or callable (`Catalog.Search`, `Catalog.Callable`). Filters go in `catalog.Filter` (category, data region, provider), so the page, the API and the MCP server narrow the list the same way. `Categories()` and `Regions()` list the values, and a test keeps `openapi.yaml` equal to them. Search matches words in a tool's name, category and description, so write those with the words people would type, say in the description what sets the tool apart from others with the same name (what it returns, its limits) and take that from the provider's docs, and add a phrase to `TestSearchFindsTheRightTool` for a new kind of tool.
- `cost` is what the provider charges us, `price` what we charge. Keep both, even while equal. `cost` and `auth` are never public: public API types are separate and don't have those fields. (Go includes untagged fields in JSON, so a missing tag hides nothing.)
- `auth: { type: account }` is a provider people sign in to with their own account, such as GitHub, instead of saving a key. Its `access` line tells them what agents can read. It isn't offered where this server has no sign-in for it.
- Pricing is a list of lines that add up. `when` applies a line only for certain enum values; `units` charges per started block of `per` results above `free`, counted at `response`. `MaxCharge` is what to reserve, `ActualCharge` what to settle.
- List only parameters whose effect on the provider's price is covered by those lines. Unlisted parameters are rejected, because one could raise our cost unnoticed. Say in a YAML comment which ones you left out and why.
- A tool whose cost can't be capped before the call (a crawl, a PDF billed per page) doesn't go in v1.
- Take prices from the provider's official page. Record it in `source` with the date in `verified_at`.
- `exit: true` marks a tool that could carry data to an outsider: the agent chooses an address that the provider then visits (a scraper) or asks (an email checker), or the tool sends or publishes something (an email, a text message, a comment). Mark it too when the provider's documents don't rule that out. `TestExits` fails for a new tool that takes an address or a message until you mark it or say there why it is harmless. It only knows the words in the parameters, so decide it yourself for every tool.
- In an `exit` tool, mark each input that holds an address with its kind: `address: page` (a full address), `email` or `domain`; for a list, on its `items`. Keys limited to some sites depend on it, and `TestExits` fails without one. An unmarked text that is only an address or a domain is checked too, because a provider may accept one where it asks for a name. That is only a second net: it misses odd spellings, and an address inside a longer text, such as a prompt, so leave out an input whose text the provider searches for pages to open.
- A tool that returns someone's private data (their email, files or customers) needs `auth: { type: account }`, because the rule against sending it out looks only at linked accounts. Don't add one that works with a provider key until the catalog can mark it as private.
- `data_region` is where the provider processes data. Use `unknown` unless an official document says otherwise, and link it in `data_region_source`. An EU-only filter excludes everything but `eu`.
- Build outbound URLs only from the catalog's `base_url` and `path`. Nothing from a request may change the host or the fixed parts of the path, or our key could be sent elsewhere. A `{name}` placeholder is filled from a required string or integer parameter as exactly one escaped segment, only through `Tool.RequestPath`.
- Parameters are `string`, `integer`, `boolean`, `array` (with `items` and `max_items`) or `object` (with `properties`). Nested values are checked as strictly as top-level ones: unknown or duplicate keys are rejected.
- Providers often charge only when they find a result; for now we charge every call except a 401, 403, 429 or 503, and say so in the YAML.
- We will support however a tool works (async jobs, extra headers, other auth shapes and so on). Until the relay or the format supports what a tool needs, leave it out and list it in [docs/catalog-backlog.md](docs/catalog-backlog.md) under that capability, and in the provider's YAML comment if the provider is already in the catalog.

## Security rules (prompt injection)

- Screening runs on the buffered tool result, after the provider responds and before we return it. The catalog marks each endpoint `guard: scan` or `guard: skip`. `skip` is for answers without text, such as images, and for streaming; nothing reads the mark yet, because a result that isn't text is `unscanned` anyway.
- **Anything not scanned is returned marked `X-AR-Guard: unscanned`**, whatever the reason: not text, too long, the detector down, out of time or not set up (`DETECTOR_URL`), or the org turned it off. Only a result that was read to the end is `clean`; one that was read in part is `unscanned`, or `flagged` when that part was enough. A result with more than three hidden characters in a row is never `clean`, because they can spell what the detector doesn't get; shorter runs can too, and pass. Never pretend a scan happened. A fail mode per org *(planned)*: `fail_closed` blocks what isn't scanned, before calling the provider when we already know it can't be.
- For JSON results, scan string values **and object keys**, keeping their JSON paths so `redact` can replace text without breaking the structure. Never skip short strings: join them and scan them together, or an attacker can split an instruction across them.
- Normalise (turn invisible tag characters into the text they spell, remove other invisible ones), then chunk (512 tokens), then score each chunk; a document's score is the maximum over its chunks. Chunking is what defeats fake "classification policy" text placed at the top of a page.
- The detector is Wolf Defender base. Alone it may only add a warning: `X-AR-Guard: flagged`, the MCP meta `agentsrouter.io/guard`, and over MCP a sentence before the answer. The body never changes for it. Before a score may redact or block anything, use at least two detectors from different model families; disagreement escalates, it never averages away.
- *(planned)* Cache detector **scores**, never actions. Cache key = hash of normalised content + versions of everything that affects the score: detectors, rules, normaliser, JSON extraction, chunking. The org's policy is applied after the cache lookup.
- The detector has 3 seconds for a result (`maxScan`), with the wait for its turn. An org has one text at a time with it, or one with many long texts would keep the others out; a few orgs together still can. When a request to it fails and its `/health` doesn't answer either, nobody asks it for 10 seconds, so that a detector that is down or hangs as a whole doesn't hold the relay's slots. `/health` must answer within a second also while it is busy: measure that on a new server. Never let failures alone start that pause: results can be built to be slow, and one workspace would switch it off for everyone. It gets a result after the secrets are removed, unless the org turned that off.
- Guard results are columns on the per-call audit row (`guard_score`, `guard_action`, `guard_scanned`), not a second write per call. Only flagged calls also get a detail row, in `call_findings` with the rule `prompt-injection`: in which field it is. A passage is up to 512 tokens long and can hold all of a short result, so the detector reads its longest fields once more (`narrow`), and the first one that is flagged also by itself is named. When none is, the place is where the passage starts, and the instruction can stand further down.
- Secrets are removed with fixed rules, no AI (`security.Clean`): Betterleaks, pinned, plus our own rule for `ar_` keys. Only high-confidence finds are removed, medium ones are reported, low ones are switched off. Its allow markers stay off, or a page could protect a secret by writing `betterleaks:allow`. Most of its rules were written for source code, so `newRules` lets a key end at anything that can't be part of one: test a new rule with a key in HTML and in a sentence, not only in quotes.
- A call is refused (`secret_in_input`) when a rule is sure that an input holds a secret, before the key lookup, the budget and the provider. `security.CheckInput` reads the validated arguments, also percent-decoded, because agents encode what they put in an address. Doubtful finds are recorded and the call goes on; the rules in `guessRules` are doubtful for inputs only. A JWT passes as a page cursor only when it is the whole value of a parameter named like one: anyone who tricks an agent can write “cursor=” before it. A check that doesn't finish refuses the call as `busy`: never send what wasn't checked. The error names the rule and the input, never the secret. An org can turn it off (`refuse_secrets`); when that can't be read, it is on. `call_findings.in_input` tells these finds from those in results.
- It doesn't find a secret that is encoded another way (base64), split over two inputs, a plain password or an AWS secret without its ID, so never say that secrets can't get out.
- Agents see how far a result was checked in `X-AR-Secrets` and the MCP meta `agentsrouter.io/secrets`, and it is stored in `calls.secrets_status`. `X-AR-Guard` is only about prompt injection. What was found goes in `call_findings`, saved with the call: rule, place and confidence, never the text. An object name can be a secret or personal data too, so a place shows only plain ones (`plainName`) and `*` for the rest. An org can turn the removal off (`org_guard_settings`); when that can't be read, it is on.
- The values of response headers are checked as well (`CleanHeader`). Text in UTF-16 and anything that isn't text stays as it is, `unchecked`: removing null characters would destroy it.
- The relay works out the price before it screens, because the price can depend on something that is removed. Whoever changes a body calls `dropChecksums`.
- A result past a limit (text, strings, escaped characters or time) goes out `unchecked`, with what was found until then removed. Never call it clean. A new limit needs a test with a result built to reach it: a rule can't be stopped halfway, and each string takes memory.
- Don't remove what an agent needs to go on: an AWS key ID alone (it is in every signed link) and a JWT that is a page cursor (`cursorName` knows them by the text before them). When a new provider's page token is a JWT under another name, add the name there with a test.
- When updating Betterleaks, `TestEverySecondPartIsKnown` fails for a rule with a new second part: decide whether that part is secret.
- Tests make their fake keys while they run, so nothing in the repo looks like a key.
- All detectors run in the EU. We never store content sent to a detector, including the text that was flagged: only its hash, scores, action and location.
- The detector is `detector/`, with its own `go.mod` and container, because its libraries need cgo; the production binary builds without. It gets a text and a time budget, and answers with a score, its place and how much it read. It has no keys and no database, and never logs a text. Keep rules, cutoffs and settings out of it.
- The model and its libraries are pinned by hash in `detector/Dockerfile`. Another model file, window size or tokenizer option changes the scores: run `make test-detector` and `make eval-security`.
- The detector shortens runs of blank characters before it reads a text, or spaces between the words would hide an instruction. When you find another way to hide one, add it to `TestAttacksThatHide`.
- When the time is up, the detector has read parts in random order, so an attacker can't put text where it never looks. Don't change that to "from the start".
- The evaluation has two halves. Choose cutoffs with the first; `EVAL_BUDGET=3s` measures it with the time a real call gets. Run the other one (`EVAL_HALF=final`) once, at the end: after someone has tuned with it, it measures nothing.
- Never put untrusted content in a detector's policy or criteria field. Only our fixed prompts go there.
- Evaluation datasets are downloaded by a script, never committed. Check each dataset's licence before publishing numbers from it.
- Changes to `security/` must pass `make eval-security` (precision and recall gates, including the counterfeit-policy set).

## Database and migrations

- Create: `laravel make:migration <name>`. It adds the migration to `migrations.All`. There are no down migrations.
- Never edit a migration that has been merged. Fix forward with a new one.
- Expand, then contract: add columns nullable or with a default; drop old columns in a later release.
- Start migrations that change existing tables with `db.Exec(ctx, "set local lock_timeout = '2s'")`. Plain `set` would leak into later migrations on the same connection.
- Don't use `.Online()` indexes yet: up to Laravel Go v0.5.0 they make `laravel migrate` wait forever, because the transaction holding its migration lock keeps an old snapshot. On a small table, build the index normally under the lock timeout. On a large one, create it by hand with `create index concurrently` first, and use `if not exists` in the migration.
- The relay caps concurrent calls per process and waits up to 250 ms for a slot before returning 503 `busy`. One org gets at most a quarter of the slots, then 429 `too_many_calls`. An API key can send 120 requests a minute (`RequestsPerMinute` in `handlers/api/key.go`). Its database operations have a 2 s deadline. See [docs/decisions.md](docs/decisions.md).
- Large backfills run as batched jobs, not inside a migration.

## Database access

- Laravel's own records (users) use models. A domain's tables (orgs, memberships, API keys, and the rest) have no models: the domain queries them with the query builder, or with SQL where that reads better (joins, database functions, row-level security), so no handler can reach them without the domain.
- A state change outside money is one conditional update, `WhereIn("state", allowedFrom).Update(...)`, never load, change, save. Zero rows changed means not allowed or already done.
- Money tables (balances, reservations, ledger entries, budgets, top-ups, payment events) have **no model structs**, so nobody can call `model.Save` on one. Only `billing` writes them, with raw SQL. Every balance, budget or state change is a guarded statement, and everything one operation changes is in one transaction.
- Only `billing` reads them too. It may use the query builder for that, and gives pages and the API methods to call.
- An architecture test (`internal/billing/architecture_test.go`) fails if a model is declared for a money table, or if code outside `billing` queries one. Add each new money table to it.
- When the connection drops, Laravel runs a statement outside a transaction once more, and the first one may have gone through. So a write that must not happen twice runs in a transaction or has a unique index.
- Always use `?` placeholders. Never build SQL by joining strings with user input.
- Column names are strings, so a typo only shows when the query runs. Every money and state query has a test against a real database, and every money write has a concurrency test: many calls at once on a small balance, then check that the totals are exact.

## Tests

- Pure code: table tests and property tests, no database.
- Code that touches Postgres: a real database (test Postgres, port 5436) through `tests.New(t)`. Not mocks.
- `tests.New(t)` runs each test inside one transaction, which hides concurrency bugs. Concurrency tests use `tests.Committed(t)` instead: its rows are committed and its queries run on several connections.
- Run with `-race`. Concurrency tests are required for changes to the ledger or budgets.
- Every catalog file passes the catalog tests in `internal/catalog`. Add the new tool's real prices to `TestCharges`. Custom adapters also pass `adapters/adaptertest` *(planned)*.
- Relay tests run against a fake provider server (`httptest`), never real providers.

## Laravel Go

- It is in beta and pinned in `go.mod`. Don't guess its API from PHP Laravel: use the skills in `.agents/skills/`, which find the docs for the installed version.
- Every job and command must be listed in its package's `All`, or it never runs.
- One handler package per resource, with standard actions (`Index`, `Show`, `Store`, `Update`, `Destroy`). Dashboard pages go in `handlers/<resource>`, JSON for programs in `handlers/api/<resource>`, the MCP server in `handlers/api/mcp`. No `v1/` folder: `/v1` comes from `APIPrefix` in `bootstrap/app.go`.
- There is no `middleware/` folder. Check first whether Laravel already has the middleware you need. Our own goes in the handler package of its feature, such as `api.Key` in `handlers/api/key.go` and `orgs.Member` in `handlers/orgs/member.go`, never in `internal/`: domains don't know about web requests. Keep it as thin as a handler: read the request, ask a domain, continue or refuse.
- Add middleware to a group in `routes/*.go`, or in `bootstrap/app.go` when every web or API route needs it.
- `TRUSTED_PROXIES` lists every proxy in front of the app (Cloudflare's ranges and the load balancer's network), so `r.IP()` is the visitor. Throttles count by `r.IPNetwork()`, which takes an IPv6 /64 as one visitor; use it in our own limits too. Never set it to `*` behind a CDN, and leave out Cloudflare's `2a06:98c0::/29`: anyone's Worker calls from it, and could then pretend to be any address. For the same reason the origin must answer only our own Cloudflare zone (Cloudflare Tunnel, or Authenticated Origin Pulls with our own certificate).

## Frontend (resources/js/)

- Inertia 3, React, TypeScript, Tailwind, shadcn/ui (Base UI), Hairline icons (MIT), copied into `components/icons/` and imported from its `index.ts`. To add one, run `npx shadcn@latest add https://hairlineui.com/r/icon-<name>.json`, move the new file there from `/components/icons/`, and add it to the index; keep our `icon-base.tsx`, which draws at 16 px by default. The `ui/` components keep Lucide, the default of our shadcn style. Use only icon sets whose licence asks for no visible credit. Handlers pass props with `inertia.Render`; there is no separate API for the dashboard.
- `app.tsx` picks the layout: none for pages in `standalone`, `auth-layout` for `pages/auth/`, the dashboard's for the rest.
- Forms use Inertia's `<Form>` with `components/form-field.tsx`. One that a button opens uses `components/morph.tsx`, not a dialog. A row that opens into details in the middle uses `MorphPanel` there. One-time messages use `inertia.Flash(r, "status", ...)`.
- `components/ui/` is shadcn-generated: don't hand-edit. Add one with `npx shadcn@latest add <name>`. Regenerating `sidebar` overwrites our `hooks/use-mobile.ts`; restore it.
- Use Inertia's `Link`, not `<a>`, between pages.
- The menu is `lib/nav.ts`, with the pages about the workspace itself (`workspacePages`) in the menu at the bottom. The layout takes the page's `h1` from it, visible only on a phone, because elsewhere the sidebar already shows the page. So pages don't add their own. The browser title is set in `routes/web.go` with `WithHead`.
- Every empty state uses `components/empty-state.tsx` (box with a dotted border, no fill): an empty page, list or table, or a placeholder for something not built yet. Don't make another one. Don't use it for loading (`Skeleton`) or errors.
- Money is formatted from micro-unit integers and their currency in `lib/money.ts`; never do arithmetic on floats.
- Dates with a time use `formatWhen` in `lib/dates.ts`, dates without one `formatDay`. Anything to copy uses `components/copy-button.tsx`, or `copy-code.tsx` with the text in a box.
- Live data uses Inertia polling every few seconds. No Reverb in v1.
- Whether a provider is connected, and the button to connect it, comes from `components/providers/provider-access.tsx`. Saving a key returns to the page the form was on.
- Follow [Design.MD](Design.MD) for theme tokens, corners, frames, navigation, form dialogs, and motion. Animations use Motion (`motion/react`) through `components/motion.tsx`. Apply shared visual changes in `resources/css/design.css` through `data-slot` selectors and keep the design reference in step with the implementation.

## Adding things

- **A provider or tool:** add or edit `internal/catalog/tools/<provider>.yaml` (endpoints, params, prices, injector), run the catalog tests. That's normally all. Decide for each tool, by the catalog rules above:
  - `category`, `guard`, `exit` with an `address` on its inputs, and whether it returns private data;
  - a description that sets it apart, and a search phrase when it is a new kind of tool.

  `TestCharges`, `TestApprovals`, `TestKeyChecks` and `TestExits` fail when a price, approval, key check or exit is missing there. No test asks for the provider's logo: add it to `resources/images/providers/` with its line in `SOURCES.md`. A tool that reads one platform starts its name with it (“YouTube video”), which also shows that platform's logo from `resources/images/platforms/`. Write an adapter only if the YAML can't express the provider, and explain why in the PR. Relay and billing should not change.
- **A category:** the constant, `Categories()` and `Label` in `catalog.go`, the list in `api/openapi.yaml`, the MCP file (see below), and its icon in `components/category-filter.tsx`, which no test asks for. Keys limited to chosen categories don't get the new one by themselves.
- **A dashboard page:** component in `resources/js/pages/`, route in `routes/web.go`, entry in `lib/nav.ts`, and a line in `tests/feature/pages_test.go`. Give it a package in `handlers/` once it has data.
- **An app people sign in to** (like GitHub): a catalog file with `auth: { type: account }`, and its sign-in in `internal/linking/<app>.go`, with its details from the environment in `services.New`. Without them the app isn't offered. Ask for read access only, and check its developer terms first. Until the detector runs in production (`DETECTOR_URL`), don't set the details there.
- **A question to try on Home:** `handlers/home/prompts.go`, with the tools that can answer it. A test checks that they can be called.
- **An agent people can connect:** the Agents tab, the last sign-up step and Home show the same list, `resources/js/components/agents/guides.tsx`. Take the steps from the agent's own documentation, put the page and the date in the comment there, and try the commands. Say so when one can't sign in and needs an API key.
- **Something agents can do over MCP:** the MCP server has three tools (`search_tools`, `describe_tool`, `call_tool`) that share their code and error texts with `handlers/api/tools`; new catalog tools need nothing here. Agents rely on the three tools' names and inputs: only add optional inputs, and give a breaking change a new tool name. `testdata/mcp_tools.json` holds what clients see; `go test ./tests/feature -run MCPTools -args -update-mcp` and then `npm run check:fix` save a wanted change. The server keeps nothing between requests. The MCP library handles messages in its own goroutines, so anything that must hold for every message (time limit, panics, counting) goes in `guard`. Keep the library updated: it has had security fixes.
- **An endpoint for agents:** edit `api/openapi.yaml` → add the route in `routes/api.go` and a handler in `handlers/api/<resource>` → call a domain → add a test in `tests/feature/`.
- **A job:** `laravel make:job <Name>`, with a `Handle` that calls one domain method. It must be safe to lose and safe to run twice.

## Don't

- Don't declare models for money tables. Redis holds the queue and nothing else: no cache, sessions or app data in it. Don't add a message broker, gRPC/tRPC or a new service without a written reason in a PR.
- Don't add a dependency nobody imports yet.
- Don't put secrets, vendor keys or customer content in logs, errors, URLs or test fixtures.
- Don't create empty packages for later.

<!-- gortex:communities:start -->
## Community Skills

| Area | Description | Explore |
|------|-------------|---------|
| Catalog 1 Dirs Parseargs | 84 symbols | `analyze(operation:"communities", id:"community-13")` |
| External Call Dep Go Laravel Com 7 Dirs | 70 symbols | `analyze(operation:"communities", id:"community-5")` |
| Catalog 1 Dirs Add | 61 symbols | `analyze(operation:"communities", id:"community-15")` |
| Catalog 1 Dirs Load | 49 symbols | `analyze(operation:"communities", id:"community-16")` |
| Catalog 1 Dirs Check | 45 symbols | `analyze(operation:"communities", id:"community-46")` |
| Catalog 3 Dirs | 44 symbols | `analyze(operation:"communities", id:"community-48")` |
| Feature 1 Dirs | 33 symbols | `analyze(operation:"communities", id:"community-49")` |
| Catalog 1 Dirs Testcatalog | 29 symbols | `analyze(operation:"communities", id:"community-9")` |
| 1 Dirs Testactualbound | 28 symbols | `analyze(operation:"communities", id:"community-8")` |
| Catalog 1 Dirs Clone | 28 symbols | `analyze(operation:"communities", id:"community-11")` |
| Js Components 3 Dirs | 27 symbols | `analyze(operation:"communities", id:"community-36")` |
| Catalog Hascoverage | 25 symbols | `analyze(operation:"communities", id:"community-14")` |
| Js Sidebar | 24 symbols | `analyze(operation:"communities", id:"community-38")` |
| 2 Dirs Sidebarprovider | 23 symbols | `analyze(operation:"communities", id:"community-39")` |
| Catalog 2 Dirs | 21 symbols | `analyze(operation:"communities", id:"community-10")` |
| Catalog 1 Dirs Testparseargs | 21 symbols | `analyze(operation:"communities", id:"community-6")` |
| External Call Dep Go Laravel Com 4 Dirs | 21 symbols | `analyze(operation:"communities", id:"community-4")` |
| 2 Dirs User | 21 symbols | `analyze(operation:"communities", id:"community-17")` |
| Catalog 1 Dirs Readprovider | 20 symbols | `analyze(operation:"communities", id:"community-12")` |
| Components Ui 5 Dirs | 19 symbols | `analyze(operation:"communities", id:"community-41")` |

<!-- gortex:communities:end -->
