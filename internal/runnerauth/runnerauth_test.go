package runnerauth

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	runnerID = "run_01jd7k6n9fexbr5q2w8y3zt4hm"
	hub      = "6ad4d4d7-7101-4405-b822-8604a387dd78"
)

var now = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func keypair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

// forge signs arbitrary header and claims with key.
func forge(t *testing.T, key ed25519.PrivateKey, h, c any) string {
	t.Helper()
	hj, _ := json.Marshal(h)
	cj, _ := json.Marshal(c)
	signed := b64(hj) + "." + b64(cj)
	return signed + "." + b64(ed25519.Sign(key, []byte(signed)))
}

func claims(iat time.Time, lifetime time.Duration) Claims {
	return Claims{Issuer: runnerID, Subject: runnerID, Audience: hub, IssuedAt: iat.Unix(), ExpiresAt: iat.Add(lifetime).Unix(), ID: "jti-1"}
}

func check(token string, key ed25519.PublicKey, audience string, at time.Time) error {
	a, err := Parse(token)
	if err != nil {
		return err
	}
	return a.Verify(key, audience, at)
}

func TestSignedAssertionVerifiesForItsRunnerAndHub(t *testing.T) {
	pub, priv := keypair(t)
	token, err := Sign(priv, runnerID, hub, now)
	if err != nil {
		t.Fatal(err)
	}
	a, err := Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Verify(pub, hub, now.Add(10*time.Second)); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if a.Issuer != runnerID || a.ID == "" || !a.Expires().Equal(now.Add(DefaultLifetime)) {
		t.Fatalf("claims: %+v", a.Claims)
	}
	other, _ := Sign(priv, runnerID, hub, now)
	if o, _ := Parse(other); o.ID == a.ID {
		t.Fatal("two assertions share a jti")
	}
}

func TestAssertionsAreRefused(t *testing.T) {
	pub, priv := keypair(t)
	otherPub, otherPriv := keypair(t)
	good := header{Algorithm: "EdDSA", Type: "JWT", KeyID: runnerID}
	signed, _ := Sign(priv, runnerID, hub, now)
	parts := strings.Split(signed, ".")
	tamperedClaims := claims(now, time.Hour)
	cj, _ := json.Marshal(tamperedClaims)

	cases := map[string]struct {
		token    string
		key      ed25519.PublicKey
		audience string
		at       time.Time
	}{
		"wrong audience":         {signed, pub, "another-hub", now},
		"expired":                {signed, pub, hub, now.Add(DefaultLifetime)},
		"issued in the future":   {signed, pub, hub, now.Add(-time.Minute)},
		"signed by another key":  {forge(t, otherPriv, good, claims(now, time.Minute)), pub, hub, now},
		"verified with another":  {signed, otherPub, hub, now},
		"claims changed":         {parts[0] + "." + b64(cj) + "." + parts[2], pub, hub, now},
		"valid too long":         {forge(t, priv, good, claims(now, time.Hour)), pub, hub, now},
		"alg none":               {forge(t, priv, header{Algorithm: "none", KeyID: runnerID}, claims(now, time.Minute)), pub, hub, now},
		"kid names someone else": {forge(t, priv, header{Algorithm: "EdDSA", KeyID: "run_other"}, claims(now, time.Minute)), pub, hub, now},
		"no jti":                 {forge(t, priv, good, Claims{Issuer: runnerID, Subject: runnerID, Audience: hub, IssuedAt: now.Unix(), ExpiresAt: now.Add(time.Minute).Unix()}), pub, hub, now},
		"unknown claim":          {forge(t, priv, good, map[string]any{"iss": runnerID, "sub": runnerID, "aud": hub, "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(), "jti": "x", "act": "anna"}), pub, hub, now},
		"not a JWT":              {"hubt_" + base64.RawURLEncoding.EncodeToString([]byte("x")), pub, hub, now},
		"too long":               {strings.Repeat("a", MaxLength+1), pub, hub, now},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if err := check(c.token, c.key, c.audience, c.at); !errors.Is(err, ErrInvalid) {
				t.Fatalf("got %v, want ErrInvalid", err)
			}
		})
	}
}
