# Architecture

agentsrouter v1 is a modular monolith on Laravel Go: one Go program, one Postgres, hosted in the EU. The rules behind this picture are in [AGENTS.md](../AGENTS.md); when the two disagree, AGENTS.md wins.

![agentsrouter v1 architecture](architecture.png)

Green is built, grey is planned, orange is an open decision. The source is an Eraser diagram; export it again as `architecture.png` when it changes.

## The parts

- **Callers** reach us through Cloudflare: agents and SDKs with an API key (REST at `/v1`, MCP at `/v1/mcp`), apps such as Claude and ChatGPT that someone connected by signing in (MCP only), and people on the dashboard with a login session.
- **Entry points** are thin. The `api.Key` middleware turns an API key or an app's access token into an org; handlers call one domain method and return the result. The dashboard is Inertia and React, rendered from Go handlers; it doesn't call the REST API. Stripe sends webhooks for top-ups.
- **Domains** in `internal/` hold every rule that could lose money, leak a key or let an attack through:
  - `relay` runs one call: resolve the tool, pick a credential, forward, screen, settle. It reaches `billing` and `security` only through interfaces that `services` connects.
  - `catalog` describes tools and prices, from `internal/catalog/tools/*.yaml` built into the program.
  - `injectors` add the credential in the shape each provider expects.
  - `accounts` holds orgs, members, roles, API keys, connected apps, stored provider keys and the accounts people linked.
  - `linking` signs people in to apps such as GitHub, and refreshes that access; `accounts` stores it.
  - `oauth` checks an app that wants to sign someone in, before `accounts` connects it.
  - `billing` holds balance, ledger, budgets and top-ups.
  - `security` finds secrets in what agents send and removes them from tool results, with fixed rules. It also asks a detector whether results hold instructions to the agent. That one runs in the EU, in a container of its own (`detector/`). It only leads to a warning.
- **Runtime:** Laravel Go provides login, sessions, the queue, the scheduler, throttling, migrations, logs and tracing. The queue worker and scheduler run thin jobs and the repair sweeps.
- **Data:** Postgres 18 holds everything, each domain in its own tables, plus failed jobs. Redis holds the queue and nothing else.

## One call

1. The agent sends a request to `/v1`, over REST or MCP. Cloudflare passes it on.
2. `api.Key` finds the org for the key or access token, and the throttle counts it.
3. The handler calls `relay.Forward`.
4. `relay` resolves the tool in the catalog, checks that the key may use it and with these sites, and refuses the call if `security` finds a secret in its input. Then it reserves the maximum price in `billing`, picks a credential from `accounts`, and has `injectors` add it.
5. `relay` forwards the call to the provider.
6. `security` removes secrets from the result, after its price is worked out. Then the detector reads it, for about 3 seconds at most, and the agent gets a warning if it may hold instructions.
7. `billing` settles the actual price and releases the rest.
8. If the program crashes partway, a scheduled sweep releases the reservation.

## Open decisions

| Decision | Why it matters |
|---|---|
| Where the public `/tools/*` pages live | `public/robots.txt` blocks this app from search engines. A separate marketing site can be crawled. |
| Cloudflare and "EU-only" | Without Cloudflare's regional option, encryption may end outside the EU |
| Which KMS wraps `PROVIDER_KEYS` | Keys are sealed with AES-256-GCM today; in production a KMS should wrap the keyring, so a stolen database and app settings together aren't enough |
| Resend or SES | Sign-up verification and password resets need one before launch |

Later, not v1: sandbox and browser sessions, cross-provider failover, circuit breakers.
