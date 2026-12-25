# Plan: the accounts domain

Status: steps 1–5 and 7 built; step 6 deferred. Delete this file when the work is done and AGENTS.md describes it.

## Decisions

| Topic | Decision |
|---|---|
| Orgs | Sign-up creates no org. A person without one is sent to onboarding to create it, unless they join one through an invitation. People can belong to several orgs. |
| Roles | `owner`, `admin`, `member`, held on the membership, not the user. No billing role for now. |
| API key format | `ar_live_` + 26 random base32 characters (`crypto/rand.Text`, 130 bits) + 7-character CRC32 checksum |
| Key storage | HMAC-SHA256 with a server-side secret, plus a `hash_version` column. The full key is shown once. |
| Provider keys | See [byok.md](byok.md): AES-256-GCM bound to org, provider and row, with a KMS-wrapped keyring before real customers store keys. Not `crypt.Encrypted` (shares `APP_KEY`, no associated data). |
| Tenant isolation | Two layers: every query scoped by the `org_id` from the credential, **and** Postgres row-level security |
| Call log retention | 30 days (applies when `relay` writes calls) |
| Data minimisation | Not decided yet |
| Packages | Standard library and Laravel Go only. No third-party key, RBAC or auth packages. |

## Tables

All in one migration per table, created with `laravel make:migration`. Every org-owned table has `org_id`, a foreign key, and row-level security.

**orgs**: `id`, `name`, `created_at`, `updated_at`, `deleted_at` (one-way).

**memberships**: `id`, `org_id`, `user_id`, `role` (`CHECK role in ('owner','admin','member')`), timestamps.
Unique `(org_id, user_id)`. Deleted with the user or the org.

**invitations**: `id`, `org_id`, `email` (lowercased), `role`, `token_hash` (unique), `state` (`pending`, `accepted`, `declined`, `revoked`, `expired`; the invitee declines, the inviter revokes), `invited_by`, `expires_at` (7 days), `accepted_at`, timestamps.
One pending invitation per `(org_id, email)`: a partial unique index `where state = 'pending'`.
Accepting needs a logged-in user whose **verified** email equals the invitation's email; holding the link isn't enough, since links get forwarded. Inviting gives the same answer whether or not the email has an account, so the form can't be used to find out who has one. A guest opening the link is shown only the step that works for the invited email (log in, or create an account), and never the email or the org; sign-up already reveals whether an email is taken, so this adds nothing for an attacker.

**api_keys**: `id`, `org_id`, `name`, `display_prefix` (`ar_live_K7Q2`), `hash` (unique), `hash_version`, `created_by`, `created_at`, `last_used_at`, `expires_at` (nullable), `state` (`active`, `disabled`, `revoked`), `revoked_at` (set exactly when revoked).

**audit_events**: `id`, `org_id`, `actor_user_id` (nullable; no `actor_key_id` yet, because nothing changes accounts with an API key), `action` (enum with `CHECK`; the action implies the target, so there is no `target_type`), `target_id`, `role` (nullable, the same values as a membership), `created_at`. IDs only: no names, emails, IP addresses or content. A name or label is joined when the log is read, and is not stored. Retention to decide.

`users` stays as Laravel Go made it. People never get a role column.

## API keys

Create:
1. `secret := rand.Text()`, then `checksum := crc32(prefix + secret)` encoded in base32, 7 characters.
2. `key := "ar_live_" + secret + checksum`.
3. Store `hmac_sha256(API_KEY_SECRET, key)` as `hash` with `hash_version = 1`, and the first 12 characters as `display_prefix`.
4. Return `key` once. It never appears in logs, errors or audit events.

Authenticate, on every `/v1` request:
1. Reject at once if the prefix or checksum is wrong, with no database query.
2. Look up by `hash` where `state = 'active'`, the key hasn't expired, and its org isn't deleted. The lookup is by hash, so there's no secret to compare in constant time.
3. Failed attempts are throttled per IP address before the lookup. The checksum is no defence here: anyone can compute a CRC32, so an attacker can make keys that pass it and force a lookup each time.
4. Update `last_used_at` at most once a minute, with one conditional `UPDATE`.
5. Return the org ID and key ID. `api.Key` puts them on the request.

The page that shows a new key sends `Cache-Control: no-store`. Inertia's history encryption is already on, so the key isn't readable from browser history.

`API_KEY_SECRET` is 32 random bytes in `.env`, separate from `APP_KEY`. The app refuses to start if it's missing or shorter than 32 bytes; an empty HMAC key would still produce hashes. Rotating it means bumping `hash_version` and verifying against both versions until old keys are reissued.

## Roles

| Action | owner | admin | member |
|---|---|---|---|
| Use the dashboard, view keys and activity | ✓ | ✓ | ✓ |
| Create and revoke API keys | ✓ | ✓ | |
| Invite and remove members, change roles below owner | ✓ | ✓ | |
| Make someone owner, delete the org, manage billing later | ✓ | | |

Checked with Laravel Go policies in `policies/`, which call `accounts` for the membership. An org always has at least one owner: removing or demoting an owner locks the org row (`select ... for update`), then checks the count, in one transaction.

- Nobody grants a role above their own, by invitation or by changing a role. Admins can't remove, demote or invite owners.
- Removing a member revokes the API keys they created, unless an owner keeps a key explicitly. They may have copied a key, and it would otherwise keep working.
- Deleting an org revokes all its keys and cancels its pending invitations in the same transaction.
- `orgs.Member` re-reads the membership on every request, so a removal or role change applies on the next request, not at the next login.

## Tenant isolation

**Layer 1, code.** Every `accounts` method that touches org data takes the `org_id` from the verified credential or login session, never from the request. Handlers return **404** for another org's records, not 403.

