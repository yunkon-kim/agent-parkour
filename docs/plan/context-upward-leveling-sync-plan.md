# AI Context Linter, Drift Guard & Fix-Prompt 아키텍처 개선 계획

- **Target Repository**: `yunkon-kim/agent-parkour` (`v0.0.6` -> `v0.1.0` ~ `v0.2.0`)
- **Reference Case Study**: `cloud-barista/cm-beetle` (2026-12-14 기준 실측 AI 컨텍스트 27개 파일)
- **Spec Verification**: `docs/references/cross-agent-spec-verification.md` (`v2.0`, 2026-12-14)
- **Status**: `Approved`
- **Updated**: `2026-12-14`

---

## 1. 배경 및 문제 정의: `cm-beetle` 컨텍스트 실증 분석

### 1.1 현황 요약

`cm-beetle` 프로젝트는 과거 GitHub Copilot(`.github/`)과 Claude Code(`.claude/`) 중심으로 운영되다가 최근 Google Antigravity(`.agents/`) 중심으로 개발되면서, 3개 에이전트 루트에 걸쳐 총 27개 파일(백업 잔재 1개 포함 28개)이 비대칭적으로 분화되었다.

| 에이전트 플랫폼 | 루트 경로 | 파일 수 | 최근 갱신일 | 현재 상태 |
| :--- | :--- | :---: | :--- | :--- |
| **Google Antigravity** | `.agents/` | 7 | 2026-12-14 (`e306430`) | 활발히 최신화 (레거시 `.agents/workflows/`에서 `.agents/skills/*/SKILL.md` 중심으로 진화) |
| **GitHub Copilot** | `.github/` | 18 (+백업 1) | 2026-12-14 (`e306430`) | 전역 1, `instructions/` 6, `prompts/` 10, `agents/` 1, 미추적 `copilot-instructions.md_backup` 1. 일부만 수동 패치되고 다수가 구버전 정체 |
| **Claude Code** | `.claude/` | 2 | 2026-09-14 (`f768acd`) | `settings.local.json`, `skills/git-commit/SKILL.md`만 존재. 루트 `CLAUDE.md` 부재 및 사실상 방치 |

### 1.2 관측된 5대 드리프트 실패 패턴

1. **양방향 분열 (Bidirectional Split-Brain)**:
   - `go`: `.agents/rules/go-development.md`에는 `cmd/test-cli/` 10초 폴링 가드레일이 있으나, `.github/instructions/go.instructions.md`에는 `snake_case` 파일명 규칙, `zerolog`/`viper` 패턴, import 컨벤션이 있다.
   - `ui`: `.agents/skills/ui-development/SKILL.md`에는 `@shadcn/lint` 규칙이 있으나, `.github/instructions/ui.instructions.md`에는 `ui/src/` 프록시 라우트 디렉터리 트리가 남아 있다.
   - `global`: `.agents/AGENTS.md`에는 Scope/Trade-off Check, PR/Auto-Merge 규칙이 있으나, `.github/copilot-instructions.md`에는 Go 1.26.2+, Echo/Swag/TB/imdl 아키텍처, API 응답 가이드, Makefile 명령어가 있다.
2. **단방향 진화 및 치명적 사각지대**:
   - `design-review`는 Antigravity에만 존재한다.
   - `tb-sync` (`imdl/**/copied-tb-model.go` 직접 수정 금지) 및 `analyzer`/`transx` (상위 `cm-beetle/pkg` import 금지) 규칙은 Copilot에만 남아 있어 Antigravity/Claude가 해당 제약을 자동 인지하지 못한다.
3. **구버전 모순 잔존**:
   - `git-commit`: `.claude/skills/git-commit/SKILL.md`는 "최대 3개 불릿, 각 40자 이하"를 지시하는 반면, `.agents/`와 `.github/`는 "최대 5개 불릿, 각 60자 이하"를 지시한다.
   - `release-imdl`: `.github/prompts/release-imdl.prompt.md`는 PR 생성 후 즉시 `/approve`를 지시하지만, `.agents/skills/release-imdl/SKILL.md`는 `auto-merge.yml`의 60초 제한 때문에 CI 성공 확인 후 `/approve`를 달도록 강제한다.
4. **크로스 엔티티 및 네이밍 드리프트**:
   - 동일 논리 주제가 에이전트마다 다른 파일명(`go-development.md` vs `go.instructions.md`)과 다른 엔티티 타입(`Skill` vs `Rule`, `Skill` vs `Prompt`)으로 분화되어 있다.
