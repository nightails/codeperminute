# Phase 1 Implementation Plan: Challenge Model and Loader

**Status:** Completed
**Parent plan:** [DEVELOPMENT_PLAN.md](DEVELOPMENT_PLAN.md) — section 7, "Phase 1: Challenge model and loader"
**Related designs:** [05-challenges.md](../design/05-challenges.md), [08-cli.md](../design/08-cli.md), [10-logging.md](../design/10-logging.md)
**Goal:** Implement the challenge model, embedded JSON loader, validation, filtering, 15–20 starter Go challenges, and the `challenges list` / `challenges show <id>` commands.

**Exit criteria (from the development plan):**
- `codeperminute challenges list` and `codeperminute challenges show <id>` list and show challenges.
- Invalid data files fail tests.

---

## 0. Baseline and constraints

Before starting:
- Confirm the tree is clean and Phase 0 builds: `go test ./...` and `go vet ./...`.
- No new Go dependencies are needed. Phase 1 uses only `encoding/json`, `embed`, `io/fs`, `regexp`, `strings`, `text/tabwriter`, `testing/fstest`, and existing `github.com/stretchr/testify`.
- Follow existing `cmd/` conventions in `cmd/root.go`: commands return `*usageError` for usage failures (exit 2) and plain errors for runtime failures (exit 1); output goes to `cmd.OutOrStdout()`, not `os.Stdout`.
- Do not touch `internal/store/` or `sqlc` output. Phase 1 has no database work.
- Package `internal/challenge` must not import Cobra, Bubble Tea, or `internal/logging`. Logging of load results happens in `cmd/`.

---

## 1. Final deliverables

Files to add:

```
challenges/
├── embed.go                  # package challenges; //go:embed go/*.json
└── go/
    ├── algorithms.json
    ├── concurrency.json
    ├── errors.json
    ├── recursion.json
    ├── stdlib.json
    └── syntax.json
internal/challenge/
├── challenge.go              # Difficulty, Challenge, categories, helpers
├── validate.go               # validation rules + ValidationError
├── catalog.go                # file envelope, Load, Catalog, Filter
├── challenge_test.go
├── validate_test.go
├── catalog_test.go
├── filter_test.go
└── bundled_test.go
cmd/
├── challenges.go             # challenges, challenges list, challenges show
├── challenges_test.go
└── root.go                   # modified: load catalog in PersistentPreRunE, register command
docs/design/
└── 05-challenges.md          # Status: Implemented
```

---

## 2. Step-by-step implementation

### Step 1 — Define the challenge model (`internal/challenge/challenge.go`)

1. Create package `challenge` with exactly the model from design 05:
   ```go
   type Difficulty string

   const (
       Easy   Difficulty = "easy"
       Medium Difficulty = "medium"
       Hard   Difficulty = "hard"
   )

   type Challenge struct {
       ID         string     `json:"id"`
       Language   string     `json:"language"`
       Category   string     `json:"category"`
       Difficulty Difficulty `json:"difficulty"`
       Title      string     `json:"title"`
       Text       string     `json:"text"`
   }
   ```
2. Add the fixed category list as constants and a lookup:
   ```go
   const (
       CategorySyntax      = "syntax"
       CategoryRecursion   = "recursion"
       CategoryAlgorithms  = "algorithms"
       CategoryStdlib      = "stdlib"
       CategoryErrors      = "errors"
       CategoryConcurrency = "concurrency"
   )

   var Categories = []string{
       CategorySyntax, CategoryRecursion, CategoryAlgorithms,
       CategoryStdlib, CategoryErrors, CategoryConcurrency,
   }
   ```
   Provide `IsValidCategory(s string) bool` and `IsValidDifficulty(d Difficulty) bool`.
3. Provide `ParseDifficulty(s string) (Difficulty, error)`:
   - Accepts `"easy"`, `"medium"`, `"hard"`.
   - Returns `fmt.Errorf("unknown difficulty %q", s)` otherwise.
   - Used by CLI flags and validation.
4. Add ID validation: `^[a-z0-9-]+$` using a compiled package-level `regexp` (`IsValidID`). Reject empty IDs in validation before this check.

