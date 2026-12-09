package secretbox_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/secretbox"
)

func ring(t *testing.T, keys ...secretbox.Key) secretbox.Keyring {
	t.Helper()
	r, err := secretbox.New(keys...)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func key(t *testing.T, id string) secretbox.Key {
	t.Helper()
	k, err := secretbox.Generate(id)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestRoundTrip(t *testing.T) {
	t.Parallel()
	r := ring(t, key(t, "k1"))
	plain := []byte("fake-webhook-secret-for-tests")
	s, err := r.Seal(plain, []byte("conn:webhook_secret"))
	if err != nil {
		t.Fatal(err)
	}
	if s.KeyID != "k1" || bytes.Contains(s.Ciphertext, plain) || bytes.Contains(s.WrappedKey, plain) {
		t.Fatalf("sealed = %+v", s)
	}
	got, err := r.Open(s, []byte("conn:webhook_secret"))
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("open = %q, %v", got, err)
	}
	again, _ := r.Seal(plain, []byte("conn:webhook_secret"))
	if bytes.Equal(again.Ciphertext, s.Ciphertext) {
		t.Fatal("sealing twice gave the same ciphertext: nonces or data keys repeat")
	}
}

func TestWrongKeyAndWrongContextCannotOpen(t *testing.T) {
	t.Parallel()
	s, err := ring(t, key(t, "k1")).Seal([]byte("fake"), []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ring(t, key(t, "k1")).Open(s, []byte("a")); !errors.Is(err, secretbox.ErrCannotOpen) {
		t.Fatalf("another key with the same id: %v", err)
	}
	if _, err := ring(t, key(t, "other")).Open(s, []byte("a")); !errors.Is(err, secretbox.ErrUnknownKey) {
		t.Fatalf("a keyring without the key: %v", err)
	}
	k := key(t, "k1")
	s, _ = ring(t, k).Seal([]byte("fake"), []byte("a"))
	if _, err := ring(t, k).Open(s, []byte("b")); !errors.Is(err, secretbox.ErrCannotOpen) {
		t.Fatalf("other additional data: %v", err)
	}
	s.Ciphertext[len(s.Ciphertext)-1] ^= 1
	if _, err := ring(t, k).Open(s, []byte("a")); !errors.Is(err, secretbox.ErrCannotOpen) {
		t.Fatalf("a tampered secret: %v", err)
	}
}

func TestRotationByKeyID(t *testing.T) {
	t.Parallel()
	k1, k2 := key(t, "k1"), key(t, "k2")
	old, err := ring(t, k1).Seal([]byte("fake"), nil)
	if err != nil {
		t.Fatal(err)
	}
	rotated := ring(t, k2, k1) // k2 is current, k1 only opens
	if rotated.Current() != "k2" {
		t.Fatalf("current = %q", rotated.Current())
	}
	if got, err := rotated.Open(old, nil); err != nil || string(got) != "fake" {
		t.Fatalf("a secret sealed by the earlier key: %q, %v", got, err)
	}
	fresh, _ := rotated.Seal([]byte("fake"), nil)
	if fresh.KeyID != "k2" {
		t.Fatalf("new secrets use the current key, got %q", fresh.KeyID)
	}
	if _, err := ring(t, k2).Open(old, nil); !errors.Is(err, secretbox.ErrUnknownKey) {
		t.Fatalf("after dropping the old key: %v", err)
	}
}

func TestNoKeysCannotSeal(t *testing.T) {
	t.Parallel()
	r := ring(t)
	if r.Enabled() || r.Current() != "" {
		t.Fatal("an empty keyring is disabled")
	}
	if _, err := r.Seal([]byte("fake"), nil); !errors.Is(err, secretbox.ErrNoKeys) {
		t.Fatalf("err = %v", err)
	}
}

func TestParseAndFormat(t *testing.T) {
	t.Parallel()
	k1, k2 := key(t, "k1"), key(t, "k2")
	for _, text := range []string{secretbox.Format(k1, k2), "# current first\n" + secretbox.Format(k1) + "\n\n" + secretbox.Format(k2) + "\n"} {
		keys, err := secretbox.Parse(text)
		if err != nil || len(keys) != 2 || keys[0].ID != "k1" || !bytes.Equal(keys[0].Key, k1.Key) || keys[1].ID != "k2" {
			t.Fatalf("Parse(%q) = %v, %v", text, keys, err)
		}
	}
	if keys, err := secretbox.Parse("  \n# nothing\n"); err != nil || len(keys) != 0 {
		t.Fatalf("an empty text holds no keys: %v, %v", keys, err)
	}
	for name, text := range map[string]string{
		"no id":      "AAAA",
		"bad base64": "k1:not base64!",
		"short key":  "k1:" + "QUJD",
		"duplicate":  secretbox.Format(k1, k1),
		"bad id":     "bad id:" + secretbox.Format(k1)[3:],
	} {
		_, err := secretbox.Parse(text)
		if err == nil {
			t.Errorf("%s: no error", name)
		} else if strings.Contains(err.Error(), secretbox.Format(k1)[3:]) {
			t.Errorf("%s: the error shows the key: %v", name, err)
		}
	}
}
