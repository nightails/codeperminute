# Design: Command-Line Interface (Cobra)

**Status:** Proposed (Phase 0 and Phase 1 commands are implemented: `version`, `challenges list`, `challenges show`)
**Plan reference:** Phase 0 and section 4.5 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Package:** `cmd/`
**Depends on:** all other feature designs

## 1. Purpose

The CLI is the entry point for CodePerMinute. It parses commands and flags with Cobra, then calls the internal packages. It does not hold scoring, storage, or typing logic. Running the program with no arguments opens the interactive menu.

## 2. Scope

**In scope**

- The command tree and flags.
- Argument validation and error messages.
- Global flags.
- Exit codes.
- Help text.

**Out of scope**

- What each screen does (see the screen designs).
- Config file handling (see [configuration](09-configuration.md)).

## 3. Command tree

```
codeperminute                             launch the interactive menu
codeperminute start                       start a session
codeperminute challenges list             list challenges
codeperminute challenges show <id>        print a challenge without starting
codeperminute history                     list past attempts
codeperminute stats                       show statistics
codeperminute config                      show effective configuration
codeperminute db migrate up|down|status   manage the database schema
codeperminute version                     print the version
```

### 3.1 `start`

| Flag | Type | Description |
|------|------|-------------|
| `--lang` | string | Filter by language |
| `--difficulty` | `easy\|medium\|hard` | Filter by difficulty |
| `--category` | string | Filter by category |
| `--id` | string | Start a specific challenge. Cannot be combined with the filters. |
| `--time` | duration | Timed session, for example `90s` or `5m`. Range rules are in [menu and timed sessions](04-main-menu-and-timed-sessions.md#6-timed-sessions). |

With no flags, `start` picks a random challenge (the same as the menu's random option).

### 3.2 `challenges list`

| Flag | Description |
|------|-------------|
| `--lang`, `--difficulty`, `--category` | Filters, as above |
| `--json` | Output as JSON |

Columns: ID, language, category, difficulty, title.

### 3.3 `challenges show <id>`

Prints the title, metadata, and the challenge text. Output is plain text so it can be piped to a file. Does not start a session.

### 3.4 `history` and `stats`

Flags and output are defined in [history and stats](07-history-and-stats.md#6-commands).

### 3.5 `config`

Prints each effective setting and where it came from (default, file, environment, or flag). See [configuration](09-configuration.md#7-the-config-command).

### 3.6 `db migrate`

| Subcommand | Behavior |
|------------|----------|
| `up` | Apply all pending migrations |
| `down` | Roll back the last migration. Asks for confirmation unless `--yes`. |
| `status` | Print the current version and pending migrations |

See [data storage](06-data-storage.md#6-migrations-goose).

## 4. Global flags

| Flag | Description |
|------|-------------|
| `--config <path>` | Use this config file instead of the default location |
| `--no-save` | Do not record results for this run |
| `--verbose` | Write debug-level messages to the log file. Nothing extra is printed to the terminal. See [logging](10-logging.md#5-levels-and-controls). |
| `--help`, `-h` | Show help for the command |

Global flags apply to every command. `--no-save` has no effect on commands that do not save.

## 5. Exit codes

| Code | Meaning |
|------|---------|
| `0` | Success, including a user quitting normally |
| `1` | Runtime error (database, file, or unexpected failure) |
| `2` | Usage error (unknown flag, invalid value, conflicting flags) |
| `130` | Interrupted (Ctrl+C) outside the TUI |

Usage errors print the error and a hint to run `--help`.

## 6. Structure

```
cmd/
├── root.go         # root command, global flags, launches the menu when no subcommand
├── start.go
├── challenges.go   # parent for list and show
├── history.go
├── stats.go
├── config.go
├── db.go           # parent for migrate
└── version.go
```

Each command file:

1. Declares the command and its flags.
2. Validates arguments and returns usage errors.
3. Builds dependencies (config, logger, store, catalog) through a shared `app` value.
4. Calls one function in `internal/` and prints the result.

Dependencies are created in `root.go`'s `PersistentPreRunE`, so each command receives the same config, logger, and database handle. The logger is closed in `PersistentPostRunE`. Panics are recovered in the root command (see [logging](10-logging.md#8-panics)).

## 7. Version

- `codeperminute version` prints the version, commit, and build date.
- These values are set with `-ldflags -X` at build time. Development builds show `dev`.
- The same values are used by GoReleaser (see Phase 8).

## 8. Error output

- Errors go to stderr. Normal output goes to stdout, so commands can be piped.
- Error messages are one line, starting with the command name, for example: `codeperminute: start: unknown difficulty "hardest"`.
- Stack traces are never printed to the terminal. They go to the log file (see [logging](10-logging.md#8-panics)).
- Errors that come from a failed operation are also logged at ERROR level.

## 9. Edge cases

| Case | Expected behavior |
|------|-------------------|
| `start --id` with `--lang` | Usage error: `--id cannot be combined with filters`. |
| `start --time 5s` | Usage error with the allowed range. |
| Unknown command | Usage error with the list of similar commands. |
| Missing argument for `challenges show` | Usage error. |
| `--config` file does not exist | Runtime error with the path. |
| Output piped to `head` | Program exits quietly on broken pipe without a stack trace. |

## 10. Testing

- **Command tests** that run the root command with arguments and capture stdout and stderr. Assertions use testify.
- **Usage error tests** for each rule in section 9.
- **Integration tests** that build the binary and run it against a temp config and database (see the testing strategy in the plan).
- **Help output tests** that check every command has a short description.

## 11. Open items

None.
