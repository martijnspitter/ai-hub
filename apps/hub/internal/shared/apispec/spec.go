// Package apispec embeds the OpenAPI description so the hub can serve it (GET /v1/openapi.json). openapi.yaml here is
// a copy of packages/api/openapi.yaml that `make assets` writes (a Go module can't embed files outside it); it is
// gitignored build output (#142). Edit the source, never the copy.
package apispec

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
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
// It parses only the info block: the document is large, and every `hub` command asks (#880).
func InfoVersion() (string, error) { return infoVersion(YAML) }

func infoVersion(doc []byte) (string, error) {
	var parsed struct {
		Info struct {
			Version string `yaml:"version"`
		} `yaml:"info"`
	}
	block, ok := topLevelBlock(doc, "info:")
	if !ok {
		return "", errors.New("parse embedded openapi.yaml: no info block")
	}
	if err := yaml.Unmarshal(block, &parsed); err != nil {
		return "", fmt.Errorf("parse embedded openapi.yaml: %w", err)
	}
	return parsed.Info.Version, nil
}

// topLevelBlock cuts the block of a top-level key out of a YAML document in block style: its line and every line after
// it that is indented, blank or a comment.
func topLevelBlock(doc []byte, key string) ([]byte, bool) {
	start, end := -1, 0
	for line := range bytes.Lines(doc) {
		switch {
		case start < 0:
			if string(bytes.TrimRight(line, " \r\n")) == key {
				start = end
			}
		case !bytes.ContainsRune([]byte(" #\r\n"), rune(line[0])):
			return doc[start:end], true
		}
		end += len(line)
	}
	if start < 0 {
		return nil, false
	}
	return doc[start:], true
}
