# Contributing

## Setup

Requires Go 1.26+

```bash
git clone https://github.com/AngeloParrinello/ccmon
cd ccmon
go build ./cmd/ccmon
```

## Testing

```bash
just test
# or
go test ./...
```

All business logic must have unit tests. Keep test coverage above 80%.

## Code Style

- Run `go fmt ./...` before committing
- Keep functions under 30 lines
- Keep lines under 80 characters

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/):
```
feat: add daily view
fix: handle missing log files
test: add edge case coverage
```

## PR Process

1. Create feature branch: `git checkout -b feat/your-feature`
2. Write tests for new logic
3. Run `just dev` (runs fmt, lint, test)
4. Push and open PR against `main`
5. Describe what changed and why
6. GitHub Actions CI will run automatically—all checks must pass

No force pushes to main.
