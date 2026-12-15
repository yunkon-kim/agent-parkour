package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// CheckConfig holds optional budget and strictness overrides for parkour check.
type CheckConfig struct {
	FailOnWarn          bool `yaml:"fail_on_warn"`
	MaxRuleBytes        int  `yaml:"max_rule_bytes"`
	MaxAlwaysOnTokens   int  `yaml:"max_always_on_tokens"`
	MaxClaudeRootLines  int  `yaml:"max_claude_root_lines"`
	MaxSkillLines       int  `yaml:"max_skill_lines"`
	MaxSkillTokens      int  `yaml:"max_skill_tokens"`
	MaxCursorChars      int  `yaml:"max_cursor_chars"`
	MaxDescriptionChars int  `yaml:"max_description_chars"`
}

// Config represents the minimal parkour.yaml v2 configuration.
type Config struct {
	Version      string            `yaml:"version"`
	Agents       []string          `yaml:"agents"`
	Check        CheckConfig       `yaml:"check"`
	PlatformOnly []string          `yaml:"platform_only"`
	Ignore       []string          `yaml:"ignore"`
	TopicAliases map[string]string `yaml:"topic_aliases"`
}

// Default returns a Config populated with 2026-12 spec defaults.
func Default() *Config {
	return &Config{
		Version: "2.0",
		Check: CheckConfig{
			MaxRuleBytes:        24000,
			MaxAlwaysOnTokens:   20000,
			MaxClaudeRootLines:  200,
			MaxSkillLines:       500,
			MaxSkillTokens:      5000,
			MaxCursorChars:      6000,
			MaxDescriptionChars: 250,
		},
		Ignore: []string{
			"**/*_backup",
			"**/*.bak_*",
		},
		TopicAliases: map[string]string{},
	}
}

// Load reads parkour.yaml from explicitPath or from root/parkour.yaml (falling back to agent-parkour.yaml).
// It returns (cfg, found, err). If no config file exists, found is false and defaults are returned.
func Load(root, explicitPath string) (*Config, bool, error) {
	cfg := Default()

	targetPath := explicitPath
	if targetPath == "" {
		for _, cand := range []string{"parkour.yaml", "agent-parkour.yaml"} {
			p := filepath.Join(root, cand)
			if _, err := os.Stat(p); err == nil {
				targetPath = p
				break
			}
		}
	}

	if targetPath == "" {
		return cfg, false, nil
	}

	data, err := os.ReadFile(targetPath)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read config %s: %w", targetPath, err)
	}

	var raw Config
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, true, fmt.Errorf("failed to parse config %s: %w", targetPath, err)
	}

	if raw.Version != "" {
		cfg.Version = raw.Version
	}
	for _, a := range raw.Agents {
		norm := normalizeAgentName(a)
		if norm != "" {
			cfg.Agents = append(cfg.Agents, norm)
		}
	}
	cfg.Check.FailOnWarn = raw.Check.FailOnWarn
	if raw.Check.MaxRuleBytes > 0 {
		cfg.Check.MaxRuleBytes = raw.Check.MaxRuleBytes
	}
	if raw.Check.MaxAlwaysOnTokens > 0 {
		cfg.Check.MaxAlwaysOnTokens = raw.Check.MaxAlwaysOnTokens
	}
	if raw.Check.MaxClaudeRootLines > 0 {
		cfg.Check.MaxClaudeRootLines = raw.Check.MaxClaudeRootLines
	}
	if raw.Check.MaxSkillLines > 0 {
		cfg.Check.MaxSkillLines = raw.Check.MaxSkillLines
	}
	if raw.Check.MaxSkillTokens > 0 {
		cfg.Check.MaxSkillTokens = raw.Check.MaxSkillTokens
	}
	if raw.Check.MaxCursorChars > 0 {
		cfg.Check.MaxCursorChars = raw.Check.MaxCursorChars
	}
	if raw.Check.MaxDescriptionChars > 0 {
		cfg.Check.MaxDescriptionChars = raw.Check.MaxDescriptionChars
	}
	if len(raw.PlatformOnly) > 0 {
		cfg.PlatformOnly = raw.PlatformOnly
	}
	if len(raw.Ignore) > 0 {
		cfg.Ignore = raw.Ignore
	}
	for k, v := range raw.TopicAliases {
		cfg.TopicAliases[strings.ToLower(strings.TrimSpace(k))] = strings.ToLower(strings.TrimSpace(v))
	}

	return cfg, true, nil
}

func normalizeAgentName(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "antigravity", "gemini", "google":
		return "antigravity"
	case "copilot", "github", "gh-copilot":
		return "copilot"
	case "claude", "claude-code", "anthropic":
		return "claude"
	case "cursor", "cursor-ai":
		return "cursor"
	default:
		return strings.ToLower(strings.TrimSpace(name))
	}
}
