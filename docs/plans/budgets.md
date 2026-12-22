# Budgets: research and plan

Approved on 2026-12-22, with the recommended answer to every question at the end.

**Status:** pull requests 1 to 4 are built (2026-12-22). Emails (5) are not.

What changed while building:
- **No code to stop Go resending a GET.** It only happens on reused HTTP/1 connections, and all approved providers with GET tools speak HTTP/2. A test covers it.
- **The `api_keys` index is built normally, not `.Online()`,** because `.Online()` makes `laravel migrate` wait forever in Laravel Go v0.4.0.
- **A lost call ends as `expired` and counts its maximum** (question 4), so the sweep does not release it.
- **Added latency** measured about 3 ms a call, so reserving stays in Go instead of a database function.

## Assumed choices (change any of them)
- **Period:** monthly, resetting at 00:00 UTC on the 1st. A daily cap can be added later without rebuilding anything.
- **Currency:** a separate cap for each currency, never converted. Of the BYOK-approved tools, 45 are priced in USD and 3 in EUR.
- **At the cap:** refuse before calling the provider, with `402 budget_exceeded`.

## What the research found
- **Checking recorded spend alone doesn't hold a cap.** LiteLLM's cap was overspent 3x in a test with its reservations turned off [1]. Cloudflare and OpenRouter both document that spend can pass the limit [2][3].
- **Reservations fail the other way when they leak.** LiteLLM had a bug where abandoned requests never released theirs, so keys were refused below their cap [4]. We need an expiry, a sweep, and tests in both directions.
- **402 is the right status.** LiteLLM and Cloudflare return 429, but OpenAI's Python SDK retries 429 automatically [5], which is pointless until next month. OpenRouter uses 403 for budgets.
- **Count our catalog price, and say so.** The provider's own invoice may differ.

## What I tested (throwaway Postgres 18, 32 clients at once, cap of 1.00)
- Check-then-spend reached **1.127**. The design below stopped at **0.994**, and a key capped at 0.30 stopped at 0.203.
- One busy workspace handled about **2,100 calls a second**, with no deadlocks or drift. Real servers have slower disks, but there's plenty of room, so no sharding or Redis.

- **Second round, sweep against live calls:** a sweep that handles reservations one by one deadlocked with settles (10 deadlocks, and almost no calls got through). Updating all key rows first, then all workspace rows, had none, and the totals matched exactly.
- Also held: the same reservation sent twice counts once. A call already waiting while an admin lowers the cap may still be checked against the old one, as if it had come a moment earlier.

## Money and currency (added after checking our conventions)
- **Store micro-units, never cents.** Amounts are an `int64` in millionths of a unit: 1.00 is 1,000,000 and one cent is 10,000. Cents can't work here: 127 of our 167 catalog price lines aren't whole cents, and the cheapest is $0.000116.
- **Name the unit.** Every amount column and JSON field ends in `_micro`, and always travels with its `currency`.
- **One currency type:** `USD` or `EUR`, checked in Go and by a Postgres `CHECK`, like `calls`. It moves to `internal/money` together with `Micro`.
- **Never add USD to EUR.** Each is counted and shown separately, with no combined total. If only a USD cap is set, EUR calls are uncapped, and the page must say so.
- **Entering a cap:** at most two decimals ("25.50"), parsed as text into micro-units. More decimals are refused, not rounded. The top limit is 1,000,000.00, which JavaScript can hold exactly.
- **Showing money:** caps use two decimals and call prices up to six, so $0.000116 never appears as $0.00. `lib/money.ts` formats from whole numbers; I checked that this is exact.
- **Stripe, later:** it takes cents, so convert once, in `billing`, when top-ups are built. Its minimum charge is 0.50 in both currencies [6].

## Tables (all owned by `billing`, with row-level security and no models)
- **`budgets`:** `org_id`, `api_key_id` (empty means the whole workspace), `currency`, `limit_micro`, `created_by`, timestamps. A limit of 0 blocks all paid calls.
- **`budget_usage`:** `org_id`, `api_key_id`, `currency`, `period_start`, `reserved_micro`, `spent_micro`. A new month is a new row, so there's no reset job to fail.
- **`reservations`:** `idempotency_key` (unique), `org_id`, `api_key_id`, `currency`, `period_start`, `max_charge_micro`, `actual_charge_micro`, `state`, `expires_at`, `created_at`, `settled_at`, `released_at`. The charge names match `calls`.
- **Checks:** no negative amounts, actual never above maximum, `settled` requires `settled_at` and an actual charge, and `released` requires `released_at`.
- **Unique keys** treat an empty `api_key_id` as a value (`nulls not distinct`), or a workspace could get two caps. Look rows up with `= ?` or `is null`: `is not distinct from` skipped the index in my test.
- Usage is counted even with no cap set, so a cap added mid-month starts from the true total.
- `(org_id, api_key_id)` is a composite foreign key, so a budget can't point at another workspace's key. It needs a unique index on `api_keys`, built `.Online()` in its own `NoTransaction` migration.
- **Month boundary:** `date.Now` returns the server's local time, so work out `period_start` from `.UTC()`. Otherwise a server outside UTC resets caps at the wrong hour.

