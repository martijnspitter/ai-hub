// Package installscript is what a hub serves at GET /install (#799): deploy/install.sh with this hub's URL and release
// version filled in, so `curl -fsSL https://<hub>/install | sh` installs the hub CLI of this hub's release and sets the
// machine up for it. Like /readyz and the web app it is not in the API spec: it is a script for a shell, not an API
// operation, and there is nothing to generate or call from it.
//
// deploy/install.sh at the repository root is the source; install.sh here is a copy that `make assets` writes (a Go
// module can't embed files outside it), gitignored build output like the hub skill (ADR-0028, #142). Edit the source,
// never the copy.
//
// The hub serves a script, never the client binary: that stays in the release (ADR-0031). A build that is not a release
// (make dev, a pull request preview, a build between tags) has no release to install, so its /install says so and fails;
// it never installs a different version.
package installscript

import (
	_ "embed"
	"fmt"
	"net/http"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
)

//go:embed install.sh
var generic string

// The lines of install.sh that the hub fills in: each is replaced whole, with the value shell-quoted.
const (
	urlLine     = "served_hub_url=''"
	versionLine = "served_version=''"
)

// Render is the script for the hub at hubURL running release version (X.Y.Z, with or without the v): the lines
// served_hub_url and served_version of script filled in. It fails when script doesn't have each of them exactly once, so
// a change to install.sh that loses a marker is caught when the hub starts, not by the first person who runs it.
func Render(script, hubURL, version string) (string, error) {
	lines := strings.Split(script, "\n")
	counts := map[string]int{}
	for i, l := range lines {
		switch l {
		case urlLine:
			lines[i] = "served_hub_url=" + quote(strings.TrimRight(hubURL, "/"))
		case versionLine:
			lines[i] = "served_version=" + quote("v"+strings.TrimPrefix(version, "v"))
		default:
			continue
		}
		counts[l]++
	}
	for _, marker := range []string{urlLine, versionLine} {
		if counts[marker] != 1 {
			return "", fmt.Errorf("install.sh has %d lines %q, want exactly one: the hub fills them in", counts[marker], marker)
		}
	}
	return strings.Join(lines, "\n"), nil
}

// Untagged is the script of a hub that isn't a release build: it says so and how to get hub from a checkout, and exits
// non-zero. It installs nothing.
func Untagged(version string) string {
	return "#!/bin/sh\n" +
		"# This hub is not a release build (" + comment(version) + "): there is no hub CLI release to install for it.\n" +
		"printf '%s\\n' " + quote("error: this hub is not a release build ("+version+"), so there is no hub CLI to download for it.") + " >&2\n" +
		"printf '%s\\n' " + quote("hint: build hub from a checkout of ai-hub that matches this hub: make install (it puts hub in $(go env GOBIN)), then hub login --server <this hub's URL>.") + " >&2\n" +
		"exit 1\n"
}

// Handler serves GET /install. hubURL is the hub's public URL; when it is empty (a hub in dev mode that wasn't told one)
// the URL the request came in on stands in for it. version is the hub's build version: a release gets the filled-in
// install.sh, anything else the Untagged script.
func Handler(hubURL, version string) (http.Handler, error) {
	if !buildinfo.IsRelease(version) {
		return serve(func(*http.Request) string { return Untagged(version) }), nil
	}
	// Checked once, with a placeholder URL: only the markers matter.
	if _, err := Render(generic, "http://hub.test", version); err != nil {
		return nil, err
	}
	return serve(func(r *http.Request) string {
		u := hubURL
		if u == "" {
			u = "http://" + r.Host
		}
		script, _ := Render(generic, u, version)
		return script
	}), nil
}

func serve(script func(*http.Request) string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// Plain text, so a browser shows the script to read before it is run. Never cached: an upgrade changes it.
		h.Set("Content-Type", "text/plain; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Content-Type-Options", "nosniff")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write([]byte(script(r)))
	})
}

// quote is s as one single-quoted shell word: inside single quotes nothing is special, so only the quote itself needs
// care ('\” ends the quote, adds a quote and starts again).
func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// comment is s on one line, for a comment: a newline in it would end the comment and start a command.
func comment(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
}
