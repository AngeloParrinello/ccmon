# Milestone 3 — "Live Terminal UI"

> **Goal**: A real-time, auto-refreshing terminal interface
> with progress bars, color coding, and multiple views.

**Depends on**: M2 complete (session blocks, burn rate,
plan support).

## Epic 3.1 — Terminal UI Framework

### T-3.1.1: Evaluate and choose a TUI library

**Description**: Research Go TUI options and make an informed
decision on the stack for ccmon's live terminal UI.

**What to do**:
- Evaluate the following options:
  - **Charm stack** (`bubbletea` + `lipgloss` + `bubbles`):
    Elm-architecture TUI framework. Pros: very active,
    composable, large community. Cons: learning curve,
    Elm model may feel foreign.
  - **`tview`**: High-level widget-based TUI (built on
    `tcell`). Pros: batteries-included (tables, forms, flex
    layouts). Cons: less composable, imperative style.
  - **`tcell` directly**: Low-level terminal library.
    Pros: full control. Cons: everything is manual.
  - **`lipgloss` only** (no bubbletea): Just styling +
    layout, no event loop. Pros: simple, works with plain
    print loops. Cons: no built-in input handling.
- Consider these criteria:
  - Does it support alternate screen buffer?
  - Does it handle terminal resize gracefully?
  - Can it render tables, progress bars, and styled text?
  - How active is the project? (stars, recent commits)
  - Does it work cross-platform (macOS, Linux, Windows)?
  - How complex is the learning curve?
- Document the decision with trade-offs

**Acceptance criteria**:
- [ ] At least 3 options evaluated with pros/cons
- [ ] Decision is made and documented
- [ ] A minimal proof-of-concept runs (hello world in the
      chosen framework)

**Notes**: The Charm stack (`bubbletea` + `lipgloss`) is the
most popular choice in the Go ecosystem for this kind of UI.
The reference Python project uses Rich, which is closest in
spirit to `lipgloss` + `bubbletea`.

---

### T-3.1.2: Set up the application shell

**Description**: Create the foundational TUI application
structure — the main loop, screen management, and layout
skeleton.

