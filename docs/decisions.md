# Decisions

Owner decisions and the questions still open. Add a line when something is decided or a new
question comes up; move a question to "Decided" with its date when it's answered. Details live in
the linked plans.

## Decided

| Date | Decision | Where it applies |
|---|---|---|
| 2026-12-21 | **Results before screening exists are returned marked `X-AR-Guard: unscanned`.** Each org's fail mode defaults to `fail_open` until screening ships; an org that picks `fail_closed` is refused before the provider is called. | Relay, security |
| 2026-12-21 | **A call the guard blocks counts against budgets at our catalog price but is not charged to the balance.** The provider was called, so budgets still cap it; the customer isn't billed for a result they never got. | AGENTS.md, relay, billing |
| 2026-12-21 | **The relay serves all three auth shapes from the start:** `bearer`, `header` and `query`. `injectors.Apply` and `Redact` already cover them. | Relay, injectors |
| 2026-12-21 | **Trust proxies from `TRUSTED_PROXIES`:** Cloudflare's published ranges plus the private networks of a load balancer, so `r.IP()` is the visitor on Laravel Cloud or UpCloud behind Cloudflare. Laravel's `"*"` default on Laravel Cloud would report the CDN's address. Check on the first deploy that the logged IP is the visitor's. | `bootstrap/app.go`, `.env.example` |
| 2026-12-20 | **Launch with BYOK.** We hold no provider licences yet. Launch with as many providers as customers' own keys allow, then ask providers for resale licences. | Catalog `approval`, [BYOK plan](plans/byok.md) |
| 2026-12-20 | **Approved for BYOK:** the 26 providers whose own documents allow it ([terms review](byok-terms.md)). **Denied:** the 19 whose terms forbid it. Not approved: captaindata (its terms limit third-party access despite its MCP docs), and the restricted, silent and unreadable ones until they confirm. | `internal/catalog/providers/*.yaml`, `TestApprovals` |
| 2026-12-20 | **No platform fee on BYOK calls.** They still count against budgets at our catalog price. | BYOK plan, billing |
| 2026-12-20 | **Fallback to our key is opt-in per org**, off by default. It only applies to tools approved for resale, so it does nothing until one is. | BYOK plan, relay |
| 2026-12-20 | **Hosting in the EU, likely Laravel Cloud or UpCloud.** | KMS choice, deploy |
| 2026-12-20 | **The relay is built on its own branch**, after the open relay questions below are answered. | Relay |
| 2026-12-20 | "Request a provider" requests go to the `provider_requests` table and are read with SQL. | Connections page |
| Earlier | Prices stay in the provider's currency (`USD`, `EUR`); multi-currency settles through Stripe later. Never add amounts of different currencies. | AGENTS.md, catalog |
| Earlier | We charge every call, even when a provider charges only for results. | AGENTS.md, catalog |
| Earlier | We'll support however a tool works (async jobs, other auth shapes); until then it waits in the [catalog backlog](catalog-backlog.md). | Catalog, relay |

## Open

### Hosting and keys
1. **Laravel Cloud or UpCloud?** Blocks the KMS choice and the deploy setup.
2. **Which KMS** protects the master keys for `PROVIDER_KEYS`? Check whether the chosen host offers one; otherwise OpenBao (self-hosted) or an EU cloud KMS. Needed before production holds real customer keys.

### Database
3. **How do we bound waiting for a pool connection?** AGENTS.md plans about 250 ms, then 503, so a slow query can't make every request queue. Laravel Go's `db.Config` and Go's `database/sql` only offer pool size, idle time and lifetime, and a context deadline covers the whole query, not just the wait. Options: ask Laravel Go for an acquire timeout, cap concurrent relay calls with a semaphore sized below `DB_MAX_CONNECTIONS`, or rely on the route timeout until load shows a need.

### Pricing
4. **Prices for calls on our key** (margin over `cost`). Decided later; nothing is resold until a licence exists.
5. **scaleserp and the Traject providers** (valueserp, rainforest, bluecart, countdown, backyard): reprice from the annual to the monthly plan rate? Only matters for resale; their terms deny BYOK.

### Providers and licences
6. **Who to ask first for a resale licence?** Terms that already allow resale with conditions: scrapecreators (outright), theirstack (proxy allowed; tell customers the source, no cross-customer caching, pass its limits on in our terms), anymailfinder (only inside our product, never named as the source), scrapingdog (data redistribution allowed; key forwarding not mentioned). See the [reselling audit](catalog-backlog.md#reselling-terms-audit-2026-12-20).
7. **BYOK confirmation emails:** the 33 restricted, 3 silent (openweather, searchapi, thecompaniesapi), and the approved providers whose evidence is only local MCP clients or n8n (aiark, numlookupapi, scrapingdog, serply, sociavault, octen, serpapi, exa, scrapecreators, scrapegraphai, search1api, tinyfish, valyu). A written yes is stronger evidence; one template can ask about resale too.
8. **Conditions on approved providers:** mailboxvalidator and tinyfish limit use to the customer's internal business; trestle ties data use to the customer's order. Do our customer terms need to say so?

### Legal and product
9. **Customer terms, privacy policy and DPA** before launch: we hold customers' provider keys and relay their data. Who drafts them, and do they list providers as sub-processors?
10. **Should "Request a provider" notify someone** (email or Slack), or is the SQL query enough for now?
