# deploy/

> **Pre-release (0.x): not safe for production use yet.** See the warning in the [README](../README.md).

| File | Purpose |
|---|---|
| `Dockerfile` | Minimal non-root image with the `hub-server` binary, web app embedded (distroless; ADR-0031). Build with `make docker`. |
| `docker-compose.yml` | **Local evaluation/development in dev mode**: hub + Postgres, published on localhost only. |
| `install.sh` | Installs `hub` from a release, checksum-verified, into `~/.local/bin`. See the README, "Join your team's hub". |

```sh
make up      # build and start hub + Postgres, wait until healthy → http://127.0.0.1:8080/readyz
make down    # stop (data volume is kept)
make dev     # start only Postgres in Docker, run `hub-server serve --dev` from source
```

Hosting a shared, production instance is covered in #29.

## Releases

Pushing a `v*` tag on `main` (e.g. `git tag -s v0.2.0 && git push origin v0.2.0`) runs `.github/workflows/release.yml`:
`make dist VERSION=<tag>` builds `hub_<os>_<arch>.tar.gz` (the client) and `hub-server_<os>_<arch>.tar.gz` (web app embedded) for macOS and Linux on arm64 and amd64,
`install.sh` (installs `hub` only) and `checksums.txt` (SHA-256), publishes them as a GitHub release, and pushes the image (linux/amd64 + linux/arm64) to `ghcr.io/martijnspitter/ai-hub`
as `<version>` and `<major>.<minor>` (and `latest`). Every pull request runs the same build as a dry run, without publishing.

Versions: both binaries' version is the tag. The API version is `info.version` in `packages/api/openapi.yaml`, bumped by the
changes themselves (`packages/api/AGENTS.md`); clients send it as `Hub-Client-Version`, and a hub refuses incompatible ones.

**Upgrading a hub: the server first, then the clients.** `hub-server` (or the image) serves its own API version and the
previous one, so clients one version behind keep working while people upgrade (`hub` warns that it is older); a client
newer than the hub, or two versions behind, is refused (`client_incompatible`, exit code 12). See `RELEASING.md`.
