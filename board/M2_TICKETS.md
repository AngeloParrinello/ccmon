# Milestone 2 — "Session Awareness"

> **Goal**: Users can see their usage grouped by 5-hour
> session blocks with burn rate, plan limits, and projections.

**Depends on**: M1 complete (JSONL ingestion + daily view).

## Epic 2.1 — Session Block Engine

### T-2.1.1: Define the SessionBlock model

**Description**: Create the data structures that represent
a session block and its associated metrics.

**What to do**:
- Define a `SessionBlock` struct with fields:
  - `ID` (ISO timestamp string of block start)
  - `StartTime`, `EndTime` (`time.Time`)
  - `Entries` (slice of `UsageEntry` from M1)
  - `IsActive` (bool — end time is in the future)
  - `IsGap` (bool — represents an inactivity period)
  - `Models` (list of distinct model names used)
  - `SentMessagesCount` (number of assistant entries)
- Define a `TokenCounts` struct:
  - `Input`, `Output`, `CacheCreation`, `CacheRead` (int)
  - `Total()` computed method
- Define a `BurnRate` struct:
  - `TokensPerMinute` (float64)
  - `CostPerHour` (float64)
- Define a `UsageProjection` struct:
  - `ProjectedTotalTokens` (int)
  - `ProjectedTotalCost` (float64)
  - `RemainingMinutes` (float64)
- Add `TokenCounts`, `CostUSD`, `BurnRate`, and
  `PerModelStats` fields to `SessionBlock`

**Acceptance criteria**:
- [ ] All structs are defined with proper types
- [ ] `TokenCounts.Total()` returns the correct sum
- [ ] `PerModelStats` allows per-model token/cost breakdown
- [ ] Structs are in their own package (e.g.,
      `internal/session/`)

---

### T-2.1.2: Group entries into session blocks

**Description**: Implement the core algorithm that segments
a sorted slice of `UsageEntry` into 5-hour session blocks.

**What to do**:
- Take a sorted (by timestamp) slice of `UsageEntry`
- Create the first block: round the first entry's timestamp
  down to the hour = block start; block end = start + 5 hours
- For each subsequent entry:
  - If `entry.Timestamp` < current block's `EndTime` AND
    gap since last entry < 5 hours → add to current block
  - Otherwise → close current block, start a new one
- For each block, accumulate:
  - `TokenCounts` (sum of all entries)
  - `CostUSD` (sum of all entry costs)
  - `PerModelStats` (group by model)
  - `Models` (distinct list)
  - `SentMessagesCount` (count of entries)

**Acceptance criteria**:
- [ ] Entries within a 5-hour window are grouped together
- [ ] A 5h+ gap between entries creates a new block
- [ ] Block start is rounded down to the hour
- [ ] Block end is exactly start + 5 hours
- [ ] An empty input produces an empty output
- [ ] A single entry produces a single block

**Notes**: The 5-hour window matches Claude Code's rate-limit
reset cycle. This is the most important algorithm in ccmon.

---

### T-2.1.3: Insert gap blocks

**Description**: Create placeholder "gap" blocks for
inactivity periods between real session blocks.

**What to do**:
- After grouping entries into blocks (T-2.1.2), iterate
  through consecutive block pairs
- If the gap between block N's end and block N+1's start
  is >= 5 hours, insert a gap block between them
- Gap blocks have `IsGap = true`, zero tokens, zero cost
- Gap blocks span from previous block's end to next block's
  start

**Acceptance criteria**:
- [ ] Gaps >= 5 hours produce a gap block
- [ ] Gaps < 5 hours do not produce a gap block
- [ ] Gap blocks have `IsGap = true` and zero metrics
- [ ] Gap block times correctly bridge the two real blocks

---

### T-2.1.4: Mark active session

**Description**: Determine which session block (if any) is
currently active.

**What to do**:
- After building all blocks, check if the last block's
  `EndTime` is in the future (i.e., `EndTime > time.Now()`)
- If yes, set `IsActive = true` on that block
- Only one block can be active at a time (the last one)

**Acceptance criteria**:
- [ ] The last block is marked active if its window hasn't
      expired
- [ ] No block is active if the last window has expired
- [ ] Only one block is ever marked active
- [ ] Works correctly across timezone boundaries

---

### T-2.1.5: Calculate burn rate

**Description**: Compute the token consumption velocity and
cost rate for a session block.

