# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.0](https://github.com/cubrid-lab/gorm-cubrid/compare/v0.1.0...v0.2.0) (2027-01-02)


### ⚠ BREAKING CHANGES

* refuse RETURNING on updates and deletes, and RenameIndex ([#121](https://github.com/cubrid-lab/gorm-cubrid/issues/121))
* move the Go module to github.com/cubrid-lab/gorm-cubrid ([#64](https://github.com/cubrid-lab/gorm-cubrid/issues/64))

### Bug Fixes

* add #nosec G104 annotations for clause.Writer buffer writes ([ca16955](https://github.com/cubrid-lab/gorm-cubrid/commit/ca16955dc4625cc843eb0a004aa82fe31513e8f1))
* add gosec annotations and fix unhandled errors in migrator ([e44c770](https://github.com/cubrid-lab/gorm-cubrid/commit/e44c770d9e06896c36acbdcc51bf673308d9b171))
* apply Limit and Order to UPDATE and DELETE ([#107](https://github.com/cubrid-lab/gorm-cubrid/issues/107)) ([b43e190](https://github.com/cubrid-lab/gorm-cubrid/commit/b43e190d2b0a4d2fac68ef8940418f75b9491375))
* **ci:** run govulncheck job on Go 1.25 ([#19](https://github.com/cubrid-lab/gorm-cubrid/issues/19)) ([c4b9f00](https://github.com/cubrid-lab/gorm-cubrid/commit/c4b9f006944d23cde13d992f59b2ebf1d31ad1ab))
* **ci:** run govulncheck on the stable Go release ([#21](https://github.com/cubrid-lab/gorm-cubrid/issues/21)) ([6a6fcb0](https://github.com/cubrid-lab/gorm-cubrid/commit/6a6fcb0b340e838e09d2d401b67d32df34506f19))
* close the connection pool Initialize opened when the ping fails ([#95](https://github.com/cubrid-lab/gorm-cubrid/issues/95)) ([e51e646](https://github.com/cubrid-lab/gorm-cubrid/commit/e51e64603b0bde0ff6e128a211f617ce68590dcf))
* count only written rows in RowsAffected after a failed upsert ([#115](https://github.com/cubrid-lab/gorm-cubrid/issues/115)) ([03118be](https://github.com/cubrid-lab/gorm-cubrid/commit/03118beb1b8f46131ce67542e9d033ddac126d7e))
* do not panic in schema lookups after a failed one ([#112](https://github.com/cubrid-lab/gorm-cubrid/issues/112)) ([88ec18e](https://github.com/cubrid-lab/gorm-cubrid/commit/88ec18ede0104f9140f48c359dfcf24de987cdbf))
* honor SkipPing when gorm.Open runs its automatic ping ([#158](https://github.com/cubrid-lab/gorm-cubrid/issues/158)) ([f3aa075](https://github.com/cubrid-lab/gorm-cubrid/commit/f3aa0757c7549c5dc7ed68d9ed450ce3a99d1f27))
* implement ErrorTranslator for unique and foreign key violations ([#90](https://github.com/cubrid-lab/gorm-cubrid/issues/90)) ([c9eb7d2](https://github.com/cubrid-lab/gorm-cubrid/commit/c9eb7d212a2878a2ce173335030607ca459aaa67))
* map bool and unsigned integers to column types that hold their values ([#124](https://github.com/cubrid-lab/gorm-cubrid/issues/124)) ([387b4c0](https://github.com/cubrid-lab/gorm-cubrid/commit/387b4c0da6bbf84e093fe35c9be63c337b7f7e0a))
* read the CUBRID catalog for schema introspection ([#97](https://github.com/cubrid-lab/gorm-cubrid/issues/97)) ([aef5b7d](https://github.com/cubrid-lab/gorm-cubrid/commit/aef5b7dc79b477339640d728d8df51cd7a4c854a))
* refuse RETURNING on updates and deletes, and RenameIndex ([#121](https://github.com/cubrid-lab/gorm-cubrid/issues/121)) ([fb300e1](https://github.com/cubrid-lab/gorm-cubrid/commit/fb300e12138a2dbce6a58e82006f1de6415b4270))
* reject locking clauses CUBRID does not support ([#99](https://github.com/cubrid-lab/gorm-cubrid/issues/99)) ([7b0be9c](https://github.com/cubrid-lab/gorm-cubrid/commit/7b0be9cdb676a04b85d73a855bf0cc7fead2d98a))
* render offset only queries with a LIMIT that CUBRID accepts ([#84](https://github.com/cubrid-lab/gorm-cubrid/issues/84)) ([b1f9603](https://github.com/cubrid-lab/gorm-cubrid/commit/b1f960302e12bb49036ed7faa7abcec018a1e415))
* render OnConflict as ON DUPLICATE KEY UPDATE ([#98](https://github.com/cubrid-lab/gorm-cubrid/issues/98)) ([7b54516](https://github.com/cubrid-lab/gorm-cubrid/commit/7b545160ff6fbc4310345e81644632b8db2a25b5))
* return an error from AlterColumn when there is no model schema ([#103](https://github.com/cubrid-lab/gorm-cubrid/issues/103)) ([269281d](https://github.com/cubrid-lab/gorm-cubrid/commit/269281d4f8163963d08e3230baa97bf978dedf0c))
* send ROLLBACK TO SAVEPOINT after the nested context has ended ([#114](https://github.com/cubrid-lab/gorm-cubrid/issues/114)) ([e54b9da](https://github.com/cubrid-lab/gorm-cubrid/commit/e54b9da0744611b28e051358e29cdab7c1680178))
* support savepoints so nested transactions work ([#100](https://github.com/cubrid-lab/gorm-cubrid/issues/100)) ([081cd1c](https://github.com/cubrid-lab/gorm-cubrid/commit/081cd1c5d63c0eda93da525cfd65f5297b4b710f))
* update DSN format from cci:CUBRID: to cubrid:// to match cubrid-go driver ([e4de201](https://github.com/cubrid-lab/gorm-cubrid/commit/e4de2010f5c01a58dbb77a7e8d2233f3ea4ffdc3))


### Miscellaneous Chores

* move the Go module to github.com/cubrid-lab/gorm-cubrid ([#64](https://github.com/cubrid-lab/gorm-cubrid/issues/64)) ([c455ca7](https://github.com/cubrid-lab/gorm-cubrid/commit/c455ca797f824a5db284e9ff3b07a905061316c9))

## [Unreleased]

### Upgrade notes

- **Module path moved to `github.com/cubrid-lab/gorm-cubrid`.** The repository
  lives under the `cubrid-lab` organization, and starting with the first
  release after v0.1.0 the Go module path is `github.com/cubrid-lab/gorm-cubrid`.
  v0.1.0 keeps its published path, `github.com/cubrid-labs/gorm-cubrid`, and
  stays fetchable under it through the module proxy and the GitHub redirect.
  Newer releases exist only under the new path: requesting one through the old
  path fails with a "module declares its path as
  github.com/cubrid-lab/gorm-cubrid" error. To migrate:

  ```sh
  go get github.com/cubrid-lab/gorm-cubrid@latest
  grep -rl 'github.com/cubrid-labs/gorm-cubrid' --include='*.go' . \
    | xargs sed -i 's#github.com/cubrid-labs/gorm-cubrid#github.com/cubrid-lab/gorm-cubrid#g'
  go mod tidy
  ```

  On macOS use `sed -i ''`. The driver import moved too: cubrid-go v0.3.0
  is published as `github.com/cubrid-lab/cubrid-go`; see
  [Migrating the driver import](docs/TROUBLESHOOTING.md#migrating-the-driver-import).

### Documentation
- Add the CUBRID Lab brand icon to the README.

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

[Unreleased]: https://github.com/cubrid-lab/gorm-cubrid/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/cubrid-lab/gorm-cubrid/releases/tag/v0.1.0
