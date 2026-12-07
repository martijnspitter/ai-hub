// Package pushtest is a fake push service for tests (#104): an HTTPS endpoint that records what the hub sends, and a
// fake browser that holds the subscription keys and can decrypt it (RFC 8291). Keys are generated per test, so nothing
// here resembles a real credential. Only tests import it.
package pushtest

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Request is one push the service received.
type Request struct {
	Path          string
	Authorization string
	Encoding      string
	TTL           string
	Body          []byte
}

// Service is a fake push service on a loopback HTTPS server.
type Service struct {
	srv      *httptest.Server
	mu       sync.Mutex
	got      []Request
	statuses map[string][]int // per path: statuses to answer, the last one repeats
}

// New starts a fake push service; the test's cleanup stops it.
func New(t *testing.T) *Service {
	t.Helper()
	s := &Service{statuses: map[string][]int{}}
	s.srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.got = append(s.got, Request{
			Path: r.URL.Path, Authorization: r.Header.Get("Authorization"), Encoding: r.Header.Get("Content-Encoding"),
			TTL: r.Header.Get("TTL"), Body: body,
		})
		status := http.StatusCreated
		if l := s.statuses[r.URL.Path]; len(l) > 0 {
			status = l[0]
			if len(l) > 1 {
				s.statuses[r.URL.Path] = l[1:]
			}
		}
		s.mu.Unlock()
		w.WriteHeader(status)
	}))
	t.Cleanup(s.srv.Close)
	return s
}

// Client is an HTTP client that trusts the fake service's certificate.
func (s *Service) Client() *http.Client { return s.srv.Client() }

// Respond makes the service answer pushes to path with these statuses in turn (the last one repeats).
func (s *Service) Respond(path string, statuses ...int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.statuses[path] = statuses
}

// Requests returns what the service received so far.
func (s *Service) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.got...)
}

// To returns what the service received at path.
func (s *Service) To(path string) []Request {
	var out []Request
	for _, r := range s.Requests() {
		if r.Path == path {
			out = append(out, r)
		}
	}
	return out
}

// WaitFor waits until the service has received n pushes at path, and returns them. It fails the test after a while.
func (s *Service) WaitFor(t *testing.T, path string, n int) []Request {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if got := s.To(path); len(got) >= n {
			return got
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("expected %d push(es) at %s, got %d", n, path, len(s.To(path)))
	return nil
}

// Browser is a fake browser: the keys of one push subscription.
type Browser struct {
	// Endpoint is the subscription's endpoint; P256dh and Auth its keys, as a browser's toJSON() gives them.
	Endpoint, P256dh, Auth string
	key                    *ecdh.PrivateKey
	auth                   []byte
}

// Subscribe makes a browser subscribed at path on the service.
func (s *Service) Subscribe(t *testing.T, path string) *Browser {
	t.Helper()
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	a := make([]byte, 16)
	if _, err := rand.Read(a); err != nil {
		t.Fatal(err)
	}
	return &Browser{
		Endpoint: s.srv.URL + path, P256dh: base64.RawURLEncoding.EncodeToString(k.PublicKey().Bytes()),
		Auth: base64.RawURLEncoding.EncodeToString(a), key: k, auth: a,
	}
}

// Decrypt decrypts a push body the way a browser does (aes128gcm, RFC 8291).
func (b *Browser) Decrypt(body []byte) ([]byte, error) {
	if len(body) < 21 {
		return nil, errors.New("body too short")
	}
	salt, idlen := body[:16], int(body[20])
	if len(body) < 21+idlen {
		return nil, errors.New("body too short")
	}
	senderKey, ciphertext := body[21:21+idlen], body[21+idlen:]
	sender, err := ecdh.P256().NewPublicKey(senderKey)
	if err != nil {
		return nil, err
	}
	secret, err := b.key.ECDH(sender)
	if err != nil {
		return nil, err
	}
	info := append(append([]byte("WebPush: info\x00"), b.key.PublicKey().Bytes()...), senderKey...)
	ikm, err := hkdf.Key(sha256.New, secret, b.auth, string(info), 32)
	if err != nil {
		return nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	// The plaintext ends with 0x02, then zero padding.
	plain = bytes.TrimRight(plain, "\x00")
	if len(plain) == 0 || plain[len(plain)-1] != 2 {
		return nil, errors.New("no padding delimiter")
	}
	return plain[:len(plain)-1], nil
}

// VAPIDKey returns the public key a push's Authorization header says it was signed for (`k=`), or "".
func VAPIDKey(authorization string) string {
	_, rest, _ := strings.Cut(authorization, ", k=")
	return rest
}