**What to do**:
- For a given block, calculate:
  - `duration` = time between first and last entry (minutes)
  - `TokensPerMinute` = total tokens / duration
  - `CostPerHour` = (total cost / duration) * 60
- Handle edge case: if duration is 0 (single entry or all
  entries at same timestamp), return zero burn rate
- Only calculate burn rate for blocks with at least 2 entries

**Acceptance criteria**:
- [ ] Burn rate matches manual calculation for test data
- [ ] Single-entry blocks return zero burn rate (not NaN/Inf)
- [ ] Burn rate updates correctly as new entries are added

---

### T-2.1.6: Project usage for active session

**Description**: Estimate where the active session will end
up if the current burn rate continues.

**What to do**:
- For the active session block:
  - `RemainingMinutes` = block EndTime - now (in minutes)
  - `ProjectedTotalTokens` = current tokens +
    (TokensPerMinute * RemainingMinutes)
  - `ProjectedTotalCost` = current cost +
    (CostPerHour / 60 * RemainingMinutes)
- Return a `UsageProjection` struct
- If burn rate is zero, projection equals current usage

**Acceptance criteria**:
- [ ] Projection is plausible given current burn rate
- [ ] Projection decreases as the session window closes
- [ ] Zero burn rate produces projection = current usage
- [ ] Only active sessions have projections

---

## Epic 2.2 — Plan Support

### T-2.2.1: Define plan limits

**Description**: Create the data model for Claude Code
subscription plans and their associated limits.

**What to do**:
- Define a `Plan` struct with fields:
  - `Name` (string: "pro", "max5", "max20", "custom")
  - `TokenLimit` (int)
  - `CostLimit` (float64, USD)
  - `MessageLimit` (int)
- Define the built-in plans:
  - **Pro**: 19,000 tokens, $18.00, 250 messages
  - **Max5**: 88,000 tokens, $35.00, 1,000 messages
  - **Max20**: 220,000 tokens, $140.00, 2,000 messages
  - **Custom**: configurable token limit, $50.00 default,
    250 messages default
- Provide a `GetPlan(name string) (Plan, error)` function

**Acceptance criteria**:
- [ ] All four plans are defined with correct limits
- [ ] `GetPlan("pro")` returns the Pro plan
- [ ] `GetPlan("unknown")` returns an error
- [ ] Custom plan allows overriding token limit

**Notes**: These limits are based on the reference project
and community knowledge. They may need updating as Anthropic
changes plans. Keep them in one place for easy maintenance.

---

### T-2.2.2: Add `--plan` and `--custom-limit-tokens` flags

**Description**: Extend the CLI to accept plan selection.

**What to do**:
- Add `--plan` flag accepting: `pro`, `max5`, `max20`,
  `custom` (default: `pro`)
- Add `--custom-limit-tokens` flag (int, only meaningful
  when `--plan custom`)
- Validate: if `--plan custom` is set without
  `--custom-limit-tokens`, use the default custom limit
- Store the resolved `Plan` in the `Config` struct

**Acceptance criteria**:
- [ ] `ccmon --plan pro` selects the Pro plan
- [ ] `ccmon --plan custom --custom-limit-tokens 50000`
      sets a 50k token limit
- [ ] Invalid plan names produce a clear error
- [ ] Default plan is `pro` when no flag is provided

---

### T-2.2.3: Compute usage percentage against plan

**Description**: Calculate how much of the plan limit has
been consumed in the active session.

**What to do**:
- Given an active `SessionBlock` and a `Plan`:
  - `TokenUsagePercent` = block total tokens / plan token
    limit * 100
  - `CostUsagePercent` = block cost / plan cost limit * 100
  - `MessageUsagePercent` = block message count / plan
    message limit * 100
- Return a `UsageStatus` struct with all three percentages
  and a `HighestPercent` field (the max of the three)

**Acceptance criteria**:
- [ ] Percentages are correct for all three metrics
- [ ] Values can exceed 100% (user went over limit)
- [ ] Zero plan limit doesn't cause division by zero

---

### T-2.2.4: Session summary view

**Description**: Display the current (or most recent) session
block with plan usage, burn rate, and projection.

**What to do**:
- Show a formatted output with:
  - Session window: start → end time
  - Status: "Active" or "Completed"
  - Token usage: current / limit (percentage)
  - Cost: current / limit (percentage)
  - Messages: current / limit (percentage)
  - Burn rate: X tokens/min, $Y/hour
  - Projection: estimated total tokens and cost at session end
  - Per-model breakdown: tokens and cost per model
