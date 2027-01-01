# Design: Challenges

**Status:** Implemented
**Plan reference:** Phase 1 and Phase 7, sections 4.3 and 12 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Package:** `internal/challenge`, data in `challenges/go/`
**Depends on:** nothing

## 1. Purpose

Challenges are the text the user types. They are code snippets with a title, language, category, and difficulty. This document covers how challenges are stored, loaded, validated, and filtered. It does not cover how they are typed (see [typing engine](01-typing-engine.md)).

## 2. Scope

**In scope**

- The challenge model and difficulty levels.
- JSON file format, embedded in the binary.
- Loading, validation, and duplicate detection.
- Listing, filtering, and lookup by ID.
- Initial content: 18 Go challenges in Phase 1, growing to 50+ in Phase 7.

**Out of scope**

- User-defined challenges (listed in [Future Features](../plans/DEVELOPMENT_PLAN.md#12-future-features)).
- Languages other than Go (also in Future Features).
- Running or compiling the code in a challenge.

## 3. Model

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

### 3.1 Field rules

| Field | Rule |
|-------|------|
| `id` | Required. Lowercase, letters, digits, and hyphens only (for example, `go-fib-recursive`). Unique across all files. |
| `language` | Required. `go` in v1. |
| `category` | Required. One of the categories listed in section 5. |
| `difficulty` | Required. `easy`, `medium`, or `hard`. |
| `title` | Required. Maximum 80 characters. |
| `text` | Required. Not empty. Maximum 2,000 characters. Uses `\n` for line breaks and `\t` or spaces for indentation. |

## 4. File format and layout

One JSON file per language and category group keeps files small and reviewable:

```
challenges/
└── go/
    ├── algorithms.json
    ├── concurrency.json
    ├── errors.json
    ├── recursion.json
    ├── stdlib.json
    └── syntax.json
```

Each file contains an array of challenges:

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
      "text": "func fib(n int) int {\n\tmemo := map[int]int{0: 0, 1: 1}\n\tvar f func(int) int\n\tf = func(x int) int {\n\t\tif v, ok := memo[x]; ok {\n\t\t\treturn v\n\t\t}\n\t\tmemo[x] = f(x-1) + f(x-2)\n\t\treturn memo[x]\n\t}\n\treturn f(n)\n}"
    }
  ]
}
```

- `schema_version` is the version of the challenge file format, not the database. It allows the loader to reject files it does not understand.
- The files are embedded with `go:embed`, so the binary is self-contained.
- Indentation in `text` uses tabs for Go, matching `gofmt`. This is the style the user is practicing, so the whitespace rule (see [typing engine](01-typing-engine.md#42-whitespace-rules)) applies directly.

## 5. Categories

Initial categories for Go:

| Category | Examples |
|----------|----------|
| `syntax` | Struct literals, closures, type switches, `defer` patterns |
| `recursion` | Recursive functions, tree traversal |
| `algorithms` | Sorting, searching, dynamic programming |
| `stdlib` | Common `net/http`, `os`, `strings`, `encoding/json` calls |
| `errors` | `errors.Is`, wrapping, custom error types |
| `concurrency` | Goroutines, channels, `select`, `sync` |

Categories are a fixed list in code. Adding a category requires a code change, so the filter and menu stay in sync with the data.

## 6. Loading

```go
func Load(fsys fs.FS) (*Catalog, error)

type Catalog struct {
    challenges []Challenge
    byID       map[string]Challenge
}

func (c *Catalog) All() []Challenge
func (c *Catalog) Get(id string) (Challenge, bool)
func (c *Catalog) Filter(f Filter) []Challenge
```

- `Load` reads every `*.json` file in the embedded filesystem.
- Files are read in sorted order, so results are the same on every platform.
- The catalog is built once at startup and is read-only afterward.

## 7. Validation

Validation runs in `Load`. Any error stops startup with a message that names the file and the challenge ID.

| Check | Error |
|-------|-------|
| Invalid JSON | `<file>: invalid JSON: <detail>` |
| Unknown `schema_version` | `<file>: unsupported schema_version <n>` |
| Missing or empty required field | `<file>: challenge <id>: <field> is required` |
| Unknown difficulty | `<file>: challenge <id>: unknown difficulty "<value>"` |
| Unknown category | `<file>: challenge <id>: unknown category "<value>"` |
| ID format | `<file>: challenge <id>: invalid id` |
| Duplicate ID | `<file>: challenge <id>: duplicate id (also in <other file>)` |
| Text too long | `<file>: challenge <id>: text exceeds 2000 characters` |
| Title too long | `<file>: challenge <id>: title exceeds 80 characters` |

Validation tests cover each row of this table. The bundled data is also validated in CI, so a bad challenge cannot be merged.

## 8. Filtering

```go
type Filter struct {
    Language   string
    Difficulty Difficulty
    Category   string
}
```

- An empty field means "any".
- Results keep the catalog's sorted order, so the menu is stable between runs.
- Filtering is exact match, case-sensitive, on the normalized lowercase values from the file.

## 9. Content guidelines

Each challenge must:

- Be valid Go code for the category it is in, or a complete fragment that reads naturally.
- Use `gofmt` formatting (tabs for indentation, no trailing spaces).
- Be self-contained: no references to undefined helper functions, unless the challenge defines them.
- Fit difficulty levels:
  - **Easy:** under 150 characters, a few lines.
  - **Medium:** 150–500 characters.
  - **Hard:** 500–2,000 characters, or dense syntax.

A review checklist is kept in `docs/` alongside the content (Phase 7).

## 10. Testing

- **Unit tests** for every validation rule, using in-memory `fstest.MapFS` fixtures.
- **Filter tests** with empty, single, and multi-field filters.
- **Bundled data test** that loads the real `challenges/` directory and checks the minimum counts (15 at Phase 1, 50 at Phase 7).
- **Determinism test** that loading twice gives the same order.

## 11. Open items

None.
