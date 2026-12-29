# Design: Results Screen

**Status:** Proposed
**Plan reference:** Phase 4, section 4.2 of the [development plan](../plans/DEVELOPMENT_PLAN.md)
**Package:** `internal/tui` (results model)
**Depends on:** [Typing engine](01-typing-engine.md), [History](07-history-and-stats.md)

## 1. Purpose

The results screen shows how the user did after a session ends. It summarizes the metrics, shows where the mistakes happened, and offers the next action: retry, pick another challenge, or quit.

## 2. Scope

**In scope**

- Summary metrics: WPM, CPM, accuracy, errors, elapsed time, and the challenge name.
- Error highlighting on the target text.
- Next-action choices.
- Saving the result to history, unless disabled.

**Out of scope**

- Long-term statistics (see [history and stats](07-history-and-stats.md)).
- Recomputing metrics. The screen reads them from the metrics package.

## 3. When it appears

- The session completes (every character typed correctly).
- A timed session reaches zero (see [menu and timed sessions](04-main-menu-and-timed-sessions.md)). Here the screen shows "Time's up" and marks the session as incomplete.

It does not appear when the user aborts with Esc or Ctrl+C. Aborted attempts are discarded and not saved.

## 4. Screen layout

```
 Recursive fibonacci (Go, medium)                            Completed

   WPM 58.2     CPM 291     Accuracy 96.4%     Errors 3     Time 00:41

 ── Mistakes ────────────────────────────────────────────────────────
   line 3, col 14   expected ')'   typed '}'
   line 5, col 9    expected 'n'   typed 'm'   (corrected)
   line 6, col 2    expected '\n'  typed ' '

 ── Target (errors marked) ─────────────────────────────────────────
   func fib(n int) int {
       if n < 2 {
   ...

 [r] Retry    [n] Next challenge    [m] Menu    [q] Quit
```

Notes on the layout:

- Errors are listed in the order they happened. A corrected error shows "(corrected)".
- The target section highlights each error position with an underline. The "(corrected)" marker keeps the information visible without relying on color.
- If there are more than 10 errors, the list is scrollable. The summary count is always shown.

## 5. Key bindings

| Key | Action |
|-----|--------|
| `r` | Retry the same challenge |
| `n` | Start a random challenge that matches the current filters |
| `m` | Return to the main menu |
| `q` or Ctrl+C | Quit |
| Up / Down, PgUp / PgDn | Scroll the error list |

## 6. Saving

- After the screen is shown, the result is saved to history as one transaction.
- Saving happens unless `--no-save` was passed or `save_results` is false in the [configuration](09-configuration.md).
- If the save fails, the screen shows a warning line with the error and the save failure is logged (see [logging](10-logging.md#6-events)). The result stays visible, and the user can still choose an action. The program does not exit on a save error.
- Incomplete timed sessions are saved with `completed = false`, so they are not counted as finished challenges in the stats.

## 7. Model

```go
type ResultsModel struct {
    result    metrics.Result
    session   *session.Session // used for the error list and target view
    completed bool             // false for timed-out sessions
    saved     bool
    saveErr   error
    cursor    int              // selected action
    errScroll int
}
```

The model is created from the finished session. It calls `metrics.Compute` once, so the numbers shown are the same ones saved.

## 8. Edge cases

| Case | Expected behavior |
|------|-------------------|
| Zero errors | Mistakes section shows "No mistakes. Clean run." |
| Many errors (100+) | List is scrollable. Target view marks all positions. |
| Timed session with no keystrokes | Shows zero metrics. Accuracy is 100%, as the metrics definition says. |
| Save fails | Warning shown; program keeps running. |
| Random challenge with no matches left under the filters | Shows "No other challenges match these filters." Action is disabled. |
| Small terminal | Lines are truncated with an ellipsis. Summary metrics always remain visible. |

## 9. Testing

- **Model tests** for each key binding and the resulting message.
- **Formatting tests** for the mistakes list, including corrected and uncorrected entries.
- **Save tests** using a fake repository (testify `require` for setup, `assert` for calls) to check save-on, save-off, and save-failure paths.
- **Golden tests** for the layout at 80×24 with zero errors, a few errors, and many errors.

## 10. Open items

None.
