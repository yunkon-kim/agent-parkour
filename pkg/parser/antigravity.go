package parser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/yunkon-kim/agent-parkour/pkg/ir"
)

// parseAntigravityFile parses a single Antigravity / shared AGENTS.md context file.
func parseAntigravityFile(root, absPath, relPath string) (*ir.UADocument, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, err
	}
	raw := string(data)
	fm := ParseFrontmatter(raw)
	normRel := filepathToSlash(relPath)
	lower := strings.ToLower(normRel)
	base := filepath.Base(absPath)

	// 1. Root AGENTS.md / GEMINI.md or .agents/AGENTS.md
	if lower == "agents.md" || lower == "gemini.md" || lower == ".agents/agents.md" || lower == ".agents/gemini.md" {
		doc := ir.NewDocument("instruction-global", "antigravity", ir.TypeInstruction, "Global Project Instructions")
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeAlwaysOn
		if lower == "agents.md" {
			doc.IsSharedStandard = true
		}
		if !fm.HasFM {
			fm.Body = strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
		}
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 2. Legacy workflows (.agents/workflows/*.md or .agent/workflows/*.md)
	if strings.Contains(lower, "/workflows/") || strings.HasPrefix(lower, "workflows/") {
		id := strings.TrimSuffix(base, ".md")
		doc := ir.NewDocument("workflow-"+id, "antigravity", ir.TypeWorkflow, formatTitle(id))
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeOnDemand
		doc.Activation.SlashCommand = id
		doc.IsDeprecated = true
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 3. Skills (.agents/skills/<name>/SKILL.md or legacy .agent/skills/<name>/SKILL.md)
	if strings.HasSuffix(lower, "/skill.md") {
		dirName := filepath.Base(filepath.Dir(absPath))
		skillName := stringField(fm.Data, "name")
		title := skillName
		if title == "" {
			title = dirName
		}
		doc := ir.NewDocument("skill-"+dirName, "antigravity", ir.TypeSkill, title)
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeOnDemand
		if normRel == ".agents/skills/"+dirName+"/SKILL.md" {
			doc.IsSharedStandard = true
		}
		if strings.HasPrefix(lower, ".agent/") {
			doc.IsDeprecated = true
		}
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 4. Rules (.agents/rules/*.md or legacy .agent/rules/*.md)
	id := strings.TrimSuffix(base, ".md")
	doc := ir.NewDocument("rule-"+id, "antigravity", ir.TypeRule, formatTitle(id))
	doc.Metadata.Description = stringField(fm.Data, "description")
	doc.Activation.Trigger = stringField(fm.Data, "trigger")
	doc.Activation.AlwaysApply = boolPtrField(fm.Data, "alwaysApply")
	doc.Activation.Globs = ParseGlobList(fm.Data["globs"])

	switch doc.Activation.Trigger {
	case "always_on":
		doc.Activation.Mode = ir.ModeAlwaysOn
	case "glob":
		doc.Activation.Mode = ir.ModeGlob
	case "model_decision":
		doc.Activation.Mode = ir.ModeModelDecision
	case "manual":
		doc.Activation.Mode = ir.ModeManualMention
	default:
		if doc.Activation.AlwaysApply != nil && *doc.Activation.AlwaysApply {
			doc.Activation.Mode = ir.ModeAlwaysOn
		} else if len(doc.Activation.Globs) > 0 {
			doc.Activation.Mode = ir.ModeGlob
		} else {
			doc.Activation.Mode = ir.ModeModelDecision
		}
	}

	if strings.HasPrefix(lower, ".agent/") {
		doc.IsDeprecated = true
	}
	populateMetrics(doc, raw, fm, absPath, relPath)
	return doc, nil
}