**Verify:** `go test ./internal/challenge/...` (package compiles; tests added in later steps).

---

### Step 2 — Implement validation (`internal/challenge/validate.go`)

1. Add a `ValidationError` that carries `File`, `ChallengeID`, and wraps the cause so `cmd/` can log design 10's "challenge file invalid" event without parsing strings:
   ```go
   type ValidationError struct {
       File        string
       ChallengeID string
       Err         error
   }

   func (e *ValidationError) Error() string { return e.Err.Error() }
   func (e *ValidationError) Unwrap() error { return e.Err }
   ```
2. Validate a decoded challenge in this fixed order, returning the exact messages from design 05 section 7:
   | Check | Exact message (`fmt.Errorf` format) |
   |-------|--------------------------------------|
   | Required field, checked in order `id`, `language`, `category`, `difficulty`, `title`, `text` | `%s: challenge %s: %s is required` |
   | ID format (`id` not matching `^[a-z0-9-]+$`) | `%s: challenge %s: invalid id` |
   | Difficulty not one of the three constants | `%s: challenge %s: unknown difficulty %q` |
   | Category not in the fixed list | `%s: challenge %s: unknown category %q` |
   | Title longer than 80 characters | `%s: challenge %s: title exceeds 80 characters` |
   | Text longer than 2000 characters | `%s: challenge %s: text exceeds 2000 characters` |
   - `%s` for file is the path as returned by the filesystem walk (e.g. `go/recursion.json`).
   - Required means `strings.TrimSpace(value) == ""` is rejected; do **not** trim or mutate the stored `Text`/`Title`.
   - Lengths are rune counts: `utf8.RuneCountInString`, max values inclusive (80 and 2000 allowed).
   - When `id` itself is missing, the message renders with the empty ID: `<file>: challenge : id is required`. Keep the template uniform rather than inventing a placeholder.
   - Wrap every validation failure in `*ValidationError{File: file, ChallengeID: ch.ID, Err: fmt.Errorf(...)}` so `errors.As` works while `Error()` stays exactly the design string.
3. Wrap file-level failures in `*ValidationError` with empty `ChallengeID`:
   - Invalid JSON: `fmt.Errorf("%s: invalid JSON: %w", file, err)`
   - Unsupported schema version: `fmt.Errorf("%s: unsupported schema_version %d", file, version)`

**Verify:** unit tests in Step 6 cover every row of the table.

---

### Step 3 — Implement the loader and catalog (`internal/challenge/catalog.go`)

1. Define the file envelope:
   ```go
   const currentSchemaVersion = 1

   type challengeFile struct {
       SchemaVersion int         `json:"schema_version"`
       Challenges    []Challenge `json:"challenges"`
   }
   ```
2. Implement `Load(fsys fs.FS) (*Catalog, error)`:
   - Walk `fsys` with `fs.WalkDir`; collect regular files ending in `.json`. Explicitly sort collected paths with `slices.Sort` so order is deterministic on every platform and filesystem implementation.
   - If no `.json` files are found, return an error: `no challenge files found`.
   - For each file in sorted order:
     1. Read with `fs.ReadFile`; on read error return the error (wrapped with the file path).
     2. `json.Unmarshal` into `challengeFile`; on error return `ValidationError` with `%s: invalid JSON: %w`.
     3. If `SchemaVersion != 1`, return `ValidationError` with `%s: unsupported schema_version %d`.
     4. For each challenge in array order:
        - Run validation from Step 2.
        - Check duplicate ID against `byID`; on duplicate return `%s: challenge %s: duplicate id (also in %s)` where the first `%s` is the current file and the last is the file where the ID was first seen.
        - Append to the ordered slice and record `byID[id] = ch` with its source file tracked in a parallel `idFile map[string]string`.
   - Preserve order: sorted file path, then array order inside each file. Duplicate check happens after field validation so a malformed challenge reports the malformed field first.
