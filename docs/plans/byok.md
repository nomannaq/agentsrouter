# Plan: bring your own key (BYOK)

Status: in progress. Delete this file when the work is done and AGENTS.md describes it.

An org stores its own key for a provider. The relay injects it server-side instead of ours, so the call
runs under the org's own contract with the provider, where the BYOK arrangement is approved. The
agent never holds the provider key,
every result is screened, budgets cap spend, and one audit log covers every provider.

Research behind this plan (2026-12-20): OpenRouter, Vercel AI Gateway, Cloudflare AI Gateway, Portkey
and LiteLLM BYOK docs; OWASP Secrets Management, Cryptographic Storage and Key Management cheat
sheets; Google and AWS envelope-encryption docs; Nango's credential encryption; Tink, Go's
`crypto/cipher`, OpenBao transit; KMS pricing for AWS, Google, OVHcloud. Sources are listed at the end.

## Decisions

| Topic | Decision |
|---|---|
| Owner | `accounts` stores provider keys (as AGENTS.md says). `relay` asks for a credential through an interface it declares; `services` connects them. `injectors` place it in the request. |
| Encryption | AES-256-GCM from the standard library (`cipher.NewGCMWithRandomNonce`, Go 1.24+), with associated data that binds each ciphertext to its org, provider and row. Not Laravel Go's `crypt`: it uses `APP_KEY` (also used for sessions and cookies), defaults to CBC, and takes no associated data, so a ciphertext copied into another org's row would still decrypt. |
| Key hierarchy | A versioned keyring of 32-byte keys. In production each key is stored wrapped by a KMS key and unwrapped once at startup (one KMS call per boot, none per request), as Nango does with `NANGO_ENCRYPTION_KEY_WRAPPED`. In dev and test the keyring comes from `PROVIDER_KEYS` (`version:base64` entries, first one current) in `.env`. A stolen database plus app settings is then not enough: unwrapping needs the KMS and the machine's identity. |
| Per-row data keys | Not now. Rows are few (one per org and provider), so rotating means re-encrypting every row in one batched command, which OWASP prefers anyway. Add per-row DEKs only if rows reach millions or we need per-row crypto-shredding. |
| Which KMS | **Open**, depends on where we host. Candidates, all in the EU: Google Cloud KMS in `europe-west3` or `europe-west9` (key material confined to the region, about $0.06 per key a month plus $0.03 per 10,000 operations), OVHcloud KMS (about €0.06 per key a month, no request fees; check its backup-region wording), OpenBao transit self-hosted (no licence cost; we run it). AWS KMS ($1 per key a month) if we host on AWS. Scaleway's pages refused our fetcher; check it by hand. One small `Unwrapper` per KMS, chosen by config. |
| Libraries | Standard library only for the cipher. One KMS SDK for unwrapping at startup. No Tink: its keysets and envelope helpers solve per-message DEKs and KMS calls per operation, which we don't need. Revisit if we need key-committing AEAD or per-row DEKs. |
| Keys per provider | One active key per org and provider. OpenRouter and Vercel allow several with priorities; add that when someone needs it. |
| Choosing a credential | `relay` checks approval for the resolved tool and chooses an eligible org connection first. A platform credential requires resale approval, configuration, and a priced tool. Once a call selects BYOK, it stays on that connection. |
| Falling back to our key | **Off.** If the org's key fails, the call fails with the provider's error. OpenRouter and Vercel fall back by default, but a customer who brings a key usually wants the call under their own contract and data terms, and a silent switch changes who pays and which terms apply. A per-org switch can come later. |
| Bad keys | Only a documented credential rejection marks the credential `invalid`. Update conditionally on the revision used by the call. Scope and plan errors, timeouts, rate limits and provider outages preserve its state. |
| Checking a key when it's saved | Use a documented, confirmed-free `verify` endpoint where available. Otherwise save it as `unverified` and use the first intentional tool call as evidence. |
| Billing | A BYOK call is never charged to the balance (AGENTS.md) but counts against budgets at our catalog price, so a budget still caps a runaway agent. OpenRouter and Vercel exclude BYOK from budgets by default; we include it, because capping spend is half the reason to route through us. |
| Platform fee | **Open.** Options seen: free (Cloudflare, Vercel with fallback on), 5% of the list price above a free allowance (OpenRouter), $0.20 per 1,000 requests (Vercel with fallback off). Whatever we pick is one catalog-independent price line, so reserve and settle work unchanged. |
| Provider approvals | Track BYOK and resale independently. Both modes are disabled until approved. Public discovery requires resale approval for the tool and a ready platform integration. |
| Key echoes | Some providers echo the key in the response (SerpWow puts it in `search_metadata`). The relay replaces any exact occurrence of the injected credential in the response body and headers before screening and returning it. This applies to our keys too. |
| Logging | Never log, return or audit the key. The dashboard shows a hint (`…a1b2`, last 4 characters) stored at save time. The call row records `credential_source` (`own` or `ours`) and the key's ID, never the key. |

