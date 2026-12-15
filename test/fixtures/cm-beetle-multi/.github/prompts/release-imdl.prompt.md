---
mode: agent
model: Claude Sonnet 4.5
description: "Automate imdl release workflow: commit, push to fork, create PR, /approve, wait for auto-merge, and tag upstream"
---

# Release imdl — Step 1 & 2 Automation

Automate the release process of `imdl` (`github.com/cloud-barista/cm-beetle/imdl`) following the guidelines in `imdl/README.md`.

## Target Tag (Optional)

${input:tag:Target imdl tag (leave empty for automatic patch bump, e.g., imdl/v0.1.18)}

## Process Overview

1. **Pre-flight & Build Check**: Verify changes in `imdl/` and ensure `go build ./imdl/...` compiles cleanly.
2. **Branch & Push**: Create a branch from `upstream/main`, commit changes with conventional commit, push to `origin`.
3. **PR & Auto-Merge**: Open PR to `cloud-barista/cm-beetle:main`, comment `/approve`, and wait for `auto-merge.yml` to complete merge.
4. **Tag & Push Upstream**: Detect next tag (or use target tag), create annotated tag on `upstream/main`, and push directly to `upstream`.
5. **Next Step Guidance**: Guide updating root `go.mod` dependency (Step 3).

## Safety Guardrails

- **NEVER push branches to `upstream`**: All code branches MUST be pushed strictly to `origin` (personal fork). Only release tags (`imdl/vX.Y.Z`) are pushed directly to `upstream`.
- **Always use `--no-track`**: When branching from `upstream/main`, `--no-track` is mandatory to prevent Git from configuring `upstream/main` as the default push tracking target.
- **Explicit push remote**: Always run `git push -u origin <branch>`, never an unqualified `git push`.

---

## Step 1: Pre-flight & Build Check

1. Run `git status -s imdl/` to verify changed files.
2. Run `go build ./imdl/...` to ensure all structs and functions compile.

## Step 2: Branch, Commit, and Push to Origin

1. Run `git fetch upstream`
2. Create release branch with `--no-track` (prevents default tracking to upstream):
   ```bash
   git checkout -b feat/update-imdl --no-track upstream/main
   git add imdl/
   git commit -m "update(imdl): sync models"
   git push -u origin feat/update-imdl
   ```

## Step 3: Open PR, Comment `/approve`, and Wait for Auto-Merge

1. Use GitHub MCP `create_pull_request` to create a PR:
   - Repo: `cloud-barista/cm-beetle`
   - Base: `main`
   - Head: `<fork-user>:feat/update-imdl`
   - Title: `update(imdl): sync models`
2. Use GitHub MCP `add_issue_comment` to comment `/approve` on the PR.
3. Poll PR merge status via GitHub MCP `pull_request_read` or API until `merged == true`.

## Step 4: Tag & Push to Upstream

1. Run `git fetch upstream` and inspect `upstream/main`.
2. Determine next tag version:
   - Run `git tag -l "imdl/*" --sort=-v:refname | head -5`
   - If `${input:tag}` is provided, use it; otherwise, increment the patch version (e.g., `imdl/v0.1.17` -> `imdl/v0.1.18`).
3. Create annotated tag and push to `upstream`:
   ```bash
   git tag -a $NEXT_IMDL_TAG upstream/main -m "imdl: release ${NEXT_IMDL_TAG#imdl/}"
   git push upstream $NEXT_IMDL_TAG
   git show $NEXT_IMDL_TAG
   ```

## Step 5: Guidance for Step 3 (`go.mod`)

Display instructions to update root `go.mod`:
```bash
git checkout -b chore/update-imdl-${NEXT_IMDL_TAG#imdl/} --no-track upstream/main
go get github.com/cloud-barista/cm-beetle/imdl@${NEXT_IMDL_TAG#imdl/}
go mod tidy
```
