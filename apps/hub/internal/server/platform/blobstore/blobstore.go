// Package blobstore keeps content that doesn't belong in the event log or in Postgres: the bytes of artifacts (ADR-0039,
// ADR-0020). Blobs are content-addressed (the SHA-256 of the bytes is the key), so the same bytes are stored once. The
// interface leaves room for an S3-compatible backend; the first and only one is the disk (Disk).
//
// A blob is **not a projection**: `hub admin rebuild` never touches it. Writing and deleting one are side effects, so the
// write goes before the command's transaction (an orphan is swept) and the delete in an async reactor.
package blobstore

import (
	"context"
	"errors"
	"io"
)

// Store is where blobs live.
type Store interface {
	// Put stores data and returns its SHA-256 (hex). Storing bytes that are already there changes nothing but their age,
	// so a sweep that deletes old unreferenced blobs spares them. mediaType is kept for backends that record it.
	Put(ctx context.Context, mediaType string, data []byte) (sha256 string, err error)
	// Open returns the blob and its size. ErrNotFound when there is none (never stored, deleted, or lost in a restore).
	Open(ctx context.Context, sha256 string) (io.ReadCloser, int64, error)
	// Delete removes the blob; none is no error.
	Delete(ctx context.Context, sha256 string) error
}

// ErrNotFound is returned by Open for a blob the store doesn't have.
var ErrNotFound = errors.New("blobstore: no such blob")
