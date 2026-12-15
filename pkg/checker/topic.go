package checker

import (
	"path/filepath"
	"strings"

	"github.com/yunkon-kim/agent-parkour/pkg/ir"
)

// ResolveTopicID normalizes a parsed document's path/ID into a canonical cross-agent topic ID.
func ResolveTopicID(doc *ir.UADocument, aliases map[string]string) string {
	if doc.Metadata.Type == ir.TypeInstruction {
		return "global"
	}

	var base string
	if doc.Metadata.Type == ir.TypeSkill {
		// .agents/skills/<dirName>/SKILL.md -> <dirName>
		base = filepath.Base(filepath.Dir(doc.Payload.RelativePath))
	} else {
		base = filepath.Base(doc.Payload.RelativePath)
	}

	lower := strings.ToLower(base)
	for _, suffix := range []string{
		".instructions.md",
		".prompt.md",
		".agent.md",
		".mdc",
		".md",
	} {
		lower = strings.TrimSuffix(lower, suffix)
	}
	for _, suffix := range []string{
		"-development",
		"-guidelines",
		"-rules",
		"-rule",
	} {
		lower = strings.TrimSuffix(lower, suffix)
	}

	lower = strings.ReplaceAll(lower, "_", "-")
	lower = strings.ReplaceAll(lower, " ", "-")
	lower = strings.Trim(lower, "-")

	if aliases != nil {
		if mapped, ok := aliases[lower]; ok && mapped != "" {
			return mapped
		}
	}
	return lower
}
