package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yunkon-kim/agent-parkour/pkg/config"
	"github.com/yunkon-kim/agent-parkour/pkg/ir"
)

func TestParseFrontmatter(t *testing.T) {
	res := ParseFrontmatter("---\ntrigger: glob\nglobs: \"**/*.go, **/*.md\"\n---\n\n# Go\nBody")
	if !res.HasFM || res.Err != nil {
		t.Fatalf("expected valid frontmatter, got hasFM=%v err=%v", res.HasFM, res.Err)
	}
	globs := ParseGlobList(res.Data["globs"])
	if len(globs) != 2 || globs[0] != "**/*.go" || globs[1] != "**/*.md" {
		t.Fatalf("unexpected parsed globs: %#v", globs)
	}

	unclosed := ParseFrontmatter("---\ntrigger: glob\n# No closing")
	if !unclosed.HasFM || unclosed.Err == nil {
		t.Fatalf("expected unclosed frontmatter error, got %+v", unclosed)
	}

	plain := ParseFrontmatter("# Plain Markdown\nNo frontmatter")
	if plain.HasFM || plain.Err != nil {
		t.Fatalf("expected no frontmatter without error, got %+v", plain)
	}
}

func TestScanWorkspaceAllFourAgents(t *testing.T) {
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

	mustWrite("AGENTS.md", "# Shared Global\n")
	mustWrite("CLAUDE.md", "@AGENTS.md\n")
	mustWrite(".agents/rules/go.md", "---\ntrigger: glob\nglobs: \"**/*.go\"\n---\n# Go\n")
	mustWrite(".github/instructions/go.instructions.md", "---\napplyTo:\n  - \"**/*.go\"\n  - \"go.mod\"\n---\n# Go\n")
	mustWrite(".claude/rules/go.md", "---\npaths:\n  - \"**/*.go\"\n---\n# Go\n")
	mustWrite(".cursor/rules/go.mdc", "---\ndescription: Go rules\nglobs: \"**/*.go\"\nalwaysApply: false\n---\n# Go\n")
	mustWrite(".claude/commands/deploy.md", "# Legacy command\n")

	snap, err := ScanWorkspace(tmp, config.Default(), false)
	if err != nil {
		t.Fatalf("ScanWorkspace error: %v", err)
	}
	if len(snap.DetectedAgents) != 4 {
		t.Fatalf("expected 4 detected agents, got %v", snap.DetectedAgents)
	}

	foundClaudeImport := false
	foundDeprecatedCmd := false
	foundMultiApplyTo := false
	for _, d := range snap.Documents {
		if d.Payload.RelativePath == "CLAUDE.md" && d.ImportsAgentsMD {
			foundClaudeImport = true
		}
		if d.Payload.RelativePath == ".claude/commands/deploy.md" && d.IsDeprecated {
			foundDeprecatedCmd = true
		}
		if d.Payload.RelativePath == ".github/instructions/go.instructions.md" && len(d.Activation.Globs) == 2 {
			foundMultiApplyTo = true
		}
		if d.Metadata.Platform == "antigravity" && d.Metadata.Type == ir.TypeRule && d.Activation.Trigger != "glob" {
			t.Fatalf("expected antigravity trigger=glob, got %q", d.Activation.Trigger)
		}
	}
	if !foundClaudeImport || !foundDeprecatedCmd || !foundMultiApplyTo {
		t.Fatalf("missing expected parsed attributes: claudeImport=%v deprecatedCmd=%v multiApplyTo=%v",
			foundClaudeImport, foundDeprecatedCmd, foundMultiApplyTo)
	}
}
