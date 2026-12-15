package test

import (
	"testing"

	"github.com/yunkon-kim/agent-parkour/pkg/checker"
	"github.com/yunkon-kim/agent-parkour/pkg/config"
	"github.com/yunkon-kim/agent-parkour/pkg/parser"
	"github.com/yunkon-kim/agent-parkour/pkg/spec"
)

func TestCMBeetleMultiFixtureDetectsKnownDrift(t *testing.T) {
	reg, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg, hasCfg, err := config.Load("fixtures/cm-beetle-multi", "")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := parser.ScanWorkspace("fixtures/cm-beetle-multi", cfg, hasCfg)
	if err != nil {
		t.Fatal(err)
	}
	rep := checker.Check(snap, reg)

	if rep.ErrorCount == 0 || rep.WarnCount == 0 {
		t.Fatalf("expected errors and warnings in cm-beetle-multi, got errors=%d warns=%d", rep.ErrorCount, rep.WarnCount)
	}

	hasFinding := func(rule checker.RuleID, fileSubstr, topic string) bool {
		for _, f := range rep.Findings {
			if f.Rule != rule {
				continue
			}
			if fileSubstr != "" && f.File != fileSubstr {
				continue
			}
			if topic != "" && f.Topic != topic {
				continue
			}
			return true
		}
		return false
	}

	checks := []struct {
		rule  checker.RuleID
		file  string
		topic string
	}{
		{checker.RuleSchemaInvalid, ".agents/rules/go-development.md", ""},
		{checker.RuleSchemaInvalid, ".claude/skills/git-commit/SKILL.md", ""},
		{checker.RuleSyntaxLeak, ".claude/skills/git-commit/SKILL.md", ""},
		{checker.RuleBudgetExceed, ".github/prompts/sync-tb.prompt.md", ""},
		{checker.RuleBudgetExceed, ".github/prompts/sync-tb-model.prompt.md", ""},
		{checker.RuleDeprecatedFormat, ".github/prompts/git-commit.prompt.md", ""},
		{checker.RuleCoverageGap, "", "global"},
		{checker.RuleCoverageGap, "", "tb-sync"},
		{checker.RuleCoverageGap, "", "design-review"},
		{checker.RuleContentDrift, "", "go"},
		{checker.RuleContentDrift, "", "git-commit"},
		{checker.RuleContentDrift, "", "release-imdl"},
		{checker.RuleContentDrift, "", "release-staging"},
		{checker.RuleScopeMismatch, "", "go"},
	}

	for _, c := range checks {
		if !hasFinding(c.rule, c.file, c.topic) {
			t.Errorf("missing expected finding: rule=%s file=%q topic=%q", c.rule, c.file, c.topic)
		}
	}

	if hasFinding(checker.RuleCoverageGap, "", "beast") {
		t.Errorf("did not expect COVERAGE_GAP for platform-specific TypeAgent topic \"beast\"")
	}
}

func TestCleanStandardsFixturePassesStrict(t *testing.T) {
	reg, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg, hasCfg, err := config.Load("fixtures/clean-standards", "")
	if err != nil {
		t.Fatal(err)
	}
	if !hasCfg {
		t.Fatalf("expected parkour.yaml in clean-standards fixture")
	}
	snap, err := parser.ScanWorkspace("fixtures/clean-standards", cfg, hasCfg)
	if err != nil {
		t.Fatal(err)
	}
	rep := checker.Check(snap, reg)
	if rep.ErrorCount != 0 || rep.WarnCount != 0 {
		t.Fatalf("expected 0 errors and 0 warnings in clean-standards, got errors=%d warns=%d findings=%+v",
			rep.ErrorCount, rep.WarnCount, rep.Findings)
	}
	if rep.ExitCode(true) != 0 {
		t.Fatalf("expected strict exit code 0")
	}
}
