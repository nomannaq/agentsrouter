# Free key checks for BYOK providers (2026-12-21)

For each provider approved for customers' own keys: an endpoint that takes the same key, is
documented as free, and tells a valid key from a bad one. Read from each provider's own docs by
research agents; no API key was used. "Not mentioned in pricing" does not count as free. Feeds the
`key_check:` blocks (see "In the catalog" below; plan in [the BYOK plan](plans/byok.md)). Re-check a provider's page before relying
on a row: docs change.

## Candidate checks (11)

| Provider | Request | Key sent as | Proof it's free | Bad key |
|---|---|---|---|---|
| hunter | `GET /v2/usage` (or `/v2/account`) | header `X-API-KEY` | "This call is free and does not consume any credits." [docs](https://hunter.io/api-documentation/v2) | 401 |
| serpapi | `GET https://serpapi.com/account.json` | query `api_key` | "Account API is free of charge, and using it will not be counted toward your monthly quota." [docs](https://serpapi.com/account-api) | not documented |
| search1api | `GET /usage` | bearer | "`GET /usage` \| free" [docs](https://s1.dev/docs/essentials/credits-and-limits) | 401 |
| trestle | `GET https://platform.trestleiq.com/1.0/get_key_details` (separate host) | header `client-api-key` | Requires enterprise enablement and counts towards key quota and rate limits. [Usage API guide](https://trestleiq.com/knowledge-base/everything-to-know-about-usage-api/) | Deferred |
| scrapegraphai | `GET https://v2-api.scrapegraphai.com/api/credits` | header `SGAI-APIKEY` | "the call costs no credits" [docs](https://docs.scrapegraphai.com/api-reference/endpoint/credits) | 403 `auth_invalid_key` (401 = missing) |
| numlookupapi | `GET /v1/status` | header `apikey` | "Requests to this endpoint do not count against your quota or rate limit." [docs](https://numlookupapi.com/docs/status/) | 401 `invalid_api_key` |
| keenable | `GET /v1/billing` | header `X-API-Key` | "The call is read-only and free, and it takes no parameters." [docs](https://docs.keenable.ai/api-reference/billing.md) | 401 `invalid_api_key`; 403 revoked. **No key = 200 with `account: null`**: check the field, not the status |
| airscale | `POST /v1/credits` (no body) | bearer | "Checking the balance is free and does not debit Airscale credits." [docs](https://docs.airscale.io/api-reference/credit-count.md) | 401 |
| aiark | `GET /api/developer-portal/v1/payments/credits` | header `X-TOKEN` | "Free — this endpoint never costs credits." [docs](https://docs.ai-ark.com/reference/fetch-credit.md) | **not documented**: treat only 401/403 as bad until observed |
| icypeas | `POST /api/a/actions/subscription-information` | header `Authorization` (raw key) | "This endpoint is **free**." [docs](https://api-doc.icypeas.com/reference/subscription.md) | 401 `unauthorized_access_error`. **Needs the account's email in the body**: ask for it at connect, or skip |
| scrapecreators | `GET /v1/account/credit-balance` (docs also say `/v1/credit-balance`) | header `x-api-key` | "It costs 0 credits" [docs](https://docs.scrapecreators.com/api-keys-and-credits.md) | 401. **Treg reports it accepts any key on every endpoint**: confirm before trusting a pass |

## No free check (15)

A balance or account endpoint exists but isn't documented as free: emailable (`/v1/account`),
mailercheck (`/api/credits`), sociavault (`/v1/credits`), tinyfish (`/v1/wallet`), scrapedo (`/info`),
scrapingant (`/v2/usage`). Worth one email each asking "is this call free?".

Nothing found: exa (only Team Management endpoints with a separate service key), serply,
coresignal (balance only in a response header), valyu, octen, enrichlayer (Meta section and OpenAPI
spec not read), mailboxvalidator (credits page 404), millionverifier (docs page truncated before
its credits endpoint; re-check), scrapingdog (Account API page not found; re-check).

These keys stay "Saved · not yet verified" until their first real call.

## In the catalog

Eight checks have `key_check:` blocks in the providers' YAML, pinned by `TestKeyChecks`.
The optional `base_url` can change the base path within the provider's origin. The optional
`content_type` accepts `application/json`, which the relay must send for Airscale and AI Ark.
`KeyCheck.Result` treats 401 as rejected. A valid key must return HTTP 200 with a non-null
account-specific JSON field named by `require`. `require_alternate` can name a second documented
location for the same field, as with Airscale's credit balance. Keenable's anonymous 200 contains
`account: null` and leaves the key unverified.
A 403 is rejected only if its JSON matches the provider's documented `forbidden` field and code.
Other results leave the key unverified.

Trestle is deferred because it needs enterprise enablement, a separate host and a separate credential header.
Icypeas needs the account's email, and ScrapeCreators needs direct confirmation that its check rejects bad keys.

Saving or re-enabling a key on the Providers tab of the Tools page queues `jobs.VerifyProviderKey`, which calls
the check through `relay.CheckKey` and records the answer with `accounts.VerifyProviderKey`: valid
moves the key to `active`, rejected to `invalid`, anything else leaves it `unverified`. Before trusting a check, call it once with a real key and once with a made-up one.
Record only the HTTP status and `KeyCheck.Result` for each call. Keep live response bodies,
headers, and URLs out of this document, logs, and test fixtures. SerpApi's account response can
include the API key itself. Use synthetic values in fixtures for response fields.

## Testing tools live (planned)

Each tool's `example` is already validated against its parameters; it doubles as the test request.
A test run calls it with a real key from an environment variable, never from a file, and reports
pass or fail per tool. A person then records the date, only for a pass. Before that run, change
examples whose target can't exist (`example.com`, `Jane Doe`) to a well-known public company or
the provider's own support address, and check the charge against the provider's balance.
