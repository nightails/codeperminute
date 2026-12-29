# Design: Logging

**Status:** Proposed
**Plan reference:** Phase 0 and the `internal/logging` entry in section 6 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Package:** `internal/logging`
**Depends on:** [CLI](08-cli.md), [Configuration](09-configuration.md), [Data storage](06-data-storage.md)

## 1. Purpose

Logging records what the program did and what went wrong, so problems can be diagnosed after the fact. The user should not see logs during normal use, because the terminal belongs to the typing screen. Logs are written to a file that the user can read or attach to a bug report.

Logging is for diagnosis only. It is not user data. Attempt results stay in the database (see [history and stats](07-history-and-stats.md)).

## 2. Scope

**In scope**

- A logger built on the standard library `log/slog`.
- A log file in the user state directory.
- Levels, and how `--verbose` and the `log_level` setting control them.
- The list of events that are logged.
- What must never be logged.
- Handling of panics and log file failures.

**Out of scope**

- Remote log shipping, metrics, or tracing. The app has no network features.
- Log rotation beyond a single size-based rotation at startup.
- Logging user keystrokes or typed text (see section 6).

## 3. Technology

- **`log/slog`** from the standard library. No new dependency.
- **Text handler** (`slog.NewTextHandler`), so lines are readable without a tool. Each line has a timestamp, level, message, and key-value fields.
- No global logger. The logger is created in the root command and passed to the packages that need it.

Example line:

```
time=2026-12-29T10:14:02.381Z level=INFO msg="session saved" challenge_id=go-fib-recursive mode=free completed=true wpm=58.2 errors=3
```

## 4. Location

| Platform | Path |
|----------|------|
| Linux and macOS | `$XDG_STATE_HOME/codeperminute/codeperminute.log`, or `~/.local/state/codeperminute/codeperminute.log` if `XDG_STATE_HOME` is not set |
| Windows | `%LOCALAPPDATA%\codeperminute\codeperminute.log` |

- The state directory is used for logs, which is the XDG convention. The database stays in the data directory (see [data storage](06-data-storage.md)).
- The directory is created with mode `0700` on Unix. The file is created with mode `0600`.
- The file is opened in append mode.
- The path is shown by `codeperminute config` as `log_file` (see [configuration](09-configuration.md#7-the-config-command)).

## 5. Levels and controls

| Level | Used for |
|-------|----------|
| `DEBUG` | Detailed flow: each command step, catalog counts, timing values |
| `INFO` | Normal lifecycle: startup, migrations applied, session started and finished, save succeeded |
| `WARN` | Something was wrong but the program continued: unknown config key, log file rotation, save retried |
| `ERROR` | An operation failed: database open failed, migration failed, save failed, panic |

### 5.1 Default level

- Default: `WARN`. Normal use writes almost nothing to the log file.
- `log_level` in the config file or `CPM_LOG_LEVEL` sets the level. Accepted values: `debug`, `info`, `warn`, `error`.
- `--verbose` sets the level to `DEBUG` for that run. It takes priority over the config file and environment, the same as other flags.

### 5.2 Precedence

The rules follow the [configuration precedence](09-configuration.md#6-precedence): defaults, then config file, then environment, then flags.

## 6. Events

### 6.1 Logged events

| Level | Event | Fields |
|-------|-------|--------|
| INFO | Program started | `version`, `db_path`, `log_level`, `config_file` (or `none`) |
| WARN | Unknown config key | `key`, `file` |
| INFO | Config loaded | `file`, `source_count` |
| INFO | Migrations applied | `from_version`, `to_version` |
| ERROR | Database open or migration failed | `db_path`, `error` |
| WARN | Database newer than program | `db_version`, `program_max` |
| DEBUG | Challenge catalog loaded | `files`, `challenges` |
| ERROR | Challenge file invalid | `file`, `challenge_id`, `error` |
| INFO | Session started | `challenge_id`, `mode`, `time_limit` |
| INFO | Session finished | `challenge_id`, `mode`, `completed`, `elapsed`, `wpm`, `errors` |
| INFO | Session saved | `challenge_id` |
| ERROR | Session save failed | `challenge_id`, `error` |
| DEBUG | Screen change | `from`, `to` |
| ERROR | Panic recovered | `error`, `stack` |
| WARN | Log file rotated | `path`, `size` |
| WARN | Log file unavailable | `path`, `error` |

### 6.2 Never logged

- Keystrokes, typed characters, or the contents of the typing buffer.
- Challenge text, which is the content of the snippets.
- The per-character error list. Summary counts are logged, not positions.
- Database contents beyond the summary fields in the table above.

The reason is privacy and noise. A log that records typing would reveal what the user was practicing and would grow quickly. The only data that appears is what is needed to explain an event.

### 6.3 Timing

- The session start and finish events are logged once each, not on every tick.
- Screen changes are DEBUG only, so they do not appear at the default level.

## 7. Failure handling

| Situation | Behavior |
|-----------|----------|
| Log directory cannot be created | Logging is disabled for the run. One warning is printed to stderr before any screen is drawn. The program continues. |
| Log file cannot be opened | Same as above. |
| Log file write fails during a run | The error is ignored by the logger. The program continues. Logging never causes a command to fail. |
| Log file is larger than 5 MB at startup | Rotate: the current file is renamed to `codeperminute.log.1` (replacing any older `.1`), and a new file starts. Logged as WARN. |

Logging is best effort. No feature depends on a log line being written.

## 8. Panics

- The root command recovers panics from the TUI and from commands.
- The panic value and stack trace are written to the log at ERROR level.
- The terminal is restored before the message is printed. The message names the log file, for example: `codeperminute: unexpected error, details in /home/user/.local/state/codeperminute/codeperminute.log`.
- The program exits with code `1` (see [CLI](08-cli.md#5-exit-codes)).

## 9. Output rules

- Logs never go to stdout or stderr during the TUI. Writing there would corrupt the screen.
- Outside the TUI, errors are printed to stderr as described in the [CLI error output rules](08-cli.md#8-error-output), and the same error is also logged.
- The `--verbose` flag does not print logs to the terminal. It only changes the file's level.

## 10. Code layout

```
internal/logging/
├── logging.go      # New(opts) (*slog.Logger, io.Closer, error): builds the handler and file
├── rotate.go       # Size check and single rotation at startup
└── path.go         # Platform log directory resolution
```

- `New` returns a no-op logger (`slog.New(slog.DiscardHandler)`) when the file cannot be opened, so callers never check for nil.
- The root command creates the logger in `PersistentPreRunE` and closes it in `PersistentPostRunE`.
- The TUI receives the logger as a dependency. Screen models log through it and never create their own.

## 11. Testing

Testify is used for assertions.

- **Level tests:** with each level setting, check which events appear in a buffer.
- **Precedence tests:** `--verbose` overrides the config file and the environment.
- **Never-logged test:** run a typing session with a known target and typed text, then check that the log contains neither the typed text nor the target text.
- **Failure tests:** read-only log directory falls back to the discard logger and prints one warning.
- **Rotation tests:** a file over 5 MB is renamed at startup, and the new file is created.
- **Panic test:** a forced panic in a command writes a stack trace to the log and returns exit code `1`.

## 12. Open items

None.
