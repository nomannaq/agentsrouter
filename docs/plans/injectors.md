# Plan: credential injectors

Status: in progress. Steps 1 and 2 are done. Delete this file when the work is done and AGENTS.md
describes it.

`internal/injectors` puts a provider credential on an outbound request, in the shape the catalog's
`auth` names. It sees credentials, never content (linted). It is the first piece of the relay path in
[the BYOK plan](byok.md) (step 5, "Inject") and the first user of the key checks in
[provider verification](../provider-verification.md).

Research behind this plan (2026-12-21): Go's `net/http` redirect and error behaviour (checked by
experiment on Go 1.27.5, below), CVE-2024-45336, Go issues on `url.Error` leaking URLs, OWASP's
HTTP parameter pollution guide, Go dependency-injection guides, and Treg's public docs
(treg.to/llms.txt, tutorial.md, skill.md, integrate.md; not its repository, see the catalog-sourcing
decision). Sources are listed at the end.

## What the catalog asks for today

82 providers, three shapes, one credential each:

| `auth` | Providers | Shape |
|---|---|---|
| `bearer` | 23 | `Authorization: Bearer <key>` |
| `header` | 34, 9 names ignoring case | `<name>: <key>` (3 use `Authorization` with the bare key) |
| `query` | 25, 9 parameter names | `?<name>=<key>` |

Not supported yet, and nothing approved needs it: Basic auth, a key plus a secret, a prefix other
than `Bearer`, several credentials per call, OAuth refresh (all in
[the catalog backlog](../catalog-backlog.md) under "auth shapes"). `thecompaniesapi` documents
storing `Basic <token>` as the key, but `accounts` refuses keys with spaces; it has no approval, so
fix it with an `auth.prefix` field when it gets one.

## Design

One file, one exported function, no interface:

```go
// Apply puts the credential on req, which relay built from the provider's base_url and path.
func Apply(req *http.Request, p catalog.Provider, secret []byte) error
```

- A `switch` over `catalog.AuthType`, every value listed (the `exhaustive` linter checks it):
  - `bearer`: `req.Header.Set("Authorization", "Bearer "+key)`.
  - `header`: `req.Header.Set(name, key)`. `Set` canonicalises the name; header names are
    case-insensitive (HTTP/2 lowercases them anyway), so never assign to the map directly.
  - `query`: parse `req.URL.Query()`, refuse if the name is already present, `Set`, re-`Encode`. Never
    concatenate strings.
