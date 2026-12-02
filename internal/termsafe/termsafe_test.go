package termsafe

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

type vector struct {
	Name string `json:"name"`
	In   string `json:"in"`
	Out  string `json:"out"`
}

// vectors are shared with the pi hub bridge's tests (src/termsafe.test.ts), so both apply the same rules.
func vectors(t *testing.T) []vector {
	t.Helper()
	raw, err := os.ReadFile("testdata/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vs []vector
	if err := json.Unmarshal(raw, &vs); err != nil {
		t.Fatal(err)
	}
	if len(vs) == 0 {
		t.Fatal("no vectors")
	}
	return vs
}

func TestSanitizeVectors(t *testing.T) {
	for _, v := range vectors(t) {
		t.Run(v.Name, func(t *testing.T) {
			if got := Sanitize(v.In); got != v.Out {
				t.Fatalf("Sanitize(%q) = %q, want %q", v.In, got, v.Out)
			}
		})
	}
}

func TestSanitizeInvalidUTF8(t *testing.T) {
	if got := Sanitize("a\x9b31mb"); got != "a\uFFFD31mb" {
		t.Fatalf("got %q", got)
	}
}

// Writing byte by byte gives what writing at once gives: a character or a \r\n split across writes is put
// back together.
func TestWriterAcrossWrites(t *testing.T) {
	for _, v := range vectors(t) {
		t.Run(v.Name, func(t *testing.T) {
			var out bytes.Buffer
			w := NewWriter(&out)
			for i := range len(v.In) {
				if n, err := w.Write([]byte{v.In[i]}); n != 1 || err != nil {
					t.Fatalf("Write = %d, %v", n, err)
				}
			}
			if err := w.Flush(); err != nil {
				t.Fatal(err)
			}
			if out.String() != v.Out {
				t.Fatalf("got %q, want %q", out.String(), v.Out)
			}
		})
	}
}

func TestWriterFlushesAnIncompleteEnd(t *testing.T) {
	var out bytes.Buffer
	w := NewWriter(&out)
	_, _ = w.Write([]byte("ok\r"))
	if out.String() != "ok" {
		t.Fatalf("before Flush: %q", out.String())
	}
	_ = w.Flush()
	if out.String() != "ok<U+000D>" {
		t.Fatalf("after Flush: %q", out.String())
	}
}
