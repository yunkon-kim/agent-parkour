# Project Agent Guidelines

## Build & Test
- Build: `go build ./...`
- Test: `go test -v ./...`

## Core Conventions
- Keep functions small, explicit, and deterministic.
- Never silently swallow errors.
