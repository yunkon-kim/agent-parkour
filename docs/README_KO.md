# Agent-Parkour Documentation (한국어)

[English](README.md) | **[한국어](README_KO.md)**

이 디렉터리는 **`agent-parkour`** (100% Read-Only, Zero-Cost 크로스 에이전트 AI 컨텍스트 린터 · 드리프트 가드 · Fix-Prompt 생성기)의 아키텍처, 스펙 검증 및 유지보수 문서를 포함합니다.

## 목차 (Table of Contents)

### 1. 아키텍처 및 계획 (Architecture & Plans)
- [docs/plan/context-upward-leveling-sync-plan.md](plan/context-upward-leveling-sync-plan.md):
  - `cloud-barista/cm-beetle` 실측 27개 파일 드리프트 패턴 분석
  - 100% Read-Only 린터 및 Fix-Prompt 아키텍처 (`parkour check` / `lint`, `parkour spec`, `parkour version`)
  - 2026-12 오픈 표준(`AGENTS.md`, `.agents/skills/<name>/SKILL.md`, `.claude/rules/*.md`) 인식 모델
  - Spec-as-Data (`specs/agents.yaml`) 및 일일 스펙 감시 자동화 (`spec-watch.yml`)
- [docs/design/agent-parkour-design-plan_KO.md](design/agent-parkour-design-plan_KO.md):
  - 초기 v1.0 설계 문서 (UA-IR 배경 및 멀티 에이전트 파편화 분석)

### 2. 유지보수 및 스펙 최신화 (Maintenance & Spec Evolution)
- [docs/maintenance/SPEC_EVOLUTION_PROMPT_KO.md](maintenance/SPEC_EVOLUTION_PROMPT_KO.md):
  - AI 도구 스펙 변경 시 `specs/agents.yaml`, `specs/watch-snapshot.json`, `pkg/parser/`, `pkg/checker/`를 업데이트하는 체크리스트 및 프롬프트 템플릿
  - 에이전트 스킬: [`.agents/skills/update-agent-specs/SKILL.md`](../.agents/skills/update-agent-specs/SKILL.md) (`/update-agent-specs`)

### 3. 스펙 검증 (Specification Verification)
- [docs/references/cross-agent-spec-verification.md](references/cross-agent-spec-verification.md):
  - Google Antigravity (`24,000` bytes / `20,000` tokens), GitHub Copilot, Claude Code (`<200`줄), Cursor AI 공식 스펙 및 2026-12 오픈 표준 호환 매트릭스 (`v2.0`)