**What to do**:
- Initialize the TUI application with alternate screen buffer
  (so ccmon doesn't pollute terminal scroll history)
- Set up the main model/update/view loop (if using bubbletea)
  or the main render loop (if using another approach)
- Implement clean shutdown: on Ctrl+C or `q`, restore the
  original terminal state
- Define the top-level layout structure:
  - Header area (app name, plan, status)
  - Main content area (will hold different views)
  - Footer area (keybindings help, last refresh time)
- Render a placeholder in the content area ("Loading...")

**Acceptance criteria**:
- [ ] `ccmon` launches in alternate screen
- [ ] Ctrl+C exits cleanly and restores terminal
- [ ] Header, content, and footer areas are visible
- [ ] Terminal resize is handled without crashing
- [ ] No flickering on initial render

---

### T-3.1.3: Implement the data refresh loop

**Description**: Periodically re-read JSONL data and update
the UI without blocking the render.

**What to do**:
- Run data loading in a background goroutine on a timer
- Default refresh interval: 10 seconds
- Support `--refresh-rate` CLI flag (1-60 seconds)
- On each tick:
  1. Discover JSONL files
  2. Parse and aggregate entries
  3. Build session blocks
  4. Calculate burn rate and projections
  5. Send updated data to the UI for re-render
- Show "last updated: HH:MM:SS" in the footer
- Show a subtle loading indicator during data refresh
  (do NOT block the UI)
- First load should show a loading screen until data is ready

**Acceptance criteria**:
- [ ] UI updates automatically at the configured interval
- [ ] `--refresh-rate 5` refreshes every 5 seconds
- [ ] Data loading does not freeze the UI
- [ ] "Last updated" timestamp is accurate
- [ ] Initial loading screen is shown until first data load

**Notes**: Separate the data refresh rate (how often files
are re-read) from the UI render rate (how often the screen
redraws). Data refresh is expensive; UI render is cheap.

---

### T-3.1.4: Implement keyboard navigation

**Description**: Allow users to switch views and interact
with the TUI via keyboard shortcuts.

**What to do**:
- Define keybindings:
  - `q` / `Ctrl+C` — quit
  - `1` — switch to realtime/session view
  - `2` — switch to daily view
  - `3` — switch to monthly view
  - `r` — force refresh data now
  - `?` — toggle help overlay
- Show active keybindings in the footer
- Highlight the currently active view

**Acceptance criteria**:
- [ ] All keybindings work as described
- [ ] Current view is clearly indicated
- [ ] `?` shows/hides a help overlay
- [ ] View switches are instant (use cached data)
- [ ] Force refresh (`r`) triggers an immediate data reload

---

## Epic 3.2 — Visual Components

### T-3.2.1: Token progress bar

**Description**: A horizontal bar showing token usage as a
percentage of the plan limit, with color thresholds.

**What to do**:
- Render a progress bar ~50 characters wide
- Fill proportionally: `filled = (usage / limit) * width`
- Color thresholds:
  - Green: < 50%
  - Yellow: 50% – 80%
  - Red: >= 80%
- Show the percentage and raw numbers to the right:
  `▓▓▓▓▓▓░░░░ 52% (9,880 / 19,000)`
- Handle edge cases:
  - 0% usage: empty bar
  - > 100% usage: full bar with "OVER LIMIT" indicator
- Use Unicode block characters for smooth fill
  (e.g., `█`, `▓`, `░`)

**Acceptance criteria**:
- [ ] Bar fills proportionally to usage
- [ ] Colors change at 50% and 80% thresholds
- [ ] Percentage and raw numbers are shown
- [ ] > 100% is handled without visual glitch
- [ ] Bar width adapts if terminal is narrow

---

### T-3.2.2: Time progress bar

**Description**: A horizontal bar showing how much time has
elapsed in the current 5-hour session window.

**What to do**:
- Calculate elapsed and remaining time:
  - `elapsed = now - block.StartTime`
  - `remaining = block.EndTime - now`
  - `percent = elapsed / 5 hours * 100`
- Render a progress bar similar to T-3.2.1
- Color thresholds:
  - Green: > 2 hours remaining
  - Yellow: 30 min – 2 hours remaining
  - Red: < 30 minutes remaining
- Show remaining time to the right:
  `▓▓▓▓▓▓▓░░░ 3h 12m remaining`
- Show "Session expired" if the window has closed
- Show "No active session" if there is no active block

**Acceptance criteria**:
- [ ] Bar fills based on elapsed time, not tokens
- [ ] Remaining time is accurate and updates on each render
- [ ] Colors reflect urgency correctly
- [ ] Expired and no-session states handled

---

### T-3.2.3: Model usage bar

**Description**: A stacked/segmented bar showing the
proportion of tokens used by each model.

**What to do**:
- For the active session, calculate each model's share of
  total tokens
- Render a single bar where each segment is a different
  color/style representing a model:
  - Opus: one color (e.g., bold/bright)
  - Sonnet: another color
  - Haiku: another color
- Show a legend below or beside the bar:
  `█ Opus: 12,345 (62%)  █ Sonnet: 7,535 (38%)`
- If only one model is used, show a single-color bar

**Acceptance criteria**:
- [ ] Each model gets a proportional segment
- [ ] Colors are distinguishable
- [ ] Legend shows model name, token count, and percentage
- [ ] Single-model sessions render cleanly
- [ ] Works with 1, 2, or 3+ models

---

### T-3.2.4: Burn rate display

**Description**: Show the current token consumption velocity
with a human-readable indicator.

**What to do**:
- Display burn rate as: `X.X tokens/min | $Y.YY/hour`
- Add a velocity label based on tokens/minute:
  - < 50: "Slow"
  - 50 – 150: "Normal"
  - 150 – 300: "Fast"
  - >= 300: "Very Fast"
- Style the velocity label with matching intensity
  (dim for slow, bold/bright for very fast)
- Show projection if active session:
  `Projected: ~45,200 tokens ($2.34) by session end`
- Show "—" or "N/A" if burn rate cannot be calculated
  (single entry, no activity)

**Acceptance criteria**:
- [ ] Tokens/min and cost/hour are accurate
- [ ] Velocity label matches the thresholds
- [ ] Projection is shown only for active sessions
- [ ] Edge cases (zero burn rate, single entry) handled

---

### T-3.2.5: Session header panel

**Description**: A header section showing session metadata
and current status at a glance.

**What to do**:
- Display a styled header with:
  - App name and version: `ccmon v0.3.0`
  - Current plan: `Plan: Pro (19,000 tokens)`
  - Session window: `Session: 14:00 → 19:00`
  - Status: `Active` (green) or `No active session` (dim)
  - Timezone: `Timezone: Europe/Rome`
- Use a bordered panel or separator to visually distinguish
  the header from the content

**Acceptance criteria**:
- [ ] All metadata is correct and formatted
- [ ] Active status is visually distinct from inactive
- [ ] Plan name and limit are shown
- [ ] Session times are in the user's local timezone

---

## Epic 3.3 — Multiple Views

### T-3.3.1: Realtime session view (compose components)

**Description**: Assemble all visual components from Epic 3.2
into the main realtime view.

**What to do**:
- Compose the realtime view layout (top to bottom):
  1. Session header (T-3.2.5)
  2. Token progress bar (T-3.2.1)
  3. Time progress bar (T-3.2.2)
  4. Model usage bar (T-3.2.3)
  5. Burn rate + projection (T-3.2.4)
  6. Per-model stats table (model, input, output, cache
     create, cache read, total, cost)
- This is the default view when `ccmon` starts
- Data updates via the refresh loop (T-3.1.3)

**Acceptance criteria**:
- [ ] All components render in the correct order
- [ ] Layout fits in an 80-column terminal
- [ ] Layout adapts to wider terminals
- [ ] Data refreshes update all components
- [ ] No active session shows a minimal "waiting" state

---

### T-3.3.2: Weekly aggregated table view

**Description**: A styled TUI table view showing one row per
ISO week with token/cost totals and a week-over-week trend
indicator rendered with color.

**What to do**:
- Render a table with columns:
  `Week | Models | Input | Output | Cache Create |
  Cache Read | Total | Cost ($) | Trend`
- `Week` column: `2026-W11  Mar 9–15`
- `Trend` column: use color to show direction vs. prior week:
  - Green `↑ +12%` — usage increased
  - Red `↓ −8%` — usage decreased
  - Dim `—` — no prior week to compare
- Sort by week descending (most recent first)
- Add a summary panel below:
  - All-time total (tokens + cost)
  - Weekly average
  - Peak week (most tokens)
- Scroll/paginate if there are more rows than screen height

**Acceptance criteria**:
- [ ] One row per ISO week with correct aggregations
- [ ] Trend column is color-coded and directionally correct
- [ ] Week date range is human-readable
- [ ] Summary panel figures are accurate
- [ ] Handles 1 week and 52+ weeks without layout breakage
- [ ] Empty state shows "No weekly data available"

---

### T-3.3.3: Daily aggregated table view

**Description**: A table view showing one row per day with
token and cost totals.

**What to do**:
- Aggregate all entries by calendar day (local timezone)
- Render a table with columns:
  `Date | Models | Input | Output | Cache Create |
  Cache Read | Total | Cost ($)`
- `Models` column shows comma-separated model names used
  that day
- Sort by date descending (most recent first)
- Add a summary panel below the table:
  - Total across all days
  - Average per day
  - Number of days with activity
- Paginate or scroll if more rows than terminal height

**Acceptance criteria**:
- [ ] One row per day with correct aggregations
- [ ] Models column lists all models used that day
- [ ] Summary panel shows totals and averages
- [ ] Table handles 1 day, 30 days, 365 days gracefully
- [ ] Numbers are formatted (thousands separator, $X.XXXX)

---

### T-3.3.4: Monthly aggregated table view

**Description**: A table view showing one row per month with
token and cost totals.

**What to do**:
- Aggregate all entries by calendar month (local timezone)
- Render a table with columns:
  `Month | Models | Input | Output | Cache Create |
  Cache Read | Total | Cost ($)`
- Sort by month descending (most recent first)
- Add a summary panel below the table:
  - Total across all months
  - Average per month
  - Number of active months
- Show month as `YYYY-MM` (e.g., `2026-03`)

**Acceptance criteria**:
- [ ] One row per month with correct aggregations
- [ ] Summary panel shows totals and averages
- [ ] Handles partial months correctly
- [ ] Numbers are formatted consistently

---

### T-3.3.5: View switching integration

**Description**: Wire up all four views so they can be
switched seamlessly via keyboard or CLI flag.

**What to do**:
- `--view` flag accepts: `realtime` (default), `daily`,
  `weekly`, `monthly`
- Keyboard shortcuts switch between views
  (as defined in T-3.1.4):
  - `1` — realtime/session view
  - `2` — daily view
  - `3` — weekly view
  - `4` — monthly view
- View switches are instant — use the already-loaded data,
  just re-aggregate and re-render
- Remember which view was active for the footer indicator
- Each view shares the same header and footer; only the
  main content area changes

**Acceptance criteria**:
- [ ] `ccmon --view weekly` starts in the weekly view
- [ ] `ccmon --view daily` starts in the daily view
- [ ] Pressing `3` switches to weekly view instantly
- [ ] Pressing `1` returns to realtime view
- [ ] Data is not re-fetched on view switch
- [ ] Footer shows which view is active

---

### T-3.3.6: No-session / loading states

**Description**: Handle the edge cases where there's no data
or no active session with dedicated screens.

**What to do**:
- **Loading state** (shown during first data load):
  - Centered message: "Loading usage data..."
  - Optional: simple spinner or dots animation
- **No data state** (no JSONL files found):
  - Message: "No Claude Code usage data found"
  - Hint: "Expected data in ~/.claude/projects/"
  - Hint: "Make sure Claude Code is installed and has
    been used at least once"
- **No active session state** (data exists but no current
  session):
  - Show last session summary (when it ended, totals)
  - Message: "No active session"
  - Hint: "Start a Claude Code session to see live data"
- All states should still allow view switching (daily/weekly/
  monthly views may have data even if there's no active
  session)

**Acceptance criteria**:
- [ ] Loading state appears on launch until data is ready
- [ ] No data state shows helpful guidance
- [ ] No active session shows last session info
- [ ] View switching works in all states
- [ ] None of these states cause a crash or blank screen

---

## Project Structure (additions for M3)

```
internal/
  tui/
    app.go            # Main TUI application, model, init
    app_test.go
    keys.go           # Keybinding definitions
    update.go         # Update logic (msg handling)
    views/
      realtime.go     # Realtime session view composition
      daily.go        # Daily table view
      weekly.go       # Weekly table view (with WoW trend)
      monthly.go      # Monthly table view
      loading.go      # Loading / no-data / no-session
    components/
      progress.go     # Token + time progress bars
      progress_test.go
      modelbar.go     # Model usage bar
      modelbar_test.go
      burnrate.go     # Burn rate display
      header.go       # Session header panel
      footer.go       # Footer with keybindings + status
    styles/
      styles.go       # Color palette, theme constants
  config/
    config.go         # (updated: add refresh-rate flag)
```

## Ticket Dependency Graph

```
T-3.1.1 (choose TUI lib)
    │
    ▼
T-3.1.2 (app shell)
    │
    ├──► T-3.1.3 (data refresh loop)
    │
    └──► T-3.1.4 (keyboard navigation)

T-3.2.1 (token bar)  ─┐
T-3.2.2 (time bar)   ─┤
T-3.2.3 (model bar)  ─┼──► T-3.3.1 (realtime view)
T-3.2.4 (burn rate)  ─┤
T-3.2.5 (header)     ─┘

T-3.3.1 (realtime view) ─┐
T-3.3.2 (weekly table)  ─┤
T-3.3.3 (daily table)   ─┼──► T-3.3.5 (view switching)
T-3.3.4 (monthly table) ─┘        │
                                   ▼
                          T-3.3.6 (edge states)
```

**Recommended order**:

**Phase A — Foundation**:
T-3.1.1 → T-3.1.2 → T-3.1.3 → T-3.1.4

**Phase B — Components** (can be parallelized):
T-3.2.1, T-3.2.2, T-3.2.3, T-3.2.4, T-3.2.5

**Phase C — Views & Integration**:
T-3.3.1 → T-3.3.2 → T-3.3.3 → T-3.3.4 → T-3.3.5 → T-3.3.6

Start with the TUI library decision (T-3.1.1) as it
influences everything else. Then build the shell (T-3.1.2)
and refresh loop (T-3.1.3). The visual components in Phase B
are independent and can be built in any order or in parallel.
Finally, compose them into views in Phase C.
