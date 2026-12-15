package parser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/yunkon-kim/agent-parkour/pkg/ir"
)

// parseCursorFile parses a single Cursor AI context file (.cursor/rules/*.mdc, .cursor/skills/*/SKILL.md, .cursorrules).
func parseCursorFile(absPath, relPath string) (*ir.UADocument, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, err
	}
	raw := string(data)
	fm := ParseFrontmatter(raw)
	normRel := filepathToSlash(relPath)
	lower := strings.ToLower(normRel)
	base := filepath.Base(absPath)

	// 1. Legacy .cursorrules
	if lower == ".cursorrules" {
		doc := ir.NewDocument("instruction-global", "cursor", ir.TypeInstruction, "Cursor Legacy Rules")
		doc.Activation.Mode = ir.ModeAlwaysOn
		doc.IsDeprecated = true
		fm.Body = strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 2. .cursor/skills/<name>/SKILL.md
	if strings.Contains(lower, ".cursor/skills/") && strings.HasSuffix(lower, "/skill.md") {
		dirName := filepath.Base(filepath.Dir(absPath))
		skillName := stringField(fm.Data, "name")
		title := skillName
		if title == "" {
			title = dirName
		}
		doc := ir.NewDocument("skill-"+dirName, "cursor", ir.TypeSkill, title)
		doc.Metadata.Description = stringField(fm.Data, "description")
		doc.Activation.Mode = ir.ModeOnDemand
		populateMetrics(doc, raw, fm, absPath, relPath)
		return doc, nil
	}

	// 3. .cursor/rules/*.mdc (or plain .md which checker will flag as SCHEMA_INVALID)
	id := strings.TrimSuffix(base, ".mdc")
	id = strings.TrimSuffix(id, ".md")
	doc := ir.NewDocument("rule-"+id, "cursor", ir.TypeRule, formatTitle(id))
	doc.Metadata.Description = stringField(fm.Data, "description")
	doc.Activation.AlwaysApply = boolPtrField(fm.Data, "alwaysApply")
	doc.Activation.Globs = ParseGlobList(fm.Data["globs"])

	if doc.Activation.AlwaysApply != nil && *doc.Activation.AlwaysApply {
		doc.Activation.Mode = ir.ModeAlwaysOn
	} else if len(doc.Activation.Globs) > 0 {
		doc.Activation.Mode = ir.ModeGlob
	} else {
		doc.Activation.Mode = ir.ModeModelDecision
	}

	populateMetrics(doc, raw, fm, absPath, relPath)
	return doc, nil
}
