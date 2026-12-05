# ADR-0036: Invite links and the join page (amends ADR-0011 and ADR-0012)

- **Status:** Proposed (the owner decides; nothing is built until this is Accepted)
- **Date:** 2026-12-05
- **Design ids:** —
- **Amends:** [ADR-0011](0011-authentication-google-and-dev-mode.md) (who may join), [ADR-0012](0012-secrets-blocked-at-api.md) (a second kind of secret the hub stores). Builds on [ADR-0035](0035-org-name-and-web-editable-allow-list.md) (proposed, the allow-list). Refs #262, #211 (`docs/design/onboarding.md` §3.8, decision 3b).

## Context
Today only the allow-list (domains, emails) admits someone. An admin cannot bring in a person outside the list without
editing it, and there is no join page that says what to do. The owner took onboarding decision 3b: **allow-list plus
invite links**, per link an expiry, a role and single or multi use. An invite link is a **bearer secret**: whoever holds it
can try to join. Sign-in still goes through the provider (ADR-0011); the link never replaces it, it only decides whether the
person who signed in may be admitted. This ADR covers slice S3 of #211 only (not the `/setup` wizard or stored Google credentials, S4).

## Decision
1. **An invite is a small aggregate** (`invite`, one stream per invite) in the identity module. Fields: `id` (`inv_…`, UUIDv7),
   `role` (`member` or `admin`; decision 5), `expires_at` (required), `max_uses` (1 = single use; N; or unlimited = 0, bounded by expiry),
   `uses`, `note` (a free label the admin sees, e.g. "Bob, contractor"; secret-guarded like any text), `created_by`, `revoked_at`.
2. **The secret.** `create_invite` generates 32 random bytes from `crypto/rand` and returns the link once:
   `{public_url}/join#<token>` with the token as a base64url string with prefix `hubinv_`. The token is in the URL **fragment**
   so it is not sent to the server by a plain page load, not written to access logs or `Referer`; the join page reads it in JS and
   sends it in a request body.
3. **Stored hashed, shown once, never logged** (extends ADR-0012; same treatment as tokens). The store keeps `sha256(token)` and an
   `id`; the token itself is never written to the event store, projections, logs, audit entries or error messages. `create_invite`'s
   response is the only place it appears (marked `x-secret-response`; the response is excluded from idempotent replay storage: a
   replay returns the invite without the link, with a hint to revoke and create a new one). `list_invites` shows the `id`, a short
   non-secret prefix of the hash (to tell links apart), role, expiry, uses, state and note. A lost link is revoked and recreated, never
   recovered. The secret guard also rejects a `hubinv_` token pasted into any message (new rule, 422 `secret_detected`).
   Events carry the hash prefix, never the token: `invite.created {invite_id, role, expires_at, max_uses, note}`, `invite.accepted {invite_id, person_id}`,
   `invite.revoked {invite_id}`, `invite.expired` is derived at read time (no event).
4. **Who may create, list and revoke:** admins, with a **person token** only. The operations are person-only in the spec with no
   `x-session-scope` (ADR-0027, ADR-0034): agent tokens, runner tokens and session tokens get 403, even an admin's own agent.
   An agent can never mint a way into the hub. `hub invite create/list/revoke` is therefore for the admin's own login and
   confirms like `hub users role`.
5. **Role.** `member` by default. `admin` is allowed but the create dialog and CLI require an explicit flag, and the audit entry says so.
   Recommendation: allow it (the first admin is a person and promotion exists; forcing a second step adds nothing). The owner decides.
6. **Expiry and uses.** Expiry is required: default 7 days, maximum 30 days (a setting later). Use counts are decided on the server inside
   the write path under the advisory lock, so two people cannot both take the last use. An invite that is expired, revoked or used up
   is refused with one answer (`invite_invalid`, 410) that does not say which, so a stranger learns nothing about it.
7. **`accept_invite`** (public, no auth, `POST /v1/invites/accept`, body `{token}`) only **checks and returns what the join page shows**
   (hub name, role) and stores nothing. Admission happens at **sign-in**: the join page passes the token through the login
   (a short-lived, `HttpOnly`, same-site cookie set by `accept_invite`, not the token in the OAuth state), and `SignIn` consumes it
   atomically: the identity from the provider is verified (email, `hd`), then, if the allow-list does not already admit the
   person, a valid invite does. Using the invite appends `invite.accepted` and the person's creation in one transaction. A person who
   already exists signs in normally and does **not** consume a use. (So the public operation is a validation + cookie step; the
   consumption is in `SignIn`. The operation name stays `accept_invite` for the one vocabulary, onboarding §3.7.)
8. **Interaction with the allow-list** (the owner decides; options):
   - **A. An invite admits someone outside the allow-list, for that person only, once (recommended).** The person is created with
     the invite's role. Later sign-ins are as for any member (they are an existing person, so the list is not re-checked for them;
     ADR-0035 item 8: the list gates sign-in of new people, deactivation is the tool for removal). Revoking the invite after use does
     not remove the person. Simple and matches Slack/GitHub.
   - **B. An invite adds the person's email to the allow-list.** Visible in the list and sign-in keeps working after deactivation
     and reactivation, but it mixes two mechanisms and the list grows with one-off guests.
   - **C. An invite only works for people the allow-list already admits** (a join page for domain members). Useless for the case
     that motivated invites.
   - **Env allow-list (ADR-0035) does not block invites.** It controls the list, not the invites. An operator who wants to forbid invites
     sets `HUB_INVITES=off` (new, default on); then `create_invite` is 409 `invites_disabled`. Recommendation: include the switch.
   - **Dev mode:** invites work but are pointless (anyone may join); the screen says so.
