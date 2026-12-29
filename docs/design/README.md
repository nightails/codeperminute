# CodePerMinute: Feature Design Documents

These documents describe how each planned feature will work, in enough detail to build and test it. They expand on the [development plan](../plans/DEVELOPMENT_PLAN.md), which covers scope, phases, and architecture.

| # | Document | Covers |
|---|----------|--------|
| 1 | [Typing engine](01-typing-engine.md) | Keystroke handling, whitespace rules, completion, and metrics |
| 2 | [Typing screen](02-typing-screen.md) | Bubble Tea typing view, key bindings, layout, and resize |
| 3 | [Results screen](03-results-screen.md) | End-of-session summary, mistakes list, and next actions |
| 4 | [Main menu and timed sessions](04-main-menu-and-timed-sessions.md) | Menu navigation, filters, random selection, and countdown |
| 5 | [Challenges](05-challenges.md) | JSON format, validation, categories, and filtering |
| 6 | [Data storage](06-data-storage.md) | SQLite, Goose migrations, sqlc, and the schema change rule |
| 7 | [History and statistics](07-history-and-stats.md) | Attempt records, stats, and the `history` and `stats` commands |
| 8 | [Command-line interface](08-cli.md) | Cobra command tree, flags, exit codes, and error output |
| 9 | [Configuration](09-configuration.md) | Config file, environment variables, precedence, and themes |
| 10 | [Logging](10-logging.md) | Diagnostic log file, levels, logged events, and panic handling |

## Conventions

- **Status** in each document is `Proposed` until the feature is implemented. Update it to `Implemented` when the work is merged.
- **Open items** list unresolved decisions. A document with no open items says so explicitly.
- Testing follows the plan: unit tests for logic, real SQLite for storage, golden tests for terminal output, and testify for assertions.
- Shared rules, such as the whitespace rule and the metric formulas, are defined once in their owning document and linked from the others.
