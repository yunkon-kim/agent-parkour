package checker

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/yunkon-kim/agent-parkour/pkg/ir"
	"github.com/yunkon-kim/agent-parkour/pkg/parser"
	"github.com/yunkon-kim/agent-parkour/pkg/spec"
)

var skillSlugRegex = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Check runs all deterministic lint and cross-agent drift rules against a WorkspaceSnapshot.
func Check(snap *parser.WorkspaceSnapshot, reg *spec.Registry) *Report {
	report := &Report{
		Root:          snap.Root,
		SpecVersion:   reg.SpecVersion,
		SpecVerified:  reg.LastVerified,
		HasConfig:     snap.HasConfig,
		ActiveAgents:  append([]string(nil), snap.ActiveAgents...),
		SkippedAgents: append([]string(nil), snap.SkippedAgents...),
		FilesScanned:  len(snap.Documents),
	}

	addFinding := func(f Finding) {
		if f.Severity == SeverityError {
			report.ErrorCount++
		} else {
			report.WarnCount++
		}
		report.Findings = append(report.Findings, f)
	}

	if !snap.HasConfig {
		addFinding(Finding{
			Severity: SeverityWarn,
			Rule:     RuleConfigMissing,
			Message:  "No parkour.yaml found; running in auto-detect mode. Run 'parkour spec --init-config > parkour.yaml' to lock active agents.",
		})
	}

	activeSet := map[string]bool{}
	for _, a := range snap.ActiveAgents {
		activeSet[a] = true
	}

	// Assign canonical TopicID to every document
	for _, doc := range snap.Documents {
		doc.Metadata.TopicID = ResolveTopicID(doc, snap.Config.TopicAliases)
	}

	// 1. Per-document checks: SCHEMA_INVALID, SYNTAX_LEAK, BUDGET_EXCEED, DEPRECATED_FORMAT
	alwaysOnTokensAntigravity := 0
	for _, doc := range snap.Documents {
		if !activeSet[doc.Metadata.Platform] && !doc.IsSharedStandard {
			continue
		}

		checkSchema(doc, addFinding)
		checkSyntaxLeaks(doc, reg, addFinding)
		checkBudgets(doc, snap, activeSet, addFinding)

		if doc.IsDeprecated {
			addFinding(Finding{
				Severity: SeverityWarn,
				Rule:     RuleDeprecatedFormat,
				File:     doc.Payload.RelativePath,
				Topic:    doc.Metadata.TopicID,
				Agent:    doc.Metadata.Platform,
				Message:  fmt.Sprintf("Deprecated %s format; migrate to SKILL.md or modern rules", doc.Metadata.Platform),
			})
		}

		if doc.Metadata.Platform == "antigravity" && (doc.Activation.Mode == ir.ModeAlwaysOn || doc.Metadata.Type == ir.TypeInstruction) {
			alwaysOnTokensAntigravity += doc.Payload.TokenCount
		}
	}

	if activeSet["antigravity"] && snap.Config.Check.MaxAlwaysOnTokens > 0 && alwaysOnTokensAntigravity > snap.Config.Check.MaxAlwaysOnTokens {
		addFinding(Finding{
			Severity: SeverityError,
			Rule:     RuleBudgetExceed,
			Agent:    "antigravity",
			Message:  fmt.Sprintf("Antigravity aggregate always-on/global rules total ~%d tokens > %d token budget", alwaysOnTokensAntigravity, snap.Config.Check.MaxAlwaysOnTokens),
		})
	}

	// 2. Cross-agent checks: COVERAGE_GAP, SCOPE_MISMATCH, CONTENT_DRIFT
	checkCrossAgentTopics(snap, activeSet, addFinding)

	sort.SliceStable(report.Findings, func(i, j int) bool {
		if report.Findings[i].Severity != report.Findings[j].Severity {
			return report.Findings[i].Severity == SeverityError
		}
		if report.Findings[i].Rule != report.Findings[j].Rule {
			return report.Findings[i].Rule < report.Findings[j].Rule
		}
		if report.Findings[i].File != report.Findings[j].File {
			return report.Findings[i].File < report.Findings[j].File
		}
		return report.Findings[i].Topic < report.Findings[j].Topic
	})

	return report
}

