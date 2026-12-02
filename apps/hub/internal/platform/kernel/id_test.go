package kernel

import (
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestIDRoundTrip(t *testing.T) {
	for range 1000 {
		id := NewID("usr")
		if !strings.HasPrefix(id, "usr_") || len(id) != len("usr_")+26 {
			t.Fatalf("bad id %q", id)
		}
		u, err := ParseID("usr", id)
		if err != nil {
			t.Fatal(err)
		}
		if "usr_"+encode(u) != id {
			t.Fatalf("round trip mismatch for %q", id)
		}
	}
}

func TestIDMatchesTypeIDSpecVector(t *testing.T) {
	// From the TypeID spec's valid test vectors.
	u := uuid.MustParse("01890a5d-ac96-774b-bcce-b302099a8057")
	if got := encode(u); got != "01h455vb4pex5vsknk084sn02q" {
		t.Fatalf("encode = %q", got)
	}
}

func TestIDsSortByCreation(t *testing.T) {
	ids := make([]string, 50)
	for i := range ids {
		ids[i] = NewID("msg")
	}
	if !sort.StringsAreSorted(ids) {
		t.Fatal("UUIDv7 TypeIDs should sort in creation order")
	}
}

func TestParseIDRejects(t *testing.T) {
	for _, id := range []string{"", "usr", "agt_01h455vb4pex5vsknk084sn02q", "usr_01h455vb4pex5vsknk084sn02", "usr_81h455vb4pex5vsknk084sn02q", "usr_01h455vb4pex5vsknk084sn0iq"} {
		if _, err := ParseID("usr", id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("ParseID(%q) error = %v, want ErrInvalidID", id, err)
		}
	}
}
