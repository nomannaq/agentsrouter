# AGENTS.md

Instructions for anyone, human or agent, writing code in this repo. Keep this file short and true. Change it in the same PR that changes a rule.

## What this is

agentsrouter.io is one API for agent tools: a catalog of hundreds of third-party tools (search, scraping, enrichment, data APIs and more) that agents or humans call with one key and one prepaid balance, paying per call. It is a Treg-style relay with one addition at its core: **every tool result can be screened for prompt injection before it reaches the agent.**

What v1 does:
- **Catalog:** tools, endpoints, prices and auth described as data (`catalog/*.yaml`), not code.
- **Relay:** resolves the tool, picks a credential (customer's own key first, then ours), injects it server-side, forwards the call, meters it.
- **Ledger:** prepaid balance in micro-USD, reserve before the call, settle after.
- **Security:** prompt-injection screening of tool results (monitor, annotate, redact or block per org).
- Budgets, per-call audit log, EU-only hosting.

Later, not v1: long-running sandbox and browser sessions (leases), cross-vendor failover. Don't build for them until they're scheduled.

Architecture: a **modular monolith**: one Go module, two programs, one Postgres, EU-only hosting. `main.go` is the dashboard (Laravel Go, Inertia, React). `cmd/relay` is the API for agents plus anything that touches money (plain Go, `ROLE=api|worker|all`).

**Status:** we are laying foundations, not building features yet. What exists: config, store, migrations, the health endpoint, the catalog format with its loader and price calculations, and the dashboard with sign-up, login and placeholder pages. This file describes the target. Items marked *(planned)* don't exist yet; remove the mark in the PR that adds them.

## Words

- **Provider:** the outside company (Exa). Not "vendor".
- **Tool:** one thing a provider offers. **Catalog:** the whole collection.
- **Call:** one request and one answer. v1 has only calls; the dashboard lists them under Activity.
- **Run** (later): a label grouping the calls of one agent task. **Job** (later): background work you start and check on. **Session** (later): a browser or sandbox that stays open.
- Say "login session" for a person being signed in.

## Commands

| Command | Does |
|---|---|
| `make up` / `make down` | Start / stop Postgres (dev on 5435, test on 5436) |
| `make migrate` | Apply the core's migrations (River's, then ours), then the dashboard's |
| `laravel dev` | Dashboard on :8000, with its queue worker and Vite |
| `make relay` | Relay on :8080 with live reload |
| `make gen` | Regenerate sqlc and oapi-codegen |
| `make test` | `go test -race -count=1 ./...` (needs `make up`) |
| `make lint` | golangci-lint, including the boundary rules. Needs a build made with Go 1.27 or newer. |
| `npm run check` / `npm run check:fix` | Format, lint and type-check the frontend |
| `make check` | All of the above checks, then fail on any unstaged change. Stage your work, then run it before every commit. |
| `make eval-security` | *(planned)* Run the prompt-injection evaluation set; required for changes in `internal/security/` |

There is no CI yet, so these checks only run when you run them.

## Layout

The module is called `app`, so imports look like `app/internal/ledger`. Most `internal/` packages hold only their package comment so far.

```
main.go             the dashboard program
bootstrap/app.go    lists everything the dashboard uses
routes/             web.go: pages. api.go: not for agents, they use the relay.
handlers/           one package per resource
models/ services/ jobs/ commands/ events/ listeners/
database/           the dashboard's tables (Laravel migrations), factories, seeders
resources/css/      Tailwind and theme
resources/js/       pages/, layouts/, components/ (ui/ is shadcn), hooks/, lib/
resources/views/    the root HTML page
tests/              dashboard tests

cmd/relay/          main.go (commands), wire.go (the only place that builds and connects the relay)
api/                openapi.yaml: the public contract for agents. The Go server is generated from it.
db/                 migrations/ (goose SQL), queries/ (sqlc input), roles.sql (local users)
catalog/            one YAML file per provider. Data, reviewed in PRs.
internal/
  api/              HTTP handlers implementing the generated interface. Thin: decode, call a domain, encode.
  accounts/         orgs, API keys, stored provider keys, budgets
  catalog/          loads and validates catalog YAML; tool lookup, search, prices
  relay/            the hot path: resolve tool → credential → inject → forward → screen → settle
  ledger/           reserve / settle / release / top-up, micro-USD
  billing/          Stripe webhooks → ledger
  security/         prompt-injection screening of tool results
  injectors/        credential shapes (header, query param, bearer, OAuth refresh), chosen per catalog entry
  jobs/             River workers
  config/ store/ money/    platform: no business logic
  api/gen/ store/sqlc/     GENERATED. Never edit.
```

