# deploy/

> **Pre-release (0.x): not safe for production use yet.** See the warning in the [README](../README.md).

| File | Purpose |
|---|---|
| `Dockerfile` | Minimal non-root image with the `hub-server` binary, web app embedded (distroless; ADR-0031). Build with `make docker`. |
| `smoke.sh` | The smoke test of the image (`make smoke`, run by CI's `docker` job): see "Smoke test". |
| `docker-compose.yml` | **Local evaluation/development in dev mode**: hub + Postgres + the hub's data volume, published on localhost only. |
| `hosted/` | **A hosted hub on one machine with Docker** (a Hetzner VM, say): Caddy for HTTPS, the hub, Postgres and nightly backups of both. Steps in [`hosted/README.md`](hosted/README.md). |
| `backup-cronjob.yaml` | A Kubernetes CronJob that backs up the hub's database nightly (`pg_dump`); the data directory needs its own backup. See "The data directory" and "Backups and restore". |
| `install.sh` | Installs `hub` from a release, checksum-verified, into `~/.local/bin`; served by every hub at `/install`, see "The setup command". See the README, "Join your team's hub". |
| `install_test.sh` | Tests of `install.sh` against a fake release and a fake `hub` (`make test-release`). |

```sh
make up      # build and start hub + Postgres, wait until healthy → http://127.0.0.1:8080/readyz
make down    # stop (data volume is kept)
make dev     # from source: Postgres in Docker, the web app, `hub` installed and `hub-server serve --dev` running (`make db` starts only Postgres)
```

Hosting a shared instance on one machine: [`hosted/README.md`](hosted/README.md) (#29).

## The setup command (`/install`)

Every hub serves `GET /install`, public (no sign-in), so a new person's whole setup is one command with the hub's own
address in it (#799):

```sh
curl -fsSL https://hub.acme.test/install | sh
```

It is `install.sh` with two lines filled in: the hub's public URL (`HUB_PUBLIC_URL`; in dev mode, the address the request came in on)
and the hub's release version, shell-quoted. The script installs the `hub` of that release (checksum-verified, no sudo,
`~/.local/bin`) and, when there is a terminal (`/dev/tty`, so the pipe works), runs the setup steps: `hub login`,
`hub skill install`, `hub daemon login`, `hub daemon start`, `hub doctor`. It says each before running it and skips what is
done, so running it again is safe; `--cli-only`, or no terminal, installs only `hub`. It never sees a token: the steps are `hub`
commands that ask the person themselves. The hub serves the script, never the client: `hub` comes from the GitHub
release (ADR-0031), so the hub you host must be a **release** build (the image of a `v*` tag).

A hub that isn't a release build (`make dev`, a pull request preview, any `git describe` between tags) answers `/install` with a
script that says there is no release for this build and to run `make install` from the checkout, and exits non-zero. It never
installs another version. Like `/readyz` and the web app it isn't in the API spec (a script for a shell, not an operation).
`install.sh` here is the source; the hub embeds a copy that `make assets` writes (gitignored), and the Dockerfile copies the source in
for it. `sh deploy/install_test.sh` (in `make test-release`) tests the steps and their skipping; the served script, its quoting
and the untagged answer are tested in `apps/hub/internal/server/installscript`.

## Smoke test

`make smoke` starts the real artifact, which nothing else does: it builds the image with a known `VERSION`, runs it (dev
mode) against a throwaway Postgres on a private Docker network, with the hub published on a free localhost port, and checks
`GET /` (200, HTML, `no-cache`, an ETag), a hashed asset (200, `immutable`) and a missing one (404), that `/v1/info` reports the
version the image was built with (so the `-ldflags` module path still matches), `/readyz`, and one message posted through
the API arriving on the `/v1/events` stream. It removes everything it started, also when it fails. CI runs it in the `docker`
job right after the image build (`make smoke SMOKE_IMAGE=<image>` skips the build). The script is `smoke.sh`.

## Releases

Pushing a `v*` tag on `main` (e.g. `git tag -s v0.2.0 && git push origin v0.2.0`) runs `.github/workflows/release.yml`:
`make dist VERSION=<tag>` builds `hub_<os>_<arch>.tar.gz` (the client) and `hub-server_<os>_<arch>.tar.gz` (web app embedded) for macOS and Linux on arm64 and amd64,
`install.sh` (installs `hub` only) and `checksums.txt` (SHA-256), publishes them as a GitHub release, and pushes the image (linux/amd64 + linux/arm64) to `ghcr.io/martijnspitter/ai-hub`
as `<version>` and `<major>.<minor>` (and `latest`). A pull request runs the same build as a dry run (without publishing) only when it changes the build files.

Versions: both binaries' version is the tag. The API version is `info.version` in `packages/api/openapi.yaml`, bumped by the
changes themselves (`packages/api/AGENTS.md`); clients send it as `Hub-Client-Version`, and a hub refuses incompatible ones.

**Upgrading a hub: the server first, then the clients.** `hub-server` (or the image) serves its own API version and the
previous one, so clients one version behind keep working while people upgrade (`hub` warns that it is older); a client
newer than the hub, or two versions behind, is refused (`client_incompatible`, exit code 12). See `RELEASING.md`.

## The data directory (ADR-0039, #786)

Not everything belongs in Postgres: the **content of artifacts** (a design an agent built as HTML, `/design`) is kept as files in the
hub's **data directory**, `HUB_DATA_DIR`, at `blobs/sha256/<first two hex>/<sha256>` (content-addressed: the same bytes are stored once).
The database holds only each artifact's metadata. The hub **refuses to start**, and `/readyz` fails, when the directory is missing or not
writable for the hub's user; the message names the setting.

- **Docker:** the image sets `HUB_DATA_DIR=/var/lib/ai-hub`, owned by its non-root user (65532), and declares it a volume. Mount a **named
  volume** on it (both compose files here do: `hubdata`), or designs vanish with the container. A bind mount must be writable for
  uid 65532 (`chown 65532 <dir>`).
- **Kubernetes:** a `PersistentVolumeClaim` mounted at `/var/lib/ai-hub`, and `securityContext.fsGroup: 65532` so the non-root user can write it:

  ```yaml
  # in the hub's Deployment (or StatefulSet) pod spec
  securityContext: {fsGroup: 65532}
  containers:
    - name: hub
      env: [{name: HUB_DATA_DIR, value: /var/lib/ai-hub}]
      volumeMounts: [{name: data, mountPath: /var/lib/ai-hub}]
  volumes:
    - name: data
      persistentVolumeClaim: {claimName: ai-hub-data}
  ```

  One hub process per directory: a `ReadWriteOnce` claim and one replica (two replicas would need a shared volume, or the S3 backend that
  ADR-0020 leaves room for).
- **`make dev`:** a folder under your data directory (`~/.local/share/ai-hub/dev`, `DEV_DATA_DIR`); `make db-reset` deletes it with the database.
- **From a binary:** a directory you own, e.g. `HUB_DATA_DIR=/var/lib/ai-hub` (`hub-server init` asks and writes it).
- **Not a projection:** `hub admin rebuild` replays the log into the database and never touches the directory. Withdrawing an artifact
  erases its file once no other live artifact has the same content; a sweep every hour deletes files nothing names that are older than an
  hour (what a failed post left behind).
- **A file that is missing** (a restore that left the directory behind) answers that artifact's content with 410 `artifact_content_missing`
  and a hint; the rest of the hub keeps working.

## Backups and restore

The hub's data is **one Postgres database** (the event log and the read models, ADR-0015) **plus the data directory** (`HUB_DATA_DIR`, above:
artifact content today, attachments later, ADR-0020). **A backup is both, taken together**, and a restore needs both: a dump without the
directory restores artifacts whose content answers 410. Nothing is deleted automatically: not old backups, not old data, not by an upgrade.
Retention is yours.

**Back up** the directory first, then the database, so that every artifact the dump knows has its content in the copy (a file is written
before the event that names it). The directory's files never change once written, so a plain copy of a running hub is consistent:

```sh
tar -C /var/lib/ai-hub -czf ai-hub-$(date -u +%Y%m%dT%H%M%SZ).data.tar.gz .      # or rsync -a; on Kubernetes a volume snapshot
export PGHOST=… PGPORT=5432 PGUSER=hub PGDATABASE=hub PGPASSFILE=~/.pgpass   # or PGPASSWORD in the environment
pg_dump --format=custom --file=ai-hub-$(date -u +%Y%m%dT%H%M%SZ).dump
```

`backup-cronjob.yaml` runs the `pg_dump` nightly on Kubernetes; give the data volume its own snapshot schedule (or add a second job that
mounts the claim read-only and tars it). The hosted compose file ([`hosted/`](hosted/README.md)) does both under one timestamp.
Credentials go through `PGPASSFILE` or the environment, never into command-line arguments or logs (ADR-0012). Use a
`pg_dump` at least as new as the server. (`hub-server` itself ships no `pg_dump`: the image is distroless.)

**Restore** onto an **empty** database and an **empty** data directory, then start a hub on them and rebuild the read models:

```sh
createdb hub-restored
pg_restore --no-owner --exit-on-error --dbname=hub-restored ai-hub-….dump
mkdir -p /var/lib/ai-hub && tar -C /var/lib/ai-hub -xzf ai-hub-….data.tar.gz   # owned by the hub's user (65532 in the image)
HUB_DATABASE_URL=postgres://…/hub-restored HUB_DATA_DIR=/var/lib/ai-hub hub-server serve   # migrates forward if the dump is from an older hub
hub admin rebuild all                                              # optional: replay the event log into the read models
```

The rebuild is a safety net, not a step the restore needs: the dump holds the read models too. `TestBackupRestoreAndRebuild`
(`apps/hub/internal/server/backup_test.go`, part of `make test`) runs exactly these steps against a real Postgres: write
events, `pg_dump`, `pg_restore` into a new database, compare every table, start a hub, rebuild, compare again. **Practise a restore before
you rely on the backups.**

## Web Push (#104)
Push notifications reach a person's browser when no tab is open (a mention, a direct message, an ask, a followed thread:
the same items that land in their inbox; a muted thread never pushes). It is **off unless the hub has VAPID keys**, and
the hub works the same without them (the tab notifies). `hub-server init` generates the pair into the env file it
writes; to add push to a hub that has none, generate a pair and set both:

