package prompter

import (
	"fmt"
	"strings"

	"github.com/yunkon-kim/agent-parkour/pkg/checker"
	"github.com/yunkon-kim/agent-parkour/pkg/spec"
)

// BuildFixPrompt generates a lightweight, directive-style prompt for an IDE AI agent
// to resolve all detected lint violations and upward-level drifted topics.
func BuildFixPrompt(report *checker.Report, reg *spec.Registry) string {
	if report.ErrorCount == 0 && report.WarnCount == 0 {
		return "All AI context checks passed with 0 errors and 0 warnings. No action needed.\n"
	}

	var sb strings.Builder
	sb.WriteString("# AI Context Upward-Leveling & Fix Request\n\n")
	sb.WriteString(fmt.Sprintf(
		"`agent-parkour` detected **%d error(s)** and **%d warning(s)** across active agents `[%s]` (spec v%s, verified %s).\n",
		report.ErrorCount, report.WarnCount, strings.Join(report.ActiveAgents, ", "), report.SpecVersion, report.SpecVerified,
	))
	sb.WriteString("Read the referenced files directly in this repository and resolve every item below using **upward-leveling** (preserve all valid safety guardrails and unique knowledge across variants; never silently drop constraints).\n\n")

	sb.WriteString("## 0. Upward-Leveling Decision Priority\n\n")
	sb.WriteString("When merging drifted or conflicting files, resolve differences in this exact order:\n")
	sb.WriteString("1. **Codebase & CI Ground Truth**: Prefer rules that match actual files, scripts, and CI workflows in this repository.\n")
	sb.WriteString("2. **Safety & Guardrail Union**: Keep all non-conflicting constraints and architecture notes regardless of which agent or date wrote them.\n")
	sb.WriteString("3. **Recent Git History**: Only when numeric limits or style conventions directly conflict and cannot be verified from code, prefer the more recent commit.\n")
	sb.WriteString("4. **2026-12 Spec & Budget Compliance**: Strip leaked platform syntax, follow open standards, and respect byte/line caps. If a conflict remains ambiguous, ask the user rather than guessing.\n\n")

	sb.WriteString("## 1. Findings to Resolve\n\n")
	idx := 1
	for _, f := range report.Findings {
		if f.Rule == checker.RuleConfigMissing {
			continue
		}
		loc := f.File
		if loc != "" && f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		} else if loc == "" && f.Topic != "" {
			loc = fmt.Sprintf("topic:%s", f.Topic)
		} else if loc == "" {
			loc = f.Agent
		}
		sb.WriteString(fmt.Sprintf("%d. **[%s] `%s`** (`%s`): %s\n", idx, f.Severity, f.Rule, loc, f.Message))
		if len(f.RelatedFiles) > 0 {
			sb.WriteString(fmt.Sprintf("   - Compare/update files: `%s`\n", strings.Join(f.RelatedFiles, "`, `")))
		}
		idx++
	}

	sb.WriteString("\n## 2. Target Architecture & 2026-12 Spec Constraints\n\n")
	sb.WriteString("- **Open Standards First**:\n")
	sb.WriteString("  - Put shared global instructions in root `AGENTS.md` (read natively by Antigravity, Copilot, Cursor). Keep `CLAUDE.md` as `@AGENTS.md` or `< 200` lines.\n")
	sb.WriteString("  - Put shared workflows/skills in `.agents/skills/<name>/SKILL.md` (read natively by Antigravity, Copilot, Cursor) and mirror to `.claude/skills/<name>/SKILL.md` when Claude is active.\n")
	sb.WriteString("- **Path-Scoped Rules (per active agent)**:\n")
	sb.WriteString("  - Antigravity `.agents/rules/*.md`: require `trigger:` (`always_on | glob | model_decision | manual`), `globs:` for `glob`, `description:` for `model_decision`, and `<= 24,000` bytes.\n")
	sb.WriteString("  - Copilot `.github/instructions/*.instructions.md`: require `applyTo:`.\n")
	sb.WriteString("  - Claude `.claude/rules/*.md`: use `paths:` YAML array.\n")
	sb.WriteString("  - Cursor `.cursor/rules/*.mdc`: use `.mdc` extension; omit `globs:` when `alwaysApply: false` for Agent Requested mode.\n")
	sb.WriteString("- **Zero Syntax Leakage & Budgets**:\n")
	sb.WriteString("  - Remove `// turbo` outside `.agents/`, and remove `${input:...}`, `@workspace`, `get_changed_files`, `run_in_terminal`, `model:` outside Copilot.\n")
	sb.WriteString("  - Split oversized files (`> 24,000` bytes or `> 500` lines) into concise `SKILL.md` + `references/`.\n")

	sb.WriteString("\n## 3. Verification\n\n")
	sb.WriteString("After applying your edits, run:\n```bash\nparkour check --strict\n```\nConfirm 0 errors and 0 warnings.\n")

	return sb.String()
}