## Table

**provider_keys** (`accounts`, row-level security like every org table):
`id`, `org_id`, `provider_id` (text, checked against the catalog when written), `kid` (16 random
bytes, part of the associated data), `ciphertext` (bytea), `key_version` (smallint, which keyring key
sealed it), `credential_revision` (advanced when replacing a credential), `hint` (masked display),
`state`, `created_by`, `created_at`, `updated_at`,
`last_used_at`, `verified_at`.
Unique `(org_id, provider_id)`. Deleting the row is deletion: nothing else holds the key, so the
row going is crypto-shredding for that key.

State machine in `accounts/state.go`, with a `CHECK` in Postgres:

| From | To |
|---|---|
| `unverified` | `active`, `invalid`, `disabled` |
| `active` | `invalid`, `disabled`, `unverified` (replacement without verification) |
| `invalid` | `active` (replaced or re-verified), `disabled`, `unverified` (replacement without verification) |
| `disabled` | `unverified` (re-enabled) |

When a free verifier exists, verify a replacement before switching. A failed check leaves the saved
credential in place. A replacement without a verifier starts as `unverified`. A disabled connection
stays disabled through replacement. Update verification state only if the connection still has the
revision that was checked and its current state permits the transition.
`audit_events` gains `provider_key.created`, `.replaced`, `.disabled`, `.enabled` and `.deleted`, with IDs only.

## Sealing

```go
// accounts/seal.go: pure, no I/O.
aad := providerKeyAAD(orgID, providerID, kid) // NUL-separated domain, decimal org ID, provider ID, and lowercase hex kid
block, _ := aes.NewCipher(keyring[version])      // 32 bytes
gcm, _ := cipher.NewGCMWithRandomNonce(block)    // 12-byte random nonce prepended, 16-byte tag
ciphertext := gcm.Seal(nil, nil, plaintext, aad)
```

- Decrypting needs the same `org_id`, `provider_id` and `kid`, so swapping ciphertexts between rows or
  orgs fails, even for someone who can write to the table.