Add these only when needed: `adapters/` (providers the generic relay can't handle), `httpx/`, `authn/`, `crypto/`, `obs/`, `testfx/`.

## Boundaries

`.golangci.yml` (depguard) enforces the import rules. Reviewers enforce the rest. When you add a package, add it to the rules in the same PR.

- Laravel Go may call `internal/`. `internal/` and `cmd/relay` never import `go.laravel.com` (linted), and never use its queue, workflows, cache or database connection.
- If a bug could lose money, leak a key or let an attack through, it goes in `internal/`. Laravel Go handlers check the person's role, call one domain method and show the result. They never query or write the core's tables.
- Two areas in one database. The core's tables are in the `core` schema (`CORE_DATABASE_URL`), the dashboard's in `public` (`DATABASE_URL`, its own Postgres user with no access to `core`). When a handler needs the core, `services/services.go` opens the core's own pool and passes it to the domain. Never give the dashboard's user access to `core`.
- Members, invites and roles belong to the dashboard. The organisation itself belongs to `accounts`, because keys and balances depend on it. No foreign keys between the two schemas.
- Use Laravel's queue only for work that is safe to lose, and make every job safe to run twice. A job can be lost between a commit and the push.
- `api` may import domains. Domains never import `api`.
- Platform packages (`config`, `store`, `httpx`, `authn`, `crypto`, `obs`, `money`) never import domains.
- Only `relay` (through its interfaces), `jobs` and `billing` move money. `catalog`, `injectors`, `adapters` and `security` never touch `ledger` or `billing`.
- Providers are data first. A provider gets code in `adapters/<provider>/` only when its catalog entry can't express it; its quirks stay there.
- `security` sees content, never credentials. `injectors` see credentials, never content.
- `relay` imports neither `security` nor `ledger`. It declares the small interfaces it needs (`Screener`, `Reserver`, `Settler`) **and the types in their signatures** in `relay/ports.go`. `security` and `ledger` don't import `relay` either: small adapters in `cmd/relay` convert between the types, and `wire.go` connects them.
- `relay` exposes its own request/response types (`Forward(ctx, ForwardRequest)`), not `http.Request`. The HTTP handler for it lives in `internal/api/passthrough.go`.
- Each domain owns its tables. No domain reads another's tables: `security` keeps guard settings in `org_guard_settings`, not on `orgs`.
- Jobs are thin: a worker calls one domain method. Logic lives in the domain, not in `internal/jobs`.
- Modules talk through Go interfaces and direct calls. No RPC inside the binary. Async work goes through River jobs inserted in the same transaction (`InsertTx`).
- Define an interface where it is **used**, not where it is implemented.

## Domain package shape

```
internal/<domain>/
  <domain>.go   package doc, exported types, Service, New()
  *.go          methods that do I/O (the shell)
  pure files    decisions with no ctx, DB or clock (the core): pricing, scoring, transitions, rules
  errors.go     sentinel errors
  store.go      the small interface this domain needs from sqlc
  *_test.go
```

Create a file when it has something in it.

## Go conventions

These apply to the core. In the dashboard, follow Laravel Go's own style first.

- `context.Context` is the first parameter of anything that does I/O.
- No globals, no `init()` side effects, no service locators. Dependencies are struct fields set in `wire.go`.
- Export as little as possible.
- Errors: wrap with the package name, `fmt.Errorf("ledger: reserve: %w", err)`. Callers use `errors.Is`/`errors.As` on sentinels. API errors map to a stable `code` string; never change a published code.
- Enums: `type X string` + constants, checked when read from outside (database, YAML, request) and backed by a `CHECK` in Postgres. List every value in each `switch`; `default` is only for invalid values. The linter enforces this.
- Guard clauses and early returns. No `else` after a `return`, no deep nesting; split the function instead.
- Logging: `log/slog` with `org_id`, `key_id`, `request_id` where known. Never log secrets, vendor keys or scanned content.
- HTTP clients to providers: one `http.Transport` per provider (a slow provider must not starve the others), explicit timeouts from the catalog, always close bodies, always pass ctx.
- The relay is a faithful proxy: it changes only hop-by-hop headers, our control headers, the injected credential, the request arguments (it forwards the validated, defaulted `catalog.Args`, never the caller's raw bytes), and the response body (with its length and encoding headers) when the guard redacts, annotates or blocks. Our own auth header is stripped before forwarding.

## State machines

Anything with a lifecycle (reservations, top-ups, later jobs and sessions) has an explicit state machine in its own domain, in `internal/<domain>/state.go`. No shared state machine library.

- `state.go` holds the state type, its constants, `Parse<X>State`, and one transition table: `map[State][]State`, from each state to the states it may move to. Every state is a key; a final state has an empty list. The linter fails if one is missing.
- A change is one statement: `UPDATE ... SET state = $to WHERE id = $id AND state = ANY($from)`, with `$from` taken from the table, in the same transaction as its side effects. Never load, check, then save.
- Zero rows updated: read the row again. Already in the target state is success (a retry); anything else is an illegal-transition error.
- Postgres backs it up: a `CHECK` on the allowed values, and `CHECK`s for fields that depend on the state, such as `settled` requiring `settled_at`.
- Only the owning domain changes its state. Others call a method (`ledger.Settle`), never write the column.
- No implicit states: never work out a lifecycle from a mix of booleans and nullable dates. A single one-way date, such as `api_keys.revoked_at`, is fine.
- Tests: every pair of states, allowed and refused; the Go constants match the Postgres `CHECK`; two concurrent transitions, where exactly one wins.

## Auth

- People sign in to the dashboard with Laravel Go's session login: `handlers/sessions`, `registrations`, `passwords` and `verification`, on `models.User`. No OAuth for now. Don't hand-roll tokens, hashing or session checks; use the `auth` package.
- Routes in `routes/web.go` are in three groups: guests only, logged in, and the dashboard (logged in with a verified email). Every new dashboard page goes in the third.
- Emails are lowercased with `transform:"lowercase"` on every form that takes one, because Postgres compares text exactly.
- `share()` in `bootstrap/app.go` sends only the user's name and email to the browser. Forms that can be abused have a throttle with its own bucket.
- Users don't belong to an organisation yet *(planned)*. No page shows customer data before they do.
- Agents use our API keys: store a prefix and a SHA-256 hash, never the key itself.
- Every query for customer data is scoped by the `org_id` from the verified credential or login session, never one taken from the request.

## Money and state rules (do not break)

- Money is `money.Micro`, an `int64` of micro-USD. Never `float64`. Round once, at settle time, in one function.
- `ledger_entries` is append-only. Corrections are new entries.
- Balance changes are a single conditional `UPDATE ... WHERE balance_micro - reserved_micro - $amt >= floor_micro`. Never load, modify, save.
- Every money mutation carries an idempotency key with a unique index. Insert with `ON CONFLICT DO NOTHING RETURNING`; never "try and catch the error" (it aborts the transaction).
- Reserve the catalog's maximum price before forwarding; settle the actual price after; release the rest. A tool with no published price is refused, never served free.
- Reserve and settle are durable database writes. Never settle from an in-memory queue: a crash would lose the charge. Reservations left behind by a crash are released by a job.
- Every call row stores the price lines it was charged with, not just a catalog version. Prices change with each deploy, and old invoices must stay explainable.
- A response that can't be priced is not charged: release the reservation and record an `unpriced` entry.
- When an org uses its own provider key, the call isn't charged to the balance, but it still counts against budgets.
- **Undecided:** whether a call the guard blocks is charged. Don't pick one in code; ask.
- State changes follow "State machines" above.

## Catalog rules

- One file per provider, `catalog/<provider>.yaml`, validated strictly by the test and again at startup. `catalog/exa.yaml` is the reference example.
- `cost` is what the provider charges us, `price` what we charge. Keep both, even while equal. `cost` and `auth` are never public: public API types are separate and don't have those fields. (Go includes untagged fields in JSON, so a missing tag hides nothing.)
- Pricing is a list of lines that add up. `when` applies a line only for certain enum values; `units` charges per started block of `per` results above `free`, counted at `response`. `MaxCharge` is what to reserve, `ActualCharge` what to settle.
- List only parameters whose effect on the provider's price is covered by those lines. Unlisted parameters are rejected, because one could raise our cost unnoticed. Say in a YAML comment which ones you left out and why.
- A tool whose cost can't be capped before the call (a crawl, a PDF billed per page) doesn't go in v1.
- Take prices from the provider's official page. Record it in `source` with the date in `verified_at`.
- `data_region` is where the provider processes data. Use `unknown` unless an official document says otherwise, and link it in `data_region_source`. An EU-only filter excludes everything but `eu`.
- Build outbound URLs only from the catalog's `base_url` and `path`. Nothing from a request may change the host or path, or our key could be sent elsewhere.

## Security rules (prompt injection)

- Screening runs on the buffered tool result, after the provider responds and before we return it. The catalog marks each endpoint `guard: scan` or `guard: skip`. Streaming endpoints are `skip`.
- **Anything not scanned follows the org's fail mode**, whatever the reason: `guard: skip`, over the buffer cap, detector down or out of time. `fail_open` returns it marked `X-AR-Guard: unscanned`; `fail_closed` blocks it, before calling the provider when we already know it can't be scanned. Never pretend a scan happened.
- For JSON results, scan string values **and object keys**, keeping their JSON paths so `redact` can replace text without breaking the structure. Never skip short strings: join them and scan them together, or an attacker can split an instruction across them.
- Normalise, then chunk (~512 tokens), then score each chunk; a document's score is the maximum over its chunks. Chunking is what defeats fake "classification policy" text placed at the top of a page.
- Use at least two detectors from different model families. Disagreement escalates; it never averages away.
- Cache detector **scores**, never actions. Cache key = hash of normalised content + versions of everything that affects the score: detectors, rules, normaliser, JSON extraction, chunking. The org's policy is applied after the cache lookup.
- The guard stage has its own time budget inside the call's timeout.
- Guard results are columns on the per-call audit row (`guard_score`, `guard_action`, `guard_scanned`), not a second write per call. Only flagged calls also get a detail row: which rule or detector fired, and the JSON path or offset.
- All detectors run in the EU. We never store content sent to a detector, including the text that was flagged: only its hash, scores, action and location.
- The DeBERTa detector runs as a sidecar by default; the production binary builds without cgo.
- Never put untrusted content in a detector's policy or criteria field. Only our fixed prompts go there.
- Evaluation datasets are downloaded by a script, never committed. Check each dataset's licence before publishing numbers from it.
- Changes to `security/` must pass `make eval-security` (precision and recall gates, including the counterfeit-policy set).

## Database and migrations

These rules are for the core (`db/`). The dashboard's migrations are made with `laravel make:migration`.

- Create: `go tool goose -dir db/migrations -s create <name> sql`. Plain SQL only.
- Never edit a migration that has been merged. Fix forward with a new one.
- Expand, then contract: add columns nullable or with a default; drop old columns in a later release.
- Start migrations that change existing tables with `SET LOCAL lock_timeout = '2s';`. Plain `SET` would leak into later migrations on the same connection.
- Build indexes on existing tables with `CREATE INDEX CONCURRENTLY`, alone in a migration marked `-- +goose NO TRANSACTION`, without the `SET LOCAL` (it does nothing outside a transaction).
- The core's pool needs a timeout on waiting for a connection (about 250 ms, then 503) *(planned)*: add it with the relay's first query.
- Large backfills run as batched River jobs, not inside a migration.
- After changing SQL: `make gen`, commit the generated code.

## Tests

- Pure code: table tests and property tests, no database.
- Code that touches Postgres: a real database through pgtestdb (test Postgres, port 5436; see `cmd/relay/migrate_test.go`). Shared helpers go in `testfx`. Not mocks, and not one shared transaction, which hides concurrency bugs.
- Run with `-race`. Concurrency tests are required for changes to the ledger.
- Every catalog file passes the catalog tests in `internal/catalog`. Add the new tool's real prices to `TestCharges`. Custom adapters also pass `adapters/adaptertest` *(planned)*.
- Relay tests run against a fake provider server from `testfx`, never real providers.

## Laravel Go

- It is in beta and pinned in `go.mod`. Don't guess its API from PHP Laravel: use the skills in `.agents/skills/`, which find the docs for the installed version.
- Every job, listener and command must be listed in its package's `All`, or it never runs.
- One handler package per resource (`handlers/keys`), with standard actions (`Index`, `Show`, `Store`, `Update`, `Destroy`).
- `tests.New(t)` runs each test inside one transaction: fine for pages, useless for concurrency. Ledger tests use pgtestdb.

## Frontend (resources/js/)

- Inertia 3, React, TypeScript, Tailwind, shadcn/ui (Base UI), Lucide icons. Handlers pass props with `inertia.Render`; there is no separate API for the dashboard.
- `app.tsx` picks the layout: none for pages in `standalone`, `auth-layout` for `pages/auth/`, the dashboard's for the rest.
- Forms use Inertia's `<Form>` with `components/form-field.tsx`. One-time messages use `inertia.Flash(r, "status", ...)`.
- `components/ui/` is shadcn-generated: don't hand-edit. Add one with `npx shadcn@latest add <name>`. Regenerating `sidebar` overwrites our `hooks/use-mobile.ts`; restore it.
- Use Inertia's `Link`, not `<a>`, between pages.
- The menu is `lib/nav.ts`. The top bar shows the page title from it as the `h1`, so pages don't repeat it. The browser title is set in `routes/web.go` with `WithHead`.
- Every empty state uses `components/empty-state.tsx` (box with a dotted border, no fill): an empty page, list or table, or a placeholder for something not built yet. Don't make another one. Don't use it for loading (`Skeleton`) or errors.
- Money is formatted from micro-USD integers in `lib/money.ts` *(planned)*; never do arithmetic on floats.
- Live data uses Inertia polling every few seconds. No Reverb in v1.

## Adding things

- **A provider or tool:** add or edit `catalog/<provider>.yaml` (endpoints, params, prices, injector, `guard`), run the catalog tests. That's normally all. Write an adapter only if the YAML can't express the provider, and explain why in the PR. Relay and ledger should not change.
- **A dashboard page:** component in `resources/js/pages/`, route in `routes/web.go`, entry in `lib/nav.ts`, and a line in `tests/feature/pages_test.go`. Give it a package in `handlers/` once it has data.
- **An endpoint for agents:** edit `api/openapi.yaml` → `make gen` → implement the new method in `internal/api` → call a domain.
- **A job:** args struct + a thin worker in `internal/jobs` that calls one domain method, registered in `wire.go`, inserted with `InsertTx` in the transaction that causes it.

## Don't

- In the core, don't use Laravel Go's ORM or any other. Don't add Redis, a message broker, gRPC/tRPC or a new service without a written reason in a PR.
- Don't add a dependency nobody imports yet.
- Don't put secrets, vendor keys or customer content in logs, errors, URLs or test fixtures.
- Don't edit generated code (`internal/store/sqlc`, `internal/api/gen`).
