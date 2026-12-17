# Architecture

agentsrouter v1 is a modular monolith on Laravel Go: one Go program, one Postgres, hosted in the EU. The rules behind this picture are in [AGENTS.md](../AGENTS.md); when the two disagree, AGENTS.md wins.

![agentsrouter v1 architecture](architecture.png)

Green is built, grey is planned, orange is an open decision. The source is an Eraser diagram; export it again as `architecture.png` when it changes.

## The parts

- **Callers** reach us through Cloudflare: agents and SDKs with an API key (REST at `/v1`, MCP at `/v1/mcp`), and people on the dashboard with a login session.
- **Entry points** are thin. The `api.Key` middleware turns an API key into an org; handlers call one domain method and return the result. The dashboard is Inertia and React, rendered from Go handlers; it doesn't call the REST API. Stripe sends webhooks for top-ups.
- **Domains** in `internal/` hold every rule that could lose money, leak a key or let an attack through:
  - `relay` runs one call: resolve the tool, pick a credential, forward, screen, settle. It reaches `billing` and `security` only through interfaces that `services` connects.
  - `catalog` describes tools and prices, from `internal/catalog/providers/*.yaml` built into the program.
  - `injectors` add the credential in the shape each provider expects.
  - `accounts` holds orgs, members, roles, API keys and stored provider keys.
  - `billing` holds balance, ledger, budgets and top-ups.
  - `security` screens tool results for prompt injection, using detectors that run in the EU.
- **Runtime:** Laravel Go provides login, sessions, the queue, the scheduler, throttling, migrations, logs and tracing. The queue worker and scheduler run thin jobs and the repair sweeps.
- **Data:** Postgres 18 holds everything, each domain in its own tables, plus failed jobs. Redis holds the queue and nothing else.

## One call

1. The agent sends a request to `/v1`. Cloudflare passes it on.
2. `api.Key` finds the org for the key, and the throttle counts it.
3. The handler calls `relay.Forward`.
4. `relay` resolves the tool in the catalog, reserves the maximum price in `billing`, picks a credential from `accounts`, and has `injectors` add it.
5. `relay` forwards the call to the provider.
6. `security` screens the result.
7. `billing` settles the actual price and releases the rest.
8. If the program crashes partway, a scheduled sweep releases the reservation.

## Open decisions

| Decision | Why it matters |
|---|---|
| Where the public `/tools/*` pages live | `public/robots.txt` blocks this app from search engines. A separate marketing site can be crawled. |
| Cloudflare and "EU-only" | Without Cloudflare's regional option, encryption may end outside the EU |
| Encrypting stored provider keys | Laravel Go's app key is simpler. A KMS is stronger: a stolen database and app settings together aren't enough |
| Email provider | Sign-up verification and password resets need one before launch |
| Whether calls the guard blocks are charged | Listed as undecided in AGENTS.md |

Later, not v1: sandbox and browser sessions, cross-provider failover, circuit breakers.