- Random nonces allow 2^32 seals per key; we will seal thousands. The rotation command resets the count.
- `services.New` loads the keyring. The current version seals; any listed version opens.
- Rotation: add a new version as current, run `laravel provider-keys:reseal` (batched, safe to run
  twice: it re-seals rows whose `key_version` isn't current with one conditional `UPDATE` each), then
  drop the old version from the config.
- The decrypted key lives only for one call: it's passed to the injector as `[]byte` and not kept.
  `runtime/secret` (Go 1.26) can erase it but is experimental and Linux-only; skip it for now.

## The relay path

1. Resolve the tool (catalog).
2. Check approval for each credential mode on the resolved tool. Use the verified org ID and the tool's catalog integration ID to find the connection through `relay.Credentials` in `relay/ports.go`.
3. Prefer an eligible org key. Use a configured platform key when resale is approved and the call is not bound to BYOK. If an approved BYOK-only tool has no usable connection, return `credential_required`.
4. Reserve: for `ours`, the catalog's maximum price against the balance and budgets; for `own`, the same amount against budgets only, plus the platform fee if we charge one.
5. Inject (`injectors`, which see the credential and never content), forward, then scrub key echoes from the response.
6. Screen (`security`, which sees content and never the credential).
7. Settle. Apply any documented credential rejection to the exact revision used. A failed BYOK call ends on that credential.
8. Respond with `X-AR-Credential: own` or `ours`.

## Provider approval and discovery

Keep researched provider YAMLs in the internal catalog. There are zero approved providers at the
start of this plan. Keep public discovery empty until a tool is covered by resale approval and
ready to serve on a configured platform credential. Apply the same rule to the website, API and
future MCP discovery. Offer **Request a provider** to collect a provider name and use case.

Define two typed fields in `catalog` and keep their values in the provider YAML. `byok` accepts
`unknown` (default), `denied` and `allowed`. `resale` accepts `none` (default), `terms` and
`agreement`. Validate enum values and require a reviewed evidence reference for each enabled
mode. Keep agreements and private references out of public responses. Add tool-level scoping
when approval covers only specific products or endpoints. Check approval when accepting a
credential, verifying it and making each outbound call. After a future BYOK-only approval, an
eligible org could connect privately while public discovery continues to require resale approval.

An uploaded credential and a successful authentication check establish no provider permission.
The findings in [the catalog backlog](../catalog-backlog.md) are leads for review. If approval is
withdrawn, stop new outbound attempts for the affected mode, including verification and queued
retries. Future async jobs must retain their connection and upstream account identity so polling
and result retrieval stay on the original account.

## Provider identity and verification

A customer starts from **Connections → Add connection → Select provider**. The server loads the
catalog's credential schema and binds the connection to the verified org ID, catalog integration
ID (the existing `provider_id`), and an opaque connection ID. Start with one connection per org and
integration. The resolved tool determines the integration at call time. Agents send only their
AgentsRouter key and tool arguments.

Use a typed credential payload so each supported integration can ask for the right fields. Start
with single API keys. Provider account IDs, production or sandbox, and region are explicit inputs
when the integration needs them. Use a documented prefix only for a local input hint. To verify a
key, send it only to the selected provider's catalog-controlled HTTPS endpoint. Disable redirects
and accept no user-supplied destination. Never probe other providers with the key. If the verifier
returns an account ID, compare it with the expected account. Successful authentication confirms
acceptance for that route. Tool scope and plan eligibility can still be checked on the actual call.

`verify` is optional and requires documentation that the operation is free. Tavily's authenticated
`GET /usage` illustrates a verification candidate, pending confirmation of cost and approval. When
no free verifier is available, show **Saved · not yet verified** and learn from the first user- or
agent-initiated tool call. Use that result to update state only when the provider's documented
semantics establish acceptance or rejection. Keep the provider response out of logs and UI errors.

Multi-field credentials and OAuth use the same connection identity as single keys. Twilio is an
example that can need an account SID, key SID and secret. OAuth needs its own consent, expiry and
refresh handling. Add those auth shapes as their integrations are scheduled.

## Dashboard

Connections (`/connections`) shows the org's eligible integrations and connection statuses. Until
BYOK approval exists, show an empty state and keep real credential entry closed. Owners and admins
add, replace, disable and delete keys. Members see status only. The key is entered once and never
shown again. Send `Cache-Control: no-store` on credential management responses. Activity identifies
the credential source and shows the platform charge, with BYOK usage counted separately against budgets.

## Order of work

Each step is one PR with its tests.

1. `accounts/seal.go`, the keyring and `PROVIDER_KEYS` (the app refuses to start without it, as it does for `API_KEY_SECRET`). Built.
2. `provider_keys` migration, RLS, state machine, `accounts` methods (put, disable, enable, delete, list, get-for-relay), audit events. Built, except the concurrent-transition test, which waits for a committed-connection test helper.
3. Catalog approval fields, public discovery filter, and optional verifier configuration. Leave every real provider disabled for both modes pending approval. Built: approval fields and validation; the discovery filter comes with the first listing endpoint.
4. Connections page with provider-first setup, status and the request-provider empty state. Test connect, verify, call, rotate and disable with a fake provider before onboarding real providers. Built: the page, add/replace, disable/enable and delete. Also built: "Request a provider" (stored in `provider_requests`, read with SQL). Not yet: connect/verify/call with a fake provider (needs the relay).
5. With the relay: approval checks, credential selection, injection, echo scrubbing, revision-aware verification and `X-AR-Credential`.
6. With billing: BYOK counts against budgets only; the platform fee line if we charge one.
7. Before real customers store keys: KMS-wrapped keyring in production, and the `provider-keys:reseal` command.

## Tests

- Seal: round trip; wrong org, provider or `kid` fails; a tampered byte fails; an old key version still opens; the plaintext never appears in the ciphertext.
- Isolation: org B can't read, list or overwrite org A's keys (404); with `app.org_id` unset, no rows.
- A ciphertext copied into another org's row fails to open.
- State machine: every pair of states, allowed and refused; Go constants match the `CHECK`; two concurrent transitions, exactly one wins.
- Approval: zero approvals give zero public listings and no real credential submissions or probes. BYOK-only approvals stay private. Direct invocation and queued retries honor mode and tool scope.
- Binding: a key is sent only to its selected provider's approved endpoint. Test wrong account, region and environment, redirect refusal, and same-tenant connections for different providers.
- Choice: an eligible own key wins. A disabled or invalid credential is never used. A failed BYOK call never retries on the platform key.
- Verification: the first intentional call can confirm an unverified key. Scope errors and transient failures preserve state. A stale verification result cannot invalidate a replacement.
- The key never appears in logs, errors, audit rows, JSON responses or Inertia props (`crypt.Encrypted`-style redacting type for the in-memory value).
- Echo scrubbing: a fake provider (`httptest`) that echoes the key gets it replaced in body and headers.
- Budgets: BYOK calls count against budgets and never touch the balance (with billing).
- The app doesn't start without `PROVIDER_KEYS`, or when any entry fails to decode to exactly 32 bytes.

## Open decisions for the owner

1. Platform fee on BYOK calls: free, a percentage, or per request.
2. Which KMS, once hosting is chosen.
3. Whether an org may opt in to falling back to our key when its own key fails.

## Sources

- OpenRouter BYOK: https://openrouter.ai/docs/use-cases/byok (5% fee, fallback levels, BYOK excluded from budgets by default)
- [Vercel AI Gateway BYOK](https://vercel.com/docs/ai-gateway/authentication-and-byok/byok) covers provider-first setup and testing replacements.
- [Nango's Fuse integration](https://nango.dev/docs/api-integrations/fuse) shows separate integration and connection IDs.
- [Tavily Usage API](https://docs.tavily.com/documentation/api-reference/endpoint/usage), [Twilio API keys](https://www.twilio.com/docs/iam/api-keys), and [Google OAuth for web server applications](https://developers.google.com/identity/protocols/oauth2/web-server) illustrate different verification and credential requirements.
- [OWASP SSRF prevention](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html) covers outbound allowlists and disabling redirects.
- Cloudflare AI Gateway BYOK: https://developers.cloudflare.com/ai-gateway/configuration/bring-your-own-keys/ and https://developers.cloudflare.com/ai-gateway/features/unified-billing/ (credential precedence, `byok_only`)
- Portkey Model Catalog: https://portkey.ai/docs/product/model-catalog.md; LiteLLM: https://docs.litellm.ai/docs/proxy/prod (`LITELLM_SALT_KEY`)
- Nango credential encryption: https://nango.dev/docs/guides/platform/security.md and https://nango.dev/docs/guides/platform/self-hosting/self-managed.md
- OWASP: https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html, https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html, https://cheatsheetseries.owasp.org/cheatsheets/Key_Management_Cheat_Sheet.html
- Envelope encryption and associated data: https://docs.cloud.google.com/kms/docs/envelope-encryption, https://docs.aws.amazon.com/kms/latest/developerguide/encrypt_context.html
- Go: https://pkg.go.dev/crypto/cipher (`NewGCMWithRandomNonce`), https://go.dev/doc/go1.24, https://pkg.go.dev/runtime/secret
- Tink: https://developers.google.com/tink/client-side-encryption; OpenBao transit: https://openbao.org/docs/secrets/transit/
- KMS pricing and locations: https://aws.amazon.com/kms/pricing/, https://cloud.google.com/kms/pricing, https://docs.cloud.google.com/kms/docs/locations, https://www.ovhcloud.com/en/identity-security-operations/key-management-service/
