package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yunkon-kim/agent-parkour/pkg/spec"
)

func TestNormalizeAndDetectChanges(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rules.md":
			_, _ = w.Write([]byte("# Rules\nUpdated 24KB limit\n"))
		default:
			_, _ = w.Write([]byte("<html><script>var x=1;</script><body><main>Docs unchanged</main></body></html>"))
		}
	}))
	defer srv.Close()

	reg := &spec.Registry{
		SpecVersion:  "2.0",
		LastVerified: "2026-12-14",
		Agents: []spec.AgentSpec{
			{
				ID:      "antigravity",
				DocURLs: []string{srv.URL + "/rules.md", srv.URL + "/page.html"},
			},
		},
	}

	snap := &Snapshot{
		Sources: []SnapshotSource{
			{Agent: "antigravity", URL: srv.URL + "/rules.md", SHA256: "oldhash000000"},
			// page.html has empty hash (initial bootstrap -> should not emit false change)
			{Agent: "antigravity", URL: srv.URL + "/page.html", SHA256: ""},
		},
	}

	changes, updated, errs := checkAll(srv.Client(), reg, snap, time.Unix(0, 0).UTC())
	if len(errs) != 0 {
		t.Fatalf("unexpected fetch errors: %v", errs)
	}
	if len(changes) != 1 || changes[0].URL != srv.URL+"/rules.md" {
		t.Fatalf("expected exactly 1 change for rules.md, got %+v", changes)
	}
	if len(updated.Sources) != 2 || updated.Sources[1].SHA256 == "" {
		t.Fatalf("expected updated snapshot hashes, got %+v", updated.Sources)
	}
}
