package specs

import _ "embed"

// AgentsYAML holds the embedded cross-agent specification registry.
//
//go:embed agents.yaml
var AgentsYAML []byte

// WatchSnapshotJSON holds the embedded spec-watch baseline snapshot.
//
//go:embed watch-snapshot.json
var WatchSnapshotJSON []byte
