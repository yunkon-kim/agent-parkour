# Agent-Parkour Documentation

[English](README.md) | [한국어](README_KO.md)

This directory contains architecture, specification verification, and maintenance documentation for **`agent-parkour`** (100% Read-Only, Zero-Cost Cross-Agent AI Context Linter, Drift Guard & Fix-Prompt Generator).

## Table of Contents

### 1. Architecture & Plans
- [docs/plan/context-upward-leveling-sync-plan.md](plan/context-upward-leveling-sync-plan.md):
  - Empirical multi-agent drift analysis (`cloud-barista/cm-beetle` 27-file study)
  - 100% Read-Only Linter & Fix-Prompt architecture (`parkour check` / `lint`, `parkour spec`, `parkour version`)
  - 2026-12 open-standard awareness (`AGENTS.md`, `.agents/skills/<name>/SKILL.md`, `.claude/rules/*.md`)
  - Spec-as-Data (`specs/agents.yaml`) & daily automated spec monitoring (`spec-watch.yml`)
- [docs/design/agent-parkour-design-plan.md](design/agent-parkour-design-plan.md):
  - Historical v1.0 design document (UA-IR background and multi-agent ecosystem fragmentation analysis)

### 2. Maintenance & Spec Evolution
- [docs/maintenance/SPEC_EVOLUTION_PROMPT.md](maintenance/SPEC_EVOLUTION_PROMPT.md):
  - Checklist and prompt template for updating `specs/agents.yaml`, `specs/watch-snapshot.json`, `pkg/parser/`, and `pkg/checker/` when AI assistant specs evolve
  - Agent Skill: [`.agents/skills/update-agent-specs/SKILL.md`](../.agents/skills/update-agent-specs/SKILL.md) (`/update-agent-specs`)

### 3. Specification Verification
- [docs/references/cross-agent-spec-verification.md](references/cross-agent-spec-verification.md):
  - Official vendor citations, byte/line/token budgets (Antigravity 24,000 bytes / 20,000 tokens, Claude `<200` lines), frontmatter schemas, and 2026-12 open-standard compatibility matrix across Antigravity, Copilot, Claude Code, and Cursor
