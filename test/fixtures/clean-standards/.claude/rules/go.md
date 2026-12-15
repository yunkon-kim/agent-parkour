---
paths:
  - "**/*.go"
---

# Go Development Rules

- Run `gofmt` and `go vet ./...` before committing.
- Wrap errors with context using `fmt.Errorf("...: %w", err)`.