- Use color/emphasis for the status and percentage
  (even in plain text: e.g., "▓▓▓▓▓░░░░░ 52%")

**Acceptance criteria**:
- [ ] Active session shows all metrics correctly
- [ ] Completed session shows final metrics (no projection)
- [ ] "No active session" case is handled gracefully
- [ ] Per-model breakdown sums to the totals
- [ ] Burn rate and projection are shown only when meaningful

---

### T-2.2.5: Wire session view into CLI

**Description**: Connect the session engine to the CLI so
users can see session data.

**What to do**:
- Add `session` as a valid value for `--view` flag
- Make `--view session` the new default (replaces `daily`)
- When `--view session`:
  1. Load and aggregate entries (from M1)
  2. Build session blocks (T-2.1.2 + T-2.1.3 + T-2.1.4)
  3. Calculate burn rate and projection (T-2.1.5 + T-2.1.6)
  4. Resolve plan (T-2.2.1 + T-2.2.2)
  5. Compute usage percentage (T-2.2.3)
  6. Render session summary (T-2.2.4)
- `--view daily` still works as before (M1)

**Acceptance criteria**:
- [ ] `ccmon` (no flags) shows the session view
- [ ] `ccmon --view daily` still shows the daily view
- [ ] `ccmon --plan max5` shows limits for Max5 plan
- [ ] End-to-end output is correct on real data

---

### T-2.2.6: Fetch model pricing from LiteLLM

**Description**: Replace hardcoded model prices with dynamic
pricing fetched from LiteLLM's public pricing JSON, with a
24-hour local cache and hardcoded fallback.

**What to do**:
- Fetch pricing from:
  `https://raw.githubusercontent.com/BerriAI/litellm/main/model_prices_and_context_window.json`
- Parse `input_cost_per_token`, `output_cost_per_token`,
  `cache_creation_input_token_cost`,
  `cache_read_input_token_cost` for each model entry
- Cache parsed pricing to `~/.cache/ccmon/litellm-pricing.json`
  with a 24-hour TTL; skip network fetch on cache hit
- On network failure or parse error, fall back silently to
  hardcoded prices in `pricing.go`
- Model lookup: try exact name, then strip provider prefix
  (e.g. `anthropic/claude-opus-4-6` → `claude-opus-4-6`)
- No new CLI flags — transparent to the user

**Acceptance criteria**:
- [ ] Prices fetched from LiteLLM on first run
- [ ] Cache written to `~/.cache/ccmon/litellm-pricing.json`
- [ ] Second run within 24h uses cache (no network call)
- [ ] Network failure falls back to hardcoded prices silently
- [ ] Existing `CalculateCost` signature unchanged

---

---

## Epic 2.3 — Weekly Aggregation

### T-2.3.1: Aggregate entries by ISO calendar week

**Description**: Group all usage entries into weekly buckets
so the data is ready for a weekly view.

**What to do**:
- Aggregate all `UsageEntry` values by ISO 8601 calendar
  week (Monday–Sunday)
- Week key format: `YYYY-WNN` (e.g., `2026-W11`)
- For each week, compute:
  - Total input, output, cache creation, cache read tokens
  - Total tokens (sum of all types)
  - Total cost (USD)
  - Distinct models used
- Sort weeks in descending order (most recent first)
- Use the user's local timezone to assign entries to weeks
  (same timezone handling as daily aggregation in M1)

**Acceptance criteria**:
- [ ] Entries are assigned to the correct ISO week
- [ ] Week boundaries are Monday 00:00:00 → Sunday 23:59:59
      in local timezone
- [ ] Partial weeks (current week, first week of data) are
      handled correctly — show actual data, not projected
- [ ] Week key is formatted as `YYYY-WNN`
- [ ] Results are sorted newest-first

**Notes**: Go's `time` package uses `ISOWeek()` which returns
(year, week number). Use this directly rather than manual
arithmetic. Be careful: the ISO week year can differ from
the calendar year for the first/last days of January/December.

---

### T-2.3.2: Compute week-over-week comparison

**Description**: Calculate how this week's usage compares
to the previous week to surface trend information.

**What to do**:
- Given the current week's totals and the previous week's
  totals, compute:
  - `TokenDelta` = current total tokens - previous total tokens
  - `CostDelta` = current total cost - previous total cost
  - `TokenChangePercent` = (delta / previous) * 100
  - `CostChangePercent` = (delta / previous) * 100
