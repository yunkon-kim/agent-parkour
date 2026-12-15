package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/yunkon-kim/agent-parkour/pkg/spec"
)

// Snapshot mirrors specs/watch-snapshot.json.
type Snapshot struct {
	SpecVersion  string           `json:"spec_version"`
	LastVerified string           `json:"last_verified"`
	Sources      []SnapshotSource `json:"sources"`
}

// SnapshotSource records the normalized hash of an official documentation URL.
type SnapshotSource struct {
	Agent     string `json:"agent"`
	URL       string `json:"url"`
	SHA256    string `json:"sha256"`
	CheckedAt string `json:"checked_at"`
}

// Change records a detected documentation change for one URL.
type Change struct {
	Agent   string `json:"agent"`
	URL     string `json:"url"`
	OldHash string `json:"old_hash"`
	NewHash string `json:"new_hash"`
}

var (
	reScript = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reStyle  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reTags   = regexp.MustCompile(`<[^>]+>`)
	reSpace  = regexp.MustCompile(`[ \t]+`)
	reLines  = regexp.MustCompile(`\n{3,}`)
)

func main() {
	snapshotPath := flag.String("snapshot", "specs/watch-snapshot.json", "Path to watch-snapshot.json")
	updateSnapshot := flag.Bool("update-snapshot", false, "Write updated hashes back to snapshot file")
	outIssue := flag.String("out-issue", "", "Write Markdown issue body to file if changes are detected")
	timeoutSec := flag.Int("timeout", 15, "HTTP request timeout in seconds")
	flag.Parse()

	reg, err := spec.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load specs: %v\n", err)
		os.Exit(1)
	}

	snap, err := loadSnapshot(*snapshotPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load snapshot %s: %v\n", *snapshotPath, err)
		os.Exit(1)
	}

	client := &http.Client{Timeout: time.Duration(*timeoutSec) * time.Second}
	changes, updatedSnap, fetchErrors := checkAll(client, reg, snap, time.Now().UTC())

	if *updateSnapshot {
		data, err := json.MarshalIndent(updatedSnap, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to marshal snapshot: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(*snapshotPath, append(data, '\n'), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "failed to write snapshot: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Updated %s (%d sources)\n", *snapshotPath, len(updatedSnap.Sources))
	}

	if len(fetchErrors) > 0 {
		for _, fe := range fetchErrors {
			fmt.Fprintf(os.Stderr, "WARN: %s\n", fe)
		}
	}

	if len(changes) == 0 {
		fmt.Println("No specification changes detected.")
		return
	}

	issueBody := formatIssueBody(changes, reg)
	if *outIssue != "" {
		if err := os.WriteFile(*outIssue, []byte(issueBody), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "failed to write issue body: %v\n", err)
			os.Exit(1)
		}
	}
	fmt.Print(issueBody)
	os.Exit(2)
}

func loadSnapshot(path string) (*Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var snap Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

func checkAll(client *http.Client, reg *spec.Registry, snap *Snapshot, now time.Time) ([]Change, *Snapshot, []string) {
	prevByURL := map[string]SnapshotSource{}
	for _, s := range snap.Sources {
		prevByURL[s.URL] = s
	}

	updated := &Snapshot{
		SpecVersion:  reg.SpecVersion,
		LastVerified: reg.LastVerified,
	}

	var changes []Change
	var errs []string
	ts := now.Format(time.RFC3339)

	for _, agent := range reg.Agents {
		for _, u := range agent.DocURLs {
			prev := prevByURL[u]
			norm, err := fetchAndNormalize(client, u)
			if err != nil {
				errs = append(errs, fmt.Sprintf("%s (%s): %v", agent.ID, u, err))
				updated.Sources = append(updated.Sources, SnapshotSource{
					Agent:     agent.ID,
					URL:       u,
					SHA256:    prev.SHA256,
					CheckedAt: prev.CheckedAt,
				})
				continue
			}

			sum := sha256.Sum256([]byte(norm))
			newHash := hex.EncodeToString(sum[:])

			if prev.SHA256 != "" && prev.SHA256 != newHash {
				changes = append(changes, Change{
					Agent:   agent.ID,
					URL:     u,
					OldHash: prev.SHA256,
					NewHash: newHash,
				})
			}

			updated.Sources = append(updated.Sources, SnapshotSource{
				Agent:     agent.ID,
				URL:       u,
				SHA256:    newHash,
				CheckedAt: ts,
			})
		}
	}

	return changes, updated, errs
}

func fetchAndNormalize(client *http.Client, url string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "agent-parkour-spec-watch/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return "", err
	}
	return normalizeDocContent(url, string(body)), nil
}

// normalizeDocContent preserves raw markdown/text for .md/.txt mirrors and strips HTML chrome for web pages.
func normalizeDocContent(url, raw string) string {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	lowerURL := strings.ToLower(url)
	if !strings.HasSuffix(lowerURL, ".md") && !strings.HasSuffix(lowerURL, ".txt") {
		s = reScript.ReplaceAllString(s, " ")
		s = reStyle.ReplaceAllString(s, " ")
		s = reTags.ReplaceAllString(s, "\n")
	}
	s = reSpace.ReplaceAllString(s, " ")
	s = reLines.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func formatIssueBody(changes []Change, reg *spec.Registry) string {
	var sb strings.Builder
	sb.WriteString("<!-- parkour-spec-watch -->\n")
	sb.WriteString(fmt.Sprintf("## [Spec Watch] Official AI Agent Documentation Changed (baseline: v%s / %s)\n\n", reg.SpecVersion, reg.LastVerified))
	sb.WriteString("| Agent | URL | Old Hash | New Hash |\n")
	sb.WriteString("| :--- | :--- | :--- | :--- |\n")
	for _, c := range changes {
		sb.WriteString(fmt.Sprintf("| `%s` | %s | `%s` | `%s` |\n", c.Agent, c.URL, shortHash(c.OldHash), shortHash(c.NewHash)))
	}
	sb.WriteString("\n### Next Steps\n")
	sb.WriteString("1. Review the changed documentation URLs above.\n")
	sb.WriteString("2. Follow `docs/maintenance/SPEC_EVOLUTION_PROMPT.md` to update `specs/agents.yaml`, `pkg/parser/`, `pkg/checker/`, and `docs/references/cross-agent-spec-verification.md`.\n")
	sb.WriteString("3. Refresh `specs/watch-snapshot.json` via `go run ./cmd/spec-watch --update-snapshot`.\n")
	return sb.String()
}

func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}
