# Milestone 1 — "First Useful Output" (MVP)

> **Goal**: A user can run `ccmon` and see their token usage
> for the current day, broken down by model and token type.

## Epic 1.1 — JSONL Data Ingestion

### T-1.1.1: Discover JSONL files

**Description**: Implement file discovery that recursively
finds all `.jsonl` files under Claude Code's data directories.

**What to do**:
- Scan `~/.claude/projects` recursively for `*.jsonl` files
- Also check `~/.config/claude/projects` as fallback path
- Support `CLAUDE_CONFIG_DIR` environment variable override
- Return a list of absolute file paths, sorted by
  modification time (newest first)

**Acceptance criteria**:
- [ ] Finds all `.jsonl` files in nested project directories
- [ ] Works when only one of the two default paths exists
- [ ] Respects `CLAUDE_CONFIG_DIR` when set
- [ ] Returns empty list (no error) if no directories exist
- [ ] Ignores non-`.jsonl` files

**Notes**: Check the structure of `~/.claude/projects` — files
are nested like `~/.claude/projects/<path-hash>/<project>/`.
Each project directory may contain multiple `.jsonl` files.

---

### T-1.1.2: Parse a single JSONL line

**Description**: Parse one JSON line from a JSONL file into
a structured `UsageEntry` with all token counts and metadata.

**What to do**:
- Define a `UsageEntry` struct with fields: `Timestamp`,
  `InputTokens`, `OutputTokens`, `CacheCreationTokens`,
  `CacheReadTokens`, `Model`, `MessageID`, `RequestID`
- Parse the JSON handling multiple token field locations:
  - `message.usage.input_tokens` (primary)
  - `message.usage.inputTokens` (camelCase variant)
  - Top-level `usage` object as fallback
- Extract model from `message.model`
- Extract message ID from `message.id`
- Extract request ID from `requestId`
- Parse timestamp from ISO 8601 format (with Z suffix)
- Skip entries where `message` is null or `message.role`
  is not `"assistant"` (only assistant messages have usage)

**Acceptance criteria**:
- [ ] Correctly parses the sample JSONL entry already in
      `internal/parser/parser.go`
- [ ] Handles both `snake_case` and `camelCase` token keys
- [ ] Returns zero tokens (not error) for entries without
      usage data
- [ ] Parses timestamps into proper `time.Time` values
- [ ] Skips user messages and non-assistant entries

