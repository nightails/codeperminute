# Design: Configuration

**Status:** Proposed
**Plan reference:** Phase 6, section 4.6 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Package:** `internal/config`
**Depends on:** [CLI](08-cli.md)

## 1. Purpose

Configuration lets the user change defaults without passing flags every time. It covers filter defaults, storage location, whether results are saved, and display preferences. Settings come from four places, in a fixed order of priority.

## 2. Scope

**In scope**

- Settings and their defaults.
- The config file format and location.
- Environment variable overrides.
- Precedence rules.
- The `config` command.
- The color theme option.

**Out of scope**

- Per-challenge settings.
- Remote or synced settings.

## 3. Settings

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `default_language` | string | `go` | Language used when no `--lang` is given |
| `default_difficulty` | string | _(none)_ | Difficulty used when no `--difficulty` is given. Empty means any. |
| `db_path` | string | `$XDG_DATA_HOME/codeperminute/codeperminute.db` | Database file location |
| `save_results` | bool | `true` | Save results to history after each session |
| `theme` | string | `default` | One of `default`, `high-contrast`, `no-color` |
| `show_live_wpm` | bool | `true` | Show WPM and CPM during typing |
| `log_level` | string | `warn` | Log file level: `debug`, `info`, `warn`, or `error`. `--verbose` overrides it for one run. See [logging](10-logging.md#5-levels-and-controls). |

Config keys use `snake_case`. These are the names used in the file, the environment, and the `config` output.

## 4. File

- Default location: `~/.config/codeperminute/config.yaml`.
  - On Windows: `%APPDATA%\codeperminute\config.yaml`.
  - If `XDG_CONFIG_HOME` is set, it is used instead of `~/.config`.
- Format: YAML.
- The file is optional. If it does not exist, defaults apply and nothing is written.
- Only the keys in section 3 are accepted. Unknown keys are reported as a warning, and the program still starts.

Example:

```yaml
default_language: go
default_difficulty: medium
save_results: true
theme: default
```

The program never writes the config file automatically. Changes are made by the user with an editor.

## 5. Environment variables

- Each key has an environment variable with the prefix `CPM_` and the key in upper case. Examples: `CPM_DEFAULT_LANGUAGE`, `CPM_SAVE_RESULTS`, `CPM_DB_PATH`.
- Booleans accept `true`, `false`, `1`, and `0`.
- An invalid value is a usage error that names the variable.

## 6. Precedence

From lowest to highest:

1. Built-in defaults.
2. Config file.
3. Environment variables.
4. Command-line flags.

Each setting takes the value from the highest-priority source that sets it. For example, `CPM_SAVE_RESULTS=false` overrides `save_results: true` in the file, and `--no-save` overrides both.

The `--config` flag changes which file is read at step 2. It does not change the order.

## 7. The `config` command

```
$ codeperminute config
KEY                 VALUE                                   SOURCE
default_language    go                                      default
default_difficulty  medium                                  file
save_results        false                                   env (CPM_SAVE_RESULTS)
theme               default                                 default
db_path             /home/user/.local/share/.../codeperminute.db   default
log_level           warn                                    default
log_file            /home/user/.local/state/.../codeperminute.log  default
config file         /home/user/.config/codeperminute/config.yaml   (found)
```

- Shows every key, its effective value, and where that value came from. `log_file` is derived from the platform rules in [logging](10-logging.md#4-location) and is shown for reference, not as a setting.
- `--json` outputs the same data.
- The command does not change any settings. Editing is done in the file or with environment variables.

## 8. Themes

| Theme | Description |
|-------|-------------|
| `default` | Colors for correct, incorrect, and corrected characters, with underline and reverse video as well |
| `high-contrast` | Brighter colors and bold text for low-contrast terminals |
| `no-color` | No color. Uses underline, reverse video, bold, and dim only |

Every theme keeps the non-color cues (underline for errors, reverse video for the cursor), so the screen stays readable without color. The theme is applied by [the typing screen](02-typing-screen.md) and the [results screen](03-results-screen.md).

## 9. Validation

| Problem | Behavior |
|---------|----------|
| File is not valid YAML | Runtime error with the path and line number. Program does not start. |
| Unknown key | Warning on stderr. Program starts. |
| Wrong type for a value (for example, `save_results: maybe`) | Usage error that names the key and the source. |
| Unknown theme | Usage error listing valid themes. |
| Unknown language in `default_language` | Usage error listing available languages. |
| `default_difficulty` not one of the valid values | Usage error. |

## 10. Testing

- **Precedence tests** that set the same key in each source and check which value wins. This covers every row of section 6.
- **Environment parsing tests** for each type, including invalid values.
- **File tests** using `t.TempDir()` for valid, invalid, and missing files.
- **`config` output tests** that check the source labels.
- **Theme tests** that check the `no-color` theme produces no color codes.

Tests use testify. Environment variables are set with `t.Setenv`, which restores them after each test.

## 11. Open items

None.
