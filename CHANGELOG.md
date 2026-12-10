# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0](https://github.com/cubrid-lab/gorm-cubrid/compare/v0.1.0...v0.2.0) (2026-12-10)

The curated release note is [docs/releases/v0.2.0.md](docs/releases/v0.2.0.md).

### Upgrade notes

- **Module path moved to `github.com/cubrid-lab/gorm-cubrid`.** The repository
  lives under the `cubrid-lab` organization, and starting with v0.2.0 the Go
  module path is `github.com/cubrid-lab/gorm-cubrid`. v0.1.0 keeps its
  published path, `github.com/cubrid-labs/gorm-cubrid`, and stays fetchable
  under it through the module proxy and the GitHub redirect. v0.2.0 and later
  exist only under the new path: requesting one through the old path fails
  with a "module declares its path as: github.com/cubrid-lab/gorm-cubrid"
  error. To migrate:

  ```sh
  go get github.com/cubrid-lab/gorm-cubrid@v0.2.0
  grep -rl --null 'github.com/cubrid-labs/gorm-cubrid' --include='*.go' . \
    | xargs -0 -r sed -i 's#github.com/cubrid-labs/gorm-cubrid#github.com/cubrid-lab/gorm-cubrid#g'
  go mod tidy
  grep -rn 'cubrid-labs/gorm-cubrid' --include='*.go' --include=go.mod .
  ```

  On macOS use `sed -i ''`. The last command must print nothing. The
  `grep | sed` also rewrites nested modules (directories with their own
  `go.mod`), but `go get` and `go mod tidy` update only the current module:
  run the steps in each nested module and skip those directories in the
  parent. The driver import moved too: cubrid-go v0.3.0 is published as
  `github.com/cubrid-lab/cubrid-go`; see
  [Migrating the driver import](docs/TROUBLESHOOTING.md#migrating-the-driver-import).
- **GORM v1.31.2 is required.** `go.mod` requires `gorm.io/gorm` v1.31.2
  (v0.1.0 required v1.25.10)
  ([#8](https://github.com/cubrid-lab/gorm-cubrid/issues/8),
  [#15](https://github.com/cubrid-lab/gorm-cubrid/issues/15)).
- **Connection errors from `gorm.Open` have a prefix.** A failing `sql.Open`
  or dialect ping of a `*sql.DB` pool (unless `Config.SkipPing` is true) now
  returns `failed to open database connection: ...` or
  `failed to ping database: ...`, still wrapping the driver error. Errors
  from GORM's own automatic ping are not prefixed
  ([#4](https://github.com/cubrid-lab/gorm-cubrid/issues/4)).
- **Known CUBRID failures, unchanged from v0.1.0:** `bool` fields
  ([#75](https://github.com/cubrid-lab/gorm-cubrid/issues/75)), schema
  introspection and repeated `AutoMigrate`
  ([#72](https://github.com/cubrid-lab/gorm-cubrid/issues/72)) and creating
  records with associations
  ([#80](https://github.com/cubrid-lab/gorm-cubrid/issues/80)). See the
  release note's Compatibility section.

### ⚠ BREAKING CHANGES

* move the Go module to github.com/cubrid-lab/gorm-cubrid ([#64](https://github.com/cubrid-lab/gorm-cubrid/issues/64)) ([c455ca7](https://github.com/cubrid-lab/gorm-cubrid/commit/c455ca797f824a5db284e9ff3b07a905061316c9))

### Bug Fixes

* document the pure-Go cubrid-go driver and its `cubrid://` DSN instead of the CGO `github.com/CUBRID/cubrid-go` driver and `cci:CUBRID:` DSNs ([ba46e43](https://github.com/cubrid-lab/gorm-cubrid/commit/ba46e43daa786b3150fa67e1e49aaf6a560bacff)) ([e4de201](https://github.com/cubrid-lab/gorm-cubrid/commit/e4de2010f5c01a58dbb77a7e8d2233f3ea4ffdc3))

### Documentation

- Add the CUBRID Lab brand icon to the README
  ([#32](https://github.com/cubrid-lab/gorm-cubrid/issues/32)).
- Import the driver as `github.com/cubrid-lab/cubrid-go` in the README,
  package documentation and guides
  ([#87](https://github.com/cubrid-lab/gorm-cubrid/issues/87)).

## [0.1.0] - 2026-03-12

### Added

- `Open(dsn string)` constructor — creates a Dialector from a CUBRID DSN string
- `New(config Config)` constructor — creates a Dialector from a `Config` struct,
  supporting custom driver name, existing `*sql.DB` connection pool, and
  default string size override
- `gorm.Dialector` interface implementation for CUBRID 11.2+:
  - `DataTypeOf` — maps GORM schema types to CUBRID SQL types
    (`TINYINT`, `SMALLINT`, `INT`, `BIGINT`, `FLOAT`, `DOUBLE`, `NUMERIC`,
    `VARCHAR`, `CLOB`, `DATETIME`, `BLOB`)
  - `BindVarTo` — MySQL-compatible `?` positional placeholders
  - `QuoteTo` — backtick identifier quoting with dot-notation and escape support
  - `Explain` — variable substitution for SQL logging
  - `DefaultValueOf` — `DEFAULT` keyword expression
- `Migrator` — CUBRID-specific schema management:
  - `CurrentDatabase` — queries current database name via `SELECT database()`
  - `GetTables` / `HasTable` — `INFORMATION_SCHEMA.TABLES`-based introspection
  - `HasColumn` — `INFORMATION_SCHEMA.COLUMNS`-based introspection
  - `HasIndex` — `db_index` system catalog-based introspection
  - `ColumnTypes` — full column metadata from `INFORMATION_SCHEMA.COLUMNS`
  - `RenameTable` — CUBRID-native `RENAME TABLE old TO new`
  - `DropIndex` — CUBRID-required `DROP INDEX idx ON table` syntax
  - `AlterColumn` — CUBRID-native `ALTER TABLE t MODIFY COLUMN col type`
- Connection validation via `Ping()` on `Initialize`
- Unit test suite (38 tests, no CUBRID server required)

[0.1.0]: https://github.com/cubrid-lab/gorm-cubrid/releases/tag/v0.1.0
