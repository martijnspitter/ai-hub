package transcript

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"time"
)

// Lines calls fn with every complete line of the file at path. With follow it keeps reading as the file grows (it polls
// every interval) until ctx ends or fn fails. A line still being written (no newline yet) waits for its end.
func Lines(ctx context.Context, path string, follow bool, interval time.Duration, fn func(line []byte) error) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	var pending []byte
	buf := make([]byte, 64*1024)
	for {
		n, err := f.Read(buf)
		pending = append(pending, buf[:n]...)
		for {
			i := bytes.IndexByte(pending, '\n')
			if i < 0 {
				break
			}
			if line := bytes.TrimRight(pending[:i], "\r"); len(line) > 0 {
				if ferr := fn(line); ferr != nil {
					return ferr
				}
			}
			pending = pending[i+1:]
		}
		if n > 0 {
			continue
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		if !follow {
			if len(bytes.TrimSpace(pending)) > 0 {
				return fn(bytes.TrimRight(pending, "\r\n")) // a last line without its newline
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(interval):
		}
	}
}
