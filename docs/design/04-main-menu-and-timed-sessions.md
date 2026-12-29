# Design: Main Menu and Timed Sessions

**Status:** Proposed
**Plan reference:** Phase 4, sections 4.1 and 4.5 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Packages:** `internal/tui` (menu model), `internal/session` (timer rules)
**Depends on:** [Challenges](05-challenges.md), [Typing screen](02-typing-screen.md), [Results screen](03-results-screen.md)

## 1. Purpose

The main menu is the starting point when the user runs `codeperminute` with no arguments. It lets the user choose a language, difficulty, and challenge, or pick one at random. Timed sessions give the user a fixed time window for a test instead of an open-ended one.

## 2. Scope

**In scope**

- A main menu with filter selection and challenge choice.
- Random challenge selection that honors filters.
- Entry into the typing screen from the menu, with or without a time limit.
- A countdown for timed sessions, with early finish.
- Navigation between menu, typing, and results.

**Out of scope**

- The typing screen's internal behavior (see [typing screen](02-typing-screen.md)).
- Stats views (see [history and stats](07-history-and-stats.md)).

## 3. Main menu

```
 CodePerMinute

   > Start random challenge
     Choose a challenge
     Practice by language
     Timed test
     History and stats
     Settings
     Quit

 ↑/↓ move   enter select   q quit
```

| Item | Action |
|------|--------|
| Start random challenge | Picks a challenge at random from the current filters and starts it |
| Choose a challenge | Opens a list of challenges with filters applied |
| Practice by language | Opens language, then difficulty, then challenge |
| Timed test | Opens a duration picker, then a random challenge, then starts a timed session |
| History and stats | Shows the stats view (from [history and stats](07-history-and-stats.md)) |
| Settings | Shows the effective configuration (from [configuration](09-configuration.md)) |
| Quit | Exits |

In v1, all challenges are Go. Language selection shows only Go, and the picker stays in the design so that later languages fit without changes (see [Future Features](../plans/DEVELOPMENT_PLAN.md#12-future-features)).

## 4. Filters

Filters are language, category, and difficulty. They are applied in the following order:

1. Language (when set).
2. Difficulty (when set).
3. Category (when set).

- Filters are chosen in menus, or set from the command line when starting a session (`--lang`, `--difficulty`, `--category`).
- An empty result shows "No challenges match these filters" and returns to the previous menu.
- Filters from the command line apply only to that run. They are not saved.

## 5. Random selection

- The choice is uniform across matching challenges.
- The same challenge is not picked twice in a row, unless it is the only match.
- The random source is seeded per process. Tests inject a fixed source so selection is deterministic.

## 6. Timed sessions

### 6.1 Duration

- Set with `--time` on the command line or in the timed-test picker.
- Accepts Go duration syntax (`30s`, `5m`, `1m30s`).
- Allowed range: 10 seconds to 60 minutes. Values outside the range are rejected with a clear message.
- Default options in the picker: 30 s, 1 min, 3 min, 5 min.

### 6.2 Behavior

- The countdown starts on the first keystroke, the same as the engine's `StartedAt`. A timed session does not start running while the user is reading the screen.
- The countdown is shown in the typing screen header, in place of the elapsed time.
- If the user finishes the challenge before the time runs out, the session ends as completed and the remaining time is recorded.
- If the time runs out, the session ends as incomplete. The results screen shows "Time's up". Metrics use the characters typed so far.
- A timed session that ends incomplete is saved with `completed = false`.

### 6.3 Clock rule

Time expiry is handled in the UI loop by a timer message. Keystrokes that arrive before that message are applied first, so the user is not penalized for a key pressed just before the deadline.

## 7. Navigation

```
Menu ──▶ Typing ──▶ Results ──▶ Menu
  ▲         │            │
  └─────────┘ (Esc)      └─ r (retry) ──▶ Typing
                          └─ n (next)  ──▶ Typing
```

- Esc on the typing screen returns to the menu without saving.
- The menu keeps the last filter choice while the program runs, so repeated practice is quick.
- `q` quits from any menu. From the typing screen it asks for confirmation first.

## 8. Model

```go
type RootModel struct {
    screen  screen       // menu, typing, results, stats, settings
    menu    MenuModel
    typing  TypingModel
    results ResultsModel
    filters challenge.Filter
    config  config.Config
    repo    history.Repository
}

type Filter struct {
    Language   string
    Difficulty challenge.Difficulty
    Category   string
}
```

The root model owns screen transitions. Each child model sends a message (for example, `startSessionMsg` or `showResultsMsg`), and the root model decides what to show next.

## 9. Edge cases

| Case | Expected behavior |
|------|-------------------|
| Timed value below 10 s or above 60 min | Error before starting. |
| Filter matches no challenges | Menu shows a message and stays on the current screen. |
| Terminal resized during countdown | Countdown continues. Layout updates on the next render. |
| Ctrl+C during a timed session | Same confirmation as untimed sessions. The timer pauses while the prompt is open. |
| Only one challenge matches random selection | It is chosen again. The "no repeat" rule does not apply. |

## 10. Testing

- **Root model tests** for each transition, with a fake repository and a fixed random source.
- **Timer tests** that send synthetic tick and timeout messages, checking that keystrokes before the timeout are applied and that the session ends as incomplete after it.
- **Filter tests** for empty results and for the order in which filters apply.
- **Duration parsing tests** for valid, invalid, and out-of-range values.
- **Golden tests** for the main menu at 80×24.

## 11. Open items

None.
