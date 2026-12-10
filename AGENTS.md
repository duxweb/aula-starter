# Repository Guide for AI Agents

`aula-starter` is the starter Go 1.27+ application template wiring `github.com/duxweb/aula` and `github.com/duxweb/aula-modules`.

## Build, Format & Test

- `gofmt -l .` (must be empty)
- `go vet ./...`
- `go test -race -count=1 ./...`

## Global English-First Code Standard

- **All source code (Go/JS), comments, built-in prompts, assistant presets, error messages, and test names/fixtures MUST be written in English.**
- Non-English UI strings belong strictly in `locales/<locale>.json` (e.g. `locales/zh-CN.json`) and localized docs (`*.zh-CN.md`).
