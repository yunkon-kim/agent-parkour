# agent-parkour Project Guidelines

## Build & Test
- Build binary: `make build`
- Run all unit and golden tests: `go test -v ./...`
- Lint AI context files: `./bin/parkour check --strict .`

## Architecture
- 100% Read-Only, Zero-Cost cross-agent AI context linter, drift guard, and fix-prompt generator.
- Specifications live in `specs/agents.yaml` (`//go:embed`) and are verified by `cmd/spec-watch`.
- Keep changes simple, deterministic, and covered by tests.
