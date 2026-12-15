# 🏃 agent-parkour (`parkour` / `pk`)

[English](README.md) | **[한국어](README_KO.md)**

> **Zero-Cost AI 컨텍스트 린터 · 크로스 에이전트 드리프트 가드 · Fix-Prompt 생성기**

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](go.mod)

> ⚡ **100% Read-Only & Zero-Cost**: `agent-parkour`는 외부 LLM API 키나 파일 덮어쓰기 없이 로컬 및 CI에서 `<10ms` 만에 동작하는 읽기 전용 검사기입니다.

**Google Antigravity**, **GitHub Copilot**, **Anthropic Claude Code**, **Cursor AI** 간 컨텍스트 파편화, 문법 누수, 예산 초과를 CI에서 자동으로 차단합니다.

---

## ⚡ 주요 기능

1. **결정론적 CI 린터 (`parkour check` / `parkour lint`)**: 깨진 frontmatter(`SCHEMA_INVALID`), 타 플랫폼 문법 누수(`SYNTAX_LEAK`), 24KB/200줄 예산 초과(`BUDGET_EXCEED`), 레거시 포맷(`DEPRECATED_FORMAT`), 에이전트 누락(`COVERAGE_GAP`), 내용·글롭 드리프트(`CONTENT_DRIFT`, `SCOPE_MISMATCH`)를 탐지합니다.
2. **2026-12 오픈 표준 인식**: 루트 `AGENTS.md` 및 `.agents/skills/<name>/SKILL.md`를 Antigravity·Copilot·Cursor 공용 표준으로 인정하고, Claude 전용 `.claude/skills/` 및 4사 경로별 규칙(`.agents/rules/`, `.github/instructions/`, `.claude/rules/`, `.cursor/rules/`)을 정밀 검증합니다.
3. **Zero-Cost AI 조치 프롬프트 (`--prompt` & PR 코멘트)**: 위반 파일 경로와 최신 스펙 제약을 담은 경량 프롬프트를 생성하며, GitHub Actions에서는 단일 Sticky PR 코멘트(`<!-- parkour-check -->`)로 Copy-Paste 조치 가이드를 남깁니다.
4. **Spec-as-Data + 일일 스펙 감시**: [`specs/agents.yaml`](specs/agents.yaml)에 스펙을 선언적으로 내장하고 [`.github/workflows/spec-watch.yml`](.github/workflows/spec-watch.yml)로 공식 문서 변경을 매일 추적합니다.

---

## ⌨️ 빠른 시작

```bash
# 설치
go install github.com/yunkon-kim/agent-parkour/cmd/parkour@latest

# Zero-Config 검사
parkour check

# CI 엄격 게이트 (WARN 포함 실패 처리)
parkour check --strict

# AI 에이전트에게 전달할 상향 평준화 수정 프롬프트 생성
parkour check --prompt

# parkour.yaml v2 초안 출력
parkour spec --init-config > parkour.yaml

# 내장된 2026-12 크로스 에이전트 스펙 매트릭스 확인
parkour spec
```

---

## 📚 문서

- [크로스 에이전트 스펙 검증 보고서 (`v2.0`, 2026-12-14)](docs/references/cross-agent-spec-verification.md)
- [아키텍처 및 구현 계획](docs/plan/context-upward-leveling-sync-plan.md)
- [스펙 진화 프롬프트 가이드](docs/maintenance/SPEC_EVOLUTION_PROMPT_KO.md)
- [GitHub Actions PR 체크 워크플로우 예시](examples/workflows/ai-context-check.yml)
