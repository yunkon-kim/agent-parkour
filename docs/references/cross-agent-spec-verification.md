# Cross-Agent Specification & Constraint Verification Report

> **Document Version**: 2.0  
> **Last Verified**: 2026-12-14  
> **Subject**: Verification of AI Assistant Constraints, Syntax, Directory Specifications, and Open Standards in `agent-parkour`

---

## 1. Overview & Purpose

This document provides official vendor references, context-budget limits, frontmatter schemas, and cross-agent open-standard mappings implemented in `agent-parkour` (`specs/agents.yaml`, `pkg/parser/`, `pkg/checker/`, and `pkg/prompter/`).

---

## 2. Platform Specification Verification Matrix

### 2.1 Google Antigravity (Google DeepMind / Gemini)

| Specification / Constraint | Verified Value & Behavior | Reference Source |
| :--- | :--- | :--- |
| **Global / Directory Rules** | Root `AGENTS.md` / `GEMINI.md` (CWD-to-root hierarchical walk) or `.agents/AGENTS.md` (plain Markdown, frontmatter optional) | [Antigravity Rules](https://antigravity.google/docs/rules.md) |
| **Path-Scoped Rules** | `.agents/rules/*.md` (YAML frontmatter required; `.agents/rules.json` for explicit registration) | [Antigravity Rules](https://antigravity.google/docs/rules.md) |
| **Rule Frontmatter Schema** | `trigger: always_on \| glob \| model_decision \| manual`<br>`globs: "<pattern>, ..."` (comma-separated string or array for `glob`)<br>`description: "<summary>"` (required for `model_decision`) | [Antigravity Rules](https://antigravity.google/docs/rules.md) |
| **Per-File Rule Cap** | **$\le 24\text{ KB}$ (`24,000` bytes)** after `@[label](path)` expansion; truncated on line boundaries | [Antigravity Rules](https://antigravity.google/docs/rules.md) |
| **Aggregate Rules Budget** | **`20,000` tokens** shared across always-on and global rules (`defaultRulesBudget`); over-budget rules demoted to file path pointers | [Antigravity Rules](https://antigravity.google/docs/rules.md) |
| **Agent Skills** | `.agents/skills/<name>/SKILL.md` (`name`, `description` required; `scripts/`, `references/`, `examples/`, `resources/`; `.agents/skills.json`) | [Antigravity Skills](https://antigravity.google/docs/skills.md) |
| **Description Density Guideline** | `description` $\le 250$ chars recommended for clean turn-0 skill/rule indexing | Context budget best practice |
| **One-Click Command Execution** | `// turbo` annotation immediately above bash command blocks (Antigravity-exclusive) | Antigravity IDE Automation |
| **Deprecated Formats** | `.agents/workflows/*.md` and legacy `.agent/` (migrated to `.agents/skills/<name>/SKILL.md`) | [Antigravity Sitemap](https://antigravity.google/llms.txt) |

---

### 2.2 GitHub Copilot (GitHub / Microsoft)

| Specification / Constraint | Verified Value & Behavior | Reference Source |
| :--- | :--- | :--- |
| **Repository Instructions** | `.github/copilot-instructions.md` + **native root/subdirectory `AGENTS.md`** (also recognizes `CLAUDE.md` / `GEMINI.md` fallback) | [GitHub Copilot Custom Instructions](https://docs.github.com/en/copilot/customizing-copilot/adding-custom-instructions-for-github-copilot) |
| **Path-Scoped Rules** | `.github/instructions/*.instructions.md` with YAML frontmatter | [GitHub Copilot Scoped Instructions](https://docs.github.com/en/copilot/customizing-copilot/adding-custom-instructions-for-github-copilot#scoped-instructions) |
| **Instruction Frontmatter** | `applyTo` (**comma-separated string OR YAML array** of globs), `description`, `excludeAgent` | [GitHub Copilot Docs](https://docs.github.com/en/copilot) |
| **Agent Skills (GA Standard)** | `.github/skills/<name>/SKILL.md` + **native discovery of `.agents/skills/` and `.claude/skills/`** | [GitHub Copilot Agent Skills](https://docs.github.com/en/copilot) |
| **Custom Agent Personas** | `.github/agents/*.agent.md` with `@agent` invocation and tool/model bindings | [GitHub Copilot Custom Agents](https://docs.github.com/en/copilot/customizing-copilot/creating-custom-agents) |
| **Deprecated / Legacy Prompts** | `.github/prompts/*.prompt.md` (`${input:...}`, `model:`, `argument-hint:`) transitioning to `.github/skills/` | [GitHub Copilot Docs](https://docs.github.com/en/copilot) |

---

### 2.3 Anthropic Claude Code

| Specification / Constraint | Verified Value & Behavior | Reference Source |
| :--- | :--- | :--- |
| **Instruction SSOT** | Root & hierarchical `CLAUDE.md` (`@AGENTS.md` import supported; falls back to `AGENTS.md` when `CLAUDE.md` is absent) | [Claude Code Memory](https://code.claude.com/docs/en/memory) |
| **Root Line & Memory Budget** | `CLAUDE.md` **$< 200$ lines** recommended (loaded every turn); auto-memory `MEMORY.md` capped at 200 lines / 25 KB | [Claude Code Memory](https://code.claude.com/docs/en/memory) |
| **Path-Scoped Rules** | **`.claude/rules/*.md`** with `paths:` YAML array or comma-separated globs (no frontmatter = always loaded) | [Claude Code Memory](https://code.claude.com/docs/en/memory) |
| **Agent Skills** | **`.claude/skills/<name>/SKILL.md`** (`name` $\le 64$ chars `[a-z0-9-]`, `description` $\le 1,024$ chars, `allowed-tools`; extensions: `disable-model-invocation`, `user-invocable`, `context: fork`). **Note**: Claude Code does NOT natively read `.agents/skills/` | [Claude Code Skills](https://code.claude.com/docs/en/skills) |
| **Skill Size Guideline** | `SKILL.md` body $< 500$ lines / $< 5,000$ tokens; offload bulk docs to `references/` | [Claude Code Skills](https://code.claude.com/docs/en/skills) |
| **Custom Subagents** | **`.claude/agents/*.md`** (`tools`, `model`, `description`) | [Claude Code Subagents](https://code.claude.com/docs/en/sub-agents) |
| **Deprecated / Merged** | `.claude/commands/*.md` merged into `.claude/skills/<name>/SKILL.md` | [Claude Code Skills](https://code.claude.com/docs/en/skills) |

---

### 2.4 Cursor AI (Anysphere)

| Specification / Constraint | Verified Value & Behavior | Reference Source |
| :--- | :--- | :--- |
| **Global Instructions** | Root/subdirectory **`AGENTS.md`** (`CLAUDE.md` compatible), or `.cursor/rules/*.mdc` with `alwaysApply: true` | [Cursor Rules Docs](https://docs.cursor.com/context/rules-for-ai) |
| **Modern Rule Format** | `.cursor/rules/*.mdc` with YAML Frontmatter (plain `.md` files in `.cursor/rules/` are ignored) | [Cursor Rules Docs](https://docs.cursor.com/context/rules-for-ai) |
| **MDC Frontmatter Schema** | `description: <string>`<br>`globs: <string or array>`<br>`alwaysApply: <boolean>`<br>4 modes: Always (`alwaysApply: true`), Auto-Attached (`globs` set), Agent Requested (`alwaysApply: false`, `description` set, **`globs` MUST be omitted**), Manual | [Cursor Rules Schema](https://docs.cursor.com/context/rules-for-ai#frontmatter) |
| **Agent Skills** | `.cursor/skills/<name>/SKILL.md` + **native discovery of `.agents/skills/`** (and `.claude/skills/` compat) | [Cursor Skills Docs](https://docs.cursor.com/context/skills) |
| **Recommended Size** | $< 6,000$ characters ($\sim 500$ lines) per rule file | Cursor Best Practices |
| **Context Referencing Syntax** | `@file`, `@rule`, `@folder`, `@docs`, `@git` (Cursor-exclusive) | [Cursor Context Symbols](https://docs.cursor.com/context/@-symbols) |
| **Deprecated Format** | Root `.cursorrules` | [Cursor Legacy Rules](https://docs.cursor.com/context/rules-for-ai#cursorrules) |

---

### 2.5 Cross-Agent Open Standards Matrix

| Open Standard | Antigravity | GitHub Copilot | Cursor AI | Claude Code | Implication for `agent-parkour` |
| :--- | :---: | :---: | :---: | :---: | :--- |
| **Root `AGENTS.md`** | Native | Native | Native | Fallback / `@AGENTS.md` | Root `AGENTS.md` satisfies Antigravity, Copilot, Cursor; Claude requires `CLAUDE.md` (or `@AGENTS.md` wrapper) |
| **`.agents/skills/<name>/SKILL.md`** ([agentskills.io](https://agentskills.io)) | Native | Native | Native | Not native (needs `.claude/skills/`) | `.agents/skills/` satisfies Antigravity, Copilot, Cursor; Claude requires `.claude/skills/<name>/SKILL.md` |
| **Path-Scoped Rules** | `.agents/rules/*.md` (`trigger:`, `globs:`) | `.github/instructions/*.instructions.md` (`applyTo:`) | `.cursor/rules/*.mdc` (`globs:`, `alwaysApply:`) | `.claude/rules/*.md` (`paths:`) | **Non-portable across all 4 platforms** — must exist and stay aligned per active agent |

---

## 3. Platform-Exclusive Syntax & Hygiene Rules

To prevent cross-agent syntax leakage (`SYNTAX_LEAK`), `agent-parkour` enforces strict platform ownership:
- **Antigravity-only**: `// turbo` (must never appear in `.claude/`, `.github/`, or `.cursor/`).
- **Copilot-only**: `${input:...}`, `@workspace`, `get_changed_files`, `run_in_terminal`, prompt frontmatter `model:` / `argument-hint:` (must never appear in `.agents/`, `.claude/`, or `.cursor/`).
- **Cursor-only**: `@rule`, `@folder`, `@docs` (must never appear in `.agents/`, `.github/`, or `.claude/`).

---

## 4. Verification Status

All specifications, path conventions, byte/line/token budgets, frontmatter schemas, and open-standard compatibility rules are verified as of **2026-12-14** and embedded into the binary via `specs/agents.yaml`.
