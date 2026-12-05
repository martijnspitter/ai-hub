# migrations/

SQL migrations ([goose](https://github.com/pressly/goose)), embedded in the binary via `migrations.go` and applied in order
when `hub-server serve` starts. File names: `NNNNN_description.sql`, with `-- +goose Up` / `-- +goose Down` sections.

Migrations are **forward-only and keep existing data** (a hub-server refuses a database whose schema is newer than its newest migration, #293; backups: `deploy/README.md`) (ADR-0015, ADR-0025):
- Never edit, rename or delete a migration that is on `main`: it may have been applied. Add a new one.
  `make lint-migrations` (part of `make lint` and CI) fails otherwise.
- A migration changes the schema around the data that is there: add columns with a default or a backfill, and move
  rows instead of dropping them. Read models can also be rebuilt from the log afterwards (`hub admin rebuild`).
- A table that isn't projected but references a read model needs a `DEFERRABLE` foreign key, so that a rebuild can
  replace the read model's rows (see `00009_rebuildable_read_models.sql`).
- `TestMigrationsKeepTheDataOfEarlierReleases` (`internal/server`) loads data written by an earlier hub
  (`internal/server/testdata/migrations/<schema version>.sql`), runs every later migration on it, and checks that no
  row is lost, people can carry on, and the log still replays into the same read models. Fixtures are never edited;
  add one for a newer schema version when the data it holds changes shape (`pg_dump --data-only --column-inserts
  -T goose_db_version` of a hub you used, with token hashes replaced by placeholders).
