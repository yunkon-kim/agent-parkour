# Agent Specification Evolution & Target Update Prompt
**AI Prompt Guide for Updating `specs/agents.yaml`, Parsers, Checkers, and Spec Verification**

> This document is a **Spec Evolution Prompt** designed to be given to an AI agent whenever configuration directories, file extensions, frontmatter schemas, syntax patterns, or budget limits change across AI coding tools, or when a new AI tool is added to `agent-parkour`.

---

## 📋 Copy-Paste Prompt Template

```markdown
# Role: Senior Toolchain Engineer for Agent-Parkour

## Goal
Update `agent-parkour` (a 100% Read-Only cross-agent AI context linter, drift guard, and fix-prompt generator) to match the latest AI coding assistant specifications.

## Target AI Tool / Specification Change
- **Tool Name**: [e.g., Google Antigravity / GitHub Copilot / Claude Code / Cursor]
- **Target Version / Date**: [e.g., 2026-12]
- **Changed / New Specifications**:
  - Config Paths & Deprecated Paths:
  - Frontmatter Schema:
  - Byte / Line / Token Limits:
  - Platform-Exclusive Syntax Patterns:
  - Open Standard Compatibility (`AGENTS.md`, `.agents/skills/`):

---

## Systematic Execution Steps (Checklist)

### 1. Update Spec-as-Data (`specs/agents.yaml` & `specs/watch-snapshot.json`)
- Update `spec_version` / `last_verified` and the target agent's `entities`, `deprecated_paths`, `limits`, `shared_standards`, `exclusive_syntax`, and `doc_urls` in `specs/agents.yaml`.
- Refresh `specs/watch-snapshot.json` via `go run ./cmd/spec-watch --update-snapshot` (if doc URLs changed).

### 2. Update Read-Only Parser (`pkg/parser/`)
- Update `pkg/parser/<tool>.go` and `pkg/parser/workspace.go` if new directories, extensions, or frontmatter fields were introduced.
- Keep `pkg/ir/types.go` clean and read-only.

### 3. Update Linter Rules & Fix Prompt (`pkg/checker/` & `pkg/prompter/`)
- Update `pkg/checker/checker.go` if schema validation, budget rules, or open-standard coverage logic changed.
- Verify `pkg/prompter/prompter.go` surfaces the updated spec constraints from `specs/agents.yaml`.

### 4. Update Verification Docs & Fixtures
- Update `docs/references/cross-agent-spec-verification.md` with official vendor citations.
- Update or add test cases in `pkg/parser/parser_test.go`, `pkg/checker/checker_test.go`, and `test/fixtures/`.

### 5. Verify
- Run `go test -v ./...`
- Run `make build && ./bin/parkour check --strict .`
- Run `./bin/parkour check test/fixtures/cm-beetle-multi` and `./bin/parkour check --strict test/fixtures/clean-standards`

---

## Official Reference Sources
- **Google Antigravity**: https://antigravity.google/docs/rules.md , https://antigravity.google/docs/skills.md , https://antigravity.google/llms.txt
- **GitHub Copilot**: https://docs.github.com/en/copilot/customizing-copilot/adding-custom-instructions-for-github-copilot
- **Claude Code**: https://code.claude.com/docs/en/memory , https://code.claude.com/docs/en/skills , https://code.claude.com/docs/en/sub-agents
- **Cursor AI**: https://docs.cursor.com/context/rules-for-ai , https://docs.cursor.com/context/skills
- **Agent Skills Open Standard**: https://agentskills.io
```
