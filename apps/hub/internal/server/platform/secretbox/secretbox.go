// Package secretbox encrypts the credentials the hub stores for its connections (ADR-0037 decision 8): AES-GCM
// envelope encryption. Every secret gets a fresh data key; the data key is sealed by a master key the operator
// supplies (HUB_MASTER_KEY or HUB_MASTER_KEY_FILE). A sealed secret names the master key's id, so keys can rotate:
// the keyring holds the current key first and the earlier ones to open what they sealed.
//
// Nothing here logs, formats or returns a key or a plaintext in an error.
package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// KeySize is the size of a master key in bytes (AES-256).
const KeySize = 32

// Errors. None of them carries key material or plaintext.
var (
	// ErrNoKeys is returned by a keyring that holds no master key: the hub runs, but can't store a secret.
	ErrNoKeys = errors.New("no master key is configured")
	// ErrUnknownKey means a secret was sealed with a master key the keyring doesn't hold (a rotated-out or wrong key).
	ErrUnknownKey = errors.New("the secret was sealed with a master key this hub doesn't have")
	// ErrCannotOpen means the secret is corrupt, belongs elsewhere (other additional data) or the key is wrong.
	ErrCannotOpen = errors.New("the secret cannot be opened with the master key")
)

// Sealed is an encrypted secret as stored: which master key sealed it, the sealed data key and the sealed secret.
type Sealed struct {
	KeyID      string
	WrappedKey []byte // nonce ‖ AES-GCM(master key, data key)
	Ciphertext []byte // nonce ‖ AES-GCM(data key, plaintext)
}

// Keyring seals and opens secrets. It is the seam where an external KMS can come later (ADR-0037).
type Keyring interface {
	// Seal encrypts plaintext with the current master key. aad (not secret) binds the ciphertext to what it belongs
	// to, so a sealed secret copied to another row doesn't open.
	Seal(plaintext, aad []byte) (Sealed, error)
	// Open decrypts a sealed secret with the master key it names.
	Open(s Sealed, aad []byte) ([]byte, error)
	// Current returns the id of the key Seal uses, "" when there is none.
	Current() string
	// Enabled reports whether Seal works.
	Enabled() bool
}

// Key is a master key with its id.
type Key struct {
	ID  string
	Key []byte
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,31}$`)

// Generate returns a fresh random master key.
func Generate(id string) (Key, error) {
	if !idPattern.MatchString(id) {
		return Key{}, fmt.Errorf("key id %q must be 1 to 32 letters, digits, - or _", id)
	}
	k := make([]byte, KeySize)
	if _, err := rand.Read(k); err != nil {
		return Key{}, fmt.Errorf("generate master key: %w", err)
	}
	return Key{ID: id, Key: k}, nil
}

// Format writes keys as the operator stores them: one "id:base64" entry each, current key first.
func Format(keys ...Key) string {
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k.ID + ":" + base64.StdEncoding.EncodeToString(k.Key)
	}
	return strings.Join(parts, ",")
}

// Parse reads master keys from the operator's text: entries "id:base64" (the key is 32 random bytes, standard base64),
// separated by commas or newlines; blank lines and lines starting with # are skipped. The first entry is the current key,
// the others only open what earlier keys sealed. The error names the entry's position, never its value.
func Parse(text string) ([]Key, error) {
	var keys []Key
	seen := map[string]bool{}
	entry := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		for _, raw := range strings.Split(line, ",") {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				continue
			}
			entry++
			id, enc, ok := strings.Cut(raw, ":")
			if !ok || !idPattern.MatchString(id) {
				return nil, fmt.Errorf("master key entry %d is not <id>:<base64 key> (the id is 1 to 32 letters, digits, - or _)", entry)
			}
			key, err := base64.StdEncoding.DecodeString(enc)
			if err != nil || len(key) != KeySize {
				return nil, fmt.Errorf("master key %q is not %d bytes of standard base64 (hub-server init generates one)", id, KeySize)
			}
			if seen[id] {
				return nil, fmt.Errorf("master key id %q appears twice", id)
			}
			seen[id] = true
			keys = append(keys, Key{ID: id, Key: key})
		}
	}
	return keys, nil
}

// New builds a keyring from keys; the first is the current one. With none, the keyring is disabled: Seal fails with ErrNoKeys.
func New(keys ...Key) (Keyring, error) {
	r := &ring{keys: map[string]cipher.AEAD{}}
	for _, k := range keys {
		if len(k.Key) != KeySize {
			return nil, fmt.Errorf("master key %q is not %d bytes", k.ID, KeySize)
		}
		block, err := aes.NewCipher(k.Key)
		if err != nil {
			return nil, fmt.Errorf("master key %q: %w", k.ID, err)
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return nil, fmt.Errorf("master key %q: %w", k.ID, err)
		}
		if _, dup := r.keys[k.ID]; dup {
			return nil, fmt.Errorf("master key id %q appears twice", k.ID)
		}
		r.keys[k.ID] = gcm
		if r.current == "" {
			r.current = k.ID
		}
	}
	return r, nil
}

type ring struct {
	current string
	keys    map[string]cipher.AEAD
}

func (r *ring) Current() string { return r.current }
func (r *ring) Enabled() bool   { return r.current != "" }

func (r *ring) Seal(plaintext, aad []byte) (Sealed, error) {
	if !r.Enabled() {
		return Sealed{}, ErrNoKeys
	}
	dataKey := make([]byte, KeySize)
	if _, err := rand.Read(dataKey); err != nil {
		return Sealed{}, fmt.Errorf("secretbox: %w", err)
	}
	data, err := newGCM(dataKey)
	if err != nil {
		return Sealed{}, err
	}
	ciphertext, err := seal(data, plaintext, aad)
	if err != nil {
		return Sealed{}, err
	}
	wrapped, err := seal(r.keys[r.current], dataKey, aad)
	if err != nil {
		return Sealed{}, err
	}
	return Sealed{KeyID: r.current, WrappedKey: wrapped, Ciphertext: ciphertext}, nil
}

func (r *ring) Open(s Sealed, aad []byte) ([]byte, error) {
	master, ok := r.keys[s.KeyID]
	if !ok {
		return nil, ErrUnknownKey
	}
	dataKey, err := open(master, s.WrappedKey, aad)
	if err != nil {
		return nil, ErrCannotOpen
	}
	data, err := newGCM(dataKey)
	if err != nil {
		return nil, ErrCannotOpen
	}
	plain, err := open(data, s.Ciphertext, aad)
	if err != nil {
		return nil, ErrCannotOpen
	}
	return plain, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("secretbox: %w", err)
	}
	return cipher.NewGCM(block)
}

func seal(a cipher.AEAD, plaintext, aad []byte) ([]byte, error) {
	nonce := make([]byte, a.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("secretbox: %w", err)
	}
	return a.Seal(nonce, nonce, plaintext, aad), nil
}

func open(a cipher.AEAD, sealed, aad []byte) ([]byte, error) {
	if len(sealed) < a.NonceSize() {
		return nil, ErrCannotOpen
	}
	return a.Open(nil, sealed[:a.NonceSize()], sealed[a.NonceSize():], aad)
}
