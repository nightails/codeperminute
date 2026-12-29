# Design: Typing Screen (Bubble Tea)

**Status:** Proposed
**Plan reference:** Phase 3, sections 4.1 and 5 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Package:** `internal/tui` (typing model)
**Depends on:** [Typing engine](01-typing-engine.md), [Challenges](05-challenges.md)

## 1. Purpose

The typing screen is where the user types a challenge. It shows the target text with the state of each character, a live timer, and live metrics. It sends every keystroke to the typing engine and renders the result.

## 2. Scope

**In scope**

- Rendering the target with per-character states.
- Handling key input and forwarding it to the engine.
- A 100 ms timer tick for the live clock, WPM, and CPM.
- Aborting and restarting.
- Terminal resize handling, with line wrapping and cursor visibility.
- Moving to the [results screen](03-results-screen.md) on completion.

**Out of scope**

- Scoring logic (owned by the engine and metrics packages).
- Menu navigation (see [menu and timed sessions](04-main-menu-and-timed-sessions.md)).
- Saving results (see [history](07-history-and-stats.md)).

## 3. User flow

```
[Start] ──▶ Typing ──┬──▶ Results (completed)
                     ├──▶ Results (time expired, timed mode only)
                     ├──▶ Menu (Esc, Ctrl+R to restart, see below)
                     └──▶ Quit (Ctrl+C)
```

- Entering the screen shows the challenge title, the target text, and a status line reading "Start typing to begin."
- The clock starts on the first keystroke, matching the engine's `StartedAt`.

## 4. Screen layout

```
 Go: Recursive fibonacci                          Time 00:12   WPM 46   Acc 97%
 ──────────────────────────────────────────────────────────────────────────────

 func fib(n int) int {
     if n < 2 {
         return n
     }
     return fib(n-1) + fib(n-2)
 }

 ──────────────────────────────────────────────────────────────────────────────
 Esc: menu   Backspace: correct   Ctrl+R: restart   Ctrl+C: quit
```

Rendering rules:

| Character state | Style |
|-----------------|-------|
| Untyped | Dim foreground |
| Correct | Default foreground, green in color themes |
| Incorrect (typed wrong) | Red foreground with underline, so it is visible without color |
| Corrected (was wrong, now right) | Yellow foreground, to show it was fixed |
| Cursor | Reverse video (inverted colors), so it works in 16-color terminals |
| Auto-indented whitespace | Dim, shown as already filled in |

Incorrect characters show the typed character, not the target character, so the user sees exactly what they pressed.

## 5. Key bindings

| Key | Action |
|-----|--------|
| Printable characters | Send `Keystroke{Char}` to the engine |
| Enter | Send `Keystroke{Enter}` |
| Tab | Send `Keystroke{Tab}` |
| Backspace | Send `Keystroke{Backspace}` |
| Esc | Leave to the menu. Session is discarded, nothing is saved. Asks for confirmation if the session has started. |
| Ctrl+R | Restart the same challenge. Session is discarded. |
| Ctrl+C | Quit the program. Same confirmation rule as Esc. |

Confirmation is a single-line prompt in the status bar: "Discard this attempt? y/N".

## 6. Timer and rendering

- A `tea.Tick` fires every 100 ms while the session is active. Each tick updates the displayed elapsed time and live metrics from `metrics.Compute`.
- Keystrokes trigger an immediate redraw, so typing does not wait for the next tick.
- Target goal: a redraw completes in under 16 ms for a 2,000-character target.
- The timer stops when the session completes or the user leaves the screen.

## 7. Layout and resize

- Text wraps at the terminal width, with the wrap point chosen at word boundaries where possible.
- The line containing the cursor is always visible. The view scrolls vertically when needed.
- On `tea.WindowSizeMsg`, the model re-wraps the text and keeps the cursor visible. The engine state is unchanged.
- Minimum supported size: 60 columns by 15 rows. Below this, the screen shows "Terminal too small" and waits for a resize. Keystrokes are not processed in this state, so no progress is lost.

## 8. Model

```go
type TypingModel struct {
    session    *session.Session
    challenge  challenge.Challenge
    width      int
    height     int
    tickStart  time.Time
    confirming bool      // showing discard prompt
    styles     styles.Theme
    timeLimit  time.Duration // zero when not in timed mode
}
```

Messages handled:

- `tea.KeyMsg`: translated into a `session.Keystroke` and applied.
- `tickMsg`: refreshes the clock.
- `tea.WindowSizeMsg`: updates the layout.
- `sessionDoneMsg` / `timeUpMsg`: sent up to the parent model, which switches to the results screen.

The model does not call `time.Now()` directly for scoring. It passes the current time into the engine with each keystroke, so the behavior stays deterministic in tests.

## 9. Edge cases

| Case | Expected behavior |
|------|-------------------|
| Very fast typing (several keys in one tick) | Each key is applied in order. The screen redraws once per batch of messages. |
| Keys pressed after completion | Ignored. |
| Paste | Treated as a series of keystrokes. Mismatches are counted as errors. |
| Terminal does not support certain keys (for example, Ctrl+Backspace) | Only the documented keys are bound. Unsupported keys do nothing. |
| Resize during a session | Re-wrap only. No change to scoring. |
| Timed mode reaches zero during a keystroke | The keystroke is applied first if it arrives before the timeout message. The session then ends. |

## 10. Accessibility

- Works in 16-color terminals. Colors are chosen from the basic palette.
- Errors are shown with an underline as well as color.
- A `no-color` theme (from the [configuration](09-configuration.md)) removes color and keeps underline, reverse video, and dim styles.

## 11. Testing

- **Model tests** that send key messages and check the resulting session state (testify `assert`).
- **Golden tests** using Bubble Tea's `teatest` at fixed sizes (for example, 80×24 and 60×15). Golden files are compared with `testify` and updated only with an explicit flag.
- **Resize tests** that check the cursor stays visible after narrowing the terminal.
- **Manual checks** on Linux, macOS, and Windows Terminal, covering Backspace, Enter auto-indent, and Tab.

## 12. Open items

None.