5. **플랫폼 문법 누수 및 컨텍스트 예산 초과**:
   - `.claude/skills/git-commit/SKILL.md`에 Antigravity 전용 `// turbo` 주석이 누수되어 있고 `name:` frontmatter가 누락되어 있다.
   - `.github/prompts/`에 Copilot 전용 `${input:...}`, `model: "Claude Sonnet 4.5"`, `@workspace`, `get_changed_files`, `run_in_terminal`이 남아 있다.
   - `sync-tb.prompt.md`(28.3KB)와 `sync-tb-model.prompt.md`(29.2KB)는 Antigravity 단일 규칙 파일 24,000 bytes 하드 리밋을 초과한다.

---

## 2. 아키텍처 피벗: 100% Read-Only AI Context Linter & Fix-Prompt Generator

### 2.1 핵심 설계 결정 (ADR)

1. **100% Read-Only Clean Break (`v0.1.0`)**:
   - 의미론적 상향 병합과 대용량 문서 분리는 Go 기반 기계적 변환기(`convert`/`emitter`/`pkg/ai`)보다 IDE 내 AI 에이전트가 압도적으로 잘 수행한다.
   - 따라서 `convert`, `init`, `pkg/emitter/`, `pkg/ai/`, `pkg/refiner/`, `pkg/describer/`, `pkg/engine/`을 제거하고 **100% 읽기 전용(Zero Side-Effect)** 도구로 단순화한다.
   - `.parkour/canonical/`, `.parkour/state.json`, 4단계 상태 머신도 두지 않는다. 모든 검사는 **무상태(Stateless)·결정론적·0원·<10ms** 로 동작한다.
2. **CLI 커맨드 (3개)**:
   - `parkour check [path]` *(alias: `lint`)*: 핵심 린터 및 드리프트 가드 (`--strict`, `--format table|json|markdown|github-annotations|pr-comment`, `--prompt`, `--config`).
   - `parkour spec`: 바이너리에 내장된 최신 스펙 매트릭스 및 `last_verified` 출력 (`--format`, `--init-config`로 15줄 `parkour.yaml` 샘플 stdout 출력).
   - `parkour version`: CLI 버전 및 내장 스펙 기준일 출력.
3. **Zero-Config 기본 실행 + `parkour.yaml` 선택적 엄격 잠금**:
   - 로컬·CI 모두 `parkour.yaml` 없이 즉시 실행 가능하며, 탐지된 에이전트와 건너뛴 에이전트를 상단에 명시한다. `parkour.yaml`이 없으면 `CONFIG_MISSING` 경고(`WARN`) 1줄로 선언적 잠금을 안내한다.
   - `parkour.yaml`에 `agents:`가 명시되면 해당 에이전트 목록을 엄격 기준으로 고정한다.
4. **2026-12 오픈 표준 인식 (`AGENTS.md`, `.agents/skills/`)**:
   - 루트 `AGENTS.md`는 Antigravity, GitHub Copilot, Cursor를 모두 충족하는 것으로 인정한다. Claude Code는 `CLAUDE.md` (단독 또는 `@AGENTS.md` thin wrapper)를 요구한다.
   - `.agents/skills/<name>/SKILL.md`는 Antigravity, Copilot, Cursor를 충족하며, Claude Code만 `.claude/skills/<name>/SKILL.md`를 별도로 요구한다.
   - 경로별 규칙(`Rule`)은 4사 포맷이 비호환이므로 각 활성 에이전트 디렉터리(`.agents/rules/`, `.github/instructions/`, `.claude/rules/`, `.cursor/rules/`)에 개별 존재해야 한다.
   - 레거시(`.github/prompts/`, `.agents/workflows/`, `.claude/commands/`, `.cursorrules`)가 공존하면 `DEPRECATED_FORMAT` 및 `CONTENT_DRIFT`로 보고한다.
5. **6종 린트 규칙 및 심각도 구분**:
   - **기본 `ERROR` (exit code 1)**:
     - `SCHEMA_INVALID`: 깨진 YAML frontmatter, Antigravity `trigger:` 누락/오류, `SKILL.md` `name`/`description` 누락 또는 slug 위반, Copilot `applyTo` 누락, Cursor `.cursor/rules/*.md` 비-MDC 파일 또는 `alwaysApply: false` + `globs: ["*"]` 와일드카드.
     - `SYNTAX_LEAK`: 타 플랫폼 전용 문법(`// turbo`, `${input:`, `@workspace`, `get_changed_files`, `run_in_terminal`, `model:`, `@rule`, `@folder`, `@docs`) 유입.
     - 하드 `BUDGET_EXCEED`: 단일 파일 `24,000` bytes 초과, Antigravity always-on/global 합계 `20,000` tokens 초과.
   - **기본 `WARN` (`--strict` 시 exit code 1)**:
     - `COVERAGE_GAP`, `CONTENT_DRIFT`, `SCOPE_MISMATCH`, `DEPRECATED_FORMAT`, 소프트 `BUDGET_EXCEED`(`CLAUDE.md` > 200줄, `SKILL.md` > 500줄/5,000토큰, Cursor `.mdc` > 6,000자, `description` > 250자), `CONFIG_MISSING`.