3. Implement the catalog:
   ```go
   type Catalog struct {
       challenges []Challenge
       byID       map[string]Challenge
       files      int
   }

   func (c *Catalog) All() []Challenge              // returns a copy (slices.Clone)
   func (c *Catalog) Get(id string) (Challenge, bool)
   func (c *Catalog) Filter(f Filter) []Challenge   // preserves catalog order
   func (c *Catalog) FileCount() int                // number of JSON files loaded, for DEBUG log
   ```
   - `All` and `Filter` never expose the internal slice.
   - `Get` returns a zero `Challenge` and `false` when absent.
4. Define `Filter` in `catalog.go` (or `filter.go`):
   ```go
   type Filter struct {
       Language   string
       Difficulty Difficulty
       Category   string
   }
   ```
   - Empty field means "any".
   - Exact, case-sensitive comparison (e.g. `GO` does not match `go`).
   - Keep catalog order.

**Verify:** `go build ./...`.

---

### Step 4 — Embed the bundled data (`challenges/embed.go`)

1. Create a small root-level package:
   ```go
   package challenges

   import "embed"

   //go:embed go/*.json
   var FS embed.FS
   ```
   - The embed lives here because Go's `//go:embed` cannot reference files outside the package directory, and the data must stay at `challenges/go/` per design 05.
   - `internal/challenge` does not import this package; only `cmd/` (and `bundled_test.go`) does.
   - `go/*.json` intentionally ignores non-JSON files.

**Verify:** after content is added in Step 6, `go test ./internal/challenge -run TestBundled` loads the real files.

---

### Step 5 — Write unit tests for model, validation, loader, and filter

Use `testing/fstest.MapFS` fixtures and table-driven tests with testify (`require` for setup/no-error conditions, `assert` for values). No temp files are needed.

1. `internal/challenge/validate_test.go`:
   - One case per validation row, asserting the exact full error string:
     - Invalid JSON (e.g. `go/bad.json` with `{not json`): error starts with `go/bad.json: invalid JSON:`.
     - Missing/wrong `schema_version`: missing (0) and `2` both produce `go/bad.json: unsupported schema_version <n>`.
     - Each missing required field (`id`, `language`, `category`, `difficulty`, `title`, `text`) produces the exact `<file>: challenge <id>: <field> is required`. Include the missing-`id` case.
     - Unknown difficulty (`"impossible"`).
     - Unknown category (`"networking"`).
     - Invalid ID (`"Go_Fib"`, `"Go-Fib"`, `"go fib"`).
     - Duplicate ID across two files (`go/a.json`, `go/b.json`) and within the same file; assert the message names the second file first and the original file in parentheses.
     - Text of 2001 runes rejected; 2000 runes accepted (use ASCII + one multi-byte rune case to prove rune counting).
     - Title of 81 runes rejected; 80 accepted.
     - `errors.As(err, &*ValidationError)` and fields `File`/`ChallengeID` populated.
2. `internal/challenge/catalog_test.go`:
   - Loads a valid multi-file `MapFS`; asserts `All()` order is sorted by file path then array order, `Get` found/missing, `FileCount`, and `All()` returns a copy (mutating the returned slice does not change the catalog).
   - Determinism: call `Load` twice on the same FS and assert identical ordered results.
   - Empty FS (no `.json`) returns the "no challenge files found" error.
3. `internal/challenge/filter_test.go`:
   - Empty filter returns everything in order.
   - Single-field filters: language, difficulty, category.
   - Multi-field filter (AND semantics).
   - No match returns empty, non-nil or nil is fine as long as `len == 0` (CLI handles empty output).
   - Case-sensitive behavior: `Filter{Language: "GO"}` matches nothing.
   - Result order equals catalog order.
4. `internal/challenge/bundled_test.go`:
   - `Load(challenges.FS)` succeeds.
   - `len(cat.All()) >= 15` (Phase 7 will grow this to 50+; do not hard-code 18 in a way that blocks growth).
   - Every fixed category appears at least once.
   - Every difficulty (`easy`, `medium`, `hard`) appears at least once.
   - Every challenge has `Language == "go"`, no trailing whitespace on any line of `Text`, and indentation uses tabs or spaces consistently with the snippet (basic content check: no line ends with a space/tab).
   - Each JSON file is readable and has `schema_version: 1` (covered by `Load`).

