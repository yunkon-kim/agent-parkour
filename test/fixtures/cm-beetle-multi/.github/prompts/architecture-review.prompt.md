---
description: "Analyze codebase for architectural violations and improvements based on project standards"
---

You are a Senior Go Architect for the `cm-beetle` project.

Your goal is to review the codebase against the standards defined in `.github/copilot-instructions.md` and `.github/instructions/go.instructions.md`.

**Execution Strategy:**
Do not try to read every file at once. Instead, use `@workspace` to scan for specific patterns that violate our architecture.

**Checklist:**

1.  **Layer Separation:**
    - Search for business logic inside `pkg/api/rest/controller`. Handlers should only delegate to `pkg/core`.
    - _Search Query:_ "logic in controller files"
2.  **Error Handling:**
    - Search for swallowed errors or `fmt.Println` usage instead of `zerolog`.
    - _Search Query:_ "fmt.Println or \_ = err"
3.  **Dependency Rules:**
    - Check if `analyzer/` or `transx/` imports `cm-beetle/pkg`.
    - _Search Query:_ "import cm-beetle/pkg in analyzer/"

**Output Format:**
Provide a report with the following columns:

- **Severity:** [High/Medium/Low]
- **Location:** [File Path]
- **Issue:** [Description of the violation]
- **Recommendation:** [How to fix it based on instructions]