## How a call works
1. Check arguments and price, get a slot, load the provider key: all as today.
2. **Reserve** the maximum price last, just before sending. In one transaction, update the key's row, then the workspace's, each only if the cap allows it. If either refuses, both roll back.
3. Create the month's row first, then do the guarded update. LiteLLM had a bug where first requests skipped the check.
4. Call the provider.
5. **Settle** in the same transaction as the call record, so neither can exist without the other. `billing` still writes only its own tables.
6. If the budget can't be checked within 2 seconds, return `503 busy`. Never let the call through unchecked.
- A call belongs to the month it was reserved in, even if it finishes after midnight.
- Lowering a cap affects new calls only. Calls already sent will finish.
- Near the cap, parallel calls can be refused early, because each one holds its maximum price. The error names the cap, currency and reset date.

## Edge cases found in this review
- **Error answers use up the cap.** Today any answer from the provider, even a 429 or 503, counts at full price for flat-priced tools. Exa says its 503s aren't billed [7], and our catalog notes say failed requests are free at SerpApi, ScrapingAnt, Scrapingdog and Serply. An agent retrying a 429 could use up its cap while spending nothing. See question 3.
- **"Unreachable" hides two cases.** Never connected costs nothing; dropped after sending may have cost money. Go can tell them apart (`httptrace`, tested), so the relay must report whether the request was sent.
- **Go silently repeats some GETs.** If a reused connection drops, Go sends a GET again: in my test the provider saw 3 requests for 2 calls. 33 BYOK-approved tools use GET. Turn this repeat off for provider calls, and prove it with a test.
- **Deploys cut off running calls.** The server waits 20 seconds by default when stopping, but 47 of the 48 approved tools may run longer (up to 120). Set `SERVER_SHUTDOWN_TIMEOUT` above the route's 2m15s limit, and the host's kill delay above that.
- **The caller hangs up:** settle must still run, using the same detached 2-second context the call record uses today.
- **The database fails after the provider answers:** neither the record nor the settle is saved. The sweep closes the reservation, and we log an error.
- **A settle arrives after the sweep:** still save the call record, change no totals, and log it.
- **A cap set below what's already spent** is allowed. New calls stop, and "remaining" shows 0, never a negative number.
- **A new API key has no cap of its own,** so replacing a key restarts its count. Only owners and admins can create keys, and the workspace cap still holds. Show "no cap" clearly.
- **Revoked keys** keep their usage in the workspace total and stay visible for that month.
- **At the cap, only paid calls stop.** `GET /v1/key` and the dashboard keep working. LiteLLM had a bug that blocked its information routes too [8].
- **The audit log has no place for amounts.** Add the new action names plus nullable `currency`, `old_limit_micro` and `new_limit_micro`, or it can't show what changed.
- **Already safe:** a provider returning extra results can't push the charge over the maximum. Pricing limits it, and `calls` has a check.

