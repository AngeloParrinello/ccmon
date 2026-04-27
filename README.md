# ccmon

Monitor your Claude Code usage and costs.

## Features

- **Session view**: See your Claude Code conversations and token usage
- **Daily view**: Aggregate token counts and estimated costs by model
- **Quota view**: Check your Claude API quota usage

## Install

```bash
go install github.com/AngeloParrinello/ccmon@latest
```

## Usage

```bash
# Session view (default)
ccmon

# Daily aggregates
ccmon --view daily

# API quota
ccmon --view quota

# Auto-refresh every 5 seconds
ccmon --refresh 5
```

## Data Source

Reads Claude Code logs from `~/.claude/projects/*/logs.jsonl`

## License

Apache 2.0
