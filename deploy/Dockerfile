# syntax=docker/dockerfile:1
# Builds the single hub binary, with the web app embedded (ADR-0014), into a minimal non-root image.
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

# 2. Go binary (module apps/hub) with apps/web/dist embedded by package webembed (build tag webembed), and the spec,
# hub skill and pi hub bridge copied in by `make assets` (gitignored build output, #142)
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src/apps/hub
COPY apps/hub/go.mod apps/hub/go.sum ./
RUN go mod download
COPY apps/hub ./
COPY --from=web /src/apps/web/dist ./internal/webembed/dist
ARG VERSION=dev
WORKDIR /src
COPY Makefile ./
COPY packages/api/openapi.yaml packages/api/
COPY skills/hub/SKILL.md skills/hub/
COPY packages/pi-hub-bridge packages/pi-hub-bridge/
RUN make assets VERSION=${VERSION}
WORKDIR /src/apps/hub
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -tags webembed \
      -ldflags "-s -w -X github.com/martijnspitter/ai-hub/apps/hub/internal/platform/buildinfo.version=${VERSION}" \
      -o /out/hub ./cmd/hub

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/hub /usr/local/bin/hub
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/hub"]
CMD ["serve"]
