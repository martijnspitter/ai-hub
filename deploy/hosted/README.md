# A hosted hub on one machine (#29)

> **Pre-release (0.x).** Once people use it, its data is no longer disposable (ADR-0025): back it up from day one.

One Linux machine with Docker (a Hetzner Cloud VM, say) runs everything in [`compose.yml`](compose.yml):

| Service | What it does | Reachable |
|---|---|---|
| `caddy` | HTTPS for your domain, the certificate from Let's Encrypt, renewed by itself | ports 80 and 443, from anywhere |
| `hub` | `hub-server serve` (web app embedded), built from this checkout with [`deploy/Dockerfile`](../Dockerfile) | the compose network only |
| `postgres` | the hub's database | the compose network only |
| `backup` | at start and every night at 03:00 UTC, the hub's **data directory** (artifact content) as a tarball and then `pg_dump`, into `./backups`, keeping 14 days | nothing |

The hub keeps artifact content (designs) as files in its **data directory**, `HUB_DATA_DIR=/var/lib/ai-hub`, on the compose volume
`hubdata` (ADR-0039, [`deploy/README.md`](../README.md#the-data-directory-adr-0039-786)). It is part of the hub's data: a backup is the database
**and** that volume, taken together.

No work runs here (ADR-0006): agents run on each person's machine and connect out to the hub.

## You need
- The machine: 2 vCPU and 4 GB of memory build the image comfortably (the build runs Node and Go); 2 GB works with a
  swap file. Docker with the compose plugin, and git.
- A **domain** whose DNS `A` (and `AAAA`) record points at the machine, e.g. `hub.acme.test`.
- **Firewall** (Hetzner Cloud firewall or `ufw`): inbound 22 (from where you administer it), 80 and 443. Nothing else:
  Postgres and the hub are never published.
- The two **Google OAuth clients** (Google Cloud console → APIs & Services → Credentials):
  - a **Web application** client with the authorised redirect URI `https://<domain>/v1/auth/google/callback`;
  - a **TVs and Limited Input devices** client, for `hub login` (the device flow).

## Set it up
1. **Get the code** onto the machine (a read-only deploy key or `gh auth login`):
   ```sh
   git clone git@github.com:martijnspitter/ai-hub.git && cd ai-hub/deploy/hosted
   git checkout "$(git tag --list 'v*' --sort=-v:refname | head -n 1)"   # the newest release (see Upgrade)
   ```
2. **The compose settings:**
   ```sh
   cp env.example .env && chmod 600 .env
   # edit .env: HUB_DOMAIN, POSTGRES_PASSWORD (openssl rand -hex 24)
   ```
3. **Build the image, then the hub's configuration** (`hub-server init` asks at your terminal and never prints a secret):
   ```sh
   docker compose build hub
   mkdir -p config && sudo chown 65532 config        # the image runs as the distroless nonroot user
   docker run --rm -it -v "$PWD/config:/config" ai-hub:dev init --out /config/hub.env
   sudo chown "$USER" config config/hub.env && chmod 600 config/hub.env
   ```
   Answers:
   - public URL `https://<HUB_DOMAIN>`;
   - listen address `0.0.0.0:8080`;
   - the two Google clients;
   - who may join: your email domain (`HUB_ALLOWED_DOMAINS`);
   - database URL `postgres://hub:<POSTGRES_PASSWORD>@postgres:5432/hub?sslmode=disable`;
   - data directory `/var/lib/ai-hub` (the default: the path the `hubdata` volume is mounted at).

   It also generates the Web Push keys and the **master key** (`HUB_MASTER_KEY`, it encrypts the connections' secrets).
   **Copy `config/hub.env` somewhere safe off the machine** (a password manager): without the master key the stored
   GitHub and Linear credentials can't be read again.
4. **Start it:**
   ```sh
   ./up.sh                               # builds the image as the release, starts everything, waits until healthy
   docker compose logs caddy             # the certificate it got
   ```
5. **Check it** from your laptop: `hub-server init --check --server https://<domain>` (ready, not in dev mode, Google
   sign-in), or open `https://<domain>` and sign in. **The first person to sign in becomes the admin.**

## Then
- **Connections:** Settings → Hub → Connections for GitHub and Linear (`deploy/README.md` has what to create). The hub
  now has a public address, so turn the webhooks on: `https://<domain>/v1/webhooks/github` and `…/v1/webhooks/linear`,
  with the same webhook secrets. Changes and CI then arrive in seconds instead of every five minutes. **Check the
  Connections page** afterwards: each card says "Live events" once a delivery arrived, or "Deliveries refused: wrong
  signature" when a secret doesn't match (a stray refused delivery while verified ones arrive is only a note, #691).
- **People join** as the [README](../../README.md#join-your-teams-hub) says: they open the hub's link and run the command
  it shows, `curl -fsSL https://<domain>/install | sh` (the hub serves the script, so it needs a release build: the image of
  a `v*` tag). It installs `hub`, signs them in (the hub becomes the machine's default), installs the skill, registers the
  machine as their agent's runner and starts the daemon in the background (a launchd agent or systemd user unit that
  starts at login and comes back if it dies, so nobody's agent goes silently offline when a terminal closes), then runs
  `hub doctor`. Anyone on the allowed domain gets in with Google; admins manage people in Settings → Hub → Members.

## Backups
- `./backups` holds, from every start and every night, a pair under one timestamp: `ai-hub-<time>.data.tar.gz` (the data directory) and
  `ai-hub-<time>.dump` (the database). **They are one backup: restore both** ([`deploy/README.md`](../README.md#backups-and-restore)). A dump alone
  restores artifacts whose content answers 410.
- **Copy them off the machine** (a Hetzner Storage Box with `rsync`, or Hetzner's own daily backups of the VM): a backup
  on the same disk is lost with the disk. Keep `config/hub.env` (the master key) apart from the dumps.
- Practise a restore once before you rely on it.

## Upgrade
```sh
cd ~/ai-hub && git fetch --tags && git checkout vX.Y.Z && deploy/hosted/up.sh     # a release (RELEASING.md)
```
Run a **release**: only a release build serves `/install` and shows people the one command (a build of `main` says
there is no installer and to build `hub` from source). `up.sh` names the image after the release tag when the checkout
sits exactly on one, else after the commit (`git checkout main && git pull` runs `main`); `-modified` when the checkout has
local changes. That name is what Settings → About and `/v1/info` report. `up.sh` then backs up the database and the data directory into `./backups/before-upgrade-….dump` and `….data.tar.gz`, builds, and replaces only the hub (a few
seconds of downtime; Postgres, Caddy and their volumes stay). The hub migrates its database on start; there is no
downgrade (restore that dump instead). **A hub from before artifacts** (ADR-0039) needs nothing by hand: `up.sh` recreates the `backup`
service with the data volume, and `compose.yml` creates `hubdata` and sets `HUB_DATA_DIR` for the hub (a `config/hub.env` without the
setting is fine; `hub-server init` writes `HUB_DATA_DIR=/var/lib/ai-hub` for a new one). Check that `/readyz` answers afterwards: it fails when the
data directory isn't writable. **Then update the clients** (`hub update`; `make install` for a hub that runs `main`):
the hub accepts a `hub` one API version behind and refuses older ones. `docker image prune` removes old images.

## Logs
`docker compose logs -f hub` (one JSON line per request, never a body or a token), `docker compose logs caddy`.
