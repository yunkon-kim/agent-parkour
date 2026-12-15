---
name: update-agent-specs
description: Update agent-parkour specs/agents.yaml, parsers, checkers, and verification docs when AI assistant specifications change.
---

# Update Agent Specifications

Use this skill when AI coding environments (Antigravity, GitHub Copilot, Claude Code, Cursor) update their configuration paths, frontmatter schemas, or budget limits.

## Steps

1. Update `specs/agents.yaml` (`last_verified`, `entities`, `deprecated_paths`, `limits`, `shared_standards`, `exclusive_syntax`, `doc_urls`).
2. Update `pkg/parser/` and `pkg/checker/` if new fields or rules are required.
3. Update `docs/references/cross-agent-spec-verification.md` and `specs/watch-snapshot.json`.
4. Verify with `go test -v ./...` and `make build && ./bin/parkour check --strict .`.
