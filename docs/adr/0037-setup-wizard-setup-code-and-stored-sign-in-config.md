# ADR-0037: The /setup wizard, the setup code and stored sign-in configuration (amends ADR-0011 and ADR-0012)

- **Status:** Proposed (the owner decides; nothing is built until this is Accepted)
- **Date:** 2026-12-05
- **Design ids:** —
- **Amends:** [ADR-0011](0011-authentication-google-and-dev-mode.md) (who becomes admin; where sign-in is configured), [ADR-0012](0012-secrets-blocked-at-api.md) (the hub now stores secrets, encrypted). Extends [ADR-0035](0035-org-name-and-web-editable-allow-list.md) (env wins, the Org aggregate); sits beside [ADR-0036](0036-invite-links-and-the-join-page.md) (proposed). Refs #263, #211 (`docs/design/onboarding.md` §3.2, §3.8; decisions 1c, 2b, 7b, 8b).

## Context
Today a hosted hub needs a wall of env before it starts (`HUB_GOOGLE_*`, the allow-list, the public URL, the database), written
by `hub-server init` at a terminal. And **the first person to sign in becomes admin** (ADR-0011): on a fresh hub whose URL is
reachable, a stranger who gets there first owns the Org. The owner took onboarding decisions 1c (sign-in config in the
database **and** env, env wins), 2b (a one-time **setup code** in the server log instead of "first sign-in wins"), 7b (a normal
`#general` with a welcome message) and 8b (`init` shrinks to bootstrap plus a non-interactive form). ADR-0035 already moved the
Org name and the allow-list into the database (plain data). This ADR covers the rest of S4: the setup state and `/setup`, the
code, and the first **secrets the hub stores** (the Google OAuth client secrets), which needs a **master key** and an
exception to ADR-0012's "the hub holds no secrets in content". It does not add providers (ADR-0011's `LoginProvider` is where they go), invites (ADR-0036) or a hosted offering.

## Decision

### 1. Setup state: a hub is either *unconfigured* or *set up*
1. The Org aggregate (ADR-0035) gains one event, `org.setup_completed {via, completed_by}`. `via` is `wizard`, `bootstrap_admin`
   (item 14) or `existing_hub` (item 11). A hub is **set up** once this event exists, **unconfigured** before. It is derived from events like everything else
   (ADR-0015); there is no flag to flip by hand.
2. An **unconfigured** hub serves only: `/setup` (the wizard), the static web assets, `GET /v1/setup/status` (public: `{state: "needs_setup"|"ready", public_url_ok, master_key_ok, code_required}`
   and nothing else; no hub version, no counts), `/healthz`, `/readyz`, `/metrics` (internal listener). **Every other `/v1` operation answers 503 `setup_required`** with a
   hint ("open {public_url}/setup"); sign-in, device flow, token exchange and event streams are off. Nothing can be created
   in an unconfigured hub except by completing setup. A set-up hub never serves `/setup` again (404), whatever the DB says.
3. `serve` needs, at the least, `HUB_DATABASE_URL`, `HUB_PUBLIC_URL` and **`HUB_MASTER_KEY`** (item 8). The public URL is mandatory
   because the wizard must show the exact OAuth redirect URIs. This differs from onboarding §3.2 ("only DB + public URL"): the
   master key is the third value, because without it the hub cannot hold the Google secret (see the fallback in item 8).
4. Dev mode (`--dev`) is unchanged: no setup, dev login, the first dev person is admin. Setup applies outside dev mode only.

### 2. The setup code
1. **Generation.** When the hub starts unconfigured (and on `hub-server setup-code`, item 6), it generates 20 characters of
   Crockford base32 from `crypto/rand` (100 bits), shown grouped `XXXXX-XXXXX-XXXXX-XXXXX`. Only one code is valid at a time; a new one invalidates the old.