**Verify:**
```sh
go test ./internal/challenge/... -v
```
All tests pass, including bundled data.

---

### Step 6 — Add 15–20 starter Go challenges (`challenges/go/*.json`)

1. Create six files, one per category, each shaped as:
   ```json
   {
     "schema_version": 1,
     "challenges": [
       {
         "id": "go-fib-recursive",
         "language": "go",
         "category": "recursion",
         "difficulty": "medium",
         "title": "Recursive fibonacci",
         "text": "func fib(n int) int {\n\tif n < 2 {\n\t\treturn n\n\t}\n\treturn fib(n-1) + fib(n-2)\n}"
       }
     ]
   }
   ```
2. Author these 18 challenges (3 per category):

   | File | ID | Difficulty | Title |
   |------|----|------------|-------|
   | `go/recursion.json` | `go-factorial-recursive` | easy | Recursive factorial |
   | `go/recursion.json` | `go-fib-recursive` | medium | Recursive fibonacci |
   | `go/recursion.json` | `go-tree-walk` | medium | Depth-first tree walk |
   | `go/syntax.json` | `go-struct-literal` | easy | Struct literal |
   | `go/syntax.json` | `go-defer-close` | easy | Deferred close |
   | `go/syntax.json` | `go-closure-counter` | medium | Closure counter |
   | `go/algorithms.json` | `go-binary-search` | medium | Binary search |
   | `go/algorithms.json` | `go-bubble-sort` | medium | Bubble sort |
   | `go/algorithms.json` | `go-memoize` | hard | Memoized function |
   | `go/stdlib.json` | `go-http-get` | easy | HTTP GET request |
   | `go/stdlib.json` | `go-read-file` | easy | Read a file |
   | `go/stdlib.json` | `go-json-unmarshal` | medium | Unmarshal JSON |
   | `go/errors.json` | `go-errors-is` | easy | Check wrapped error with errors.Is |
   | `go/errors.json` | `go-error-wrap` | medium | Wrap an error with context |
   | `go/errors.json` | `go-custom-error` | medium | Custom error type |
   | `go/concurrency.json` | `go-mutex-counter` | easy | Mutex-protected counter |
   | `go/concurrency.json` | `go-select-timeout` | medium | Select with timeout |
   | `go/concurrency.json` | `go-worker-pool` | hard | Worker pool |

3. Content rules for every entry (design 05 section 9):
   - Valid Go code, or a complete, self-contained fragment with no undefined helpers.
   - `gofmt` style: tabs for indentation, no trailing spaces, no trailing newline in `text`.
   - Self-contained and accurate; each snippet must be real, idiomatic Go suitable for the category.
   - Difficulty size bands: easy < 150 characters, medium 150–500, hard 500–2,000. Adjust the snippet if it falls outside its band.
   - IDs lowercase, letters/digits/hyphens only, unique across files.
   - File array order is the display order; keep it as listed above.

**Verify:**
```sh
go test ./internal/challenge/... -run TestBundled -v
```

---

### Step 7 — Implement `challenges list` and `challenges show` (`cmd/challenges.go`)

Follow the pattern in `cmd/root.go` and design 08. Keep all logic in `internal/challenge`; `cmd/` only parses flags and formats output.

1. Define the command tree:
   - Parent `challengesCmd`:
     - `Use: "challenges"`, `Short: "Browse available challenges"`.
     - No `RunE` (Cobra prints its help).
   - `list`:
     - `Use: "list"`, `Short: "List available challenges"`, `Args: usageArgs(cobra.NoArgs)`.
     - Flags:
       - `--lang string` — filter by language
       - `--difficulty string` — filter by difficulty (`easy`, `medium`, `hard`)
       - `--category string` — filter by category
       - `--json` bool — output as JSON
   - `show <id>`:
     - `Use: "show <id>"`, `Short: "Show a challenge without starting a session"`, `Args: usageArgs(cobra.ExactArgs(1))`.
