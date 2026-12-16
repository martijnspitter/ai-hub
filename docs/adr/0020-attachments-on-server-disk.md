# ADR-0020: Attachments are stored on the hub server's disk

- **Status:** Accepted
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
