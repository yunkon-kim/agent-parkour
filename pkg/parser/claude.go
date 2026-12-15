package parser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/yunkon-kim/agent-parkour/pkg/ir"
)

// parseClaudeFile parses a single Anthropic Claude Code context file.
func parseClaudeFile(absPath, relPath string) (*ir.UADocument, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, err
	}
	raw := string(data)
	fm := ParseFrontmatter(raw)
	normRel := filepathToSlash(relPath)
	lower := strings.ToLower(normRel)
	base := filepath.Base(absPath)

	// 1. Root CLAUDE.md
	if lower == "claude.md" {
		doc := ir.NewDocument("instruction-global", "claude", ir.TypeInstruction, "Claude Code Global Instructions")
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeAlwaysOn
		if !fm.HasFM {
			fm.Body = strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
		}
		for _, line := range strings.Split(fm.Body, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "@AGENTS.md" || strings.HasPrefix(trimmed, "@AGENTS.md ") {
				doc.ImportsAgentsMD = true
				break
			}
		}
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 2. .claude/rules/*.md (paths: frontmatter)
	if strings.Contains(lower, ".claude/rules/") {
		id := strings.TrimSuffix(base, ".md")
		doc := ir.NewDocument("rule-"+id, "claude", ir.TypeRule, formatTitle(id))
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Globs = ParseGlobList(fm.Data["paths"])
		if len(doc.Activation.Globs) > 0 {
			doc.Activation.Mode = ir.ModeGlob
		} else {
			doc.Activation.Mode = ir.ModeAlwaysOn
		}
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 3. .claude/skills/<name>/SKILL.md
	if strings.Contains(lower, ".claude/skills/") && strings.HasSuffix(lower, "/skill.md") {
		dirName := filepath.Base(filepath.Dir(absPath))
		skillName := stringField(fm.Data, "name")
		title := skillName
		if title == "" {
			title = dirName
		}
		doc := ir.NewDocument("skill-"+dirName, "claude", ir.TypeSkill, title)
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeOnDemand
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 4. .claude/agents/*.md
	if strings.Contains(lower, ".claude/agents/") {
		id := strings.TrimSuffix(base, ".md")
		doc := ir.NewDocument("agent-"+id, "claude", ir.TypeAgent, formatTitle(id))
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeOnDemand
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 5. Legacy .claude/commands/*.md (merged into .claude/skills/)
	id := strings.TrimSuffix(base, ".md")
	doc := ir.NewDocument("command-"+id, "claude", ir.TypePrompt, formatTitle(id))
	doc.Metadata.Description = stringField(fm.Data, "description")
	doc.Activation.Mode = ir.ModeOnDemand
	doc.Activation.SlashCommand = id
	doc.IsDeprecated = true
	populateMetrics(doc, raw, fm, absPath, relPath)
	return doc, nil
}