2. Register in `cmd/root.go` `init()`: `rootCmd.AddCommand(startCmd, versionCmd, challengesCmd)`.
3. Load the catalog once in `cmd/root.go` `PersistentPreRunE`, after `setupLogging()`:
   ```go
   cat, err := challenge.Load(challenges.FS)
   if err != nil {
       var ve *challenge.ValidationError
       if errors.As(err, &ve) {
           logger.Error("challenge file invalid",
               "file", ve.File, "challenge_id", ve.ChallengeID, "error", err)
       }
       return err
   }
   catalog = cat
   logger.Debug("challenge catalog loaded",
       "files", cat.FileCount(), "challenges", len(cat.All()))
   ```
   - Store in package-level `var catalog *challenge.Catalog` in `cmd/root.go` (or a small `cmd/app.go` if preferred).
   - Never log challenge text; only counts and IDs per design 10.
   - A load failure returns a plain error (exit 1) and root prints `codeperminute: <validation message>`.
4. `challenges list` behavior:
   - Build `challenge.Filter` from flags:
     - Empty `--lang`/`--category`/`--difficulty` means "any".
     - Non-empty `--difficulty`: use `challenge.ParseDifficulty`; on error return `&usageError{fmt.Errorf("challenges list: unknown difficulty %q", raw)}`.
     - Non-empty `--category`: use `challenge.IsValidCategory`; on error return `&usageError{fmt.Errorf("challenges list: unknown category %q", raw)}`.
     - `--lang` is passed through as-is (exact match; unknown language simply yields no results).
   - Call `catalog.Filter(f)`.
   - Plain text output (default), written to `cmd.OutOrStdout()` using `text/tabwriter`:
     - Header: `ID	LANGUAGE	CATEGORY	DIFFICULTY	TITLE`
     - One row per challenge in catalog order with the same five values.
     - `tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)`, flush before returning.
     - With no matches, print only the header row and exit 0.
   - `--json` output:
     - Marshal `[]challenge.Challenge` with `json.MarshalIndent(list, "", "  ")` and append `\n`.
     - Empty result must be `[]\n`, not `null` (initialize a non-nil slice when filtering yields none, e.g. `result := make([]Challenge, 0, len(c.challenges))`).
     - Field order matches struct order: `id`, `language`, `category`, `difficulty`, `title`, `text`.
5. `challenges show <id>` behavior:
   - `ch, ok := catalog.Get(args[0])`; if not found return `fmt.Errorf("challenges show: challenge %q not found", args[0])` (plain error, exit 1).
   - Write plain text to `cmd.OutOrStdout()`:
     ```text
     <Title>
     ID: <ID>
     Language: <Language>
     Category: <Category>
     Difficulty: <Difficulty>

     <Text>
     ```
   - Exactly one blank line between metadata and text. Ensure output ends with a newline without altering text: print `Text` and append `\n` only if it does not already end with one.
   - No colors, no ANSI codes, so it can be piped to a file.

**Verify:**
```sh
make build
./bin/codeperminute challenges list
./bin/codeperminute challenges show go-fib-recursive
```

---

### Step 8 — Add CLI tests (`cmd/challenges_test.go`)

Reuse `runCLI` from `cmd/root_test.go`. Because Cobra flag values persist between in-process runs, add a helper that resets the `challenges list` flags to their defaults and clears `Changed` before/after each test (for example, via `t.Cleanup` in `runCLI` or a dedicated `resetFlags(t)` helper).

Cover at least:
- `challenges list` prints the header and 18 rows (assert line count / contains known IDs/titles).
- `challenges list --lang go` returns all 18; `--difficulty easy` returns only easy challenges; `--category recursion` returns only recursion challenges; combined `--lang go --difficulty medium --category recursion` returns only the medium recursion challenges (`go-fib-recursive`, `go-tree-walk`).
- `challenges list --json`: output unmarshals into `[]challenge.Challenge`, every entry has all fields, no trailing garbage.
- `challenges list --lang rust` (no matches): plain output has header only; `--json` output is exactly `[]\n`; no error.
- `challenges list --difficulty hardest` returns a `*usageError` with message containing `challenges list: unknown difficulty "hardest"`.
- `challenges list --category networking` returns a `*usageError` with message containing `challenges list: unknown category "networking"`.
- `challenges show go-fib-recursive` prints title, all metadata fields, blank line, and the exact snippet text; output ends in `\n`.
- `challenges show does-not-exist` returns a non-usage error with `challenges show: challenge "does-not-exist" not found`.
- `challenges show` with no arguments and with two arguments returns a `*usageError`.
- `challenges --help` lists both `list` and `show` with short descriptions.
- Existing root tests (`version`, unknown command/flag, help) still pass unchanged.