- Handle edge cases:
  - No previous week data → return nil/zero comparison
  - Previous week was zero → percentage is undefined, show
    absolute delta only
- Return a `WeekComparison` struct

**Acceptance criteria**:
- [ ] Positive delta when this week > last week
- [ ] Negative delta when this week < last week
- [ ] No previous week returns a zero/null comparison
- [ ] Zero previous week avoids division by zero

---

### T-2.3.3: Weekly summary view (plain text)

**Description**: Display a table showing one row per week,
including week-over-week trend indicators.

**What to do**:
- Render a table with columns:
  `Week | Models | Input | Output | Cache Create |
  Cache Read | Total | Cost ($) | vs. prev week`
- `Week` column shows ISO week identifier: `2026-W11
  (Mar 9–15)`
- `vs. prev week` column shows the delta with a direction
  indicator:
  - `↑ +12%` (increase, shown in plain text for now)
  - `↓ -8%`  (decrease)
  - `—`      (no previous data)
- Add a summary panel below:
  - Total across all weeks
  - Weekly average (tokens and cost)
  - Most expensive week
  - Most active week (by total tokens)
- Numbers formatted with thousands separator

**Acceptance criteria**:
- [ ] One row per week with correct aggregations
- [ ] Week date range is human-readable (e.g., `Mar 9–15`)
- [ ] Trend column is correct and handles edge cases
- [ ] Summary panel figures are accurate
- [ ] Handles 1 week and 52+ weeks gracefully
- [ ] Empty state: "No weekly data available"

---

### T-2.3.4: Wire weekly view into CLI

**Description**: Add `--view weekly` to the CLI and wire it
to the weekly aggregation and display.

**What to do**:
- Add `weekly` as a valid value for `--view` flag
- When `--view weekly`:
  1. Load and aggregate entries (from M1)
  2. Run weekly aggregation (T-2.3.1)
  3. Compute week-over-week comparison (T-2.3.2)
  4. Render weekly table (T-2.3.3)
- `--view daily`, `--view session` still work as before

**Acceptance criteria**:
- [ ] `ccmon --view weekly` renders the weekly table
- [ ] Output is correct on real data
- [ ] No regression on other `--view` values

---

## Project Structure (additions for M2)

```
internal/
  session/
    block.go          # SessionBlock, TokenCounts structs
    builder.go        # Entry → block grouping algorithm
    builder_test.go
    burnrate.go       # Burn rate + projection calculation
    burnrate_test.go
  plan/
    plan.go           # Plan definitions, GetPlan()
    plan_test.go
    usage.go          # UsageStatus, percentage calculation
    usage_test.go
  aggregator/
    daily.go          # (from M1)
    weekly.go         # Weekly aggregation + WoW comparison
    weekly_test.go
  display/
    table.go          # (from M1)
    session.go        # Session summary formatting
    session_test.go
    weekly.go         # Weekly table formatting
    weekly_test.go
```

## Ticket Dependency Graph

```
T-2.1.1 (SessionBlock model)
    │
    ├──► T-2.1.2 (group into blocks)
    │        │
    │        ├──► T-2.1.3 (gap blocks)
    │        │
    │        └──► T-2.1.4 (mark active)
    │
    ├──► T-2.1.5 (burn rate)
    │
    └──► T-2.1.6 (projection)

T-2.2.1 (plan limits)
    │
    ├──► T-2.2.2 (CLI flags)
    │
    └──► T-2.2.3 (usage %)
             │
             ▼
        T-2.2.4 (session view)
             │
             ▼
        T-2.2.5 (wire into CLI)

T-2.3.1 (weekly aggregation)
    │
    └──► T-2.3.2 (WoW comparison)
             │
             ▼
        T-2.3.3 (weekly view)
             │
             ▼
        T-2.3.4 (wire into CLI)
```

**Recommended order**:
T-2.1.1 → T-2.1.2 → T-2.1.3 → T-2.1.4 → T-2.1.5 →
T-2.1.6 → T-2.2.1 → T-2.2.2 → T-2.2.3 → T-2.2.4 →
T-2.2.5 → T-2.3.1 → T-2.3.2 → T-2.3.3 → T-2.3.4

Epic 2.3 is independent from 2.1 and 2.2 — it only needs
the `UsageEntry` type from M1. It can be worked on in
parallel with Epics 2.1 and 2.2 if desired.

Start with the data model (T-2.1.1) and the grouping
algorithm (T-2.1.2) — they are the foundation of everything
else in this milestone.
