# ADR-0035: Org name and a web-editable allow-list (amends ADR-0011)

- **Status:** Proposed (the owner decides; nothing is built until this is Accepted)
- **Date:** 2026-12-05
- **Design ids:** —
- **Amends:** [ADR-0011](0011-authentication-google-and-dev-mode.md). Refs #261, #211 (`docs/design/onboarding.md`, decisions 1c and 4).

## Context
ADR-0011 says Org membership is controlled by an allowed domain and/or an email allow-list. Today that list lives only in
`HUB_ALLOWED_DOMAINS` / `HUB_ALLOWED_EMAILS`: changing who may join means editing env and restarting, and an admin has no
way to do it in the web. The Org also has no name, so the login page, the sidebar and `hub whoami` cannot say which hub
this is. The owner took onboarding decision 1c (config in the database **and** env, env wins when set) and decision 4
(a name, no logo yet). This ADR covers only those two things (slice S2 of #211). It does not store Google credentials
(that is S4, and the only part that needs ADR-0012 and a master key), invites (S3) or the `/setup` wizard (S4).

## Decision
1. **Two Org settings move to the database:** the **Org name** and the **allow-list** (`domains[]`, `emails[]`, the same
   shapes and normalisation as today: lowercase, `@` stripped, emails compared trimmed and lowercase). Both are plain
   data. **No secret is stored**, so ADR-0012 is not triggered; the secret guard still runs on the write path as for every command.
2. **One singleton Org aggregate** in the event store (`org`, one stream), owned by the identity module. Events:
   `org.named {name}` and `org.allow_list_changed {domains, emails, before_domains, before_emails}`. The read model is
   a one-row `org_settings` table with a version. State is derived from events like everything else (ADR-0015).
3. **Precedence: env wins when set, per setting.**
   - Allow-list: if `HUB_ALLOWED_DOMAINS` or `HUB_ALLOWED_EMAILS` is non-empty, the env lists are the effective list and the DB list is ignored (not merged, not deleted).
   - Name: if the new `HUB_ORG_NAME` is non-empty it is the effective name.
   - Otherwise the DB value applies. With neither, behaviour is exactly today's (dev mode: anyone; no name shown).
   - The API and the screen say where each value comes from (`source: env | database | default`). A setting that env controls is shown read-only with the text "Set by the server's environment"; `set_org` for it is 409 `org_setting_env_locked` with a hint naming the variable.
4. **The server stays the only decider.** `SignIn` evaluates the *effective* allow-list on **every** sign-in (web and device flow), as it does now. The web and CLI only display and edit; they never decide. Startup validation (ADR-0011, `config`) now requires an effective allow-list outside dev mode, but on a **fresh** hub the database is empty, so env is still required for the first boot. This keeps S2 safe: no open hub by omission. Removing that requirement is S4.
5. **Who may change it:** admins, with a **person token** only. `set_org` is person-only in the spec with no `x-session-scope`: agent tokens and session tokens are refused (403, ADR-0027 and ADR-0034), even an admin's own agent. Reading the settings (`get_org_settings`) is admins only; reading the name is for everyone.
6. **Lock-out guard.** A change is refused (422) if it would (a) leave the allow-list empty outside dev mode (`allow_list_empty`), or (b) no longer admit the acting admin's own email (`allow_list_locks_you_out`; the hint says to add the email first). An admin can still remove others, and env remains the way back in.
7. **Audit.** Both event types are added to the admin audit log's audited types (#294, `list_audit_log`, `hub admin audit`, Settings → Hub → Audit log). Entries carry actor, credential type (ADR-0027), time and the before/after lists. Emails are personal data but not secrets; the audit log is admin-only, and the lists are visible to admins anyway.
8. **Removing a domain or email does not sign anyone out and does not deactivate anyone.** The list gates *sign-in*, not membership of the Org. People already signed in keep their tokens until they expire or are revoked; their next sign-in is refused (`sign_in_not_allowed`). To remove someone now, an admin uses the existing deactivate action (which revokes every token). After a save the screen shows "N active people no longer match the list" with a link to People, so the gap is visible, never silent. (Alternative, not chosen: auto-deactivate. It is destructive, can mass-lock after a typo, and a person is never a function of a list.)
9. **What is public.** `get_org` (no auth, like the login page) returns the name and the allowed **domains** so the login page can say "{org}. People with an {domain} address may join." (onboarding §3.4). Individual **emails are never public.** This tells a stranger which domains are accepted; the same fact is already revealed by the refusal hint today.
10. **Vocabulary.** **Org** already exists (GLOSSARY: everyone who shares one hub). "Org name" is an attribute of it, not a new term, so GLOSSARY.md does not change. If the owner prefers a term for the allow-list itself ("join policy" in onboarding §3.7 is for S3), that is decided with S3.

## The build, in slices (after the owner says yes)
Each slice is usable end to end (ADR-0022). Spec first (ADR-0016): `operationId` = Go command = web command.

**S2a: server and API** (`packages/api/openapi.yaml` first, then `make gen`)
- Operations: `get_org` (public: `name`, `domains`), `get_org_settings` (admin: name, domains, emails, `source` per setting, `version`), `set_org` (admin, person-only; body: optional `name`, optional `domains`/`emails`; `Idempotency-Key`, `If-Match` on `version`; returns the settings + `seq`).
- Domain (`identity/domain`): `Org` aggregate with `Name` and `SetAllowList` deciders; typed errors above; given/when/then tests including the lock-out guard and unchanged-value (no event) cases.
- App + store: command `identity.SetOrg`, projector into `org_settings` (migration, rebuild-safe), an `EffectiveAllowList` used by `SignIn` (reads the projection, env override applied in app, not in domain).
- Config: `HUB_ORG_NAME`; startup validation unchanged in effect (decision 4).
- Audit: add the two types to `auditedTypes`; extend the audit test.
- Integration tests on real Postgres: sign-in admitted/refused after a DB change with env unset; env set wins and `set_org` is 409; agent and session tokens get 403; idempotent replay; stale `If-Match` is 412; the lock-out cases; audit lists both events.

**S2b: CLI**
- `hub whoami` and `hub info` show the Org name; `hub admin org` shows the settings, `hub admin org set --name … --domain … --email …` (owner-confirmed like `hub users role`), with `--json` and stable exit codes. Update `skills/hub/SKILL.md`.

**S2c: web** (`features/admin`, one use case, pure views, all strings via i18n keys)
- Settings → Hub → **Org** (admins; route `/settings/org`, key `g r` to be checked against the shortcut map): name field, two chip lists (domains, emails), env-locked state, the "N people no longer match" notice, error texts for the guard codes. Optimistic only through the event stream (`org.*` events in the stream, ADR-0018).
- Org name on the login page (with the who-may-join line), in the sidebar header and in the settings title; fall back to the current wording when unnamed.
- Playwright: edit and save, env-locked read-only, non-admin has no tab. Pure Vitest for the view model.

**Docs:** README/`deploy/README.md` (`HUB_ORG_NAME`, "the list is editable in the web unless env sets it"), `docs/ROADMAP.md`, `docs/design/onboarding.md` S2 status, API changelog entry.

## Consequences
- Admins change who may join in the web, without a restart. Env installs (Kubernetes, `init`) behave as before, and the screen explains why it is read-only.
- Two sources of truth need a visible `source`; "env wins" can surprise an admin who edits the DB list while env is set, hence the 409 and the read-only state instead of a silent ignore.
- The allow-list is now data in the event log (emails, not secrets). Admin-only audit, no redaction needed.
- No master key, no encrypted store and no Google credentials move in this ADR; S4 owns those.
- ADR-0011 stays as written; its status gains "Amended by ADR-0035" and its README row is updated.

## Decisions the owner is asked to make
1. Accept the DB + env split with **env wins per setting** (not merge, not DB wins)? (decision 3)
2. **Removed domain = next sign-in refused only**, with a visible count and the existing deactivate, not auto-deactivation? (decision 8)
3. **Lock-out guard** (never empty outside dev, never lock out yourself)? (decision 6)
4. **Public `get_org` shows the name and allowed domains** (emails never)? Or name only? (decision 9)
5. New env variable **`HUB_ORG_NAME`** (env wins for the name too)? Or the name DB-only? (decision 3)
6. Fresh hub keeps requiring env for the first boot until S4? (decision 4)
