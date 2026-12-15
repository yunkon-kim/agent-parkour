package ir

// EntityType represents the core dimensions of AI context documents.
type EntityType string

const (
	TypeInstruction EntityType = "Instruction"
	TypeRule        EntityType = "Rule"
	TypeSkill       EntityType = "Skill"
	TypeWorkflow    EntityType = "Workflow"
	TypePrompt      EntityType = "Prompt"
	TypeAgent       EntityType = "Agent"
)

// ActivationMode defines how and when an instruction is activated into context.
type ActivationMode string

const (
	ModeAlwaysOn      ActivationMode = "AlwaysOn"
	ModeGlob          ActivationMode = "Glob"
	ModeModelDecision ActivationMode = "ModelDecision"
	ModeOnDemand      ActivationMode = "OnDemand"
	ModeManualMention ActivationMode = "ManualMention"
)

// UAMetadata represents normalized metadata for an AI context document.
type UAMetadata struct {
	ID          string     `yaml:"id" json:"id"`
	TopicID     string     `yaml:"topic_id,omitempty" json:"topic_id,omitempty"`
	Platform    string     `yaml:"platform" json:"platform"`
	Type        EntityType `yaml:"type" json:"type"`
	Name        string     `yaml:"name" json:"name"`
	Description string     `yaml:"description,omitempty" json:"description,omitempty"`
	Tags        []string   `yaml:"tags,omitempty" json:"tags,omitempty"`
}

// Activation controls condition-based loading into context.
type Activation struct {
	Mode         ActivationMode `yaml:"mode" json:"mode"`
	Trigger      string         `yaml:"trigger,omitempty" json:"trigger,omitempty"`
	AlwaysApply  *bool          `yaml:"always_apply,omitempty" json:"always_apply,omitempty"`
	Globs        []string       `yaml:"globs,omitempty" json:"globs,omitempty"`
	ExcludeAgent []string       `yaml:"exclude_agent,omitempty" json:"exclude_agent,omitempty"`
	SlashCommand string         `yaml:"slash_command,omitempty" json:"slash_command,omitempty"`
}

// Payload contains raw and normalized Markdown content plus metrics.
type Payload struct {
	MarkdownBody         string                 `yaml:"markdown_body" json:"markdown_body"`
	RawSource            string                 `yaml:"-" json:"-"`
	RelativePath         string                 `yaml:"relative_path" json:"relative_path"`
	RawContent           string                 `yaml:"-" json:"-"`
	HasFrontmatter       bool                   `yaml:"has_frontmatter" json:"has_frontmatter"`
	Frontmatter          map[string]interface{} `yaml:"-" json:"-"`
	FrontmatterErr       string                 `yaml:"frontmatter_err,omitempty" json:"frontmatter_err,omitempty"`
	FrontmatterLineCount int                    `yaml:"-" json:"-"`
	LineCount            int                    `yaml:"line_count" json:"line_count"`
	ByteCount            int                    `yaml:"byte_count" json:"byte_count"`
	CharCount            int                    `yaml:"char_count" json:"char_count"`
	TokenCount           int                    `yaml:"token_count" json:"token_count"`
}

// UADocument represents a single Read-Only parsed AI context document.
type UADocument struct {
	Metadata         UAMetadata `yaml:"metadata" json:"metadata"`
	Activation       Activation `yaml:"activation" json:"activation"`
	Payload          Payload    `yaml:"payload" json:"payload"`
	IsDeprecated     bool       `yaml:"is_deprecated,omitempty" json:"is_deprecated,omitempty"`
	IsSharedStandard bool       `yaml:"is_shared_standard,omitempty" json:"is_shared_standard,omitempty"`
	IsPlatformOnly   bool       `yaml:"is_platform_only,omitempty" json:"is_platform_only,omitempty"`
	ImportsAgentsMD  bool       `yaml:"imports_agents_md,omitempty" json:"imports_agents_md,omitempty"`
}

// NewDocument creates a new UADocument with sensible defaults.
func NewDocument(id, platform string, entityType EntityType, name string) *UADocument {
	return &UADocument{
		Metadata: UAMetadata{
			ID:       id,
			Platform: platform,
			Type:     entityType,
			Name:     name,
		},
		Activation: Activation{
			Mode: ModeAlwaysOn,
		},
	}
}
