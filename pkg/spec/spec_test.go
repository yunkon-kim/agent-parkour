package spec

import "testing"

func TestLoadEmbeddedRegistry(t *testing.T) {
	reg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if reg.SpecVersion != "2.0" {
		t.Fatalf("expected spec_version 2.0, got %q", reg.SpecVersion)
	}
	if reg.LastVerified != "2026-12-14" {
		t.Fatalf("expected last_verified 2026-12-14, got %q", reg.LastVerified)
	}
	for _, id := range []string{"antigravity", "copilot", "claude", "cursor"} {
		a, ok := reg.GetAgent(id)
		if !ok {
			t.Fatalf("missing agent %q in registry", id)
		}
		if len(a.DocURLs) == 0 {
			t.Fatalf("expected non-empty doc_urls for %q", id)
		}
	}
}
