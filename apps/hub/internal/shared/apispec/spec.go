// Package apispec embeds the OpenAPI description so the hub can serve it (GET /v1/openapi.json). openapi.yaml here is
// a copy of packages/api/openapi.yaml that `make assets` writes (a Go module can't embed files outside it); it is
// gitignored build output (#142). Edit the source, never the copy.
package apispec

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"

	"go.yaml.in/yaml/v3"
)

// YAML is packages/api/openapi.yaml, the single source of truth for the API (ADR-0016). Missing? Run `make assets`
// from the repository root (a fresh clone: `make setup`).
//
//go:embed openapi.yaml
var YAML []byte

// Document returns the OpenAPI document as a JSON-compatible value. Every call returns a fresh copy, which the caller
// may change.
func Document() (map[string]any, error) {
	raw, err := documentJSON()
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// documentJSON parses the YAML once per process: under -race the parse costs a test that starts a hub about half a
// second (#749), and every hub a test starts would pay it again.
var documentJSON = sync.OnceValues(func() ([]byte, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(YAML, &doc); err != nil {
		return nil, fmt.Errorf("parse embedded openapi.yaml: %w", err)
	}
	// Round-trip through JSON to guarantee the value is JSON-encodable (YAML allows non-string keys).
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("encode openapi document: %w", err)
	}
	return raw, nil
})

// Version returns info.version of the embedded document.
func Version(doc map[string]any) string {
	info, _ := doc["info"].(map[string]any)
	v, _ := info["version"].(string)
	return v
}

// InfoVersion returns info.version of the embedded document: the API version clients built from this source speak.
func InfoVersion() (string, error) {
	var doc struct {
		Info struct {
			Version string `yaml:"version"`
		} `yaml:"info"`
	}
	if err := yaml.Unmarshal(YAML, &doc); err != nil {
		return "", fmt.Errorf("parse embedded openapi.yaml: %w", err)
	}
	return doc.Info.Version, nil
}