func checkSchema(doc *ir.UADocument, add func(Finding)) {
	rel := doc.Payload.RelativePath
	if doc.Payload.FrontmatterErr != "" {
		add(Finding{
			Severity: SeverityError,
			Rule:     RuleSchemaInvalid,
			File:     rel,
			Line:     1,
			Topic:    doc.Metadata.TopicID,
			Agent:    doc.Metadata.Platform,
			Message:  doc.Payload.FrontmatterErr,
		})
		return
	}

	// Antigravity .agents/rules/*.md validation
	if doc.Metadata.Platform == "antigravity" && doc.Metadata.Type == ir.TypeRule && !doc.IsDeprecated {
		switch doc.Activation.Trigger {
		case "":
			add(Finding{
				Severity: SeverityError,
				Rule:     RuleSchemaInvalid,
				File:     rel,
				Line:     1,
				Topic:    doc.Metadata.TopicID,
				Agent:    "antigravity",
				Message:  "Missing required YAML frontmatter 'trigger:' (always_on | glob | model_decision | manual); Antigravity may silently ignore this rule",
			})
		case "always_on", "manual":
			// valid
		case "glob":
			if len(doc.Activation.Globs) == 0 {
				add(Finding{
					Severity: SeverityError,
					Rule:     RuleSchemaInvalid,
					File:     rel,
					Line:     1,
					Topic:    doc.Metadata.TopicID,
					Agent:    "antigravity",
					Message:  "trigger 'glob' requires non-empty 'globs:' field",
				})
			}
		case "model_decision":
			if doc.Metadata.Description == "" {
				add(Finding{
					Severity: SeverityError,
					Rule:     RuleSchemaInvalid,
					File:     rel,
					Line:     1,
					Topic:    doc.Metadata.TopicID,
					Agent:    "antigravity",
					Message:  "trigger 'model_decision' requires non-empty 'description:' field",
				})
			}
		default:
			add(Finding{
				Severity: SeverityError,
				Rule:     RuleSchemaInvalid,
				File:     rel,
				Line:     1,
				Topic:    doc.Metadata.TopicID,
				Agent:    "antigravity",
				Message:  fmt.Sprintf("Invalid trigger %q (must be always_on, glob, model_decision, or manual)", doc.Activation.Trigger),
			})
		}
	}

	// SKILL.md validation across all platforms
	if doc.Metadata.Type == ir.TypeSkill {
		fmName := ""
		if doc.Payload.Frontmatter != nil {
			if n, ok := doc.Payload.Frontmatter["name"].(string); ok {
				fmName = strings.TrimSpace(n)
			}
		}
		if fmName == "" {
			add(Finding{
				Severity: SeverityError,
				Rule:     RuleSchemaInvalid,
				File:     rel,
				Line:     1,
				Topic:    doc.Metadata.TopicID,
				Agent:    doc.Metadata.Platform,
				Message:  "SKILL.md missing required frontmatter 'name:' field",
			})
		} else if len(fmName) > 64 || !skillSlugRegex.MatchString(fmName) {
			add(Finding{
				Severity: SeverityError,
				Rule:     RuleSchemaInvalid,
				File:     rel,
				Line:     1,
				Topic:    doc.Metadata.TopicID,
				Agent:    doc.Metadata.Platform,
				Message:  fmt.Sprintf("SKILL.md 'name' %q must be <=64 chars lowercase alphanumeric with hyphens", fmName),
			})
		}
		if doc.Metadata.Description == "" {
			add(Finding{
				Severity: SeverityError,
				Rule:     RuleSchemaInvalid,
				File:     rel,
				Line:     1,
				Topic:    doc.Metadata.TopicID,
				Agent:    doc.Metadata.Platform,
				Message:  "SKILL.md missing required frontmatter 'description:' field",
			})
		}
	}

	// Copilot .instructions.md validation
	if doc.Metadata.Platform == "copilot" && doc.Metadata.Type == ir.TypeRule {
		if len(doc.Activation.Globs) == 0 {
			add(Finding{
				Severity: SeverityError,
				Rule:     RuleSchemaInvalid,
				File:     rel,
				Line:     1,
				Topic:    doc.Metadata.TopicID,
				Agent:    "copilot",
				Message:  "Copilot .instructions.md missing required 'applyTo:' frontmatter",
			})
		}
	}

	// Cursor .cursor/rules/ validation
	if doc.Metadata.Platform == "cursor" && doc.Metadata.Type == ir.TypeRule {
		if !strings.HasSuffix(strings.ToLower(rel), ".mdc") {
			add(Finding{
				Severity: SeverityError,
				Rule:     RuleSchemaInvalid,
				File:     rel,
				Line:     1,
				Topic:    doc.Metadata.TopicID,
				Agent:    "cursor",
				Message:  "Cursor rule files under .cursor/rules/ must use '.mdc' extension (plain .md is ignored)",
			})
		}
		if (doc.Activation.AlwaysApply == nil || !*doc.Activation.AlwaysApply) && hasWildcardGlob(doc.Activation.Globs) {
			add(Finding{
				Severity: SeverityError,
				Rule:     RuleSchemaInvalid,
				File:     rel,
				Line:     1,
				Topic:    doc.Metadata.TopicID,
				Agent:    "cursor",
				Message:  "Cursor rule with alwaysApply: false should omit 'globs:' for Agent Requested mode instead of using wildcard '*'",
			})
		}
	}
}

