# Test Suite & Fixtures

## Fixtures
- `test/fixtures/cm-beetle/`: Legacy single-agent Copilot fixture.
- `test/fixtures/cm-beetle-multi/`: Real-world multi-agent drift snapshot (`.agents/`, `.github/`, `.claude/`) demonstrating split-brain rules, syntax leaks (`// turbo`), oversized prompts (`>24KB`), missing `CLAUDE.md`, and coverage gaps.
- `test/fixtures/clean-standards/`: 2026-12 standards-compliant multi-agent fixture expected to pass `parkour check --strict` with 0 errors and 0 warnings.

## Running Tests
```bash
go test -v ./...
```