**Notes**: The existing `RawEntry` struct in `parser.go` is a
good starting point but needs to be moved to the correct
package and restructured (it's currently in `package main`).

---

### T-1.1.3: Parse an entire JSONL file

**Description**: Read a JSONL file line-by-line and produce
a slice of `UsageEntry` values.

**What to do**:
- Open and read a JSONL file using buffered line-by-line
  reading (files can be large)
- For each line, attempt to parse into `UsageEntry`
- Skip blank lines and lines that fail to parse (log at
  debug level, do not crash)
- Support an optional time cutoff filter (`hoursBack`)
  to limit entries to recent data only
- Return entries sorted by timestamp (ascending)

**Acceptance criteria**:
- [ ] Reads a multi-line JSONL file and returns valid entries
- [ ] Silently skips malformed lines
- [ ] Filters by time cutoff when `hoursBack` is provided
- [ ] Does not load entire file into memory at once (stream)
- [ ] Handles empty files without error

---

### T-1.1.4: Aggregate entries from all files

**Description**: Combine entries from all discovered JSONL
files into one unified, deduplicated, sorted collection.

**What to do**:
- Iterate over all discovered JSONL file paths
- Parse each file (using T-1.1.3)
- Merge all entries into a single slice
- Deduplicate using `MessageID:RequestID` as composite key
- Sort the final result by timestamp ascending
- Skip files that fail to open (log warning, continue)

**Acceptance criteria**:
- [ ] Produces a single deduplicated list from multiple files
- [ ] Duplicate entries (same message_id + request_id) across
      different files are counted only once
- [ ] One corrupt file does not prevent others from loading
- [ ] Result is sorted chronologically

---

### T-1.1.5: Calculate cost per entry

**Description**: Compute the USD cost of each `UsageEntry`
based on its model and token counts.

**What to do**:
- Define a pricing table (per million tokens):
  - **Opus**: input=$15, output=$75, cache_creation=$18.75,
    cache_read=$1.50
  - **Sonnet**: input=$3, output=$15, cache_creation=$3.75,
    cache_read=$0.30
  - **Haiku**: input=$0.25, output=$1.25,
    cache_creation=$0.30, cache_read=$0.03
- Implement model name normalization: map variations like
  `claude-sonnet-4-6`, `claude-3-5-sonnet-20241022`,
  `Claude 3.5 Sonnet` to canonical families (opus, sonnet,
  haiku)
- Calculate cost: `(tokens / 1_000_000) * rate` for each
  token type, summed
- Unknown models default to Sonnet pricing
- Add a `CostUSD` field to `UsageEntry` (or compute it
  separately)

**Acceptance criteria**:
- [ ] Cost for a known Opus entry matches manual calculation
- [ ] Cost for a known Sonnet entry matches manual calculation
- [ ] Model name variants are normalized correctly
- [ ] Unknown model names fall back to Sonnet pricing
- [ ] Pricing table is easy to update (defined in one place)

**Notes**: Keep the pricing table as a simple Go map/struct,
not a config file (for now). We can externalize it in M4.

---

## Epic 1.2 — Basic CLI Output

### T-1.2.1: CLI flags scaffold

**Description**: Set up the CLI entry point with flag parsing
using Go's standard `flag` package or a lightweight library.

**What to do**:
- Support these flags:
  - `--help` — show usage information
  - `--version` — print version string
  - `--view` — select view mode (only `daily` for now)
- Define a clean `Config` struct to hold parsed options
- Wire up `main.go` to parse flags and call into the
  appropriate logic
- Print a meaningful error for unknown flags

**Acceptance criteria**:
- [ ] `ccmon --help` prints usage with all available flags
- [ ] `ccmon --version` prints the version
- [ ] `ccmon --view daily` is accepted
- [ ] Unknown flags produce a clear error message
- [ ] Default behavior (no flags) shows the daily view

**Notes**: Evaluate whether `flag` is sufficient or if
`cobra`/`pflag` is worth adding. Keep it simple for now —
we can upgrade later if needed.

---

### T-1.2.2: Daily summary view

**Description**: Display a table showing today's token usage
and cost, broken down by model.

**What to do**:
- Filter all entries to today (based on local timezone)
- Aggregate by model:
  - Total input tokens
  - Total output tokens
  - Total cache creation tokens
  - Total cache read tokens
  - Total tokens (sum of above)
  - Total cost (USD)
- Print a formatted table to stdout with columns:
  `Model | Input | Output | Cache Create | Cache Read |
  Total | Cost ($)`
- Add a **totals row** at the bottom summing all models
- Format numbers with thousand separators (e.g., `12,345`)
- Format cost to 4 decimal places (e.g., `$0.0312`)

**Acceptance criteria**:
- [ ] Table shows one row per model used today
- [ ] Token counts match the raw JSONL data
- [ ] Costs match manual calculation
- [ ] Totals row sums all models correctly
- [ ] Numbers are human-readable (formatted)
- [ ] Empty state: if no usage today, print a friendly
      message ("No usage data for today")

---

### T-1.2.3: Wire it all together (end-to-end)

**Description**: Connect all the pieces so that running
`ccmon` produces the daily summary from real data.

**What to do**:
- In `main.go`:
  1. Parse CLI flags (T-1.2.1)
  2. Discover JSONL files (T-1.1.1)
  3. Parse and aggregate entries (T-1.1.4)
  4. Calculate costs (T-1.1.5)
  5. Filter to today and render table (T-1.2.2)
- Handle the "no data" case gracefully
- Handle the "no Claude directory" case with a helpful
  message pointing the user to check their Claude Code
  installation

**Acceptance criteria**:
- [ ] `ccmon` works end-to-end on a real Claude Code
      installation
- [ ] Output is correct when compared to the Python
      reference tool
- [ ] Errors are user-friendly (no stack traces)
- [ ] Exit code 0 on success, non-zero on fatal errors

---

## Project Structure (recommended for M1)

```
ccmon/
  cmd/
    ccmon/
      main.go           # CLI entry point, flag parsing
  internal/
    config/
      config.go         # Config struct, flag parsing
    discovery/
      discovery.go      # JSONL file discovery
      discovery_test.go
    parser/
      entry.go          # UsageEntry struct
      parser.go         # JSONL line/file parsing
      parser_test.go
    pricing/
      pricing.go        # Cost calculation, pricing table
      model.go          # Model name normalization
      pricing_test.go
    aggregator/
      daily.go          # Daily aggregation logic
      daily_test.go
    display/
      table.go          # Table formatting and printing
      table_test.go
  go.mod
  go.sum
```

## Ticket Dependency Graph

```
T-1.1.1 (discover files)
    │
    ▼
T-1.1.2 (parse line) ──► T-1.1.3 (parse file)
    │                         │
    ▼                         ▼
T-1.1.5 (cost calc)     T-1.1.4 (aggregate all)
    │                         │
    └────────┬────────────────┘
             ▼
T-1.2.1 (CLI flags) ──► T-1.2.2 (daily table)
                              │
                              ▼
                     T-1.2.3 (wire end-to-end)
```

**Recommended order**: T-1.1.2 → T-1.1.1 → T-1.1.3 →
T-1.1.4 → T-1.1.5 → T-1.2.1 → T-1.2.2 → T-1.2.3

Start with parsing (T-1.1.2) since you already have a
prototype in `parser.go`, then build outward.
