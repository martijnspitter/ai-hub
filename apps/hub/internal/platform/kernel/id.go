package kernel

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// IDs are TypeIDs: "<prefix>_<26 chars>" where the suffix is a UUIDv7 in lowercase Crockford base32
// (https://github.com/jetify-com/typeid). They sort by creation time and are safe in URLs.

const alphabet = "0123456789abcdefghjkmnpqrstvwxyz"

var (
	prefixPattern = regexp.MustCompile(`^[a-z]{1,63}$`)
	decodeTable   = func() [256]byte {
		var t [256]byte
		for i := range t {
			t[i] = 0xFF
		}
		for i := 0; i < len(alphabet); i++ {
			t[alphabet[i]] = byte(i)
		}
		return t
	}()
)

// ErrInvalidID is returned for malformed ids.
var ErrInvalidID = errors.New("invalid id")

// NewID returns a new TypeID with the given prefix, e.g. NewID("usr").
func NewID(prefix string) string {
	if !prefixPattern.MatchString(prefix) {
		panic(fmt.Sprintf("kernel.NewID: invalid prefix %q", prefix))
	}
	u, err := uuid.NewV7()
	if err != nil {
		panic(fmt.Sprintf("kernel.NewID: %v", err))
	}
	return prefix + "_" + encode(u)
}

// ParseID checks that id is a TypeID with the expected prefix and returns its UUID.
func ParseID(prefix, id string) (uuid.UUID, error) {
	p, suffix, ok := strings.Cut(id, "_")
	if !ok || p != prefix || len(suffix) != 26 {
		return uuid.Nil, fmt.Errorf("%w: %q is not a %s_ id", ErrInvalidID, id, prefix)
	}
	u, err := decode(suffix)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: %q: %w", ErrInvalidID, id, err)
	}
	return u, nil
}

// HasPrefix reports whether id looks like a TypeID with the given prefix.
func HasPrefix(id, prefix string) bool {
	_, err := ParseID(prefix, id)
	return err == nil
}

func encode(u uuid.UUID) string {
	// 128 bits → 26 base32 chars; the first char carries the top 3 bits (so it is 0-7).
	var out [26]byte
	var n uint64
	hi := uint64(u[0])<<56 | uint64(u[1])<<48 | uint64(u[2])<<40 | uint64(u[3])<<32 |
		uint64(u[4])<<24 | uint64(u[5])<<16 | uint64(u[6])<<8 | uint64(u[7])
	lo := uint64(u[8])<<56 | uint64(u[9])<<48 | uint64(u[10])<<40 | uint64(u[11])<<32 |
		uint64(u[12])<<24 | uint64(u[13])<<16 | uint64(u[14])<<8 | uint64(u[15])
	for i := 25; i >= 0; i-- {
		n = lo & 31
		out[i] = alphabet[n]
		lo = lo>>5 | hi<<59
		hi >>= 5
	}
	return string(out[:])
}

func decode(s string) (uuid.UUID, error) {
	var hi, lo uint64
	for i := 0; i < 26; i++ {
		v := decodeTable[s[i]]
		if v == 0xFF {
			return uuid.Nil, fmt.Errorf("invalid character %q", s[i])
		}
		if i == 0 && v > 7 {
			return uuid.Nil, errors.New("suffix overflows 128 bits")
		}
		hi = hi<<5 | lo>>59
		lo = lo<<5 | uint64(v)
	}
	var u uuid.UUID
	for i := 0; i < 8; i++ {
		u[i] = byte(hi >> (56 - 8*i))
		u[8+i] = byte(lo >> (56 - 8*i))
	}
	return u, nil
}
