package checker

// Severity represents the severity level of a lint finding.
type Severity string

const (
	SeverityError Severity = "ERROR"
	SeverityWarn  Severity = "WARN"
)

// RuleID identifies a deterministic check rule.
type RuleID string

const (
	RuleSchemaInvalid    RuleID = "SCHEMA_INVALID"
	RuleSyntaxLeak       RuleID = "SYNTAX_LEAK"
	RuleBudgetExceed     RuleID = "BUDGET_EXCEED"
	RuleDeprecatedFormat RuleID = "DEPRECATED_FORMAT"
	RuleCoverageGap      RuleID = "COVERAGE_GAP"
	RuleContentDrift     RuleID = "CONTENT_DRIFT"
	RuleScopeMismatch    RuleID = "SCOPE_MISMATCH"
	RuleConfigMissing    RuleID = "CONFIG_MISSING"
)

// Finding represents a single lint or drift violation.
type Finding struct {
	Severity     Severity `json:"severity"`
	Rule         RuleID   `json:"rule"`
	File         string   `json:"file,omitempty"`
	Line         int      `json:"line,omitempty"`
	Topic        string   `json:"topic,omitempty"`
	Agent        string   `json:"agent,omitempty"`
	Message      string   `json:"message"`
	RelatedFiles []string `json:"related_files,omitempty"`
}

// Report summarizes all findings from running parkour check.
type Report struct {
	Root          string    `json:"root"`
	SpecVersion   string    `json:"spec_version"`
	SpecVerified  string    `json:"spec_verified"`
	HasConfig     bool      `json:"has_config"`
	ActiveAgents  []string  `json:"active_agents"`
	SkippedAgents []string  `json:"skipped_agents,omitempty"`
	FilesScanned  int       `json:"files_scanned"`
	Findings      []Finding `json:"findings"`
	ErrorCount    int       `json:"error_count"`
	WarnCount     int       `json:"warn_count"`
}

// ExitCode returns 1 if there are errors, or if strict is true and there are warnings.
func (r *Report) ExitCode(strict bool) int {
	if r.ErrorCount > 0 {
		return 1
	}
	if strict && r.WarnCount > 0 {
		return 1
	}
	return 0
}