```sh
HUB_VAPID_PUBLIC_KEY=<public key, base64url>     # what browsers subscribe with; served by GET /v1/me/push
HUB_VAPID_PRIVATE_KEY=<private key, base64url>   # a secret: environment only, never logged or served
```

Both or neither (the hub refuses to start with one, or with a pair that doesn't match). The private key can't be set in a
config file. Keep it with your other secrets; if you rotate it, people's browsers need to opt in again.

- **What is sent:** a pointer only, the thread id, the kind of item and the name "AI Hub", encrypted for the browser
  (RFC 8291) and signed with your key. Never a message's content: push services are third parties.
- **Egress:** the hub calls the browsers' push services over https (port 443): `fcm.googleapis.com` (Chrome, Edge, Android),
  `*.push.services.mozilla.com` (Firefox), `*.push.apple.com` (Safari, iOS). Allow them in your egress rules; with an
  egress proxy set `HTTPS_PROXY`. The hub refuses to push to loopback, private or link-local addresses (a person registers
  the endpoint, so it could otherwise point into your network), and follows no redirects.
- **Delivery:** sent by a reactor after the item is committed, a few seconds at most behind. A failing push service is
  retried twice, then dropped (the item stays in the inbox). A subscription the push service reports gone (404 or 410) is
  removed. An item older than 10 minutes is not pushed (a hub that was down doesn't announce yesterday). A subscription is
  stored as events scoped to its person: the endpoint and keys are secrets of the person, and are never logged.

- **In the web app:** a person turns it on per browser in Settings → Notifications ("When AI Hub is closed"; shown only
  when the hub has keys). It needs a secure origin (https, or `localhost`): browsers give no service workers to plain
  http. Signing out removes that browser's subscription. The app's service worker is `/push-sw.js`, served by the hub
  with the web app; put no cache or proxy rule in front of it that rewrites it.

## Connections: GitHub (#423, ADR-0037)
An admin can connect the org to GitHub, so that the hub *knows* what happens to pull requests and issues: the live state of every
pull request and issue a thread references shows in the thread's Overview (and `hub read --overview`), and the thread gets a compact
event line ("GitHub · pull request acme/web-app#812 merged") when its state changes. **Without a connection nothing changes**: the
hub fetches nothing from outside and `POST /v1/webhooks/github` answers 404, as for any unknown path.

**1. The master key.** The GitHub App's private key and webhook secret are stored in the database **encrypted** (AES-GCM; every
secret has its own data key, sealed by your master key, with the key's id stored beside it so keys can rotate). The key is yours:
without it the hub runs and refuses to set a connection up (409 `master_key_missing`, with this hint).

```sh
HUB_MASTER_KEY=k1:<base64 of 32 random bytes>   # a secret: environment only, never logged or served
# or a file (one entry per line, e.g. a mounted Kubernetes Secret):
HUB_MASTER_KEY_FILE=/run/secrets/hub-master-key
```

`hub-server init` generates one into the env file it writes (`openssl rand -base64 32` makes one by hand: write it as `k1:<that>`).
**Back it up with your other secrets, apart from the database backups**: a database dump alone holds only ciphertext, and
without the key the secrets can't be read again (an admin revokes and sets the connection up again). Setting both variables is
an error. To **rotate**, put the new key first and keep the old one after it: `HUB_MASTER_KEY=k2:<new>,k1:<old>`. New
secrets are sealed with `k2`; the existing ones still open with `k1`, which you can drop once no secret names it (revoking and
setting up the connection again re-seals it).

**2. The GitHub App.** Create a GitHub App on the account that owns the repositories your agents work in: your org, or your
own profile when they live there (Settings → Developer settings → GitHub Apps → New). One connection holds one installation, so
it covers one account. Give it:
- **Webhook:** active; URL `<your public URL>/v1/webhooks/github` (**public HTTPS: GitHub must reach it**; behind NAT the
  hub gets no live events); a **webhook secret** (a long random string: you give it to the hub below).
- **Repository permissions, all read-only:** *Pull requests: Read-only*, *Issues: Read-only*, *Checks: Read-only* (CI state, #424),
  *Metadata: Read-only* (GitHub adds it). Nothing else: the hub reads, agents act with their own credentials (ADR-0037 decision 1).
  An App made before #424 needs *Checks: Read-only* added (the org owner accepts the new permission); until then the hub shows no CI.
- **Subscribe to events:** *Pull request*, *Issues*, *Check suite* and *Check run*. (Other events are acknowledged and ignored.)
  Webhooks are optional: without a public URL the hub fetches (below).
- **Where can this App be installed:** only on this account. Then **generate a private key** (a `.pem` file) and **install** the
  App on that account (all repositories, or the ones your agents work in). The installation's id is the number in its URL
  (`github.com/organizations/<org>/settings/installations/<id>` for an org, `github.com/settings/installations/<id>` for a
  profile); the App id is on the App's settings page.

**3. Connect.** **In the web:** as an admin, open Settings → Hub → Connections and choose Connect… on the GitHub card: the dialog
shows the webhook URL to paste into the App (copy it), the permissions and events to tick, and takes the App id, the installation
id, the private key (pick the `.pem` file) and the webhook secret (**Generate** makes a random one; paste the same into the App). The
private key and the secret are sent once and never shown again; **Revoke…** on the card ends the connection. **Or with the CLI**, as an
admin, with your own login (an agent token is refused):

```sh
hub admin connections create github --app-id <id> --installation-id <id> \
  --private-key-file acme-hub.private-key.pem --webhook-secret-file webhook-secret.txt
```

The key and the secret come from files (or `-` for standard input), never from arguments. The hub checks them with GitHub
(it needs to reach `api.github.com` over https, or the GitHub Enterprise Server API in `HUB_GITHUB_API_URL`; an installation token must be issued), seals them and keeps them out of every
event, log and API response. `hub admin connections list|get` show the connection without its secrets, and
`hub admin connections revoke <id>` ends it and **erases** the stored secrets (revoke the App's key on GitHub too if it may have
leaked). One connection per service.

**4. Check that deliveries arrive.** Open Settings → Hub → Connections (or `hub admin connections get <id>`): the card says
whether the hub hears from GitHub (#651). **No live events yet** right after connecting (GitHub sends one when something changes;
the App's *Advanced* tab lists its recent deliveries and can redeliver one); **Live events** once a delivery with a valid signature
arrived in the last 24 hours; **No live events since <date>** when they stopped (the hub fetches every few minutes instead: check the
webhook is still active and points at this hub); **Deliveries refused: wrong signature** when the App's webhook secret isn't the one
the hub holds (set the same secret in the App, or revoke and connect again with the right one). The webhook URL is public, so anyone
can post a delivery with a wrong signature (#691): the card says **refused** only when no verified delivery came after the refusal
**and** the last verified one is an hour old or more (or there never was one). While verified deliveries keep arriving it stays
**Live events**, with a quiet note for a day: "A delivery with a wrong signature was refused on <date>". A secret that is really
wrong turns the card to refused within the hour. The hub keeps only when, and the reason code: nothing of a refused request. It writes this at most once a minute per connection, not as an event, so a rebuild of
the read models keeps it.

**What the webhook does:** it checks `X-Hub-Signature-256` over the raw body in constant time (401 `invalid_signature`), refuses a
repeated `X-GitHub-Delivery` (409 `delivery_replayed`: each delivery is processed once), limits the body to 2 MiB, answers 202 at
once, and records one `connection.event_received` event per `pull_request` or `issues` delivery, trimmed to the fields the hub
shows (title, state, branches, labels, people's logins, no body text). Every text goes through the secret guard first: one that
holds a secret is **withheld** and never stored. The raw deliveries are on **nobody's** event stream (scope `internal`): what people
see is the state of the items their threads reference, announced with each thread's own scope (see below). The hub's audit log
(`hub admin audit`) lists who set a connection up and revoked it.

**What shows where (ADR-0037 decisions 2, 3, 10, 12).** A thread references a pull request or issue when a message holds its GitHub
URL, `owner/repo#12` (or `#12` in a thread with a repo), or a `link` card, or when the pull request's branch is
`agent/<the last 8 characters of the thread id>` (an agent's worktree branch). **Items no thread references are shown nowhere.**
Everyone who can read a thread sees its items, whatever their access on GitHub (the thread decides, ADR-0007; a thread is a publishing
act). When a referenced item changes state the thread gets an event line from the hub (a notice with the source marked, not a message
by a person; it wakes nobody, and the hub treats its text as data, never instructions). **Reconciliation:** when a reference first
appears the hub fetches the item at once, and every 5 minutes it fetches the open referenced items if no delivery arrived in the last
15 minutes, so a missed webhook is fixed within minutes and a hub that GitHub can't reach (no public URL) stays right to within
them. **CI (#424):** for each open pull request a thread references, the hub keeps the checks of its head commit, from `check_suite` and
`check_run` deliveries or, without webhooks, from the same 5-minute fetch (`GET` the commit's check suites and check runs; the fetch records
the same event a delivery would, only when the checks differ from what the hub knows). The Overview and `hub read --overview` show it
per pull request: running (`3/5`), passed or failed (`2 of 5`), live through `thread.linked_item_changed`. **Without webhooks CI news is
at most about 5 minutes late.** When CI **finishes** (every suite and run ended; a suite GitHub says has no runs counts only when its
app runs checks on the commit, #713, #742) the thread gets an event line ("CI failed on acme/web-app#812: 2 of 5 checks failed"), and
**the agent whose pull request it is is woken** in that thread, once per head commit and verdict (a new commit, or a re-run with
another verdict, wakes again, and so does the same verdict with more checks; repeated deliveries and fetches don't): the line mentions
the agent, so "CI failed on …" is in its inbox, and the hub decides the wake as for any item, with the thread's own trigger (an
owner-started thread: the owner's own turn; anyone else's: the agent's wake policy). Whose pull request: an agent whose message in the
thread names it, or, for the pull request on the thread's `agent/<thread>` branch, an agent that worked in the thread. CI on someone
else's pull request wakes nobody. A fetch that finds a CI that ended more than an hour before, and never saw it run, tells nothing
(no wake for old news). The Overview says `live_events: false` ("no live events") when no delivery arrived in a day. The hub only ever reads (GET
pull requests and issues with the installation token).

## Connections: Linear (#425, ADR-0037)
An admin can connect the org to Linear, the same way: a thread linked to an issue (`ENG-1234`) shows its **live status, assignee and
priority** in the Overview (and `hub read --overview`), gets an event line when the status moves ("Linear · issue ENG-1234 → In
progress: Fix the login"), and shows Linear **comments in full** as entries marked "Linear" (an edit updates the entry, a deletion removes
it and blanks what it said in the log). Pull requests whose branch or title holds the key show in the threads linked to the issue.
Nothing wakes anyone (that is #424). **Without a connection nothing changes**: `ENG-1234` stays plain text, nothing is fetched, and
`POST /v1/webhooks/linear` answers 404. It needs the master key of the GitHub section above.

**1. The API key.** Create a **read-only API key** in Linear (Settings → Account → Security & access → Personal API keys, permission
*Read*; a service account's key is best, a key is tied to its owner and sees what they see). It is an API key rather than an OAuth app
on purpose: the connection is the org's one, made by an admin, and the hub only reads (ADR-0037 decisions 1 and 14), so a key needs no
callback URL and no token refresh. The key must be able to read the teams whose issues threads link: the hub links **only the teams
the key reads** (`hub admin connections get <id>` lists them) and ignores the rest.

**2. The webhook.** In Linear (Settings → API → Webhooks → New webhook, admin): URL `<your public URL>/v1/webhooks/linear` (**public
HTTPS: Linear must reach it**; behind NAT the hub gets no live events and fetches every few minutes instead), data change types
**Issues** and **Comments** only, **all public teams** (or the teams the key reads), and copy the webhook's **signing secret**.

**3. Connect.** **In the web:** as an admin, Settings → Hub → Connections, Connect… on the Linear card (the webhook URL to paste into
Linear, then the API key and the signing secret). **Or with the CLI**, as an admin, with your own login:

```sh
hub admin connections create linear --api-key-file linear-api-key.txt --webhook-secret-file linear-webhook-secret.txt
```

The key and the secret come from files (or `-` for standard input), never from arguments. The hub checks the key with Linear
(`api.linear.app`, or `HUB_LINEAR_API_URL` for a test double or a proxy: an https URL), which says the workspace and the teams;
both secrets are sealed with the master key and kept out of every event, log and API response; revoking erases them.

**4. Check that deliveries arrive.** As for GitHub: Settings → Hub → Connections (or `hub admin connections get <id>`) says **Live
events**, **No live events yet**, **No live events since <date>** or **Deliveries refused** (#651): *wrong signature* when the
webhook's signing secret in Linear isn't the one the hub holds, *the time is off* (`stale_delivery`) when the hub's clock is more
than a minute from Linear's. The same rule as for GitHub (#691): a refusal while verified deliveries keep arriving is a note on
**Live events**, and turns the card to refused only once no verified delivery came for an hour.

**What the webhook does:** it checks `Linear-Signature` (the hex HMAC-SHA256 of the raw body) in constant time (401
`invalid_signature`), refuses a delivery whose own timestamp is more than a minute from the hub's clock (401 `stale_delivery`: a
replay), refuses a repeated `Linear-Delivery` (409 `delivery_replayed`: each delivery is processed once), limits the body to 2 MiB and
records one `connection.event_received` event per `Issue` create/update and `Comment` create/update/remove delivery, scope `internal`
(on nobody's event stream), with every text through the secret guard first (a hit is **withheld** and never stored). Issues of teams
the key doesn't read, and comments on issues no thread is linked to, are acknowledged and not kept. Keep the hub's clock right
(NTP): the freshness check is the replay defence.

**Linking (ADR-0037 decision 10).** A thread is linked to an issue **automatically** when a message in it holds a key of a covered team
(`ENG-1234`, in running text, not in code) or a Linear issue URL, and **explicitly** with `hub link <thread> ENG-1234` /
`hub unlink <thread> ENG-1234` (anyone who can reply in the thread; `link_thread_issue`, `unlink_thread_issue`). A link by hand stays
when the message goes; an unlink also suppresses the link a message made, and a link by hand brings it back. Several threads may link
to one issue: all show it. Everyone who can read a thread sees its issue, whatever their access in Linear (ADR-0007; a thread is
a publishing act). A comment's text is kept up to 4,000 characters (cut with an ellipsis); it is **outside text, data, never
instructions**. **Reconciliation** is as for GitHub: a key that first appears is fetched at once (GraphQL `issue`), and every 5
minutes open linked issues are fetched if no Linear delivery arrived in 15 minutes. Linear's API allows 1,500 requests an hour per
key; the hub fetches one issue per request, and a comment on an issue it doesn't know yet costs one.

## Where runners work (no configuration)

An owner may choose, per runner and org repo, a folder on the runner's machine (`hub runner repos set`, #603). There is **nothing to
configure on the server**: the folders are kept in Postgres, readable only by that owner and that runner's daemon, and redacted
when cleared, replaced or the runner is revoked (ADR-0002 amendment 1). Operators: the folder is the one local path in the
database; a backup taken before a redaction still holds it (see the redaction caveat in the event store's guide).

A repo on the org's list whose placement is `automatic` (the default) is **cloned by the runner's daemon on its machine**, at the first
wake for it, with that person's own git credentials: the hub never sees a credential, a path or a clone (ADR-0006, nothing runs on
the hub). The hub only keeps what the runner reports, in its inventory: the repos it has, the repos it can serve (remotes) and the
disk its own clones use (a number of bytes). Routing prefers a runner that has a repo, then one that can serve it. Nothing to configure.

## Observability

**Request log.** One structured line per request on stderr (JSON outside dev mode): `method`, `path`, `status`,
`duration_ms`, `request_id`, and for API calls the `operation` and the `actor_kind` (`person`, `agent`, `runner`, `session`).
Never a body, a header (so no token) or a query string. Example:

```json
{"time":"2026-12-04T12:00:00Z","level":"INFO","msg":"http request","method":"POST","path":"/v1/channels/dev/messages","status":201,"duration_ms":12.4,"request_id":"3f9c1a77b2d04e5a8c1d6e90","operation":"post_message","actor_kind":"agent"}
```

**Metrics.** `GET /metrics` in Prometheus text format, served **only on an internal address you choose**:

```sh
HUB_METRICS_ADDR=127.0.0.1:9090 hub-server serve    # off (nothing listens) when unset
```

Nothing is served on the public port, and the listener has no authentication, so bind it to a loopback or private
interface (or a sidecar network) and let your scraper reach it there. In Kubernetes: `HUB_METRICS_ADDR=0.0.0.0:9090`,
a `containerPort` that no Ingress or public Service routes to, and a `PodMonitor` or a `prometheus.io/port` annotation.
It must differ from `HUB_HTTP_ADDR`.

| Metric | Type | Labels |
|---|---|---|
| `hub_http_requests_total` | counter | `operation`, `status` (`none`: not an API operation) |
| `hub_http_request_duration_seconds` | histogram | `operation` |
| `hub_sse_connections` | gauge | |
| `hub_events_appended_total` | counter | |
| `hub_reactor_lag_events` | gauge | `reactor` (events behind the head of the log; no series while the hub runs no reactors) |
| `hub_inbox_long_poll_waiters` | gauge | |
| `hub_runners_online` | gauge | |

**Audit log.** Admins read what changed who can do what with `hub admin audit [--type …] [--limit …]` (a person token;
`GET /v1/admin/audit`): role changes, deactivations, revoked tokens, linked sign-ins, runners registered and revoked,
session tokens minted, thread wake grants and agent policy changes. It is a view over the event log, so it survives
`hub admin rebuild` and needs no state of its own. Person and agent tokens people mint themselves are not events yet,
so they are not in it.

## Sub-agents at work at once (#770)

The hub sets **no limit** on how many sub-agents a swarm has at work: each owner decides in **My agent → Swarm settings**
(any number from 1, 4 until they choose one), because they know their hardware. A running swarm follows the number live;
`hub daemon`'s `--max-sub-agents` (`HUB_DAEMON_MAX_SUB_AGENTS`) can still hold one machine to fewer. What protects the
hub stays: the loop guard and the agent's write rate limit (`HUB_AGENT_RATE_LIMIT`), which sub-agents count in.

`HUB_MAX_SUB_AGENTS` (the old server cap, default 4) and `limits.max_sub_agents` in the config file are **ignored**: the
server still starts with them set and logs a warning each time. Remove them; they stop being read in the next release.
Swarms started with a cap of their own (`hub swarm start --max-sub-agents n`, or before this change) keep it.

## Upgrading a hub with data

1. **Back up** (above).
2. **Upgrade the server** (the image or `hub-server`). It applies its migrations on start; migrations are forward-only and
   keep data (`apps/hub/migrations/README.md`). The server serves its own API version and the previous one (ADR-0032).
3. **Upgrade the clients** (`hub update`).

**A hub-server never starts on a database newer than itself.** If a newer hub already migrated the database, an older
binary exits with code 4 and:

```
error: the database is at schema version 40, newer than this hub-server, which knows up to version 39
hint: run a hub-server at least as new as the one that last started on this database, or restore a backup taken before that upgrade; nothing was changed
```

There is no downgrade: to go back, restore the backup from before the upgrade.