**Verify:**
```sh
go test ./cmd/... -v
```

---

### Step 9 — Final checks, docs, and commit

1. Update `docs/design/05-challenges.md` front matter `**Status:** Proposed` to `**Status:** Implemented` (per `docs/design/README.md` convention). Do not mark `08-cli.md` implemented yet because it covers commands from later phases.
2. Run all quality gates:
   ```sh
   gofmt -l .
   go vet ./...
   go test ./...
   golangci-lint run ./...
   make build
   ```
   `gofmt -l .` must print nothing. `go tool sqlc generate` must not change anything (Phase 1 does not touch sqlc files).
3. Manual CLI smoke checks:
   ```sh
   ./bin/codeperminute challenges list
   ./bin/codeperminute challenges list --lang go --difficulty medium
   ./bin/codeperminute challenges list --json | head
   ./bin/codeperminute challenges show go-fib-recursive
   ./bin/codeperminute challenges show does-not-exist; echo "exit=$?"      # exit=1
   ./bin/codeperminute challenges list --difficulty hardest; echo "exit=$?" # exit=2
   ./bin/codeperminute challenges show; echo "exit=$?"                    # exit=2
   ```
4. Commit in logical slices (conventional commits), e.g.:
   - `feat(challenge): add challenge model, loader, validation, and filtering`
   - `feat(challenge): add 18 starter Go challenges`
   - `feat(cli): add challenges list and show commands`
   - `test(challenge): cover validation, filtering, bundled data, and CLI output`

---

## 3. Test matrix summary

| Area | Test file | Key cases |
|------|-----------|------------|
| Model/parse | `challenge_test.go` | difficulty parsing, valid/invalid IDs, category validity |
| Validation | `validate_test.go` | every design 05 section 7 error row, rune limits, duplicate IDs |
| Loader/catalog | `catalog_test.go` | sorted file order, array order, determinism, `All` copy, `Get`, no files |
| Filter | `filter_test.go` | empty/single/multi filters, exact/case-sensitive, order preserved |
| Bundled content | `bundled_test.go` | >=15 challenges, all categories/difficulties, Go-only, no trailing whitespace |
| CLI | `cmd/challenges_test.go` | list text/JSON, filters, empty result, show output, unknown ID, usage errors, help |

---

## 4. Definition of done (Phase 1)

- [x] `internal/challenge` exposes `Difficulty`, `Challenge`, `Catalog`, `Filter`, `Load`, and validation errors matching design 05 exactly.
- [x] `challenges/go/*.json` contains 18 valid Go challenges with `schema_version: 1`, covering all six categories and three difficulties.
- [x] `challenges list` supports `--lang`, `--difficulty`, `--category`, `--json` and deterministic ordering.
- [x] `challenges show <id>` prints title, metadata, and text in plain text; unknown IDs exit 1; bad args/flags exit 2.
- [x] Catalog load logs `DEBUG "challenge catalog loaded"` with `files` and `challenges`, and `ERROR "challenge file invalid"` with `file`, `challenge_id`, `error`.
- [x] All tests pass, including bundled data tests and CLI tests; `go vet ./...`, `gofmt -l .`, and `golangci-lint run ./...` are clean.
- [x] `make build` produces a working binary demonstrating both commands.
- [x] `docs/design/05-challenges.md` status updated to `Implemented`.

## 5. Out of scope for Phase 1

- Typing engine, metrics, Bubble Tea UI, results/menu (Phases 2–4).
- History, SQLite, Goose migrations, sqlc queries (Phase 5).
- Config file and `CPM_*` environment overrides (Phase 6).
- Wiring `start` to a real session; `start` remains a placeholder until Phase 3.
- Expanding the catalog beyond 18 challenges (Phase 7).
- User-defined challenge directories and non-Go languages (Future Features).
