package checker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yunkon-kim/agent-parkour/pkg/config"
	"github.com/yunkon-kim/agent-parkour/pkg/parser"
	"github.com/yunkon-kim/agent-parkour/pkg/spec"
)

func TestCheckerAllRulesAndFormats(t *testing.T) {
	tmp := t.TempDir()
	mustWrite := func(rel, content string) {
		p := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Trigger SCHEMA_INVALID (missing trigger), SYNTAX_LEAK (// turbo in claude), BUDGET_EXCEED (>24KB),
	// DEPRECATED_FORMAT (.github/prompts), COVERAGE_GAP, SCOPE_MISMATCH, CONTENT_DRIFT, CONFIG_MISSING
	mustWrite("AGENTS.md", "# Global\n")
	mustWrite(".agents/rules/go.md", "# Go\nMissing frontmatter\n")
	mustWrite(".github/instructions/go.instructions.md", "---\napplyTo: \"**/*.go\"\n---\n# Go\nUse fmt\n")
	mustWrite(".claude/skills/commit/SKILL.md", "---\ndescription: commit helper\n---\n// turbo\ngit status\n")
	mustWrite(".github/prompts/huge.prompt.md", "---\ndescription: huge\n---\n"+strings.Repeat("x", 24500))
	mustWrite(".cursor/rules/bad.mdc", "---\ndescription: bad\nglobs: \"*\"\nalwaysApply: false\n---\n# Bad\n")

	reg, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	snap, err := parser.ScanWorkspace(tmp, config.Default(), false)
	if err != nil {
		t.Fatal(err)
	}
	rep := Check(snap, reg)

	rulesSeen := map[RuleID]bool{}
	for _, f := range rep.Findings {
		rulesSeen[f.Rule] = true
	}

	expected := []RuleID{
		RuleConfigMissing,
		RuleSchemaInvalid,
		RuleSyntaxLeak,
		RuleBudgetExceed,
		RuleDeprecatedFormat,
		RuleCoverageGap,
		RuleScopeMismatch,
		RuleContentDrift,
	}
	for _, r := range expected {
		if !rulesSeen[r] {
			t.Fatalf("expected rule %s to fire; got findings: %+v", r, rep.Findings)
		}
	}

	if rep.ExitCode(false) != 1 {
		t.Fatalf("expected exit code 1 on errors")
	}

	for _, fmtName := range []OutputFormat{FormatTable, FormatJSON, FormatMarkdown, FormatGitHubAnnotations, FormatPRComment} {
		out, err := FormatReport(rep, fmtName, "fix prompt body")
		if err != nil || out == "" {
			t.Fatalf("FormatReport(%s) failed: err=%v len=%d", fmtName, err, len(out))
		}
		if fmtName == FormatPRComment && !strings.Contains(out, "<!-- parkour-check -->") {
			t.Fatalf("expected sticky marker in pr-comment output")
		}
	}
}
