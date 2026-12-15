package parser

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/yunkon-kim/agent-parkour/pkg/audit"
	"github.com/yunkon-kim/agent-parkour/pkg/ir"
	"gopkg.in/yaml.v3"
)

// FrontmatterResult holds the parsed YAML frontmatter and body metadata.
type FrontmatterResult struct {
	Data          map[string]interface{}
	Body          string
	HasFM         bool
	BodyStartLine int // 1-based line number where markdown body starts
	Err           error
}

// ParseFrontmatter extracts leading YAML frontmatter delimited by --- lines.
// It distinguishes missing frontmatter (HasFM=false, Err=nil) from malformed or unclosed frontmatter.
func ParseFrontmatter(content string) FrontmatterResult {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return FrontmatterResult{
			Body:          normalized,
			HasFM:         false,
			BodyStartLine: 1,
		}
	}

	closingIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			closingIdx = i
			break
		}
	}

	if closingIdx == -1 {
		return FrontmatterResult{
			Body:          normalized,
			HasFM:         true,
			BodyStartLine: 1,
			Err:           fmt.Errorf("unclosed YAML frontmatter delimiter '---'"),
		}
	}

	fmStr := strings.Join(lines[1:closingIdx], "\n")
	var fmData map[string]interface{}
	if strings.TrimSpace(fmStr) != "" {
		if err := yaml.Unmarshal([]byte(fmStr), &fmData); err != nil {
			return FrontmatterResult{
				Body:          strings.Join(lines[closingIdx+1:], "\n"),
				HasFM:         true,
				BodyStartLine: closingIdx + 2,
				Err:           fmt.Errorf("invalid YAML frontmatter: %w", err),
			}
		}
	}
	if fmData == nil {
		fmData = map[string]interface{}{}
	}

	body := strings.TrimSpace(strings.Join(lines[closingIdx+1:], "\n"))
	return FrontmatterResult{
		Data:          fmData,
		Body:          body,
		HasFM:         true,
		BodyStartLine: closingIdx + 2,
	}
}

// ParseGlobList normalizes either a comma-separated string or a YAML sequence of globs.
func ParseGlobList(raw interface{}) []string {
	if raw == nil {
		return nil
	}
	var out []string
	addSplit := func(s string) {
		for _, part := range strings.Split(s, ",") {
			trimmed := strings.TrimSpace(part)
			trimmed = strings.Trim(trimmed, `"'`)
			if trimmed != "" {
				out = append(out, trimmed)
			}
		}
	}

	switch v := raw.(type) {
	case string:
		addSplit(v)
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok {
				addSplit(s)
			}
		}
	case []string:
		for _, s := range v {
			addSplit(s)
		}
	}
	return out
}

func populateMetrics(doc *ir.UADocument, raw string, fm FrontmatterResult, absPath, relPath string) {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	doc.Payload.RawSource = absPath
	doc.Payload.RelativePath = filepathToSlash(relPath)
	doc.Payload.RawContent = normalized
	doc.Payload.MarkdownBody = fm.Body
	doc.Payload.HasFrontmatter = fm.HasFM
	doc.Payload.Frontmatter = fm.Data
	if fm.Err != nil {
		doc.Payload.FrontmatterErr = fm.Err.Error()
	}
	doc.Payload.FrontmatterLineCount = fm.BodyStartLine - 1
	doc.Payload.LineCount = countLines(normalized)
	doc.Payload.ByteCount = len(raw)
	doc.Payload.CharCount = utf8.RuneCountInString(normalized)
	doc.Payload.TokenCount = audit.EstimateTokens(fm.Body)
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	trimmed := strings.TrimSuffix(s, "\n")
	return strings.Count(trimmed, "\n") + 1
}

func filepathToSlash(p string) string {
	return strings.ReplaceAll(p, "\\", "/")
}

func stringField(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func boolPtrField(m map[string]interface{}, key string) *bool {
	if m == nil {
		return nil
	}
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return &b
		}
	}
	return nil
}

func formatTitle(id string) string {
	parts := strings.Split(id, "-")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, " ")
}
