# ccmon — Product & Project Plan

## Vision

**ccmon** is a Go-based CLI tool that monitors Claude Code
usage in real-time, showing token consumption, costs, session
tracking, and rate-limit utilization — directly in the
terminal. In later phases, it evolves into a graphical
menubar/dashboard experience.

## Reference Projects

| Aspect | Claude-Code-Usage-Monitor (Python) | claudecodeusage (Swift) |
|---|---|---|
| **What it answers** | "How much have I spent and on what?" | "How much of my rate limit is left?" |
| **Data source** | Local JSONL files (`~/.claude/projects`) | Anthropic OAuth API (`/api/oauth/usage`) |
| **UI** | Rich terminal UI (tables, progress bars, live refresh) | macOS menubar app (SwiftUI popover) |
| **Key value** | Cost tracking, model breakdown, burn rate | Rate-limit %, countdown timers, at-a-glance status |

**ccmon will combine both**: local JSONL parsing for
cost/token analytics **and** (later) API-based rate-limit
tracking, delivered first as a CLI tool and later as a
graphical app.

## Milestones & Epics

### Milestone 1 — "First Useful Output" (MVP)

> **Goal**: A user can run `ccmon` and see their token usage
> for the current day.

**Details**: [M1_TICKETS.md](M1_TICKETS.md)

#### Epic 1.1 — JSONL Data Ingestion

- Discover JSONL files recursively
- Parse entries (tokens, model, timestamps)
- Deduplicate by message_id:request_id
- Calculate per-model costs

#### Epic 1.2 — Basic CLI Output

- Daily summary table (tokens by type, cost, model breakdown)
- CLI flags scaffold (`--help`, `--version`, `--view`)

---

### Milestone 2 — "Session Awareness"

> **Goal**: Users can see their usage grouped by 5-hour
> session blocks with burn rate.

**Details**: [M2_TICKETS.md](M2_TICKETS.md)

#### Epic 2.1 — Session Block Engine

- Group entries into 5-hour windows
- Active session detection
- Per-block stats (tokens, cost, model breakdown, duration)
- Burn rate calculation (tokens/min, cost/hour)
- Usage projection for remaining session window

#### Epic 2.2 — Plan Support

- Define plan limits: Pro (19k/\$18), Max5 (88k/\$35),
  Max20 (220k/\$140), Custom
- `--plan` and `--custom-limit-tokens` CLI flags

#### Epic 2.3 — Weekly Aggregation

- Aggregate entries by ISO calendar week (Mon–Sun)
- Per-week token counts and cost totals
- Weekly average and trend (vs previous week)

---

### Milestone 3 — "Live Terminal UI"

> **Goal**: A real-time, auto-refreshing terminal interface
> with progress bars and color coding.

**Details**: [M3_TICKETS.md](M3_TICKETS.md)

#### Epic 3.1 — Terminal UI Framework

- Evaluate TUI libraries (bubbletea, tview, lipgloss)
- Alternate screen buffer
- Auto-refresh loop with `--refresh-rate`

#### Epic 3.2 — Visual Components

- Token progress bar (green/yellow/red thresholds)
- Time progress bar (session time remaining)
- Model usage bar (stacked by model)
- Burn rate display with velocity indicator
- Session header (plan, timezone, times)

#### Epic 3.3 — Multiple Views

- View switching via `--view` (realtime/daily/weekly/monthly)
- Daily aggregated table
- Weekly aggregated table (ISO weeks, week-over-week trend)
- Monthly aggregated table

---

### Milestone 4 — "Polish & Reliability"

> **Goal**: Production-quality CLI with robust error handling,
> theming, and configuration persistence.

#### Epic 4.1 — Configuration & Persistence

- Config file (`~/.ccmon/config.json`)
- Timezone auto-detection + `--timezone` override
- Time format auto-detection + `--time-format` flag

#### Epic 4.2 — Theme System

- Light/Dark/Auto theme with `--theme` flag

#### Epic 4.3 — Robustness

- Graceful error handling (missing dirs, corrupt JSONL)
- Rate-limit message detection in JSONL data
- Notification system with cooldown

#### Epic 4.4 — Distribution

- Cross-platform builds (goreleaser)
- Install method (go install, Homebrew tap)
- README with screenshots and usage docs

---

### Milestone 5 — "Rate-Limit Intelligence" (API)

> **Goal**: Complement local JSONL data with live rate-limit
> data from Anthropic's API.

#### Epic 5.1 — OAuth Credential Access

- Read Claude Code OAuth tokens from OS keychain
- Graceful fallback to JSONL-only mode

#### Epic 5.2 — Usage API Client

- Call `/api/oauth/usage` with retry + backoff
- Rate-limit utilization display (5h session %, 7d weekly %)
- Merge local + API data into unified view

---

### Milestone 6 — "Graphical Dashboard" (Desktop App)

> **Goal**: A graphical version of ccmon — menubar app,
> web dashboard, or both.

#### Epic 6.1 — Architecture Decision

- Evaluate: systray+webview, local web server, Electron/Tauri,
  native per-platform
- Documented decision with trade-offs

#### Epic 6.2 — Menubar / System Tray App

- System tray icon (color-coded by usage level)
- Popover summary (session %, cost, burn rate, countdown)
- Launch at login toggle

#### Epic 6.3 — Web Dashboard

- Local HTTP server (`ccmon dashboard`)
- Usage charts (time-series tokens and cost)
- Weekly usage bar chart (week-over-week comparison)
- Session timeline with gaps
- Model distribution pie/donut chart
- Cost trend analysis and projected monthly cost
- Real-time updates via WebSocket/SSE

#### Epic 6.4 — Desktop Notifications

- Native OS notifications for threshold alerts

---

## Execution Timeline

```
M1 (MVP)          ████████░░░░░░░░░░░░░░░░░░░░░░░░
M2 (Sessions)     ░░░░░░░░████████░░░░░░░░░░░░░░░░
M3 (Live TUI)     ░░░░░░░░░░░░░░░░████████████░░░░
M4 (Polish)       ░░░░░░░░░░░░░░░░░░░░░░░░░░██████
M5 (API)          ░░░░░░░░░░░░░░░░░░░░░░░░░░░░████
M6 (GUI)          ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░██
```

Each milestone produces a **usable, shippable artifact**.

## Risks & Open Questions

| Risk | Mitigation |
|---|---|
| Anthropic changes JSONL format | Defensive parsing, handle missing fields |
| `/api/oauth/usage` is undocumented | M5 is additive — core works without it |
| Go TUI ecosystem maturity | Evaluate Charm stack early in M3 |
| Cross-platform GUI in Go | Web dashboard sidesteps native complexity |
| Token pricing changes | Externalize pricing config |
