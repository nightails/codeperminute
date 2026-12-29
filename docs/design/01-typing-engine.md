# Design: Typing Engine and Metrics

**Status:** Proposed
**Plan reference:** Phase 2, sections 4.1 and 6.5 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Packages:** `internal/session`, `internal/metrics`

## 1. Purpose

The typing engine is the core of CodePerMinute. It takes a challenge text and a stream of keystrokes, tracks the user's position and errors, and decides when the session is complete. The metrics package turns that state into WPM, CPM, accuracy, and error counts.

Both packages have no dependency on Bubble Tea or Cobra. The UI renders the engine's state, but it never scores anything itself. This makes the scoring rules testable with plain Go tests.

## 2. Scope

**In scope**

- Applying one keystroke at a time to a session.
- Correct, incorrect, and corrected input, including Backspace.
- The whitespace rules from section 4.1 of the plan.
- Completion detection.
- Metric calculation from recorded timestamps.

**Out of scope**

- Rendering, key bindings, and timers that drive the UI (see the [typing screen](02-typing-screen.md)).
- Persistence (see [data storage](06-data-storage.md)).
- Time-limited mode logic beyond providing an elapsed time (see [menu and timed sessions](04-main-menu-and-timed-sessions.md)).

## 3. Concepts

| Term | Meaning |
|------|---------|
| **Target** | The challenge text the user must type. |
| **Cursor** | The index in the target of the next character to type. |
| **Keystroke** | One input event: a printable character, Enter, Tab, or Backspace. |
| **Error** | An incorrect keystroke. Each one is recorded when it happens, even if the user later corrects it. |
| **Elapsed time** | Time from the first keystroke to the last correct character typed. |

## 4. Behavior

### 4.1 Input handling

| Input | Behavior |
|-------|----------|
| Printable character | If it equals the target at the cursor, the cursor advances and the character counts as correct. Otherwise, it is recorded as an error, the cursor advances, and the character is stored as typed. |
| Backspace | The cursor moves back one position. The character at that position is no longer typed. The original error stays recorded. Backspace at position 0 does nothing. |
| Enter | Matches a newline in the target. Auto-indents: after a newline, the engine adds the indentation that the target has at the cursor. Auto-inserted indentation is neither typed input nor an error. |
| Tab | Inserts the indentation unit the target uses at the cursor (one tab, or the target's spaces). Treated as one keystroke for accuracy, and it counts as correct if it matches the target. |

Auto-indent consumes the target's leading whitespace on the new line. The user never types that whitespace, so they are not penalized for it.

### 4.2 Whitespace rules

- **Indentation must match the target.** Tabs must be tabs, and spaces must be spaces. Width is taken from the target.
- **Trailing whitespace is ignored.** Spaces at the end of a target line are skipped automatically, and typing them does not count as an error.
- **Leading whitespace mismatches are errors.** If the user types the wrong indentation characters when the editor has not auto-filled them, each wrong character is an error.

### 4.3 Completion

A session is complete when the cursor reaches the end of the target and every character is correct at the time of completion. Corrected errors still count.

Completion stops the clock. The engine records `FinishedAt` at the keystroke that completed the text.

### 4.4 Time tracking

- `StartedAt` is set on the first keystroke, not when the screen opens.
- The engine never calls `time.Now()`. Callers pass a timestamp with each keystroke, so tests use fixed times.

## 5. Data model

```go
type Session struct {
    Challenge  challenge.Challenge
    Cursor     int            // next target index
    Typed      []rune         // what is currently on screen at each target index
    Errors     []ErrorEvent   // every incorrect keystroke, in order
    Keystrokes int            // every counted keystroke, including Backspace
    Correct    int            // correct keystrokes, net of Backspace corrections
    StartedAt  time.Time
    FinishedAt time.Time      // zero until complete
}

type ErrorEvent struct {
    Position int       // target index where the error happened
    Expected rune
    Typed    rune
    At       time.Time
}
```

`Typed` is kept in step with the cursor, so the UI can show what the user typed at each position, including mistakes they have corrected.

## 6. Metrics

| Metric | Formula |
|--------|---------|
| Elapsed | `FinishedAt - StartedAt` for completed sessions. Live display: `now - StartedAt`. |
| CPM | Correct characters ÷ elapsed minutes |
| WPM | CPM ÷ 5 |
| Accuracy | Correct keystrokes ÷ total keystrokes × 100 |
| Errors | Count of `ErrorEvent`s |

Notes:

- Backspace counts as a keystroke in the total, but it is never a correct keystroke.
- If elapsed time is zero (for example, a single keystroke at the same instant), CPM and WPM are reported as 0 instead of dividing by zero.
- Accuracy is 100 when there are no keystrokes.
- Values are rounded only for display. Stored values keep full precision.

## 7. Public API

```go
package session

func New(ch challenge.Challenge) *Session
func (s *Session) Apply(k Keystroke, at time.Time) Event
func (s *Session) Done() bool
func (s *Session) Elapsed(now time.Time) time.Duration

type Keystroke struct {
    Kind KeyKind // Char, Enter, Tab, Backspace
    Rune rune    // used when Kind == Char
}

package metrics

type Result struct {
    Elapsed   time.Duration
    WPM       float64
    CPM       float64
    Accuracy  float64
    Errors    int
    Keystrokes int
}

func Compute(s *session.Session) Result
```

`Apply` returns an `Event` describing what changed (for example, `Correct`, `Incorrect`, `Corrected`, `Completed`). The TUI uses these events to pick styles and sounds, and the results screen uses them to build the error list.

## 8. Edge cases

| Case | Expected behavior |
|------|-------------------|
| Keystroke after completion | Ignored. Returned event is `Ignored`. |
| Backspace on an empty session | No change, and it does not count as a keystroke. |
| Tab where the target has spaces | Inserts the target's spaces for that indentation step. |
| Target uses mixed tabs and spaces | Follow the target exactly. |
| Non-ASCII characters (for example, `→` or `é` in a comment) | Handled as runes, not bytes. |
| Very long target (2,000+ characters) | Apply runs in O(1) per keystroke. |
| Paste | Each character is applied as a separate keystroke, so mismatches are counted as errors. |

## 9. Testing

Testify is used throughout (`assert` for values, `require` for setup).

- **Table-driven tests** for each input type and whitespace rule.
- **Metric tests** with fixed timestamps, covering zero elapsed time, Backspace-only input, and a fully corrected session.
- **Property-style check:** typing the target exactly, with no errors, gives 100% accuracy and zero errors.
- **Coverage target:** 90% or more for both packages (from Phase 2 exit criteria).

## 10. Open items

None. The design follows the decisions recorded in the plan.
