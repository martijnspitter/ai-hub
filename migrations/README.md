# migrations/

SQL migrations ([goose](https://github.com/pressly/goose)), embedded in the binary via `migrations.go` and applied in order
when `hub serve` starts. File names: `NNNNN_description.sql`, with `-- +goose Up` / `-- +goose Down` sections.
Never edit an applied migration; add a new one. (Until M1 the database may be reset instead, see ADR-0022.)
