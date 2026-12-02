// Package webembed embeds the built web app into the hub binary (ADR-0014). `make build` builds apps/web/dist, copies
// it into this package's dist/ (gitignored) and compiles with the webembed build tag; without it (plain `go build`,
// CI's Go jobs) the hub serves a page saying the web app isn't built in, and `make dev-web` serves the app instead.
package webembed
