# syntax=docker/dockerfile:1
# Builds the single hub binary, with the web app embedded (ADR-0014), into a minimal non-root image.
# Multi-platform builds (the release: linux/amd64 and linux/arm64) run the build stages natively and cross-compile.

# 1. Web app → web/dist
FROM --platform=$BUILDPLATFORM node:26-slim AS web
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
# Node 26 ships without corepack: install the pnpm version pinned in package.json.
RUN npm install -g "$(node -p 'require("./package.json").packageManager')"
COPY web/package.json web/
RUN pnpm install --frozen-lockfile
COPY web ./web
RUN pnpm --dir web build

# 2. Go binary with web/dist embedded (build tag webembed)
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -tags webembed \
      -ldflags "-s -w -X github.com/martijnspitter/ai-hub/internal/platform/buildinfo.version=${VERSION}" \
      -o /out/hub ./cmd/hub

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/hub /usr/local/bin/hub
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/hub"]
CMD ["serve"]