func hasWildcardGlob(globs []string) bool {
	for _, g := range globs {
		if g == "*" || g == "**/*" {
			return true
		}
	}
	return false
}

func checkSyntaxLeaks(doc *ir.UADocument, reg *spec.Registry, add func(Finding)) {
	lines := strings.Split(doc.Payload.RawContent, "\n")
	for _, ownerSpec := range reg.Agents {
		if ownerSpec.ID == doc.Metadata.Platform {
			continue
		}
		// Root AGENTS.md is shared, but still should not contain platform-exclusive syntax like // turbo or ${input:
		for _, syn := range ownerSpec.ExclusiveSyntax {
			if syn.Pattern == "model:" && doc.Metadata.Type == ir.TypeAgent {
				continue
			}
			for lineIdx, line := range lines {
				if strings.Contains(line, syn.Pattern) {
					add(Finding{
						Severity: SeverityError,
						Rule:     RuleSyntaxLeak,
						File:     doc.Payload.RelativePath,
						Line:     lineIdx + 1,
						Topic:    doc.Metadata.TopicID,
						Agent:    doc.Metadata.Platform,
						Message:  fmt.Sprintf("%s-only syntax %q found in %s file (%s)", ownerSpec.Name, syn.Pattern, doc.Metadata.Platform, syn.Description),
					})
					break
				}
			}
		}
	}
}

