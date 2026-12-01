# deploy/

| File | Purpose |
|---|---|
| `Dockerfile` | Minimal non-root image with the single `hub` binary, web app embedded (distroless). Build with `make docker`. |
| `docker-compose.yml` | **Local evaluation/development in dev mode**: hub + Postgres, published on localhost only. |

```sh
make up      # build and start hub + Postgres, wait until healthy → http://127.0.0.1:8080/readyz
make down    # stop (data volume is kept)
make dev     # start only Postgres in Docker, run `hub serve --dev` from source
```

Hosting a shared, production instance is covered in #29.
