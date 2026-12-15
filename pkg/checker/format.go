package checker

import (
	"encoding/json"
	"fmt"
	"strings"
)

// OutputFormat defines supported output formats for parkour check.
type OutputFormat string

const (
	FormatTable             OutputFormat = "table"
	FormatJSON              OutputFormat = "json"
	FormatMarkdown          OutputFormat = "markdown"
	FormatGitHubAnnotations OutputFormat = "github-annotations"
	FormatPRComment         OutputFormat = "pr-comment"
)

// FormatReport renders a Report in the requested format.
// For FormatPRComment, fixPrompt is embedded inside a collapsible <details> block.
func FormatReport(report *Report, format OutputFormat, fixPrompt string) (string, error) {
	switch format {
	case FormatJSON:
		b, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return "", err
		}
		return string(b) + "\n", nil

	case FormatGitHubAnnotations:
		return formatGitHubAnnotations(report), nil

	case FormatMarkdown:
		return formatMarkdown(report, false, ""), nil

	case FormatPRComment:
		return formatMarkdown(report, true, fixPrompt), nil

	case FormatTable, "":
		return formatTable(report), nil

	default:
		return "", fmt.Errorf("unsupported format %q (expected: table, json, markdown, github-annotations, pr-comment)", format)
	}
}

func formatTable(r *Report) string {
	var sb strings.Builder
	active := strings.Join(r.ActiveAgents, ", ")
	if active == "" {
		active = "(none)"
	}
	skipped := strings.Join(r.SkippedAgents, ", ")
	if skipped == "" {
		skipped = "(none)"
	}

	sb.WriteString(fmt.Sprintf("parkour check (spec v%s, verified %s)\n", r.SpecVersion, r.SpecVerified))
	sb.WriteString(fmt.Sprintf("Active agents: [%s] | Skipped: [%s] | Files scanned: %d\n\n", active, skipped, r.FilesScanned))

	if len(r.Findings) == 0 {
		sb.WriteString("PASS: 0 errors, 0 warnings\n")
		return sb.String()
	}

	for _, f := range r.Findings {
		loc := f.File
		if loc != "" && f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		} else if loc == "" && f.Topic != "" {
			loc = "topic:" + f.Topic
		} else if loc == "" {
			loc = f.Agent
		}
		if loc == "" {
			loc = "-"
		}
		sb.WriteString(fmt.Sprintf("[%-5s] %-17s %-44s %s\n", f.Severity, f.Rule, loc, f.Message))
	}

	sb.WriteString(fmt.Sprintf("\nSummary: %d error(s), %d warning(s)\n", r.ErrorCount, r.WarnCount))
	return sb.String()
}

func formatGitHubAnnotations(r *Report) string {
	var sb strings.Builder
	for _, f := range r.Findings {
		level := "warning"
		if f.Severity == SeverityError {
			level = "error"
		}
		file := f.File
		if file == "" && len(f.RelatedFiles) > 0 {
			file = f.RelatedFiles[0]
		}
		if file != "" {
			line := f.Line
			if line <= 0 {
				line = 1
			}
			sb.WriteString(fmt.Sprintf("::%s file=%s,line=%d,title=%s::%s\n", level, file, line, f.Rule, f.Message))
		} else {
			sb.WriteString(fmt.Sprintf("::%s title=%s::%s\n", level, f.Rule, f.Message))
		}
	}
	return sb.String()
}

func formatMarkdown(r *Report, prComment bool, fixPrompt string) string {
	var sb strings.Builder
	if prComment {
		sb.WriteString("<!-- parkour-check -->\n")
	}

	status := "Passed"
	if r.ErrorCount > 0 || r.WarnCount > 0 {
		status = fmt.Sprintf("Found %d error(s), %d warning(s)", r.ErrorCount, r.WarnCount)
	}
	sb.WriteString(fmt.Sprintf("### 🏃 agent-parkour Context Check — %s\n\n", status))
	sb.WriteString(fmt.Sprintf("- **Active agents**: `%s` | **Files scanned**: `%d` | **Spec**: `v%s` (`%s`)\n\n",
		strings.Join(r.ActiveAgents, "`, `"), r.FilesScanned, r.SpecVersion, r.SpecVerified))

	if len(r.Findings) == 0 {
		sb.WriteString("All AI context files pass checks with 0 errors and 0 warnings.\n")
		return sb.String()
	}

	sb.WriteString("| Level | Rule | Location | Message |\n")
	sb.WriteString("| :--- | :--- | :--- | :--- |\n")
	for _, f := range r.Findings {
		badge := "⚠️ WARN"
		if f.Severity == SeverityError {
			badge = "❌ ERROR"
		}
		loc := f.File
		if loc != "" && f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		} else if loc == "" && f.Topic != "" {
			loc = "topic:" + f.Topic
		} else if loc == "" {
			loc = f.Agent
		}
		if loc == "" {
			loc = "-"
		}
		msg := strings.ReplaceAll(f.Message, "|", "\\|")
		sb.WriteString(fmt.Sprintf("| %s | `%s` | `%s` | %s |\n", badge, f.Rule, loc, msg))
	}

	if prComment && fixPrompt != "" {
		sb.WriteString("\n<details>\n<summary>📋 Click to copy AI Agent Fix Prompt (Zero-Cost)</summary>\n\n")
		sb.WriteString("```markdown\n")
		sb.WriteString(strings.TrimSpace(fixPrompt))
		sb.WriteString("\n```\n\n</details>\n")
	}

	return sb.String()
}