- Refuses, before touching the request: a scheme other than `https`; a host other than the host of
  the provider's `base_url` (the key check's `base_url` is validated to the same origin); an empty
  secret, or one with control characters or spaces (platform keys come from config and skip
  `accounts`' check, so check again here).
- Errors are sentinels (`ErrWrongOrigin`, `ErrBadSecret`, `ErrBadQuery`, `ErrParamTaken`,
  `ErrUnknownAuth`) wrapped with `injectors: apply <provider>:`, and never include the secret or the
  URL. The query is parsed with `url.ParseQuery`, because `URL.Query` silently drops pairs it can't
  parse.
- `Redact(err error) error` returns a `*url.Error` with the URL cut to scheme, host and path, keeping
  `Op` and `Err` so `errors.Is` still works. Relay passes every transport error through it before
  logging or returning it.

**Dependency injection.** Go's usual answer, and what AGENTS.md already says: constructor injection,
dependencies as struct fields set in `services.New`, interfaces defined where they're used, no
container (Wire, Fx) and no registry. `injectors` is pure (no I/O, no state), so it needs none of
it: relay calls `injectors.Apply` directly, as it calls `catalog`. A per-shape `Injector` interface
would have one caller and a switch already covers it. The interface that does belong is relay's
`Credentials` port in `relay/ports.go`, implemented by `accounts` through an adapter in `services`.

## Catalog validation added with it

- `header` names must be RFC 9110 tokens and not one we control or that breaks framing: `Host`,
  `Content-Length`, `Content-Type`, `Transfer-Encoding`, `Connection`, `Cookie`, hop-by-hop headers,
  `X-AR-*`.
- `query` names must match `^[A-Za-z0-9_.-]+$`, and no tool of that provider may have a parameter
  with the same name (none does today). Otherwise the caller could send a second value, and whether
  the provider reads the first or the last is up to its framework (OWASP HPP).

## Traps for the relay's HTTP client

These sit in the relay, not in `injectors`, but the injected key is what they leak:

1. **Don't follow redirects** (`CheckRedirect` returns `http.ErrUseLastResponse`). Checked on Go
   1.27.5: on a redirect to another host, Go drops `Authorization` but **sends `X-Api-Key` on**. 31
   providers put the key in a custom header. A 3xx goes back as the provider's answer, and `KeyCheck.Result`
   already treats it as unknown. (CVE-2024-45336, `Authorization` coming back on a later
   same-host hop, is fixed in our Go, and this rule avoids it anyway.)
2. **Transport errors carry the URL.** Checked: a refused dial prints
   `Get "http://…/?api_key=SECRET": dial tcp …`. Always `injectors.Redact`, never log `req.URL`.
3. **No proxy from the environment.** Build each provider's `http.Transport` with `Proxy: nil`;
   `http.DefaultTransport` would send keys through any `HTTPS_PROXY` set on the machine.
4. **Keys echoed in responses.** SerpApi's account answer and SerpWow's results can contain the key.
   Replace the secret (raw, URL-encoded and JSON-escaped) in the buffered body before screening and
   returning. This needs both the key and the content, so it belongs in `relay`, not `injectors` or
   `security`.
5. **Build a fresh request.** Never copy the caller's headers or query; relay already forwards only
   `catalog.Args`. This also strips our own `Authorization` before it can reach a provider.
6. The secret is a `[]byte` living for one call. Converting it to a string for the header is
   unavoidable; don't keep either. `accounts.ProviderCredential` already hides it from `fmt`.

## How Treg does it (public docs)

- A tool is a `base_url` plus credential **bindings**, each a location (header or query), a name and
  a format such as `Bearer {secret}`. A Basic pair and several bindings per call are supported, and
  OAuth has a guided connect. Their format template is the general form of our `bearer` type and the
  `auth.prefix` we'd need later. We'll take that idea when a provider needs it.
- Key order: the team's own key, then a free public route, then Treg's account (billed). If the
  team's key fails, they retry once on their own key, billed, unless the team turns it off. Ours is
  opt-in and off by default ([BYOK plan](byok.md)).
- Keys are write-only and injected server-side. Their tutorial shows an echo service returning the
  injected `Authorization` to the caller, so they don't seem to scrub echoes. We do (trap 4).
- The docs say nothing about redirects.

## Tests

- Table test per shape: the secret appears exactly once, in the right place. Method, path, other
  headers and existing query values are unchanged.
- Refusals: `http`, another host, empty secret, a secret with CR/LF/space, the query name already set.
- Every embedded provider: `Apply` succeeds on a request built from its `base_url` and, if it has
  one, its `KeyCheckURL()`.
- `Redact`: a dial error to a URL carrying a fake key doesn't contain the key, and `errors.Is` still
  finds the inner error.
- No returned error contains the secret (`%v` and `%+v`).
- Catalog validation cases for the new header and query rules.

## Order

1. This PR: `injectors.Apply` and `Redact`, the catalog validation, tests. Pure, no relay.
2. Done: checking a key when it's saved or re-enabled. `relay.CheckKey` makes the call with one
   client per provider (no redirects, no proxy, 10 s, body capped at 1 MiB). `jobs.VerifyProviderKey`
   passes it to `accounts.VerifyProviderKey`, which opens the key, calls outside any transaction,
   and records the answer only on the revision it checked while it is still unverified. Saving
   doesn't wait: the page polls while a check is expected (2 minutes after the change, for providers
   with a check). Not built: a sweep for checks lost with their job (the key stays unverified, which
   is still usable), audit events for checks (the actor is the system), concurrency tests on
   committed rows (same gap as the other state machines).
3. Done: `relay.Forward` sends BYOK calls, scrubs echoes and records each attempt. Tested with
   an `httptest` provider and Postgres. Agents can call tools through `POST /v1/tools/{provider}/{tool}`.

## Sources

- Go `net/http` client source (redirect header copying): https://go.googlesource.com/go/+/refs/heads/release-branch.go1.27/src/net/http/client.go
- CVE-2024-45336 / GO-2025-3420: https://pkg.go.dev/vuln/GO-2025-3420
- `url.Error` leaking URLs: https://golang.org/issue/44819, https://golang.org/issue/47442
- `http.Header` canonicalisation: https://go.dev/src/net/http/header.go, https://golang.org/issue/5022
- OWASP HTTP parameter pollution: https://owasp.org/www-project-web-security-testing-guide/latest/4-Web_Application_Security_Testing/07-Input_Validation_Testing/04-Testing_for_HTTP_Parameter_Pollution
- Go DI without a container: https://encore.dev/articles/go-dependency-injection, https://academy.threedots.tech/knowledge/dependency-injection/
- Treg public docs: https://treg.to/llms.txt, https://treg.to/tutorial.md, https://treg.to/skill.md, https://treg.to/integrate.md
