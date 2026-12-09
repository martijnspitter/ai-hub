package app

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"
	"time"
)

func testKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestTheAppJWTIsRS256WithAShortLifeAndTheAppsId(t *testing.T) {
	t.Parallel()
	key := testKey(t)
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	token, err := AppJWT(123456, key, now)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token %q", token)
	}
	var header struct{ Alg, Typ string }
	var claims struct {
		Iss      string
		Iat, Exp int64
	}
	for i, dst := range []any{&header, &claims} {
		raw, err := base64.RawURLEncoding.DecodeString(parts[i])
		if err != nil || json.Unmarshal(raw, dst) != nil {
			t.Fatalf("part %d: %v", i, err)
		}
	}
	if header.Alg != "RS256" || header.Typ != "JWT" || claims.Iss != "123456" || claims.Exp-claims.Iat > 600+60 || claims.Iat >= now.Unix() || claims.Exp <= now.Unix() {
		t.Fatalf("header %+v claims %+v", header, claims)
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, sum[:], sig); err != nil {
		t.Fatalf("signature: %v", err)
	}
}

func TestParsePrivateKeyReadsPKCS1AndPKCS8AndNothingElse(t *testing.T) {
	t.Parallel()
	key := testKey(t)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	for name, block := range map[string]*pem.Block{
		"pkcs1": {Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)},
		"pkcs8": {Type: "PRIVATE KEY", Bytes: pkcs8},
	} {
		if _, err := ParsePrivateKey(pem.EncodeToMemory(block)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, in := range map[string]string{"empty": "", "text": "not a key", "garbage": "-----BEGIN RSA PRIVATE KEY-----\nAAAA\n-----END RSA PRIVATE KEY-----\n"} {
		if _, err := ParsePrivateKey([]byte(in)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestSignaturesAreCheckedInTheFormGitHubSends(t *testing.T) {
	t.Parallel()
	secret, body := []byte("example-webhook-secret-0123456789"), []byte(`{"action":"opened"}`)
	good := "sha256=3b8a0a3a1f5ee0a11f4dc8a3c93a5e0c52d3a1a2b4f9a31c78d9d4c0a7a1a55"
	if validSignature(secret, body, good) {
		t.Fatal("a made-up signature was accepted")
	}
	for _, h := range []string{"", "sha256=", "sha256=xyz", "sha1=abcd", strings.Repeat("a", 64)} {
		if validSignature(secret, body, h) {
			t.Errorf("accepted %q", h)
		}
	}
}
