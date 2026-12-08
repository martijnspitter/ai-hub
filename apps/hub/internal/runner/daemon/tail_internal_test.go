package daemon

import (
	"strings"
	"sync"
	"testing"
)

// The harness's stdout and stderr are copied by two goroutines into one tail; `go test -race` fails if it isn't guarded.
func TestTailTakesStdoutAndStderrAtOnce(t *testing.T) {
	t.Parallel()
	var out tail
	var wg sync.WaitGroup
	for _, line := range []string{"out line\n", "err line\n"} {
		wg.Go(func() {
			for range 500 {
				_, _ = out.Write([]byte(line))
			}
		})
	}
	wg.Wait()
	if got := out.size(); got != 500*len("out line\n")*2 {
		t.Fatalf("size = %d", got)
	}
	if got := out.String(); len(got) > tailSize || !strings.Contains(got, "line") {
		t.Fatalf("tail = %d bytes", len(got))
	}
}
