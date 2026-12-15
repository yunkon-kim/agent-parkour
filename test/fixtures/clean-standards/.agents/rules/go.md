---
trigger: glob
globs: "**/*.go"
description: Go coding standards and error handling rules.
---

# Go Development Rules

- Run `gofmt` and `go vet ./...` before committing.
- Wrap errors with context using `fmt.Errorf("...: %w", err)`.
