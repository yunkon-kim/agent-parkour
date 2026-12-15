package parser

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yunkon-kim/agent-parkour/pkg/config"
	"github.com/yunkon-kim/agent-parkour/pkg/ir"
)

// WorkspaceSnapshot holds all parsed AI context documents and detected platform state.
type WorkspaceSnapshot struct {
	Root           string
	HasConfig      bool
	Config         *config.Config
	DetectedAgents []string
	ActiveAgents   []string
	SkippedAgents  []string
	Documents      []*ir.UADocument
}

var allKnownAgents = []string{"antigravity", "copilot", "claude", "cursor"}

// ScanWorkspace scans a repository root for all 4 AI agent context roots in read-only mode.
func ScanWorkspace(root string, cfg *config.Config, hasConfig bool) (*WorkspaceSnapshot, error) {
	if cfg == nil {
		cfg = config.Default()
	}

	snap := &WorkspaceSnapshot{
		Root:      root,
		HasConfig: hasConfig,
		Config:    cfg,
	}

	detected := detectAgents(root)
	snap.DetectedAgents = detected

	if len(cfg.Agents) > 0 {
		snap.ActiveAgents = append([]string(nil), cfg.Agents...)
	} else {
		snap.ActiveAgents = append([]string(nil), detected...)
	}

	activeSet := map[string]bool{}
	for _, a := range snap.ActiveAgents {
		activeSet[a] = true
	}
	for _, a := range allKnownAgents {
		if !activeSet[a] {
			snap.SkippedAgents = append(snap.SkippedAgents, a)
		}
	}

	addDoc := func(doc *ir.UADocument) {
		if doc == nil {
			return
		}
		if matchesAnyPattern(doc.Payload.RelativePath, cfg.Ignore) {
			return
		}
		if matchesAnyPattern(doc.Payload.RelativePath, cfg.PlatformOnly) {
			doc.IsPlatformOnly = true
		}
		snap.Documents = append(snap.Documents, doc)
	}

	// 1. Root shared/global files
	for _, rel := range []string{"AGENTS.md", "GEMINI.md"} {
		abs := filepath.Join(root, rel)
		if isRegularFile(abs) {
			if doc, err := parseAntigravityFile(root, abs, rel); err == nil {
				addDoc(doc)
			}
		}
	}
	if abs := filepath.Join(root, "CLAUDE.md"); isRegularFile(abs) {
		if doc, err := parseClaudeFile(abs, "CLAUDE.md"); err == nil {
			addDoc(doc)
		}
	}
	if abs := filepath.Join(root, ".cursorrules"); isRegularFile(abs) {
		if doc, err := parseCursorFile(abs, ".cursorrules"); err == nil {
			addDoc(doc)
		}
	}

	// 2. Antigravity (.agents/ and legacy .agent/)
	for _, agRoot := range []string{".agents", ".agent"} {
		if isDir(filepath.Join(root, agRoot)) {
			for _, rel := range []string{agRoot + "/AGENTS.md", agRoot + "/GEMINI.md"} {
				abs := filepath.Join(root, rel)
				if isRegularFile(abs) {
					if doc, err := parseAntigravityFile(root, abs, rel); err == nil {
						addDoc(doc)
					}
				}
			}
			for _, sub := range []string{"rules", "workflows"} {
				for _, abs := range listMarkdownFiles(filepath.Join(root, agRoot, sub), ".md") {
					rel, _ := filepath.Rel(root, abs)
					if doc, err := parseAntigravityFile(root, abs, rel); err == nil {
						addDoc(doc)
					}
				}
			}
			for _, abs := range listSkillFiles(filepath.Join(root, agRoot, "skills")) {
				rel, _ := filepath.Rel(root, abs)
				if doc, err := parseAntigravityFile(root, abs, rel); err == nil {
					addDoc(doc)
				}
			}
		}
	}

	// 3. GitHub Copilot (.github/)
	ghDir := filepath.Join(root, ".github")
	if isDir(ghDir) {
		if abs := filepath.Join(ghDir, "copilot-instructions.md"); isRegularFile(abs) {
			if doc, err := parseCopilotFile(abs, ".github/copilot-instructions.md"); err == nil {
				addDoc(doc)
			}
		}
		for _, sub := range []string{"instructions", "prompts", "agents"} {
			for _, abs := range listMarkdownFiles(filepath.Join(ghDir, sub), ".md") {
				rel, _ := filepath.Rel(root, abs)
				if doc, err := parseCopilotFile(abs, rel); err == nil {
					addDoc(doc)
				}
			}
		}
		for _, abs := range listSkillFiles(filepath.Join(ghDir, "skills")) {
			rel, _ := filepath.Rel(root, abs)
			if doc, err := parseCopilotFile(abs, rel); err == nil {
				addDoc(doc)
			}
		}
	}

	// 4. Claude Code (.claude/)
	clDir := filepath.Join(root, ".claude")
	if isDir(clDir) {
		for _, sub := range []string{"rules", "agents", "commands"} {
			for _, abs := range listMarkdownFiles(filepath.Join(clDir, sub), ".md") {
				rel, _ := filepath.Rel(root, abs)
				if doc, err := parseClaudeFile(abs, rel); err == nil {
					addDoc(doc)
				}
			}
		}
		for _, abs := range listSkillFiles(filepath.Join(clDir, "skills")) {
			rel, _ := filepath.Rel(root, abs)
			if doc, err := parseClaudeFile(abs, rel); err == nil {
				addDoc(doc)
			}
		}
	}

	// 5. Cursor AI (.cursor/)
	cuDir := filepath.Join(root, ".cursor")
	if isDir(cuDir) {
		for _, abs := range listMarkdownFiles(filepath.Join(cuDir, "rules"), ".mdc", ".md") {
			rel, _ := filepath.Rel(root, abs)
			if doc, err := parseCursorFile(abs, rel); err == nil {
				addDoc(doc)
			}
		}
		for _, abs := range listSkillFiles(filepath.Join(cuDir, "skills")) {
			rel, _ := filepath.Rel(root, abs)
			if doc, err := parseCursorFile(abs, rel); err == nil {
				addDoc(doc)
			}
		}
	}

	sort.Slice(snap.Documents, func(i, j int) bool {
		return snap.Documents[i].Payload.RelativePath < snap.Documents[j].Payload.RelativePath
	})

	return snap, nil
}