## State machine (`internal/billing/state.go`)
- `reserved` → `settled` or `released`. Both are final.
- A sweep runs every minute and releases reservations past their expiry (the tool's timeout plus 5 minutes), using a `security definer` function like `expire_invitations()`. It works in small batches, skips locked rows, and updates key rows before workspace rows.
- Reserve, settle and sweep retry on a deadlock (`db.TransactionWithAttempts`). The provider call is never inside a transaction, so it can't be repeated by that.

## Dashboard and API
- **`/billing`:** this month's spend against each cap, for the workspace and each key. Owners and admins edit; members only view. Changes go in the audit log.
- **`GET /v1/key`:** add the caps that apply, what's left and the reset time, so agents can check first.
- The API returns `limit_micro`, `remaining_micro`, `currency` and `resets_at` (UTC).
- Role checks go in `policies/`, like API keys and connections. Forms are throttled and use our shared form field and empty state.

## Tests
- Needs a new helper with committed rows. Three concurrency tests are skipped today because it's missing, so this unblocks them too.
- Many calls at once on a small cap: never over, and never refused while there's room.
- Two caps at once, first call of a month, month rollover, settling twice, a crash before settling, and settle racing the sweep.
- Money: exact parsing and formatting, too many decimals refused, sub-cent prices, and EUR calls never touching a USD cap.
- The month boundary on a server that isn't set to UTC.
- The sweep running against live settles, with no deadlocks and exact totals.
- Caller hangs up, connection dropped after sending, server stopped mid-call, cap lowered mid-call, and a 429 loop.
- Every pair of states, Go constants against the Postgres `CHECK`, and one workspace unable to see or use another's budget.
- An architecture test that nothing outside `billing` touches its tables.

## Pull requests
1. **Groundwork:** move `Micro` and `Currency` to `internal/money`, correct AGENTS.md where it says "micro-USD" (we also price in EUR), and add the committed-rows test helper. No behaviour change.
2. **`billing` core:** tables, state machine, reserve, settle, release, sweep and concurrency tests. Not connected yet.
3. **Connect the relay:** the `Reserver` and `Settler` ports in `relay/ports.go`, `402 budget_exceeded`, OpenAPI, `GET /v1/key`, the "was it sent" signal, no silent GET repeats, and the shutdown setting. Measure the added latency; if it's over 5 ms, move the reserve into one database function.
4. **`/billing` page:** set, change and remove caps, with audit events.
5. **Emails at 80% and 100%,** from a scheduled job. A unique row per cap, month and threshold makes each one send once; LiteLLM had to fix duplicate alerts [9]. Production needs the Resend or SES decision first.

## Not in this plan
- Balance, top-ups, Stripe and the ledger. The same reservation will cover the balance later.
- **The ledger comes next, in its own plan, and will be double-entry:** each transfer is one row with a debit account, a credit account, an amount and one currency. Budgets move no money, so they write nothing to it. Later, settling a call paid from the balance adds its transfer in the same transaction, so nothing here needs redoing.
- Per-member budgets, daily caps, and idempotency keys from callers (a retry counts as a new call).

## Questions for you
1. **Go with the three assumed choices?**
2. **What should a call with no usable answer count as?** I recommend the maximum price if the request was sent (timeouts, hang-ups, dropped connections, answers we can't read or price), and nothing if it wasn't. Otherwise a retry loop spends money the cap never sees. AGENTS.md says to release calls we can't price, so this is a new decision for budgets only.
3. **Should refusals count?** I recommend counting 401, 403, 429 and 503 as nothing, because the provider normally did no work, and everything else at our price. This changes "we charge every call", and I only confirmed the billing rule for Exa, so check the others first.
4. **After a crash, release the reservation or count it?** AGENTS.md says release, and the plan follows that. I now recommend counting the maximum instead: we reserve just before sending, so most of these calls reached the provider. The cost is that some caps fill slightly early after a crash. It would add a third final state, `expired`.
5. **Emails now or later?** I recommend later.

## Fix first
- `make lint` fails on `staging`: `internal/relay/state.go`, committed in `090d480`, has an unused `func main`. Delete the file, or `make check` can't pass for any of these PRs.

## Sources
1. [Do LiteLLM budgets hold under load?](https://dev.to/harshit3355/30-requests-a-cap-of-10-do-litellm-budgets-hold-under-load-49m1) (one developer's test; the default settings held in all 25 runs)
2. [Cloudflare spend limits](https://developers.cloudflare.com/ai-gateway/features/spend-limits/)
3. [OpenRouter workspace budgets](https://openrouter.ai/docs/guides/features/workspaces/workspace-budgets.md) and [limits](https://openrouter.ai/docs/limits.md)
4. LiteLLM issues [#52362](https://github.com/BerriAI/litellm/issues/52362) (leak, closed) and [#40095](https://github.com/BerriAI/litellm/issues/40095) (first requests)
5. [OpenAI Python SDK retry rules](https://github.com/openai/openai-python/blob/main/src/openai/_base_client.py)
6. [Stripe currencies](https://docs.stripe.com/currencies)
7. [Exa error codes](https://docs.exa.ai/reference/error-codes)
8. LiteLLM issue [#48809](https://github.com/BerriAI/litellm/issues/48809) (closed)
9. LiteLLM pull request [#32011](https://github.com/BerriAI/litellm/pull/32011) (merged)
- Design: [TigerBeetle two-phase transfers](https://docs.tigerbeetle.com/coding/two-phase-transfers/) and [Postgres isolation rules](https://www.postgresql.org/docs/18/transaction-iso.html)
