# CodePerMinute

**Practice typing real code, right from your terminal.**

CodePerMinute is a terminal app that measures your typing speed with coding challenges instead of prose. Forgot how to write that recursive function? Relying on autocomplete for syntax you should know by heart? CodePerMinute helps you rebuild that muscle memory and sharpen your coding speed.

> **Status:** In development. See the [development plan](docs/plans/DEVELOPMENT_PLAN.md) for the roadmap.

## ✨ Features

- **Code challenges** with real snippets, starting with Go
- **Live feedback** on WPM, CPM, accuracy, and errors as you type
- **IDE-style editing:** Enter auto-indents and Tab inserts the snippet's indentation
- **Correct mistakes** with Backspace. Mistakes still count toward your errors
- **Filter challenges** by language, category, and difficulty
- **Track progress** with a local history and stats, stored in SQLite
- **Time-limited sessions** for quick practice
- **Single binary** for Linux, macOS, and Windows. No runtime dependencies

## 📦 Installation

Requires [Go](https://go.dev/dl/) 1.27 or later.

```sh
go install github.com/nightails/codeperminute@latest
```

## 🚀 Usage

Launch the interactive menu:

```sh
codeperminute
```

Start a session directly:

```sh
codeperminute start --lang go --difficulty medium
codeperminute start --id <challenge-id>
codeperminute start --time 5m
```

Browse challenges and your results:

```sh
codeperminute challenges list --lang go
codeperminute challenges show <challenge-id>
codeperminute history --limit 10
codeperminute stats
```

Run `codeperminute --help` or `codeperminute <command> --help` for all options.

### 🚩 Global flags

| Flag | Description |
|------|-------------|
| `--config <path>` | Use a specific config file |
| `--no-save` | Do not record the result |
| `--verbose` | Write debug messages to the log file |

## 📊 Metrics

| Metric | Formula |
|--------|---------|
| **CPM** | Correct characters ÷ elapsed minutes |
| **WPM** | CPM ÷ 5 (the standard convention, so results are comparable to other typing tools) |
| **Accuracy** | Correct keystrokes ÷ total keystrokes × 100 |
| **Errors** | Incorrect keystrokes, including ones later corrected with Backspace |

Elapsed time runs from your first keystroke to your last correct character.

## ⚙️ Configuration

CodePerMinute reads an optional config file at `~/.config/codeperminute/config.yaml`. Settings can also be set with environment variables prefixed with `CPM_`, and command-line flags take the highest priority.

Configurable options include the default language and difficulty, the database path, whether results are saved, the color theme, and whether live WPM is shown.

Your data is stored locally in `$XDG_DATA_HOME/codeperminute/codeperminute.db` (or `~/.local/share/codeperminute/` if `XDG_DATA_HOME` is not set). Nothing is sent over the network.

Diagnostic logs are written to `$XDG_STATE_HOME/codeperminute/codeperminute.log` (or `~/.local/state/codeperminute/`). Logs record events and errors, never what you type. Set `log_level` to `info` or `debug` for more detail, or run with `--verbose` for one session.

## 🗺️ Roadmap

- [x] Project plan
- [x] Challenge catalog, validation, and browsing CLI
- [ ] Typing engine and live metrics
- [ ] Interactive terminal UI
- [ ] Local history and statistics
- [ ] Configuration and 50+ Go challenges
- [ ] First release (v0.1.0)

**Future:** user-defined challenges, and more languages such as C++ and Rust.

## 🧰 Built With

- [Go](https://go.dev/)
- [Cobra](https://github.com/spf13/cobra) for commands and flags
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the terminal UI
- [SQLite](https://www.sqlite.org/) via [modernc.org/sqlite](https://gitlab.com/cznic/sqlite), with [Goose](https://github.com/pressly/goose) for migrations and [sqlc](https://sqlc.dev/) for queries
- [testify](https://github.com/stretchr/testify) for tests

## 🤝 Contributing

The project is still early. The [development plan](docs/plans/DEVELOPMENT_PLAN.md) describes the architecture, phases, and testing strategy. Issues and pull requests are welcome once the first version is available.

## 📄 License

This project is licensed under the MIT License.