2. **Where it is printed.** Once, to **stderr** at startup, as a plain framed block (not a structured log field, so it never lands in a
   JSON log pipeline's searchable fields by accident), with the URL: `Open https://hub.acme.test/setup and enter the setup code: …`.
   The log of whoever runs the server is the proof that they run the server. The code is **never** in an API response, an event, a
   metric, a request log line, the audit log or an error message, and the secret guard rejects it if pasted into a message (a new rule, like `hubinv_` in ADR-0036; prefix-free, so matched by exact value while the code is active).
3. **Stored hashed.** The hub keeps `sha256(code)`, its expiry and a failure counter in a one-row `setup_code` table (not an event stream: it exists before
   the Org does and holds nothing the event log should replicate). The plain code is held in process memory only for printing. Compared in constant time.
4. **Single use, expiry.** Valid for **1 hour** from printing. It is consumed when setup completes (item 5.5) and the row is deleted. Entering it correctly only
   opens a **setup session**; it is not itself consumed until completion (a refresh must not lock the operator out), but the session is bound to one browser (below).
5. **Abuse.** Wrong attempts are rate limited (5 a minute per IP, 20 a minute globally, `RateLimit-*` headers, 429 `setup_code_rate_limited`). **After 10 wrong attempts in total
   the code is burned** and a new one is printed to stderr (an attacker can therefore not grind through 100 bits, but can force the operator to read a new code; the cost is an
   annoyance, not a takeover). The failure answer never says whether the code is expired, burned or wrong (`setup_code_invalid`, 403).
6. **Getting a new code** (expired, lost log): restart the hub, or run **`hub-server setup-code`** on the server host. It needs the same env as `serve` (database + master key), so
   only an operator can run it; it writes a new hash and prints the new code on its own stdout. It refuses on a set-up hub.
7. **The setup session** is a random 256-bit token in an `HttpOnly`, `Secure` (unless the public URL is plain-HTTP localhost), `SameSite=Strict` cookie, stored hashed in the `setup_code` row, valid 30 minutes
   from the last step. One browser at a time: starting a session invalidates the previous one. It authorises only the `/setup` operations, never any other API.

### 3. What an attacker on the network can do before setup completes
They can load `/setup` and the static assets, read `get_setup_status`, and try codes at the rate limits above. They **cannot**: read anything else (503), sign in, create
anything, learn the Org's name or settings (none exist), or complete setup without the code. A passive observer of plain HTTP could read the code and the Google secret as they are
entered, so **`/setup` over plain HTTP is refused** unless the public URL is `localhost`/`127.0.0.1` (`public_url_ok` false; the screen says "Put the hub behind HTTPS first"). Someone who can read the server's
stderr or run `hub-server` against the database is the operator, and is trusted by construction. Two operators racing: the first to complete wins; the other's session is invalid on its next step. A hub left unconfigured and
publicly reachable is therefore "claimable by the operator only", where it used to be "claimable by anyone who signs in first".

### 4. The wizard (`/setup`)
Four screens in a calm, one-column flow (Quiet design language; all strings via i18n keys; no part of it runs agent or connector work). Progress is kept server-side as a **draft** (a `setup_draft` row,
secrets encrypted exactly like item 7), so a refresh or a closed tab loses nothing; the draft is deleted at completion.
1. **Setup code**: enter it. (Skipped, with a note, when item 14's bootstrap admin is configured.)
2. **Org name** (required, same rules as ADR-0035).
3. **Sign-in method**: Google (client ID and secret; optional device client ID and secret for `hub login`, with a plain explanation of why there are two) or, only where the public URL is localhost, dev login. The screen shows the exact
   redirect URIs (`{public_url}/v1/auth/google/callback`, and the device flow one), each with a copy button, and a **Check** button that verifies what the hub can verify: the issuer's discovery document loads, the client ID has the right shape, the secret is non-empty. It cannot prove the
   Console's redirect URI list, only the real sign-in can (step 5 says so). Fields that env controls are shown read-only ("Set by the server's environment", ADR-0035 item 3) and skipped.
4. **Who may join**: allowed domains and emails (ADR-0035 shapes), with the lock-out guard (the signing-in admin must be admitted). Invite links arrive with ADR-0036 and show here only once that slice exists.
5. **Finish by signing in**: "Sign in with Google to become the first admin". The setup session cookie rides through the OAuth round trip (the same cookie, not the code in `state`). On the callback, **inside one transaction under the advisory lock**,
   `SignIn` sees the setup session, checks the verified identity against the draft's allow-list, creates the person as **admin**, and appends `org.named`, `org.allow_list_changed`, `org.sign_in_configured` (item 5), the seed events (item 12) and `org.setup_completed {via: wizard}`; it deletes the code,
   the draft and the session. If sign-in fails or the identity is not admitted, nothing was committed and the operator can fix the draft. The person who completes the sign-in is the admin; whoever *entered the code* and whoever *signs in* must be the same browser, but not necessarily the same Google account as anyone else.
After completion the person lands on the Get started checklist (S1) and the Org settings screens (ADR-0035) show everything just entered.

### 5. Stored sign-in configuration
1. **Plain settings** (no ADR-0012 concern): `provider` (`google`), `client_id`, `device_client_id`, `issuer` (default Google's; the override exists for tests). Stored with the Org in `org_settings` (ADR-0035) from `org.sign_in_configured {provider, client_id, device_client_id, issuer, secret_changed, device_secret_changed, before_*}`. The event carries **no secret, no ciphertext and no hash**, only the booleans that a secret was set or replaced.
2. **Secrets** (`client_secret`, `device_client_secret`) are **encrypted at rest** and live in a non-event table `org_secrets {name, key_id, nonce, ciphertext, version, updated_at}`, written in the same transaction as the event. They are **not** in events, projections, the audit log, logs,
   metrics, API responses or error messages, so ADR-0015's rebuild of read models from events never needs them and a rebuild never loses them (they are source data, like the event log itself). Consequence: **backups must include `org_secrets`** (a `pg_dump` does) and `org_secrets` is useless without the master key, so back the two up separately; `deploy/README.md` says so.
   (Alternative, not chosen: ciphertext inside events. It makes the immutable log hold ciphertext forever, so key rotation could never rewrite it, and every event-log consumer would carry it.)
3. **API shape.** `get_sign_in_config` (admin, person token): `client_id`, `device_client_id`, `issuer`, `client_secret_set` (bool), `client_secret_updated_at`, same for device, and `source: env | database | default` per provider. **Never any part of a secret**, not a length, not the last four characters.
   `set_sign_in_config` (admin, **person-only**, no `x-session-scope`: agent, runner and session tokens are 403, even an admin's own agent, ADR-0027 and ADR-0034; `Idempotency-Key`, `If-Match` on `version`): the secret fields are **write-only**. Omitting a secret keeps it; an empty string is a 422.
   `get_setup_status`, `setup_with_code` (public, rate limited), `save_setup_draft` and `complete_setup` are the wizard's operations (completion is the sign-in callback, item 4.5; there is no "complete" call that skips the provider).
4. **Secret guard (ADR-0012 amended).** The guard exists to stop secrets reaching *visible content*. A write-only secret input is the opposite case, so the spec marks those fields **`x-secret-input: true`**: the guard does not scan them, and only them (every other field of the same body, e.g. a note, is still scanned). The request
   body is never logged (request logs already carry no body), is excluded from the idempotency store (a replayed request returns the settings without the secret; the hint says to retry with a new key if the first attempt failed), and is never echoed in an error.
   A lint check over the spec requires `x-secret-input` on any write-only credential field and forbids it elsewhere (a new `make lint-api` rule).
5. **Who may read or change it:** admins only, person token only. Changes are audited (`org.sign_in_configured` joins the audited types, #294): actor, credential type, time, which fields changed, never values.
6. **A save is tested first.** `set_sign_in_config` fetches the issuer's discovery document before storing; an unreachable issuer is a 422 `sign_in_check_failed` with a hint. It cannot prove the secret, only the real sign-in can; the screen reminds the admin to open the hub in a private window and sign in before closing the current session.
7. **Encryption.** AES-256-GCM with a fresh random 96-bit nonce per value and **additional authenticated data = `name || key_id || version`**, so a ciphertext cannot be moved to another setting or replayed as an old version. A per-purpose data key is derived from the master key with HKDF-SHA256 (`info = "ai-hub org_secrets v1"`), so the master key itself never encrypts directly and other purposes can be added without reuse. Go standard library plus `golang.org/x/crypto/hkdf`; no new dependency beyond `x/crypto` (already indirect, to be checked at build time).

### 6. Precedence: ADR-0035's env-wins, extended
1. **Per provider, all or nothing.** If `HUB_GOOGLE_CLIENT_ID` and `HUB_GOOGLE_CLIENT_SECRET` are both set, the whole web client's config is the env's (client ID, secret, issuer) and the database's is ignored (not merged, not deleted). The device client is a separate pair (`HUB_GOOGLE_DEVICE_CLIENT_ID` + `_SECRET`) with the same rule. No field-level mixing (a half-env, half-database
   client would be impossible to reason about). Otherwise the database config applies; with neither, Google sign-in is off (and, outside dev, the hub has no way in, which is only reachable as "unconfigured", item 1, or after `org_secrets` is wiped, item 9).
2. The API and the screen show `source` and, for an env-controlled provider, the text "Set by the server's environment" with the variable names. The effective config is resolved once per request in the app layer (as ADR-0035's `EffectiveAllowList`), never in domain.
3. **Saving while env is set (a deliberate deviation from ADR-0035's 409).** ADR-0035 refuses `set_org` for an env-locked setting. For sign-in credentials that makes migration unsafe: an admin who wants to move from env to the database would have to remove the env first, lose sign-in at the next restart, and be unable to enter the config in the web. So `set_sign_in_config` is **accepted while env is set**: it stores the config ("saved, not in use: the environment takes precedence"),
   the screen says so, and the operator verifies and then removes the env variables. (The allow-list and name keep ADR-0035's 409; they carry no such lockout.) Recommendation: yes.
4. Startup validation (`config`): outside dev, "no effective allow-list" and "no Google config" stop being startup errors on a **fresh** hub (it is unconfigured, item 1). On a **set-up** hub they stay errors: a hub that is set up must still have a way in and a list (ADR-0035 item 4), else it refuses to start with a hint.

### 7. The master key
1. **Source.** `HUB_MASTER_KEY` (or `HUB_MASTER_KEY_FILE`, the same pattern as `HUB_TOKEN_FILE`; the file must not be group- or world-readable): 32 random bytes, base64url, from `hub-server init` or `hub-server master-key generate` (prints it to stdout once, prints it; the
   operator stores it). It is **never** in the database, an event, a log, a metric or an API response, and the config printer redacts it.
2. **Key id.** `key_id = first 8 bytes of sha256("key-id" || key)` in hex, stored beside each ciphertext, so the hub knows which key encrypted what and can say so.
3. **Rotation.** `HUB_MASTER_KEY` is the current key; **`HUB_MASTER_KEY_PREVIOUS`** (comma separated, optional) holds old keys, used only to decrypt. `hub-server master-key rotate` (needs the same env, the database, and both keys) re-encrypts every `org_secrets` row under the current key in one transaction and prints how many; it is idempotent; afterwards the previous key can be dropped. Rotation never needs the web or an admin sign-in.
4. **A wrong or missing key.** At startup the hub checks that **every** `org_secrets` row decrypts with the supplied keys. If some row does not, the hub **refuses to start** (exit with the key ids it needs and the ones it has) **unless** env supplies the corresponding provider (env wins, so the stored secret is dead weight and a warning says so). It does not start degraded with sign-in silently off.
   A hub **without any `HUB_MASTER_KEY`** still starts when the sign-in config is entirely env (nothing is stored) or in dev mode; if the database holds `org_secrets`, it refuses to start. `/setup` without a key shows "Set HUB_MASTER_KEY" and offers only the env route (a hub whose Google config is all env can be set up with just the name and who may join).
5. **If the key is lost.** The stored secrets are **unrecoverable, by design** (no escrow, no backdoor, no copy in the database). Recovery: set Google config in env, restart (env wins; the hub starts), sign in, then run `hub-server master-key reset` (deletes `org_secrets` and appends the `org.sign_in_configured` event with `secret_changed`), generate a new key and re-enter the secrets in Settings. Nothing else is encrypted, so
   nothing else is lost. The Google client secret can always be re-issued in the Google console. The docs say: keep the key where you keep the database password, and **not in the same backup**.
6. **What is encrypted:** the Google client secret and device client secret now. Not encrypted (not secret): client IDs, the allow-list, the Org name. The master key is **not** used for session or agent tokens (those are hashed, ADR-0030, ADR-0034), invite tokens (hashed, ADR-0036) or the setup code (hashed, item 2.3). Future stored credentials (e.g. an optional connector, ADR-0009) must use `org_secrets` too, which is why the table is named for the Org and not for Google.

### 8. Fallbacks and automation (no web)
1. **Bootstrap admin without the code** (for Kubernetes and scripts): `HUB_BOOTSTRAP_ADMIN_EMAIL` (optional). On an unconfigured hub that has env sign-in and an env allow-list, the first sign-in whose verified email equals it becomes the admin and completes setup (`via: bootstrap_admin`), with the Org name defaulting to unnamed (named later in Settings). No code is generated or printed.
   The setup state still exists, so no stranger can claim it: only the named email can. Recommendation: include. It replaces "first sign-in is admin" for automation, with the same one-step convenience and none of the race.
2. **A fully env-configured fresh hub** without `HUB_BOOTSTRAP_ADMIN_EMAIL` is unconfigured too and prints a code (the wizard shows the env steps locked). This **changes today's behaviour** for a fresh install: the first sign-in no longer makes the first person admin. Release notes and `deploy/README.md` say so.

### 9. `hub-server init` after this
1. `hub-server init` (interactive) **asks only for the bootstrap values** the web cannot hold: database URL, public URL, and it generates the master key; it writes the env file (0600) or, with `--kubernetes-secret`, the Secret manifest to stdout (as today).
   It no longer asks for Google clients or the allow-list; those are the wizard's. An opt-in `--with-sign-in` keeps the old questions for people who want an env-only install (and the env route stays valid forever, item 6).
2. **Non-interactive form:** `hub-server init --non-interactive --public-url … --database-url-from-env HUB_DATABASE_URL [--bootstrap-admin-email …] [--out … | --kubernetes-secret NAME]`, reading values from flags and the environment, never prompting, `--json` for its result (paths written, key id, never the key). The master key is generated unless `--master-key-from-env` is given. Secrets are never taken as flag values (they would show in `ps`), only from env or a file, as today.
3. `hub-server init --check` keeps working and learns "set up / needs setup" and "master key present" from `get_setup_status`.

### 10. Upgrade path: hubs already configured by env
1. A hub that already has people is **set up**. On the first start of the new version the hub appends `org.setup_completed {via: existing_hub}` once (system actor, idempotent), if **any person exists**. No code, no wizard, no change in behaviour: env Google and env allow-list still apply (item 6), the DB sign-in config is empty, `get_sign_in_config` says `source: env`.
2. Nothing requires a master key on such a hub **until the admin stores a secret**: `set_sign_in_config` then answers 409 `master_key_required` with a hint, and the startup check (item 7.4) only complains once secrets exist.
3. To move to the database: set the key, save the config in Settings (accepted while env is set, item 6.3), sign in in a private window to verify, remove the env variables and restart. Rolling back is putting the variables back.
4. A hub with **no people yet** (installed, never signed in) becomes unconfigured on upgrade, which is the safe default and the intended new behaviour.
5. A downgrade after `org_secrets` or `org.setup_completed` exists is unsupported, as for any migration (ADR-0032); migrations only add tables.

### 11. Seed content (decision 7b)
In the same transaction as `org.setup_completed` (so only when the wizard or bootstrap path completes, **never** on `existing_hub`), the hub creates a normal public channel **`#general`** (the same `create_channel` command and events any person would trigger, not special storage; deletable, archivable, renamable like any channel) and posts **one welcome message** from the system actor (the actor `PostNotice` uses), in plain Markdown, i18n'd in the Org's UI language: what the hub is,
where the Get started checklist is, how to invite people. The admin is a member. Nothing hidden: no system-owned channel, no sample task. If the admin deletes `#general`, it stays deleted (the hub never re-creates it). A person-visible message from the system actor has precedent (notices, ADR-0034).

### 12. Vocabulary
**Setup code** (the one-time code printed in the server log), **setup session**, **master key**, **sign-in configuration** (the stored provider settings), **bootstrap admin**. GLOSSARY.md gets **Setup code** and **Master key**; "setup wizard" is just `/setup`.

## The build, in slices (after the owner says yes)
Each slice is usable end to end (ADR-0022), with spec first (ADR-0016) and `operationId` = Go command = web command. They follow ADR-0036's S3 and can start from S4a once ADR-0035's S2a is in main.

**S4a: master key and the encrypted store** (no behaviour change for env installs)
- `crypto` helper (`shared` or identity module, pure): AES-256-GCM + HKDF, key ids, AAD, rotation over a keyring. Table tests, known-answer vectors, wrong-key and moved-ciphertext cases.
- `org_secrets` migration; `config`: `HUB_MASTER_KEY(_FILE)`, `HUB_MASTER_KEY_PREVIOUS`, redaction; startup check (item 7.4); `hub-server master-key generate|rotate|reset`. Integration (real Postgres): rotate, lost-key start refusal, env-wins start with dead rows, concurrent rotate.
- Spec: `x-secret-input` and its lint rule (`packages/api/redocly.yaml`); the guard skips only those fields; idempotency store excludes them. Tests: a secret-shaped value in a note is still rejected, in a marked field accepted, never echoed or replayed.

**S4b: stored sign-in configuration**
- Spec: `get_sign_in_config`, `set_sign_in_config` (person-only, admin, `If-Match`), examples; `org.sign_in_configured` event and projection, effective-config resolution (per provider, env wins; saved-while-env-set), audited types, issuer discovery check.
- Settings → Hub → **Sign-in** (web, `features/admin`, pure views, i18n): fields, write-only secret input ("Set" / "Replace"), the redirect URIs with copy, source chips. CLI: `hub admin sign-in show|set` (secrets only via stdin or file, never flags). Tests: agent/session tokens 403; secret never in any response, event, audit entry or log (a test greps a captured log and the event store); env-locked display; upgrade-path integration test.

**S4c: setup state, code and `/setup`**
- Spec: `get_setup_status` (public), `setup_with_code` (public, rate limited), `save_setup_draft`; `org.setup_completed`; the gate middleware (503 `setup_required` on every other operation while unconfigured, tested over the whole operation list so a new operation cannot forget it); the `setup_code` and `setup_draft` tables; code generation, hash, burn-after-10, rate limits; `hub-server setup-code`; stderr block; HTTPS refusal; startup validation change (item 6.4).
- Completion in the sign-in callback (item 4.5) with seed (item 11) and `existing_hub` marking (item 10.1); `HUB_BOOTSTRAP_ADMIN_EMAIL`.
- Web: the four-screen wizard (`features/setup`, outside the app shell), keyboard first, empty/error states, the Check button. Playwright: happy path, wrong code, burned code, refresh keeps the draft, failed sign-in commits nothing, a set-up hub 404s `/setup`.
- Integration: two racing completions (one wins); a stranger cannot sign in or read anything on an unconfigured hub; the first sign-in is no longer admin.

**S4d: `init` and docs**
- `hub-server init` shrinks and gains `--non-interactive` (item 9); `--check` learns the setup state. Update `README.md`, `deploy/README.md` (the production path, master key custody, backups), `deploy/docker-compose.yml` if it needs the key, GLOSSARY, `docs/ROADMAP.md`, `docs/design/onboarding.md` S4 status, API changelog, `skills/hub/SKILL.md` (agents never set up a hub), release notes (first sign-in is no longer admin).

## Consequences
- A person with a server and a database can bring up a hub and finish setup in the web, with a code only the operator can read. The "stranger signs in first" hole closes.
- The hub now holds secrets. The surface is two columns, one key, a clear loss story, and no secret in the event log, so the event log stays safe to back up, replay and show to admins. The cost is an operator duty (keep the master key apart from the database backup) and a refusal to start on a wrong key.
- Env installs keep working; their first sign-in no longer makes an admin on a fresh hub (a breaking change for scripts, softened by `HUB_BOOTSTRAP_ADMIN_EMAIL`).
- One more public, secret-taking surface (`/setup`), with rate limits, a uniform failure answer, burn-after-10, HTTPS-only and a 1-hour code. A single replica is assumed for the in-memory limiter (as ADR-0036 and #29).
- The code is a secret in a log by intent; it is single use and consumed at completion, so a log that ships elsewhere holds nothing live afterwards.
- ADR-0035's "env locked means 409" gets one documented exception (saving sign-in config while env is set).
- ADR-0011 and ADR-0012 stay as written; their status lines point here. Dev mode and `LoginProvider` are untouched.

## Decisions the owner is asked to make
1. **Master key required for a hub that stores secrets** (`HUB_MASTER_KEY`, the third bootstrap value beside database and public URL), rather than generating one into the database? Recommendation: **required**, with the env-only fallback in item 7.4. (A key beside its ciphertext protects nothing.)
2. **Ciphertext in a non-event table `org_secrets`**, not in events? (item 5.2) Recommendation: yes; backups must carry the table, and the log never holds a secret.
3. **A lost master key means the secrets are gone** (no escrow), recovery via env then `master-key reset`? (item 7.5) Recommendation: yes.
4. **Refuse to start** when a stored secret can't be decrypted (unless env supplies the provider), rather than start with sign-in off? (item 7.4) Recommendation: refuse.
5. **Setup code shape:** 100 bits, 1-hour life, printed to stderr at start, rotated by `hub-server setup-code`, burned after 10 wrong tries, `/setup` refused over plain HTTP except localhost? (item 2, 3) Recommendation: as written.
6. **`hub-server setup-code`** (new command) to issue a fresh code, instead of "restart the server"? (item 2.6) Recommendation: yes, both work.
7. **The person who signs in at the end is the admin**, and nothing is committed until that sign-in succeeds (draft in the meantime)? (item 4) Recommendation: yes.
8. **`HUB_BOOTSTRAP_ADMIN_EMAIL`** for automation instead of the code? (item 8.1) Recommendation: yes. And accept that a fresh, fully-env hub no longer makes the first sign-in admin (item 8.2)? Recommendation: yes, say so in the release notes.
9. **Save sign-in config while env is set** ("saved, not in use"), the one exception to ADR-0035's 409? (item 6.3) Recommendation: yes; it makes env → database migration safe.
10. **Per provider all-or-nothing** env precedence (no field mixing; the device client is its own pair)? (item 6.1) Recommendation: yes.
11. **`x-secret-input`** as the narrow, spec-declared exception to the secret guard, with a lint rule? (item 5.4) Recommendation: yes.
12. **Existing hubs are marked set up on upgrade** (`existing_hub`, no wizard, no code, no behaviour change); a hub with no people yet becomes unconfigured? (item 10) Recommendation: yes.
13. **Seed `#general` and one welcome message from the system actor**, only after wizard or bootstrap completion, a normal deletable channel, never re-created? (item 11) Recommendation: yes.
14. **`hub-server init` asks only the bootstrap values**, with `--with-sign-in` for the old env questions and a non-interactive form? (item 9) Recommendation: yes.
15. **Order and slicing:** S4a, S4b, S4c, S4d as above, after ADR-0036's S3a. Anything to cut? Recommendation: ship S4a+S4b first (they help every env install, no behaviour change), then S4c.
