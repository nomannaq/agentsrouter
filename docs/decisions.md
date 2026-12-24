# Decisions

Owner decisions and the questions still open. Add a line when something is decided or a new
question comes up; move a question to "Decided" with its date when it's answered. Details live in
the linked plans.

## Decided

| Date | Decision | Where it applies |
|---|---|---|
| 2026-12-24 | **Overview is now Home, and what it shows depends on whether the workspace has made a call.** Before it, people need the steps; after it, what needs attention. Warnings come only from what exists now, so nothing has to be dismissed. A budget warns from 80%. | `handlers/home`, `/home` (`/overview` redirects) |
| 2026-12-24 | **Security shows from where a limited key was refused, for 90 days.** It is the best sign of a stolen key. IP addresses are personal data, so they don't stay longer. There is no count: we write at most once a minute, so it would be wrong. | `internal/accounts/refused_key_uses.go`, Security page |
| 2026-12-24 | **An API key can be limited to IP addresses and ranges; agents that sign in can't.** A stolen key is then useless elsewhere. Everyone's Claude or ChatGPT calls from the same few addresses, so a list wouldn't tell people apart there. Refused requests count for nobody: for the key, a thief could use up its owner's requests, and for the network, one key in the wrong place would lock out the others there. | `internal/accounts/key_addresses.go` |
| 2026-12-24 | **Tools lists providers, and each opens to show its tools; the Providers tab is gone.** Both tabs named the same providers with the same Connect button. A search or a category still shows one list of tools, so people who don't know the providers can compare them and their prices. | Tools page |
| 2026-12-24 | **Connections and API keys are now one page, Keys & Agents, with a tab for each.** Both hold what may use the workspace’s tools, with the same limits and budgets, so two pages in two menu groups confused people. “App” had two meanings, Claude and GitHub: now Claude is an agent and GitHub an app. Overview has a button for connecting one, because the menu alone may not lead people there. | Dashboard menu, product copy |
| 2026-12-24 | **A key that can read someone's account can't send data out, unless that person allows it.** Hidden instructions can fool an agent and a detector, but not a fixed rule. We look at what a key may read, not at what it has read, so there is nothing to track and splitting an attack over several chats doesn't help. It covers only calls through us. | `internal/accounts/key_rules.go`, `exit` in the catalog |
| 2026-12-24 | **Email checkers and finders count as sending out.** They ask the mail server of an address that the agent chooses, and a password fits in an address. A tool that takes an address counts too when its provider doesn't say what it does with it. | `exit` in the catalog |
| 2026-12-24 | **Keys are limited by kind of tool, not by provider or single tool.** Provider keys already decide which providers work. Existing and new keys start with every tool. | API keys |
| 2026-12-23 | **Wolf Defender base is our prompt-injection detector in production,** hosted by us in the EU, on CPU. In our own test it flagged none of 393 harmless texts and caught 88% of the attacks, against 60% for Horizon-Labs. It misses many politely worded attacks, so at first it only warns, and fixed rules do the protecting. | [Screening research](research/screening.md), `internal/security` |
| 2026-12-23 | **People link their own account at an app; nobody else can use it.** A shared account would let every agent in the workspace read one person's private data. Sharing can come later, as a choice. Starting with GitHub, read only. | `internal/accounts/linked_accounts.go` |
| 2026-12-23 | **An app's tools are ordinary catalog entries on its normal API,** with a little code per app for signing in. Passing calls on to the app's own MCP server would bring tools we haven't reviewed or described, and errors, limits and Activity would work differently. | `internal/linking`, catalog |
| 2026-12-23 | **Disconnecting cancels one token, not the person's whole permission at GitHub,** which would also disconnect them in their other workspaces. We delete the refresh token, so nothing can use what is left. | `internal/linking/github.go` |
| 2026-12-23 | **No customer gets apps before screening works and keys can be limited to chosen tools.** An issue anyone can write could otherwise tell an agent to send private data out through another tool. Apps stay off in production until then. | Environment |
| 2026-12-23 | **“Connections” are the apps people connect; provider keys are the Providers tab of Tools.** Tools and the old Connections page repeated each other, and people look for “how do I use this in Claude” under Connections. API keys stay a page of their own, for code and for apps that can't sign in. Changed on 2026-12-24: see above. | Dashboard menu |
| 2026-12-22 | **We are our own OAuth server for connected apps,** with the authorization code flow and PKCE only. Laravel Go has none; `ory/fosite` had its last release in December 2024 and lacks Client ID Metadata Documents; `zitadel/oidc` is built for full OpenID Connect; an outside service would hold our customers' sign-ins. | `internal/accounts/oauth.go` |
| 2026-12-22 | **A connected app is a row in `api_keys`,** so budgets, limits and call records need no second kind of caller. The same person connecting the same app again keeps the row and its budget. | `api_keys.kind` |
| 2026-12-22 | **A replaced refresh token works for one more minute.** One lost answer, or two windows refreshing at once, would otherwise sign the app out. The cost: a thief who uses a stolen token within that minute isn't noticed. | `internal/accounts/oauth.go` |
| 2026-12-22 | **An app is identified by the web address of its public details** (Client ID Metadata Document), which Claude, Claude Code and ChatGPT have. Its name can be made up and its address can't, so the consent page shows both. Apps without one use an API key until automatic registration is built. | `internal/oauth` |
| 2026-12-22 | **A bad sign-in request shows a page with a link back, and never redirects on its own.** Anyone can publish an app's details, so an automatic redirect would let any link use our address to send people elsewhere. | `handlers/authorizations` |
| 2026-12-22 | **No limit on failed attempts at MCP and the token endpoint.** Everyone who uses Claude or ChatGPT shares a few addresses, and anyone can make their servers send us bad codes, so any limit per address lets one person lock out all the others. Keys and tokens have 130 random bits, and a made-up one usually fails its checksum before any query. The rest of the API keeps its 10 a minute. | `handlers/api/key.go`, `handlers/api/oauth` |
| 2026-12-22 | **Owners and admins connect apps, as with API keys,** until the full RBAC. A connection stays when its owner's role changes and ends when they leave the workspace. | `policies/` |
| 2026-12-22 | **MCP at `/v1/mcp`: three tools, no sessions, every version from 2024-11-05 to 2026-07-28,** through the official Go library. Agents search, describe and call instead of loading every tool, so the list stays small as the catalog grows. Any server can answer any request. | `handlers/api/mcp` |
| 2026-12-22 | **MCP answers stream, with a keep-alive every 15 s,** because Claude Code gives up after 60 silent seconds and some tools take 2 minutes. Test a slow call through Cloudflare before launch. | `handlers/api/mcp`, deploy |
| 2026-12-22 | **Hanging up cancels an MCP call only from version 2026-07-28 on,** as each version's spec says: before that, a lost connection should not count as a cancel. The older call finishes and counts its actual price; a cancelled one counts its maximum, so cancelling saves no budget. | `handlers/api/mcp` |
| 2026-12-22 | **MCP answers are cut at 140,000 bytes, with a note,** because Claude's apps stop at about 150,000 characters. The API returns up to 10 MB. | `handlers/api/mcp` |
| 2026-12-22 | **An API key can send 120 requests a minute, and a workspace can run a quarter of a server's calls at once** (8 of 32). Going over gives 429 `rate_limited` or `too_many_calls`. Requests are counted in the database, so the limit holds across servers: with 100 at the same moment, all were counted and the slowest took 0.17 s. Call slots are per server. | `handlers/api/key.go`, relay |
| 2026-12-22 | **Budgets are monthly caps per currency**, for the workspace and for each API key, resetting at 00:00 UTC on the 1st. A call that doesn't fit gets `402 budget_exceeded` before the provider is called. | [Budgets plan](plans/budgets.md), billing |
| 2026-12-22 | **A call with no usable answer counts its maximum price if it was sent, and nothing if it wasn't.** The same goes for a call lost in a crash: its reservation ends as `expired`. | Relay, billing |
| 2026-12-22 | **"Sent" means the request had a connection.** If a caller hangs up in that instant, a call that never arrived may count its maximum. The other way round, a call the provider got could count as nothing. | `traceSent` in relay |
| 2026-12-22 | **A failed reserve is undone by reserving again under the same key, then releasing.** A deadline can pass while the database is still committing, and an update by key would not see that reservation yet. | `undoReserve` in relay |
| 2026-12-22 | **A 401, 403, 429 or 503 costs nothing**, because the provider did no work. Documented by Exa (503), Scrape.do (401, 429) and Coresignal (charges only on 200); SerpApi and Scrapingdog don't say. | Relay |
| 2026-12-22 | **We don't stop Go from resending a GET.** It only does so on reused HTTP/1 connections, and every approved provider with GET tools speaks HTTP/2 (checked 2026-12-22). A test covers HTTP/2. Check this when approving a provider. | Relay, catalog |
| 2026-12-22 | **A stopping server waits 140 s for running calls**, just above the longest call. The host's kill delay must be longer. | `bootstrap/app.go`, deploy |
| 2026-12-21 | **Cap concurrent relay calls per process** with `RELAY_MAX_CALLS` (default 32). After 250 ms waiting for a slot, return 503 `busy`. Relay queries have a 2 s deadline. A Laravel Go connection-acquire timeout would replace the query deadlines if it becomes available. | Relay, services, `.env.example` |
| 2026-12-21 | **Results before screening exists are returned marked `X-AR-Guard: unscanned`.** Each org's fail mode defaults to `fail_open` until screening ships; an org that picks `fail_closed` is refused before the provider is called. | Relay, security |
| 2026-12-21 | **A call the guard blocks counts against budgets at our catalog price but is not charged to the balance.** The provider was called, so budgets still cap it; the customer isn't billed for a result they never got. | AGENTS.md, relay, billing |
| 2026-12-21 | **The relay serves all three auth shapes from the start:** `bearer`, `header` and `query`. `injectors.Apply` and `Redact` already cover them. | Relay, injectors |
| 2026-12-21 | **Trust proxies from `TRUSTED_PROXIES`:** Cloudflare's published ranges (without `2a06:98c0::/29`, which other people's [Workers](https://developers.cloudflare.com/fundamentals/reference/http-headers/) call from) plus the private networks of a load balancer, so `r.IP()` is the visitor on Laravel Cloud or UpCloud behind Cloudflare. Laravel's `"*"` default on Laravel Cloud would report the CDN's address. Check on the first deploy that the logged IP is the visitor's, and that the origin answers only our own Cloudflare zone (Cloudflare Tunnel, or Authenticated Origin Pulls with our own certificate): other Cloudflare customers call from the same ranges. Narrow the private networks to the load balancer's own. | `bootstrap/app.go`, `.env.example` |
| 2026-12-20 | **Launch with BYOK.** We hold no provider licences yet. Launch with as many providers as customers' own keys allow, then ask providers for resale licences. | Catalog `approval`, [BYOK plan](plans/byok.md) |
| 2026-12-20 | **Approved for BYOK:** the 26 providers whose own documents allow it ([terms review](byok-terms.md)). **Denied:** the 19 whose terms forbid it. Not approved: captaindata (its terms limit third-party access despite its MCP docs), and the restricted, silent and unreadable ones until they confirm. | `internal/catalog/tools/*.yaml`, `TestApprovals` |
| 2026-12-20 | **No platform fee on BYOK calls.** They still count against budgets at our catalog price. | BYOK plan, billing |
| 2026-12-20 | **Fallback to our key is opt-in per org**, off by default. It only applies to tools approved for resale, so it does nothing until one is. | BYOK plan, relay |
| 2026-12-20 | **Hosting in the EU, likely Laravel Cloud or UpCloud.** | KMS choice, deploy |
| 2026-12-20 | **The relay is built on its own branch**, after the open relay questions below are answered. | Relay |
| 2026-12-20 | "Request a provider" requests go to the `provider_requests` table and are read with SQL. | Tools page |
| Earlier | Prices stay in the provider's currency (`USD`, `EUR`); multi-currency settles through Stripe later. Never add amounts of different currencies. | AGENTS.md, catalog |
| Earlier | We charge every call, even when a provider charges only for results. Since 2026-12-22, except a 401, 403, 429 or 503. | AGENTS.md, catalog |
| Earlier | We'll support however a tool works (async jobs, other auth shapes); until then it waits in the [catalog backlog](catalog-backlog.md). | Catalog, relay |

## Open

### Hosting and keys
1. **Laravel Cloud or UpCloud?** Blocks the KMS choice and the deploy setup.
2. **Which KMS** protects the master keys for `PROVIDER_KEYS`? Check whether the chosen host offers one; otherwise OpenBao (self-hosted) or an EU cloud KMS. Needed before production holds real customer keys.

### Pricing
3. **Prices for calls on our key** (margin over `cost`). Decided later; nothing is resold until a licence exists.
4. **scaleserp and the Traject providers** (valueserp, rainforest, bluecart, countdown, backyard): reprice from the annual to the monthly plan rate? Only matters for resale; their terms deny BYOK.

### Providers and licences
5. **Who to ask first for a resale licence?** Terms that already allow resale with conditions: scrapecreators (outright), theirstack (proxy allowed; tell customers the source, no cross-customer caching, pass its limits on in our terms), anymailfinder (only inside our product, never named as the source), scrapingdog (data redistribution allowed; key forwarding not mentioned). See the [reselling audit](catalog-backlog.md#reselling-terms-audit-2026-12-20).
6. **BYOK confirmation emails:** the 33 restricted, 3 silent (openweather, searchapi, thecompaniesapi), and the approved providers whose evidence is only local MCP clients or n8n (aiark, numlookupapi, scrapingdog, serply, sociavault, octen, serpapi, exa, scrapecreators, scrapegraphai, search1api, tinyfish, valyu). A written yes is stronger evidence; one template can ask about resale too.
7. **Conditions on approved providers:** mailboxvalidator and tinyfish limit use to the customer's internal business; trestle ties data use to the customer's order. Do our customer terms need to say so?

### Screening
12. **May we use Wolf Defender commercially without worry?** The model is Apache-2.0, but several datasets its maker lists state no licence. Ask Patronus Studio or a lawyer before customers use it.
13. **How well does it do on web pages, search results and other languages?** We tested GitHub text, mostly English. Test before launch.

### Legal and product
8. **Customer terms, privacy policy and DPA** before launch: we hold customers' provider keys and relay their data. Who drafts them, and do they list providers as sub-processors?
9. **Should "Request a provider" notify someone** (email or Slack), or is the SQL query enough for now?
10. **How long to keep `calls` and `reservations`?** Both get a row per call and nothing removes them yet. `calls` also gets one each time an agent retries a call refused for budget or a missing provider key, at most 120 a minute per key. Activity shows at most the last 30 days, or any one call by its ID.
11. **Who is told when the queue or the scheduler stops?** The sweep for lost calls then stops too, so their held amounts stay and budgets fill early. Needs monitoring before launch.
