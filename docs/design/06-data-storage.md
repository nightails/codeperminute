# Design: Data Storage (SQLite, Goose, sqlc)

**Status:** Proposed
**Plan reference:** Phase 5, sections 4.4, 6.2, and 6.3 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Packages:** `internal/store`, `internal/store/db` (generated), `internal/history`
**Depends on:** nothing

## 1. Purpose

This document describes how CodePerMinute stores data on disk. The store uses one SQLite file for attempt history. This document covers the database setup, schema migration, and the query workflow. The contents and queries for history are in [history and stats](07-history-and-stats.md).

## 2. Scope

**In scope**

- Database location and file creation.
- Connection settings: WAL mode, busy timeout, foreign keys.
- Goose migrations embedded in the binary, and the `db migrate` command.
- sqlc configuration, the separate `schema.sql` file, and generated code.
- The workflow for schema changes.
- Failure handling.

**Out of scope**

- The attempt table's columns and queries (see [history and stats](07-history-and-stats.md)).
- Challenge data, which is embedded JSON (see [challenges](05-challenges.md)).

## 3. Technology

| Tool | Role |
|------|------|
| `modernc.org/sqlite` | Pure-Go SQLite driver. No CGO, so cross-compiling still works. |
| Goose (`github.com/pressly/goose/v3`) | Applies schema changes at runtime from embedded SQL files. |
| sqlc | Generates type-safe Go for queries from `queries/*.sql`. Development tool only. |

## 4. Location

- Default path: `$XDG_DATA_HOME/codeperminute/codeperminute.db`.
- If `XDG_DATA_HOME` is not set: `~/.local/share/codeperminute/codeperminute.db`.
- On Windows: `%LOCALAPPDATA%\codeperminute\codeperminute.db`.
- Overridable through the config file or `CPM_DB_PATH`. See [configuration](09-configuration.md).
- The parent directory is created with mode `0700` on Unix. The file is created with mode `0600`.

## 5. Connection

Opened once per process:

```go
func Open(path string) (*sql.DB, error)
```

Each connection runs these settings:

| Setting | Value | Reason |
|---------|-------|--------|
| `journal_mode` | `WAL` | Readers do not block the writer, so the TUI can read stats while saving. |
| `busy_timeout` | `5000` ms | Short waits instead of immediate `database is locked` errors. |
| `foreign_keys` | `ON` | Enforces relations if they are added later. |
| `synchronous` | `NORMAL` | Safe with WAL, and faster than `FULL`. |

The pool is limited to one writer connection (`SetMaxOpenConns` is set so writes do not contend within the process).

## 6. Migrations (Goose)

### 6.1 Layout

```
internal/store/
├── store.go          # Open()
├── migrate.go        # Up, Down, Status, embedded via embed.FS
└── migrations/
    └── 00001_create_attempts.sql
```

### 6.2 File format

```sql
-- +goose Up
CREATE TABLE attempts (...);

-- +goose Down
DROP TABLE attempts;
```

### 6.3 When migrations run

- On startup, the program runs `goose.Up` before any command that reads or writes data.
- If the database is newer than the binary (a higher migration version exists), the program refuses to start and says so. It does not run `Down`.
- `codeperminute db migrate status` prints the current version and pending migrations.
- `codeperminute db migrate up` and `down` are available for development. `down` asks for confirmation unless `--yes` is passed.

## 7. Queries (sqlc)

### 7.1 Layout

```
internal/store/
├── schema.sql        # sqlc schema: the current shape of all tables
├── queries/
│   └── attempts.sql  # named queries
└── db/               # generated, committed, do not edit
sqlc.yaml             # at the repository root
```

### 7.2 Configuration

```yaml
version: "2"
sql:
  - engine: "sqlite"
    schema: "internal/store/schema.sql"
    queries: "internal/store/queries"
    gen:
      go:
        package: "db"
        out: "internal/store/db"
        emit_json_tags: true
```

sqlc uses `schema.sql`, not the Goose files. The two are kept in step by hand.

### 7.3 Schema change rule

Every schema change touches both files in one commit:

1. Add a new Goose migration in `internal/store/migrations/`. This changes the real database.
2. Update `internal/store/schema.sql` to the same final shape. This changes what sqlc generates from.
3. Run `sqlc generate` and commit the regenerated `internal/store/db/`.

Checks that enforce the rule:

- **Migration test:** applies all Goose migrations to a fresh temp database, dumps the schema, and compares it to `schema.sql` after loading `schema.sql` into a second temp database. A mismatch fails the test.
- **CI drift check:** runs `sqlc generate` and fails if the output differs from what is committed.

Neither check updates the other file. A developer has to change both.

## 8. Access pattern

- `internal/history` is the only package that imports `internal/store/db`.
- Other packages depend on the `history.Repository` interface.
- Each saved session is one transaction, so a partial write cannot be read.

## 9. Failure handling

| Failure | Behavior |
|---------|----------|
| Parent directory cannot be created | Error with the path. Exit with a non-zero status. |
| File cannot be opened (permissions, locked by another program) | Error with the path and the cause. Exit. |
| Migration fails | Error with the migration version and message. The failed migration is rolled back by Goose. Exit. |
| Database is newer than the binary | Error: "database schema version N is newer than this program supports". Exit. |
| Corrupt file detected by SQLite | Error with the path. The program does not delete or overwrite the file. The user decides what to do. |

The program never deletes or replaces the database file automatically.

## 10. Testing

Testify is used for assertions and setup.

- **Repository tests** use a real SQLite file in `t.TempDir()`. No mocks.
- **Migration tests** cover Up on a fresh database, Down back to empty, and Up again.
- **Schema match test** described in section 7.3.
- **Concurrency test** that runs a reader and a writer at the same time and confirms no `database is locked` error with WAL and the busy timeout.
- **Failure tests** for a read-only directory and a newer-than-supported schema version.

## 11. Open items

None.