**Layer 2, Postgres.**
- The app connects as `app`, an ordinary user without `BYPASSRLS`. Migrations run as the owner user. Dev gets both users from a Docker init script. Production creates them once, by hand.
- Each org-owned table: `enable row level security` (not `force`: the app isn't the table owner, so `enable` restricts it fully, and `force` would also block the `security definer` functions below, which run as the owner), with the policy `for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (same)`. The `nullif` matters: after a transaction that set the value ends, Postgres leaves it as `''` on that pooled connection, and `''::bigint` is an error (tested).
- `accounts` has one helper, `inOrg(ctx, orgID, fn)`, that opens `db.Transaction` and runs `select set_config('app.org_id', ?, true)` first. If it isn't set, Postgres returns no rows.
- `inOrg` reads the current value first and **sets it back when `fn` succeeds**. A nested `db.Transaction` is a savepoint, and a value set inside a savepoint stays set for the rest of the outer transaction after the savepoint is released, so without this the outer code would silently see the other org's rows (tested). When `fn` fails, rolling back the savepoint restores the value by itself (tested). Refusing to nest was rejected: tests run inside one transaction and often act as two orgs in turn.
- Lookups that run before the org is known (an API key by hash, invitations by token, a user's memberships at login) use `security definer` functions. Each one: owned by the owner user, `set search_path = pg_catalog, public`, returns only the IDs it needs, `execute` revoked from `public` and granted to `app` alone. Each is written down and tested.
- Work across all orgs (the 30-day call log sweep, expiring invitations) loops over orgs with `inOrg`, or uses one such function. Never by connecting as the owner user.
- Privileges for `app`: no table ownership, no `create`, no DDL. `select, insert, update, delete` on ordinary tables; only `select, insert` on `audit_events`, so the database itself keeps it append-only. Default privileges grant the same on future tables, including Laravel's own (`sessions`, `cache`, `jobs`).
- Migrations need the owner user's connection while the app runs as `app`. Check how Laravel Go's `migrate` picks its connection before step 1; if it can't take a separate one, run migrations with the owner's `DATABASE_URL`.
- `users` has no `org_id`, so only layer 1 protects it. Only `accounts` queries it.
- Tests act as `app` too, with `set local role app` in `tests.New`, so a missing policy fails a test, not production. (Laravel Go builds test databases, and runs each test's transaction, on connections it opens itself, so connection settings in `cfg.Database.Init` never reach tests.)

## Sign-up and the current org

- Sign-up creates no org. A person without one is sent to onboarding to create it, unless they join one through an invitation.
- Onboarding also lists the pending invitations sent to the person's verified email, with Join and Decline, so an invitee who verified in another browser (and lost the link) isn't pushed into creating an org. Accepting by ID is as safe as by token: the verified email is what allows it. The invitation email names the invited address.
- Onboarding has three steps: create the org (required), invite people (`/onboarding/invite`) and create an API key (`/onboarding/key`). The last two can be skipped, and run again after creating another org from the switcher. Someone whose role can't do a step is sent past it.
- There is no "onboarding done" flag. The only thing enforced is having an org (`orgs.Member`). The Overview page shows a "Get started" checklist worked out from what exists (other members or pending invitations, an active key), so a skipped step shows up there.
- The dashboard keeps the current org ID in the login session. Middleware `orgs.Member` checks the membership on every request and puts the org and role on the request. With no valid membership, it falls back to the user's first org. With none, it sends them to onboarding.
- An org switcher in the sidebar changes the current org.

## GDPR

- **Delete account:** removes the user's memberships and personal data. A sole owner must hand over or delete the org first. Billing records, later, are kept for tax law and refer to people only by ID.
- **Export:** one `accounts` method returns a person's data and memberships as JSON.
- **Audit log:** IDs only, as above.
- **Retention:** call logs 30 days, deleted by the scheduler.
- **Isolation:** the two layers above.

## Order of work

Each step is one PR with its tests.

1. Database users `owner` and `app`, the Docker init script, and the test setup connecting as `app`.
2. `orgs` and `memberships`, onboarding creating the first org, `orgs.Member` middleware, the policies.
3. `api_keys` with create, list, revoke and authenticate, and the `api.Key` middleware. The Keys page.
4. `invitations`, with its state machine in `accounts/state.go`, and the invitation email.
5. `audit_events`, written by the steps above.
6. Delete account and export. *Deferred: build it later, before launch.*
7. Org switcher and members page.

## Tests

- Keys: format, checksum, a wrong checksum rejected without a query, revoked and expired keys refused, the hash never equal to the key, the key never in logs.
- Isolation: org B's key or session against each of org A's records gives 404. With `app.org_id` unset, every org-owned table returns no rows. A reused connection whose earlier transaction set the value returns no rows, not an error. After `inOrg` for org B returns inside org A's transaction, org A's rows are visible again and org B's aren't.
- Database users: `app` can't create tables, can't update or delete `audit_events`, and can't call the `security definer` functions with a wrong argument to read another org.
- Keys: the app doesn't start without `API_KEY_SECRET`. Failed attempts from one IP get throttled. Removing a member revokes their keys. A deleted org's keys stop working.
- Invitations: accepting with a different or unverified email is refused. Roles above the inviter's are refused.
- Roles: each action in the table above, allowed and refused.
- Last owner: two demotions at the same time, exactly one wins.
- Invitations: every pair of states, allowed and refused. Expired and reused tokens refused.

## AGENTS.md changes with step 1

- "Everything shares one database user" becomes: the app connects as `app`, with row-level security on org-owned tables.
- "Store a prefix and a SHA-256 hash" becomes the HMAC-SHA256 rule above.