9. **Provider checks stay.** The signed-in email must be verified by the provider. A **per-invite email restriction** is not in
   this slice (a field `email` could pin an invite to one address; recommended as a later addition, not now).
10. **Abuse limits.** `accept_invite` and the sign-in path that consumes an invite are rate limited **per client IP** (the in-memory
    token bucket from #95, generalised: 10 per minute, burst 5, `RateLimit-*` headers, 429) and globally (a failure counter that adds
    delay after 20 invalid tokens a minute). Tokens have 256 bits, so guessing is impractical; the limits stop log spam and hash-lookup
    load. The lookup compares hashes with a constant-time compare. One replica assumed, as with the existing limiter (#29).
11. **Audit.** `invite.created`, `invite.revoked` and `invite.accepted` are added to the admin audit log's audited types (#294,
    `list_audit_log`, `hub admin audit`, Settings → Hub → Audit log): actor and credential type (ADR-0027), invite id, role, hash
    prefix, note, person admitted. Never the token.
12. **Revoking** is immediate and idempotent (`invite.revoked` once). Deactivating the admin who created an invite does not revoke it.
    Revoking never touches people who already joined with it.
13. **The join page** (`/join`, public, outside the app shell): reads the fragment, calls `accept_invite`; valid: "{hub name}: you are invited
    to join as {role}", a **Sign in with Google** button (and dev login in dev mode); invalid: one neutral message ("This invite is not valid
    any more. Ask an admin for a new one."). The token is removed from the address bar after reading (`history.replaceState`), and the page
    sets `Referrer-Policy: no-referrer`. After sign-in the person lands on the get-started checklist (S1).
14. **Vocabulary.** **Invite** (the link), **join page**, **accept** (sign in through a valid invite). GLOSSARY.md gets **Invite**; "join policy"
    stays unnamed (it is the allow-list plus invites).

## The build, in slices (after the owner says yes)
Each slice is usable end to end (ADR-0022). Spec first (ADR-0016); `operationId` = Go command = web command.

**S3a: server and API**
- Spec: `create_invite` (admin, person-only, `Idempotency-Key`; response carries the link once), `list_invites` (admin, cursor), `revoke_invite`
  (admin, person-only), `accept_invite` (public, rate limited), with examples; the `hubinv_` secret-guard rule.
- Domain: `Invite` aggregate (create, accept, revoke; use-count, expiry, revoked), given/when/then tests including the last-use race and the
  single `invite_invalid` answer. Store: `invites` projection (hash unique index), migration. App: `SignIn` consumes a valid invite atomically
  (option A of 8). Config: `HUB_INVITES`. Rate limiter for the public paths. Audit types added.
- Integration (real Postgres): a person outside the list joins once; second use of a single-use invite fails; expired/revoked/used-up give the same body;
  existing person does not use a use; agent, runner and session tokens get 403; link never in events, projections, logs or the replayed response;
  concurrent accepts on the last use; rate limit 429.

**S3b: CLI**: `hub invite create --role --expires --uses --note` (prints the link once, a warning that it is a secret),
`hub invite list`, `hub invite revoke <id>`; `--json`, stable exit codes; update `skills/hub/SKILL.md` (agents must not ask for invites).

**S3c: web**: Settings → Hub → **Members** (#283): People and **Invites** sections (create dialog with role, expiry, uses and note; the link shown
once with a copy button and a warning; list with state; revoke with confirm; empty state `admin.invites.empty`); the `/join` page; all strings via i18n.
Playwright: create, copy, join as a new person, revoked link, non-admin sees no Invites. Vitest for the view model.

**Docs:** README / `deploy/README.md` (`HUB_INVITES`), GLOSSARY, `docs/ROADMAP.md`, `docs/design/onboarding.md` S3 status, API changelog.

## Consequences
- Admins bring in people outside the domain without editing config, and no email is needed to be known in advance.
- The hub stores a second kind of credential, hashed and shown once; a leaked link works until it expires, is used up or revoked. Short
  default expiry and single-use are the mitigation; the admin sees uses in the list.
- Public endpoints now exist that take a secret: rate limited, with a uniform failure answer.
- A pasted link in a channel is a leak the guard catches by prefix; it still does not stop someone copying it elsewhere.
- ADR-0011 and ADR-0012 stay as written; their status lines point here.

## Decisions the owner is asked to make
1. **Option A** (an invite admits the person once, outside the list; later sign-ins as any member) rather than B (adds to the list) or C (list members only)? (item 8)
2. May an invite carry the **`admin` role**, with an explicit flag? Or `member` only? (item 5) Recommendation: allow.
3. **Expiry required**, default 7 days, max 30; use counts single, N or unlimited? (item 6) Recommendation: yes; unlimited only with expiry.
4. **Token in the URL fragment**, hashed at rest, link shown once and never recoverable? (items 2, 3)
5. **Admins with a person token only**; never agents or session tokens? (item 4)
6. `HUB_INVITES=off` switch for operators? (item 8) Recommendation: yes.
7. Rate limits as in item 10 (per IP, in memory, one replica) acceptable for now?
8. A per-invite **email pin** later, not in S3? (item 9)