func checkBudgets(doc *ir.UADocument, snap *parser.WorkspaceSnapshot, activeSet map[string]bool, add func(Finding)) {
	cfg := snap.Config.Check
	rel := doc.Payload.RelativePath

	// Hard 24KB limit when Antigravity is active or on Antigravity files
	if (doc.Metadata.Platform == "antigravity" || activeSet["antigravity"]) && cfg.MaxRuleBytes > 0 && doc.Payload.ByteCount > cfg.MaxRuleBytes {
		add(Finding{
			Severity: SeverityError,
			Rule:     RuleBudgetExceed,
			File:     rel,
			Topic:    doc.Metadata.TopicID,
			Agent:    doc.Metadata.Platform,
			Message:  fmt.Sprintf("%d bytes exceeds %d byte hard limit (split large procedures into SKILL.md + references/)", doc.Payload.ByteCount, cfg.MaxRuleBytes),
		})
	}

	// Soft budgets (WARN)
	if doc.Metadata.Platform == "claude" && doc.Metadata.Type == ir.TypeInstruction && cfg.MaxClaudeRootLines > 0 && doc.Payload.LineCount > cfg.MaxClaudeRootLines {
		add(Finding{
			Severity: SeverityWarn,
			Rule:     RuleBudgetExceed,
			File:     rel,
			Topic:    doc.Metadata.TopicID,
			Agent:    "claude",
			Message:  fmt.Sprintf("CLAUDE.md has %d lines (> %d recommended lines); move details to .claude/rules/ or .claude/skills/", doc.Payload.LineCount, cfg.MaxClaudeRootLines),
		})
	}

	if doc.Metadata.Type == ir.TypeSkill {
		if cfg.MaxSkillLines > 0 && doc.Payload.LineCount > cfg.MaxSkillLines {
			add(Finding{
				Severity: SeverityWarn,
				Rule:     RuleBudgetExceed,
				File:     rel,
				Topic:    doc.Metadata.TopicID,
				Agent:    doc.Metadata.Platform,
				Message:  fmt.Sprintf("SKILL.md has %d lines (> %d recommended lines); offload bulk docs to references/", doc.Payload.LineCount, cfg.MaxSkillLines),
			})
		} else if cfg.MaxSkillTokens > 0 && doc.Payload.TokenCount > cfg.MaxSkillTokens {
			add(Finding{
				Severity: SeverityWarn,
				Rule:     RuleBudgetExceed,
				File:     rel,
				Topic:    doc.Metadata.TopicID,
				Agent:    doc.Metadata.Platform,
				Message:  fmt.Sprintf("SKILL.md is ~%d tokens (> %d recommended tokens); offload bulk docs to references/", doc.Payload.TokenCount, cfg.MaxSkillTokens),
			})
		}
	}

	if doc.Metadata.Platform == "cursor" && doc.Metadata.Type == ir.TypeRule && cfg.MaxCursorChars > 0 && doc.Payload.CharCount > cfg.MaxCursorChars {
		add(Finding{
			Severity: SeverityWarn,
			Rule:     RuleBudgetExceed,
			File:     rel,
			Topic:    doc.Metadata.TopicID,
			Agent:    "cursor",
			Message:  fmt.Sprintf("Cursor MDC rule has %d chars (> %d recommended chars)", doc.Payload.CharCount, cfg.MaxCursorChars),
		})
	}

	if doc.Metadata.Platform == "antigravity" && cfg.MaxDescriptionChars > 0 && utf8.RuneCountInString(doc.Metadata.Description) > cfg.MaxDescriptionChars {
		add(Finding{
			Severity: SeverityWarn,
			Rule:     RuleBudgetExceed,
			File:     rel,
			Topic:    doc.Metadata.TopicID,
			Agent:    "antigravity",
			Message:  fmt.Sprintf("Frontmatter description is %d chars (> %d recommended chars)", utf8.RuneCountInString(doc.Metadata.Description), cfg.MaxDescriptionChars),
		})
	}
}