func detectAgents(root string) []string {
	var detected []string
	if isDir(filepath.Join(root, ".agents")) || isDir(filepath.Join(root, ".agent")) || isRegularFile(filepath.Join(root, "GEMINI.md")) {
		detected = append(detected, "antigravity")
	}
	if isRegularFile(filepath.Join(root, ".github", "copilot-instructions.md")) ||
		isDir(filepath.Join(root, ".github", "instructions")) ||
		isDir(filepath.Join(root, ".github", "prompts")) ||
		isDir(filepath.Join(root, ".github", "skills")) ||
		isDir(filepath.Join(root, ".github", "agents")) {
		detected = append(detected, "copilot")
	}
	if isRegularFile(filepath.Join(root, "CLAUDE.md")) || isDir(filepath.Join(root, ".claude")) {
		detected = append(detected, "claude")
	}
	if isDir(filepath.Join(root, ".cursor")) || isRegularFile(filepath.Join(root, ".cursorrules")) {
		detected = append(detected, "cursor")
	}
	if len(detected) == 0 && isRegularFile(filepath.Join(root, "AGENTS.md")) {
		detected = append(detected, "antigravity")
	}
	return detected
}

func isRegularFile(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && !fi.IsDir()
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func listMarkdownFiles(dir string, exts ...string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		for _, ext := range exts {
			if strings.HasSuffix(strings.ToLower(name), ext) {
				files = append(files, filepath.Join(dir, name))
				break
			}
		}
	}
	sort.Strings(files)
	return files
}

func listSkillFiles(skillsDir string) []string {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		return nil
	}
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		p := filepath.Join(skillsDir, entry.Name(), "SKILL.md")
		if isRegularFile(p) {
			files = append(files, p)
		}
	}
	sort.Strings(files)
	return files
}

func matchesAnyPattern(relPath string, patterns []string) bool {
	norm := filepathToSlash(relPath)
	base := filepath.Base(norm)
	for _, rawPat := range patterns {
		pat := filepathToSlash(strings.TrimSpace(rawPat))
		if pat == "" {
			continue
		}
		if norm == pat || base == pat {
			return true
		}
		if strings.HasPrefix(pat, "**/") {
			sub := strings.TrimPrefix(pat, "**/")
			if ok, _ := filepath.Match(sub, base); ok {
				return true
			}
			if ok, _ := filepath.Match(sub, norm); ok {
				return true
			}
		}
		if strings.Contains(pat, "/*/") || strings.HasSuffix(pat, "/**") {
			prefix := strings.TrimSuffix(pat, "/**")
			if strings.HasPrefix(norm, prefix+"/") || norm == prefix {
				return true
			}
		}
		if ok, _ := filepath.Match(pat, norm); ok {
			return true
		}
		if ok, _ := filepath.Match(pat, base); ok {
			return true
		}
	}
	return false
}