6. **경량 지시형 `--prompt` + GitHub Actions Sticky PR 코멘트**:
   - `--prompt`는 위반 파일 경로·라인·진단 요약·2026 스펙 제약·검증 명령(`parkour check`)만 담은 경량 프롬프트를 생성해 AI 에이전트가 직접 파일을 읽고 상향 평준화하도록 위임한다.
   - GitHub Actions에서는 인라인 어노테이션(`github-annotations`), `$GITHUB_STEP_SUMMARY`, 그리고 단일 Sticky PR 코멘트(`<!-- parkour-check -->`, 접이식 `<details>` Copy-Paste Fix Prompt 포함)를 지원한다.
7. **Spec-as-Data (`specs/agents.yaml`) + 일일 스펙 감시 (`spec-watch.yml`)**:
   - 4개 에이전트의 경로, 스키마, 예산, 전용 문법, 공식 문서 URL을 `specs/agents.yaml` (`//go:embed`)로 분리한다.
   - `cmd/spec-watch` + `.github/workflows/spec-watch.yml`이 매일 공식 문서 본문을 정규화해 `specs/watch-snapshot.json`과 대조하고, 변경 시 단일 Sticky `spec-watch` Issue에 diff와 AI 업데이트 프롬프트를 기록한다.

---

## 3. 2단계 구현 로드맵 (2 Phases)

### Phase 1 (`v0.1.0`): Foundation — Spec-as-Data, 4대 에이전트 Read-Only 파서 & Clean Break
- `specs/agents.yaml`, `specs/watch-snapshot.json`, `specs/embed.go`, `pkg/spec/` 구축.
- `pkg/config/` (`parkour.yaml` v2 경량 설정 로더) 구축.
- `pkg/ir/types.go` Read-Only 메타데이터 확장 및 `pkg/parser/` 4사 파서 완성 (`antigravity`, `copilot`, `claude`, `cursor`, `workspace`).
- 레거시 패키지(`emitter`, `ai`, `refiner`, `describer`, `engine`) 및 구 테스트 제거.

### Phase 2 (`v0.2.0`): Linter, Drift Guard, Fix-Prompt & CI Workflows
- `pkg/checker/` (6종 규칙 + `CONFIG_MISSING`, 토픽 정규화, 본문/글롭 드리프트 비교, 5종 포매터) 구현.
- `pkg/prompter/` (경량 지시형 Fix Prompt 생성기) 구현.
- `cmd/parkour/main.go` (`check`/`lint`, `spec`, `version`) 및 `cmd/spec-watch/main.go` 구현.
- `.github/workflows/{ci,spec-watch}.yml`, `examples/workflows/ai-context-check.yml` 작성.
- `test/fixtures/cm-beetle-multi/` (실측 드리프트 픽스처) & `test/fixtures/clean-standards/` (이상적 통과 픽스처) 구축 및 골든 테스트 검증.

---

## 4. 목표 상태 형상 (`cm-beetle` 적용 예시)

```text
cm-beetle/
├── parkour.yaml                  # ~15줄 (agents, check, platform_only, ignore)
├── AGENTS.md                     # Antigravity · Copilot · Cursor 공용 전역 지침
├── CLAUDE.md                     # "@AGENTS.md" 또는 <200줄 요약
├── .agents/
│   ├── skills/<name>/SKILL.md    # Antigravity · Copilot · Cursor 3사 공용 스킬
│   └── rules/<topic>.md          # trigger: glob (Antigravity 경로별 규칙)
├── .github/
│   ├── instructions/<topic>.instructions.md  # applyTo: (Copilot 경로별 규칙)
│   └── agents/beast.agent.md     # platform_only
└── .claude/
    ├── rules/<topic>.md          # paths: (Claude 경로별 규칙)
    ├── skills/<name>/SKILL.md    # Claude 스킬 미러
    └── settings.local.json       # ignore
```