func checkCrossAgentTopics(snap *parser.WorkspaceSnapshot, activeSet map[string]bool, add func(Finding)) {
	groups := map[string][]*ir.UADocument{}
	var topicOrder []string
	for _, doc := range snap.Documents {
		if doc.IsPlatformOnly || doc.Metadata.Type == ir.TypeAgent {
			continue
		}
		if !activeSet[doc.Metadata.Platform] && !doc.IsSharedStandard {
			continue
		}
		tid := doc.Metadata.TopicID
		if _, exists := groups[tid]; !exists {
			topicOrder = append(topicOrder, tid)
		}
		groups[tid] = append(groups[tid], doc)
	}
	sort.Strings(topicOrder)

	for _, tid := range topicOrder {
		docs := groups[tid]
		covered := map[string]bool{}
		hasRule := false
		hasSkillOrPrompt := false
		hasGlobal := tid == "global"

		for _, d := range docs {
			switch d.Metadata.Type {
			case ir.TypeRule:
				hasRule = true
			case ir.TypeSkill, ir.TypePrompt, ir.TypeWorkflow:
				hasSkillOrPrompt = true
			}

			covered[d.Metadata.Platform] = true
			// 2026-12 Open Standards: root AGENTS.md and .agents/skills/ satisfy antigravity, copilot, and cursor
			if d.IsSharedStandard {
				if activeSet["antigravity"] {
					covered["antigravity"] = true
				}
				if activeSet["copilot"] {
					covered["copilot"] = true
				}
				if activeSet["cursor"] {
					covered["cursor"] = true
				}
			}
		}

		// Check COVERAGE_GAP across active agents
		var missing []string
		var present []string
		for _, agent := range snap.ActiveAgents {
			if covered[agent] {
				present = append(present, agent)
			} else {
				missing = append(missing, agent)
			}
		}
		if len(missing) > 0 && len(present) > 0 {
			var relFiles []string
			for _, d := range docs {
				relFiles = append(relFiles, d.Payload.RelativePath)
			}
			hint := ""
			if hasGlobal {
				hint = " (root AGENTS.md covers Antigravity/Copilot/Cursor; Claude needs CLAUDE.md)"
			} else if hasSkillOrPrompt && !hasRule {
				hint = " (.agents/skills/<name>/SKILL.md covers Antigravity/Copilot/Cursor; Claude needs .claude/skills/)"
			}
			add(Finding{
				Severity:     SeverityWarn,
				Rule:         RuleCoverageGap,
				Topic:        tid,
				Message:      fmt.Sprintf("Topic %q present in [%s], missing in [%s]%s", tid, strings.Join(present, ", "), strings.Join(missing, ", "), hint),
				RelatedFiles: relFiles,
			})
		}

		// Check SCOPE_MISMATCH & CONTENT_DRIFT when 2+ files exist for the topic
		if len(docs) < 2 {
			continue
		}

		var compareDocs []*ir.UADocument
		hasRootAgentsMD := false
		for _, d := range docs {
			if d.IsSharedStandard && tid == "global" {
				hasRootAgentsMD = true
			}
		}
		for _, d := range docs {
			if tid == "global" && d.Metadata.Platform == "claude" && d.ImportsAgentsMD && hasRootAgentsMD {
				continue
			}
			compareDocs = append(compareDocs, d)
		}

		if len(compareDocs) < 2 {
			continue
		}

		// Scope comparison for Rule topics
		if hasRule {
			scopeSet := map[string]bool{}
			var scopeDetails []string
			for _, d := range compareDocs {
				globs := append([]string(nil), d.Activation.Globs...)
				sort.Strings(globs)
				key := strings.Join(globs, ",")
				scopeSet[key] = true
				if key == "" {
					scopeDetails = append(scopeDetails, fmt.Sprintf("%s: <none>", d.Payload.RelativePath))
				} else {
					scopeDetails = append(scopeDetails, fmt.Sprintf("%s: [%s]", d.Payload.RelativePath, key))
				}
			}
			if len(scopeSet) > 1 {
				var relFiles []string
				for _, d := range compareDocs {
					relFiles = append(relFiles, d.Payload.RelativePath)
				}
				add(Finding{
					Severity:     SeverityWarn,
					Rule:         RuleScopeMismatch,
					Topic:        tid,
					Message:      fmt.Sprintf("Topic %q has mismatched file globs/scopes (%s)", tid, strings.Join(scopeDetails, "; ")),
					RelatedFiles: relFiles,
				})
			}
		}

		// Normalized content hash comparison
		hashes := map[string]bool{}
		var variantInfo []string
		var relFiles []string
		for _, d := range compareDocs {
			h := normalizedContentHash(d.Payload.MarkdownBody)
			hashes[h] = true
			variantInfo = append(variantInfo, fmt.Sprintf("%s (%dL)", d.Payload.RelativePath, d.Payload.LineCount))
			relFiles = append(relFiles, d.Payload.RelativePath)
		}
		if len(hashes) > 1 {
			add(Finding{
				Severity:     SeverityWarn,
				Rule:         RuleContentDrift,
				Topic:        tid,
				Message:      fmt.Sprintf("Topic %q content diverged across: %s", tid, strings.Join(variantInfo, ", ")),
				RelatedFiles: relFiles,
			})
		}
	}
}

func normalizedContentHash(body string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	var kept []string
	skippedFirstHeading := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "// turbo" {
			continue
		}
		if !skippedFirstHeading && strings.HasPrefix(trimmed, "# ") {
			skippedFirstHeading = true
			continue
		}
		if trimmed == "" && (len(kept) == 0 || kept[len(kept)-1] == "") {
			continue
		}
		kept = append(kept, strings.TrimRight(line, " \t"))
	}
	norm := strings.TrimSpace(strings.Join(kept, "\n"))
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:8])
}
