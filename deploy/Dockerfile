# syntax=docker/dockerfile:1
# Builds hub-server, with the web app embedded (ADR-0031), into a minimal non-root image.
# Multi-platform builds (the release: linux/amd64 and linux/arm64) run the build stages natively and cross-compile.

# 1. Web app → apps/web/dist
FROM --platform=$BUILDPLATFORM node:26-slim AS web
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
# Node 26 ships without corepack: install the pnpm version pinned in package.json.
RUN npm install -g "$(node -p 'require("./package.json").packageManager')"
COPY apps/web/package.json apps/web/
RUN pnpm install --frozen-lockfile
COPY apps/web ./apps/web
RUN pnpm --dir apps/web build

# 2. hub-server (module apps/hub) with apps/web/dist embedded by package webembed (build tag webembed), and the spec and
# hub skill, hub commands and install script copied in by `make assets` (gitignored build output, #142)
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src/apps/hub
COPY apps/hub/go.mod apps/hub/go.sum ./
RUN go mod download
COPY apps/hub ./
COPY --from=web /src/apps/web/dist ./internal/server/webembed/dist
ARG VERSION=dev
WORKDIR /src
COPY Makefile ./
COPY packages/api/openapi.yaml packages/api/
COPY skills/hub skills/hub/
COPY packages/hub-commands packages/hub-commands/
COPY deploy/install.sh deploy/
RUN make assets
WORKDIR /src/apps/hub
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -tags webembed \
      -ldflags "-s -w -X github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo.version=${VERSION}" \
      -o /out/hub-server ./cmd/hub-server
# The data directory (HUB_DATA_DIR, ADR-0039): the image has no shell, so it is made here and copied in owned by the non-root user.
RUN mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/hub-server /usr/local/bin/hub-server
# Artifact content lives here, as files. Mount a persistent volume on it, or designs vanish with the container; a new named
# volume takes this directory's owner (nonroot, 65532), a bind mount or a Kubernetes volume must be writable for that user
# (fsGroup: 65532). Back it up together with the database (deploy/README.md).
COPY --from=build --chown=65532:65532 /out/data /var/lib/ai-hub
ENV HUB_DATA_DIR=/var/lib/ai-hub
VOLUME /var/lib/ai-hub
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/hub-server"]
CMD ["serve"]
