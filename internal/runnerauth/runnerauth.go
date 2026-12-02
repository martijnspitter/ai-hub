// Package runnerauth is the signed assertion a runner trades for short-lived agent tokens (#11, ADR-0011): a
// compact JWT (RFC 7519) signed with the runner's Ed25519 key, in the style of OAuth's private_key_jwt client
// authentication (RFC 7523). The runner (hub daemon) signs it; the hub verifies it against the public key the owner
// registered. Stdlib crypto only.
//
// Header {"alg":"EdDSA","typ":"JWT","kid":<runner id>}; claims iss = sub = the runner id, aud = the hub's instance
// id (GET /v1/info), iat, exp (at most MaxLifetime after iat) and a random jti, which the hub accepts once.
package runnerauth

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Limits the hub enforces on an assertion.
const (
	MaxLifetime = 5 * time.Minute  // exp - iat
	ClockSkew   = 30 * time.Second // how far iat may be in the future
	MaxLength   = 2048             // bytes of the compact token
)

// DefaultLifetime is how long the assertions Sign makes are valid.
const DefaultLifetime = time.Minute

const algorithm = "EdDSA"

// Claims are an assertion's claims.
type Claims struct {
	Issuer    string `json:"iss"`
	Subject   string `json:"sub"`
	Audience  string `json:"aud"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
	ID        string `json:"jti"`
}

type header struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ,omitempty"`
	KeyID     string `json:"kid"`
}

// Sign makes an assertion for runnerID to the hub with instance id audience, valid for DefaultLifetime from now.
func Sign(key ed25519.PrivateKey, runnerID, audience string, now time.Time) (string, error) {
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", err
	}
	h, err := json.Marshal(header{Algorithm: algorithm, Type: "JWT", KeyID: runnerID})
	if err != nil {
		return "", err
	}
	c, err := json.Marshal(Claims{
		Issuer: runnerID, Subject: runnerID, Audience: audience, IssuedAt: now.Unix(), ExpiresAt: now.Add(DefaultLifetime).Unix(),
		ID: base64.RawURLEncoding.EncodeToString(jti),
	})
	if err != nil {
		return "", err
	}
	signed := b64(h) + "." + b64(c)
	return signed + "." + b64(ed25519.Sign(key, []byte(signed))), nil
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// Assertion is a parsed assertion whose signature isn't checked yet.
type Assertion struct {
	Claims
	signed    []byte
	signature []byte
}

// ErrInvalid is the reason for every refused assertion: callers answer with one generic error, so a caller learns
// nothing about which check failed.
var ErrInvalid = errors.New("invalid runner assertion")

func invalid(why string) error { return fmt.Errorf("%w: %s", ErrInvalid, why) }

// Parse decodes an assertion and checks its form: alg EdDSA, and kid, iss and sub naming the same runner. Verify
// checks the signature and the claims.
func Parse(token string) (Assertion, error) {
	if len(token) > MaxLength {
		return Assertion{}, invalid("too long")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Assertion{}, invalid("not a compact JWT")
	}
	var h header
	if err := decodePart(parts[0], &h); err != nil {
		return Assertion{}, err
	}
	var c Claims
	if err := decodePart(parts[1], &c); err != nil {
		return Assertion{}, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Assertion{}, invalid("bad signature encoding")
	}
	switch {
	case h.Algorithm != algorithm:
		return Assertion{}, invalid("alg must be EdDSA")
	case h.Type != "" && h.Type != "JWT":
		return Assertion{}, invalid("typ must be JWT")
	case c.Issuer == "" || c.Issuer != c.Subject || c.Issuer != h.KeyID:
		return Assertion{}, invalid("kid, iss and sub must name the runner")
	}
	return Assertion{Claims: c, signed: []byte(parts[0] + "." + parts[1]), signature: sig}, nil
}

// decodePart decodes a base64url JSON part strictly: no unknown fields, nothing after the object.
func decodePart(part string, v any) error {
	raw, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil {
		return invalid("bad base64url")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return invalid("bad JSON")
	}
	if dec.More() {
		return invalid("trailing data")
	}
	return nil
}

// Verify checks the signature against the runner's public key, that the assertion is for audience, and that it is
// valid at now: issued no later than ClockSkew from now, not expired, valid at most MaxLifetime, with a jti.
func (a Assertion) Verify(key ed25519.PublicKey, audience string, now time.Time) error {
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, a.signed, a.signature) {
		return invalid("bad signature")
	}
	iat, exp := time.Unix(a.IssuedAt, 0), time.Unix(a.ExpiresAt, 0)
	switch {
	case a.Audience == "" || a.Audience != audience:
		return invalid("wrong audience")
	case a.ID == "" || len(a.ID) > 128:
		return invalid("jti missing or too long")
	case iat.After(now.Add(ClockSkew)):
		return invalid("issued in the future")
	case !exp.After(now):
		return invalid("expired")
	case !exp.After(iat) || exp.Sub(iat) > MaxLifetime:
		return invalid("valid too long")
	}
	return nil
}

// Expires is when the assertion expires: the hub remembers its jti until then.
func (a Assertion) Expires() time.Time { return time.Unix(a.ExpiresAt, 0) }
