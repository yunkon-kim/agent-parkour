package spec

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yunkon-kim/agent-parkour/specs"
	"gopkg.in/yaml.v3"
)

// Registry holds the declarative cross-agent specification loaded from specs/agents.yaml.
type Registry struct {
	SpecVersion  string      `yaml:"spec_version" json:"spec_version"`
	LastVerified string      `yaml:"last_verified" json:"last_verified"`
	Agents       []AgentSpec `yaml:"agents" json:"agents"`
}

// AgentSpec describes a single AI coding agent's context conventions and limits.
type AgentSpec struct {
	ID              string          `yaml:"id" json:"id"`
	Name            string          `yaml:"name" json:"name"`
	RootDir         string          `yaml:"root_dir" json:"root_dir"`
	Description     string          `yaml:"description" json:"description"`
	DocURLs         []string        `yaml:"doc_urls" json:"doc_urls"`
	SharedStandards SharedStandards `yaml:"shared_standards" json:"shared_standards"`
	Entities        []EntitySpec    `yaml:"entities" json:"entities"`
	DeprecatedPaths []string        `yaml:"deprecated_paths" json:"deprecated_paths"`
	Limits          LimitsSpec      `yaml:"limits" json:"limits"`
	ExclusiveSyntax []SyntaxPattern `yaml:"exclusive_syntax" json:"exclusive_syntax"`
}

// SharedStandards indicates which cross-agent open standards the agent reads natively.
type SharedStandards struct {
	AgentsMD        bool `yaml:"agents_md" json:"agents_md"`
	AgentsSkillsDir bool `yaml:"agents_skills_dir" json:"agents_skills_dir"`
}

// EntitySpec describes one entity category (Instruction, Rule, Skill, Agent) for a platform.
type EntitySpec struct {
	Type        string `yaml:"type" json:"type"`
	Location    string `yaml:"location" json:"location"`
	Syntax      string `yaml:"syntax" json:"syntax"`
	TriggerMode string `yaml:"trigger_mode" json:"trigger_mode"`
	Description string `yaml:"description" json:"description"`
}

// LimitsSpec defines byte, line, character, and token budgets for an agent.
type LimitsSpec struct {
	MaxRuleBytes        int `yaml:"max_rule_bytes,omitempty" json:"max_rule_bytes,omitempty"`
	MaxAlwaysOnTokens   int `yaml:"max_always_on_tokens,omitempty" json:"max_always_on_tokens,omitempty"`
	MaxRootLines        int `yaml:"max_root_lines,omitempty" json:"max_root_lines,omitempty"`
	MaxSkillLines       int `yaml:"max_skill_lines,omitempty" json:"max_skill_lines,omitempty"`
	MaxSkillTokens      int `yaml:"max_skill_tokens,omitempty" json:"max_skill_tokens,omitempty"`
	MaxRuleChars        int `yaml:"max_rule_chars,omitempty" json:"max_rule_chars,omitempty"`
	MaxRuleLines        int `yaml:"max_rule_lines,omitempty" json:"max_rule_lines,omitempty"`
	MaxDescriptionChars int `yaml:"max_description_chars,omitempty" json:"max_description_chars,omitempty"`
}

// SyntaxPattern represents a platform-exclusive syntax marker.
type SyntaxPattern struct {
	Pattern     string `yaml:"pattern" json:"pattern"`
	Description string `yaml:"description" json:"description"`
}

// Load parses the embedded specs/agents.yaml into a Registry.
func Load() (*Registry, error) {
	var reg Registry
	if err := yaml.Unmarshal(specs.AgentsYAML, &reg); err != nil {
		return nil, fmt.Errorf("failed to parse embedded specs/agents.yaml: %w", err)
	}
	return &reg, nil
}

// GetAgent returns the AgentSpec for a normalized agent ID.
func (r *Registry) GetAgent(id string) (AgentSpec, bool) {
	norm := strings.ToLower(strings.TrimSpace(id))
	for _, a := range r.Agents {
		if a.ID == norm {
			return a, true
		}
	}
	return AgentSpec{}, false
}

// FormatTable renders the registry as a concise human-readable table.
func (r *Registry) FormatTable() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("agent-parkour Spec Registry v%s (verified %s)\n", r.SpecVersion, r.LastVerified))
	sb.WriteString(strings.Repeat("=", 78) + "\n\n")
	for _, a := range r.Agents {
		sb.WriteString(fmt.Sprintf("[%s] %s (root: %s)\n", strings.ToUpper(a.ID), a.Name, a.RootDir))
		sb.WriteString(fmt.Sprintf("  Open Standards: AGENTS.md=%v, .agents/skills=%v\n", a.SharedStandards.AgentsMD, a.SharedStandards.AgentsSkillsDir))
		for _, e := range a.Entities {
			sb.WriteString(fmt.Sprintf("  - %-11s | %-42s | %s\n", e.Type, e.Location, e.TriggerMode))
		}
		if len(a.DeprecatedPaths) > 0 {
			sb.WriteString(fmt.Sprintf("  - Deprecated  | %s\n", strings.Join(a.DeprecatedPaths, ", ")))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// FormatMarkdown renders the registry in Markdown format.
func (r *Registry) FormatMarkdown() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Cross-Agent Specification Matrix (v%s, verified %s)\n\n", r.SpecVersion, r.LastVerified))
	for _, a := range r.Agents {
		sb.WriteString(fmt.Sprintf("## %s (`%s`)\n\n", a.Name, a.ID))
		sb.WriteString(fmt.Sprintf("- **Open Standards**: `AGENTS.md`=%v, `.agents/skills/`=%v\n", a.SharedStandards.AgentsMD, a.SharedStandards.AgentsSkillsDir))
		sb.WriteString("\n| Entity | Location | Trigger | Syntax |\n| :--- | :--- | :--- | :--- |\n")
		for _, e := range a.Entities {
			sb.WriteString(fmt.Sprintf("| %s | `%s` | %s | %s |\n", e.Type, e.Location, e.TriggerMode, e.Syntax))
		}
		if len(a.DeprecatedPaths) > 0 {
			sb.WriteString(fmt.Sprintf("\n- **Deprecated**: `%s`\n", strings.Join(a.DeprecatedPaths, "`, `")))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// FormatJSON renders the registry as indented JSON.
func (r *Registry) FormatJSON() (string, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

// DefaultConfigYAML returns the minimal recommended parkour.yaml v2 configuration.
func DefaultConfigYAML() string {
	return `version: "2.0"

# Declare active AI agents to lock CI coverage checks (omit for auto-detection)
agents:
  - antigravity
  - copilot
  - claude
  # - cursor

check:
  fail_on_warn: false
  max_rule_bytes: 24000
  max_always_on_tokens: 20000
  max_claude_root_lines: 200
  max_skill_lines: 500
  max_cursor_chars: 6000
  max_description_chars: 250

platform_only:
  - ".github/agents/*.agent.md"

ignore:
  - ".claude/settings.local.json"
  - "**/*_backup"
  - "**/*.bak_*"
`
}
