package parser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/yunkon-kim/agent-parkour/pkg/ir"
)

// parseCopilotFile parses a single GitHub Copilot context file under .github/.
func parseCopilotFile(absPath, relPath string) (*ir.UADocument, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, err
	}
	raw := string(data)
	fm := ParseFrontmatter(raw)
	normRel := filepathToSlash(relPath)
	lower := strings.ToLower(normRel)
	base := filepath.Base(absPath)

	// 1. .github/copilot-instructions.md
	if strings.HasSuffix(lower, "copilot-instructions.md") {
		doc := ir.NewDocument("instruction-global", "copilot", ir.TypeInstruction, "Global Project Instructions")
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeAlwaysOn
		if !fm.HasFM {
			fm.Body = strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
		}
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 2. .github/instructions/*.instructions.md
	if strings.Contains(lower, ".github/instructions/") {
		id := strings.TrimSuffix(base, ".instructions.md")
		id = strings.TrimSuffix(id, ".md")
		doc := ir.NewDocument("rule-"+id, "copilot", ir.TypeRule, formatTitle(id))
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Globs = ParseGlobList(fm.Data["applyTo"])
		doc.Activation.ExcludeAgent = ParseGlobList(fm.Data["excludeAgent"])
		if len(doc.Activation.Globs) > 0 {
			doc.Activation.Mode = ir.ModeGlob
		} else {
			doc.Activation.Mode = ir.ModeAlwaysOn
		}
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 3. .github/prompts/*.prompt.md (deprecated in favor of .github/skills/ or .agents/skills/)
	if strings.Contains(lower, ".github/prompts/") {
		id := strings.TrimSuffix(base, ".prompt.md")
		id = strings.TrimSuffix(id, ".md")
		name := stringField(fm.Data, "name")
		if name == "" {
			name = formatTitle(id)
		}
		doc := ir.NewDocument("prompt-"+id, "copilot", ir.TypePrompt, name)
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeOnDemand
		doc.Activation.SlashCommand = id
		doc.IsDeprecated = true
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 4. .github/skills/<name>/SKILL.md
	if strings.Contains(lower, ".github/skills/") && strings.HasSuffix(lower, "/skill.md") {
		dirName := filepath.Base(filepath.Dir(absPath))
		skillName := stringField(fm.Data, "name")
		title := skillName
		if title == "" {
			title = dirName
		}
		doc := ir.NewDocument("skill-"+dirName, "copilot", ir.TypeSkill, title)
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeOnDemand
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 5. .github/agents/*.agent.md
	id := strings.TrimSuffix(base, ".agent.md")
	id = strings.TrimSuffix(id, ".md")
	doc := ir.NewDocument("agent-"+id, "copilot", ir.TypeAgent, formatTitle(id))
	doc.Metadata.Description = stringField(fm.Data, "description")
	doc.Activation.Mode = ir.ModeOnDemand
	populateMetrics(doc, raw, fm, absPath, relPath)
	return doc, nil
}
