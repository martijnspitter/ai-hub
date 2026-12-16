package cli

import (
	"fmt"
	"io"
	"sync"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/apispec"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// cliVersions is what this CLI was built as: its release version and the API version it speaks (info.version of
// the packages/api/openapi.yaml it was built from). It sends the API version on every request (Hub-Client-Version), and the
// hub refuses it with client_incompatible when the two aren't compatible.
type cliVersions struct {
	version    string
	apiVersion string
}

func builtVersions() (cliVersions, error) {
	api, err := apispec.InfoVersion()
	if err != nil {
		return cliVersions{}, err
	}
	return cliVersions{version: buildinfo.Get().Version, apiVersion: api}, nil
}

func (v cliVersions) clientVersion() client.ClientVersion {
	return client.ClientVersion{APIVersion: v.apiVersion, UserAgent: "hub-cli/" + v.version}
}

// compatibleWith reports whether the hub accepts this CLI (the rule is on ServerInfo.api_version in the spec).
func (v cliVersions) compatibleWith(hubAPIVersion string) bool {
	return buildinfo.APICompatible(v.apiVersion, hubAPIVersion)
}

// olderThan says how this CLI is older than the hub, or "" when it isn't. Dev and untagged builds are never older
// by release version, only by API version.
func (v cliVersions) olderThan(hub client.HubVersions) string {
	switch {
	case buildinfo.Older(v.version, hub.Version):
		return fmt.Sprintf("this hub CLI (%s) is older than the hub (%s)", v.version, hub.Version)
	case buildinfo.Older(v.apiVersion, hub.APIVersion):
		return fmt.Sprintf("this hub CLI speaks API %s, older than the hub's API %s", v.apiVersion, hub.APIVersion)
	}
	return ""
}

// compatibility is how this CLI stands against a hub.
type compatibility int

const (
	compatible   compatibility = iota
	olderThanHub               // still compatible: the CLI warns once per command
	incompatible               // the hub refuses this CLI
)

// compatibilityWith is how this CLI stands against the hub that answered info (hub info and hub doctor say it).
func (v cliVersions) compatibilityWith(info *client.ServerInfo) compatibility {
	switch {
	case !v.compatibleWith(info.ApiVersion):
		return incompatible
	case v.olderThan(client.HubVersions{APIVersion: info.ApiVersion, Version: info.Version}) != "":
		return olderThanHub
	}
	return compatible
}

// warnWhenOlder returns the observer for client.WithClientVersion: it warns on stderr, at most once per command,
// when this CLI is older than the hub but still compatible (incompatible requests fail with exit code 12 instead).
func warnWhenOlder(v cliVersions, stderr io.Writer) func(client.HubVersions) {
	var once sync.Once
	return func(hub client.HubVersions) {
		if !v.compatibleWith(hub.APIVersion) {
			return
		}
		if reason := v.olderThan(hub); reason != "" {
			once.Do(func() {
				_, _ = fmt.Fprintf(stderr, "warning: %s\nhint: %s\n", reason, installHint(hub.Version))
			})
		}
	}
}

// errIncompatible is how the CLI refuses a hub it can't talk to before asking it anything (hub login); every
// other command hears it from the hub (client_incompatible).
func errIncompatible(v cliVersions, info *client.ServerInfo) error {
	return &exitError{
		code: ExitIncompatible,
		msg: fmt.Sprintf("this hub CLI (%s, API %s) can't talk to the hub (%s, API %s)",
			v.version, v.apiVersion, info.Version, info.ApiVersion),
		hint: installHint(info.Version),
	}
}

// installHint says how to get a CLI that matches a hub running hubVersion.
func installHint(hubVersion string) string {
	if !buildinfo.IsRelease(hubVersion) {
		return "this hub isn't a release build: install the hub CLI from the same source (make install)"
	}
	return "run `hub update --version " + hubVersion + "` (or deploy/install.sh --version " + hubVersion + "; README: Join your team's hub)"
}
