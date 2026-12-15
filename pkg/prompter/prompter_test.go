package prompter

import (
	"strings"
	"testing"

	"github.com/yunkon-kim/agent-parkour/pkg/checker"
	"github.com/yunkon-kim/agent-parkour/pkg/spec"
)

func TestBuildFixPromptLightweight(t *testing.T) {
	reg, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	rep := &checker.Report{
		SpecVersion:  reg.SpecVersion,
		SpecVerified: reg.LastVerified,
		ActiveAgents: []string{"antigravity", "claude"},
		ErrorCount:   1,
		WarnCount:    1,
		Findings: []checker.Finding{
			{
				Severity: checker.SeverityError,
				Rule:     checker.RuleSyntaxLeak,
				File:     ".claude/skills/git-commit/SKILL.md",
				Line:     24,
				Message:  `Google Antigravity-only syntax "// turbo" found in claude file`,
			},
			{
				Severity:     checker.SeverityWarn,
				Rule:         checker.RuleContentDrift,
				Topic:        "go",
				Message:      `Topic "go" content diverged`,
				RelatedFiles: []string{".agents/rules/go.md", ".claude/rules/go.md"},
			},
		},
	}

	prompt := BuildFixPrompt(rep, reg)
	for _, want := range []string{
		"Upward-Leveling Decision Priority",
		"Codebase & CI Ground Truth",
		".claude/skills/git-commit/SKILL.md:24",
		"SYNTAX_LEAK",
		"CONTENT_DRIFT",
		"parkour check --strict",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("expected prompt to contain %q, got:\n%s", want, prompt)
		}
	}
}
