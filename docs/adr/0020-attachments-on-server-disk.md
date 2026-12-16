# ADR-0020: Attachments are stored on the hub server's disk

- **Status:** Accepted; amendment 1 Proposed (ADR-0039, #786): blobs in Postgres first
- **Date:** 2026-12-01
- **Design ids:** D30

## Context
Messages can carry files (screenshots, logs, test output). Self-hosting must stay simple.

## Decision
- Attachment blobs are stored in the hub server's **data directory** (a Docker volume), content-addressed by sha256.
  Metadata (name, size, type, message) lives in Postgres.
- Storage sits behind an interface so S3-compatible storage can be added later.
- Messages themselves are never stored as files.

## Consequences
- Backups must include the data directory as well as Postgres.
- Limits on attachment size and count are enforced by the API.

## Amendment 1 (2026-12-16, Proposed with ADR-0039, #786): blobs live in Postgres first

[ADR-0039](0039-artifacts-blobs-and-sandboxed-html.md) (artifacts) builds the storage interface this ADR asked for and puts its
first backend in **Postgres** (a `blobs` table, content-addressed), because artifacts are small and the hub has no data
directory yet: one backup, no orphan files, no volume. The data directory stays the answer for large files: when attachments
land, a disk backend goes behind the same interface, and backups then include the data directory.

