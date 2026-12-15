# Agent Specification Evolution & Target Update Prompt (한국어)
**AI 코딩 에이전트 스펙 변경 및 신규 타겟 추가를 위한 AI 프롬프트 가이드**

> 이 문서는 Google Antigravity, GitHub Copilot, Claude Code, Cursor 등 AI 도구들의 **설정 경로, 파일 확장자, 프론트매터 스키마, 예산 제한, 크로스 에이전트 오픈 표준이 변경되었을 때**, AI 에이전트에게 전달하여 `agent-parkour`의 `specs/agents.yaml`, 파서, 린터(`pkg/checker/`)를 일관되게 최신화하도록 지시하는 **스펙 진화 프롬프트**입니다.

---

## 📋 복사하여 사용할 수 있는 프롬프트 템플릿

```markdown
# Role: Senior Toolchain Engineer for Agent-Parkour

## Goal
100% Read-Only 크로스 에이전트 AI 컨텍스트 린터(`agent-parkour`)를 최신 AI 코딩 에이전트 스펙에 맞게 업데이트해 주세요.

## Target AI Tool / Specification Change
- **Tool Name**: [예: Google Antigravity / GitHub Copilot / Claude Code / Cursor]
- **Target Version / Date**: [예: 2026-12]
- **Changed / New Specifications**:
  - Config Paths & Deprecated Paths:
  - Frontmatter Schema:
  - Byte / Line / Token Limits:
  - Platform-Exclusive Syntax Patterns:
  - Open Standard Compatibility (`AGENTS.md`, `.agents/skills/`):

---

## Systematic Execution Steps (Checklist)

### 1. Spec-as-Data 업데이트 (`specs/agents.yaml` & `specs/watch-snapshot.json`)
- `specs/agents.yaml`의 `last_verified`, 대상 에이전트의 `entities`, `deprecated_paths`, `limits`, `shared_standards`, `exclusive_syntax`, `doc_urls`를 갱신합니다.
- 필요 시 `go run ./cmd/spec-watch --update-snapshot`으로 스냅샷을 갱신합니다.

### 2. Read-Only 파서 업데이트 (`pkg/parser/`)
- 신규 디렉터리, 확장자, 프론트매터 필드가 추가되었다면 `pkg/parser/<tool>.go`와 `pkg/parser/workspace.go`를 수정합니다.

### 3. 린터 규칙 및 프롬프트 업데이트 (`pkg/checker/` & `pkg/prompter/`)
- 스키마 검증, 예산 제한, 오픈 표준 커버리지 판정 변경 사항을 `pkg/checker/checker.go`에 반영합니다.
- `pkg/prompter/prompter.go`가 `specs/agents.yaml`의 최신 제약 조건을 반영하는지 확인합니다.

### 4. 스펙 검증 문서 및 테스트 픽스처 동기화
- `docs/references/cross-agent-spec-verification.md`를 공식 문서 링크와 함께 갱신합니다.
- `pkg/parser/parser_test.go`, `pkg/checker/checker_test.go`, `test/fixtures/` 테스트를 보강합니다.

### 5. 검증
- `go test -v ./...`
- `make build && ./bin/parkour check --strict .`
- `./bin/parkour check test/fixtures/cm-beetle-multi` 및 `./bin/parkour check --strict test/fixtures/clean-standards`

---

## Official Reference Sources
- **Google Antigravity**: https://antigravity.google/docs/rules.md , https://antigravity.google/docs/skills.md , https://antigravity.google/llms.txt
- **GitHub Copilot**: https://docs.github.com/en/copilot/customizing-copilot/adding-custom-instructions-for-github-copilot
- **Claude Code**: https://code.claude.com/docs/en/memory , https://code.claude.com/docs/en/skills , https://code.claude.com/docs/en/sub-agents
- **Cursor AI**: https://docs.cursor.com/context/rules-for-ai , https://docs.cursor.com/context/skills
- **Agent Skills Open Standard**: https://agentskills.io
```
