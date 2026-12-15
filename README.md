# 🏃 agent-parkour (`parkour` / `pk`)

**[English](README.md)** | [한국어](README_KO.md)

> **Zero-cost AI context linter, drift guard, and fix-prompt generator.**

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](go.mod)

> ⚡ **100% Read-Only & Zero-Cost**: `agent-parkour` runs locally or in CI in `<10ms` with **zero API keys, zero LLM calls, and zero file writes**.

Keep your AI agent contexts clean, portable, and drift-free across **Google Antigravity**, **GitHub Copilot**, **Anthropic Claude Code**, and **Cursor AI**.

---

## ⚡ Why `agent-parkour`?

AI coding agents are great at editing and consolidating markdown files once told what is wrong—but they cannot cheaply guard every PR in CI. `agent-parkour` fills that gap:

1. **Deterministic CI Linter (`parkour check` / `parkour lint`)**: Catches broken frontmatter (`SCHEMA_INVALID`), foreign syntax leaks (`// turbo` in Claude, `${input:` in Antigravity), hard byte/token caps (`24,000` bytes / `20,000` tokens), deprecated formats (`.github/prompts/`, `.agents/workflows/`), coverage gaps, and cross-agent content/glob drift.
2. **2026-12 Open-Standard Aware**: Recognizes root `AGENTS.md` and `.agents/skills/<name>/SKILL.md` as shared standards across Antigravity, Copilot, and Cursor, while enforcing Claude's `.claude/skills/` and per-agent path-scoped rules (`.agents/rules/`, `.github/instructions/`, `.claude/rules/`, `.cursor/rules/`).
3. **Zero-Cost AI Fix Prompt (`--prompt` & PR Comment)**: Outputs a lightweight, copy-pasteable fix prompt (or sticky GitHub PR comment `<!-- parkour-check -->`) so any IDE AI agent can upward-level and synchronize drifted files in one shot.
4. **Spec-as-Data + Daily Spec Watch**: Agent specifications live in [`specs/agents.yaml`](specs/agents.yaml) (`//go:embed`) and are monitored daily by [`.github/workflows/spec-watch.yml`](.github/workflows/spec-watch.yml).

---

## ⌨️ Quick Start

```bash
# Install
go install github.com/yunkon-kim/agent-parkour/cmd/parkour@latest

# Lint & check cross-agent drift (Zero-Config auto-detect)
parkour check

# Strict CI gate (fails on warnings too)
parkour check --strict

# Generate a lightweight AI agent fix prompt
parkour check --prompt

# Print starter parkour.yaml v2 config
parkour spec --init-config > parkour.yaml

# View embedded 2026-12 cross-agent specification matrix
parkour spec
```

---

## 📚 Documentation

- [Cross-Agent Specification Verification (`v2.0`, 2026-12-14)](docs/references/cross-agent-spec-verification.md)
- [Architecture & Implementation Plan](docs/plan/context-upward-leveling-sync-plan.md)
- [Spec Evolution Prompt](docs/maintenance/SPEC_EVOLUTION_PROMPT.md)
- [GitHub Actions PR Check Example](examples/workflows/ai-context-check.yml)
