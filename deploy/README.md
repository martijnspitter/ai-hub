# deploy/

| File | Purpose |
|---|---|
| `Dockerfile` | Minimal non-root image with the single `hub` binary, web app embedded (distroless). Build with `make docker`. |
| `docker-compose.yml` | **Local evaluation/development in dev mode**: hub + Postgres, published on localhost only. |
| `install.sh` | Installs `hub` from a release, checksum-verified, into `~/.local/bin` (`--pi-bridge` then runs `hub pi install`: `hub` carries the pi bridge). See the README, "Join your team's hub". |

```sh
make up      # build and start hub + Postgres, wait until healthy → http://127.0.0.1:8080/readyz
make down    # stop (data volume is kept)
make dev     # start only Postgres in Docker, run `hub serve --dev` from source
```

Hosting a shared, production instance is covered in #29.

## Releases

Pushing a `v*` tag on `main` (e.g. `git tag -s v0.2.0 && git push origin v0.2.0`) runs `.github/workflows/release.yml`:
`make dist VERSION=<tag>` builds `hub_<os>_<arch>.tar.gz` for macOS and Linux on arm64 and amd64 (web app embedded),
`pi-hub-bridge.tar.gz` (its `package.json` stamped with the tag's version), `install.sh` and `checksums.txt` (SHA-256),
publishes them as a GitHub release, and pushes the image (linux/amd64 + linux/arm64) to `ghcr.io/martijnspitter/ai-hub`
as `<version>` and `<major>.<minor>` (and `latest`). Every pull request runs the same build as a dry run, without publishing.

Versions: the binary's version is the tag. The API version is `info.version` in `packages/api/openapi.yaml`, bumped by the
changes themselves (`packages/api/AGENTS.md`); clients send it as `Hub-Client-Version`, and a hub refuses incompatible ones.
