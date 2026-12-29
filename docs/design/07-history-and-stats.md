# Design: History and Statistics

**Status:** Proposed
**Plan reference:** Phase 5, section 4.4 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Packages:** `internal/history`, `internal/store/queries`
**Depends on:** [Data storage](06-data-storage.md), [Typing engine](01-typing-engine.md) (metrics), [Results screen](03-results-screen.md) (saving)

## 1. Purpose

History keeps a record of every saved attempt so the user can see progress over time. The `history` and `stats` commands, and the stats view in the menu, read from it.

## 2. Scope

**In scope**

- The `attempts` table and what each row stores.
- Saving an attempt after a session.
- Listing recent attempts.
- Stats: totals, averages per language, personal bests, and a simple trend.
- The `history` and `stats` commands and their output.

**Out of scope**

- Database setup and migrations (see [data storage](06-data-storage.md)).
- Syncing or exporting history (not planned for v1).

## 3. Attempts table

```sql
CREATE TABLE attempts (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    challenge_id       TEXT    NOT NULL,
    language           TEXT    NOT NULL,
    category           TEXT    NOT NULL,
    difficulty         TEXT    NOT NULL,
    mode               TEXT    NOT NULL CHECK (mode IN ('free', 'timed')),
    time_limit_ms      INTEGER,                      -- NULL unless mode = 'timed'
    started_at         TEXT    NOT NULL,             -- RFC 3339, UTC
    elapsed_ms         INTEGER NOT NULL,
    completed          INTEGER NOT NULL CHECK (completed IN (0, 1)),
    keystrokes         INTEGER NOT NULL,
    correct_keystrokes INTEGER NOT NULL,
    errors             INTEGER NOT NULL,
    cpm                REAL    NOT NULL,
    wpm                REAL    NOT NULL,
    accuracy           REAL    NOT NULL
);

CREATE INDEX attempts_started_at ON attempts (started_at);
CREATE INDEX attempts_language_started ON attempts (language, started_at);
CREATE INDEX attempts_challenge ON attempts (challenge_id);
```

### 3.1 Field notes

- **`challenge_id`** is stored as text, not a foreign key. Challenges are embedded in the binary and can change between releases, so history must survive a challenge being renamed or removed.
- **Metrics** (`cpm`, `wpm`, `accuracy`, `errors`) are stored, not recomputed. A result always shows the numbers the user saw, even if the formula changes later. The formula version is recorded implicitly by the release.
- **`started_at`** is stored in UTC. Local display is converted at read time.
- **`completed`** is `0` for timed sessions that ran out. These are saved for history but excluded from personal bests and per-language averages.
- **`mode`** and **`time_limit_ms`** support the timed-test feature (see [menu and timed sessions](04-main-menu-and-timed-sessions.md)).

## 4. Saving

```go
type Attempt struct {
    ChallengeID       string
    Language          string
    Category          string
    Difficulty        string
    Mode              string
    TimeLimit         time.Duration
    StartedAt         time.Time
    Elapsed           time.Duration
    Completed         bool
    Keystrokes        int
    CorrectKeystrokes int
    Errors            int
    CPM               float64
    WPM               float64
    Accuracy          float64
}

type Repository interface {
    Save(ctx context.Context, a Attempt) error
    Recent(ctx context.Context, limit int) ([]Attempt, error)
    Stats(ctx context.Context, f StatsFilter) (Stats, error)
}
```

- `Save` inserts one row in a transaction.
- Saving happens once per session, from the results screen, unless `--no-save` or `save_results: false` is set.
- Attempts with zero keystrokes are not saved. They carry no information and would skew averages.

## 5. Stats

### 5.1 Definitions

| Stat | Definition |
|------|------------|
| Total attempts | Count of all saved rows |
| Completed | Count where `completed = 1` |
| Total practice time | Sum of `elapsed_ms` |
| Average WPM | Mean WPM across completed attempts |
| Best WPM | Max WPM across completed attempts |
| Average accuracy | Mean accuracy across completed attempts |
| Per language | Attempts, average WPM, best WPM, average accuracy, grouped by language |
| Trend | Average WPM per day for the last 14 days with attempts, plus the change from the first to the last of those days |

Averages count completed attempts only. Timed-out attempts are shown in the total attempts count, but they do not affect averages.

### 5.2 Personal bests

Personal best is the highest WPM per challenge, among completed attempts. The stats view lists the top 10 challenges by best WPM and shows the date of each best.

### 5.3 Queries

Named queries in `queries/attempts.sql`:

| Query | Purpose |
|-------|---------|
| `InsertAttempt` | Save one attempt |
| `ListRecentAttempts` | `history` command, ordered newest first, with `LIMIT` |
| `TotalsStats` | Totals and overall averages |
| `StatsByLanguage` | Per-language grouping |
| `PersonalBests` | Best WPM per challenge |
| `DailyTrend` | Average WPM per day over the trend window |

Every query is written in sqlc syntax. The Go types come from sqlc, and `internal/history` maps them to `Attempt` and `Stats`.

## 6. Commands

### 6.1 `codeperminute history`

```
$ codeperminute history --limit 5
DATE                 CHALLENGE           MODE   WPM    ACC     ERR   TIME
2026-12-28 19:04     go-fib-recursive    free   58.2   96.4%   3     00:41
2026-12-28 18:57     go-map-iteration    timed  44.0   91.2%   7     03:00 (time up)
...
```

- Default `--limit` is 20. Maximum 500.
- Output is a table. `--json` prints the same data as JSON for scripting.
- Dates are shown in local time.

### 6.2 `codeperminute stats`

```
$ codeperminute stats
Attempts        132 (118 completed)
Practice time   6h 12m
Average WPM     51.3   Best WPM 83.0
Average acc.    94.8%

Language   Attempts   Avg WPM   Best WPM   Avg acc.
go         132        51.3      83.0       94.8%

Trend (last 14 days): 46.1 → 53.7 (+7.6)

Personal bests (top 10):
  go-fib-recursive        83.0   2026-11-02
  ...
```

- `--lang <name>` limits the output to one language.
- `--json` is available for scripting.
- With no completed attempts, the command prints "No completed attempts yet" instead of empty averages.

## 7. Edge cases

| Case | Expected behavior |
|------|-------------------|
| No history yet | `history` prints "No attempts yet." `stats` prints the same message. |
| Challenge removed from the catalog | History still shows the saved row. The title is not stored, so the saved `challenge_id` is shown instead. |
| Clock change (system time moved backward) | Rows are ordered by `id`, not `started_at`, for `history`. Trend uses `started_at`. |
| Only one day of data | Trend shows "Not enough data" instead of a change. |
| Very large history (10,000+ rows) | Queries use the indexes. Totals are computed by SQL aggregates, not in Go. |

## 8. Testing

- **Repository tests** on a real temp database: insert, list order, each stat query, and timed-out rows excluded from averages.
- **Formatting tests** for `history` and `stats` output, including the empty-state messages.
- **JSON output tests** to check the field names are stable.
- **Golden tests** for the table layout at a fixed width.

## 9. Open items

None.
