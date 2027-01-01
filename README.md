# Runx Examples

[![Validate Examples](https://github.com/aryankahar31/runx-examples/actions/workflows/validate.yml/badge.svg)](https://github.com/aryankahar31/runx-examples/actions/workflows/validate.yml)
[![GitHub Marketplace: Setup Runx](https://img.shields.io/badge/Marketplace-Setup%20Runx-blue?logo=github-actions)](https://github.com/marketplace/actions/setup-runx)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](./LICENSE)

Reproducible, CI-tested example projects for [**Runx**](https://github.com/aryankahar31/runx) — *deterministic project runtimes without shell hooks*.

Every example in this repository is validated in GitHub Actions across **Linux, macOS, and Windows** against a published Runx release (`v0.7.3`).

## Install Runx

```sh
# macOS / Linux
curl -fsSL https://raw.githubusercontent.com/aryankahar31/runx/main/install.sh | sh

# Homebrew
brew install aryankahar31/tap/runx-launcher

# Cargo
cargo install runx-launcher

# npm (no global install needed)
npx runx-launcher --version
```

## Examples

| Directory | Stack / Workflow | What it demonstrates |
| :--- | :--- | :--- |
| [`01-node-zero-config`](./01-node-zero-config) | Node.js | Zero-config detection from `.nvmrc` + `package.json` (no `runx.toml`) |
| [`02-python-isolated`](./02-python-isolated) | Python | Pinned portable Python (`python-build-standalone`) via `runx.toml` |
| [`03-go-project`](./03-go-project) | Go | Pinned Go toolchain running `go test` without global Go installed |
| [`04-java-temurin`](./04-java-temurin) | Java (Temurin) | Zero-admin JVM execution from `.java-version` + `runx.toml` |
| [`05-rust-with-web-tooling`](./05-rust-with-web-tooling) | Rust + Node.js | Using Runx to pin companion Node.js build/test tooling in a Rust repo (`rustc`/`cargo` remain managed by `rustup`) |
| [`06-polyglot-monorepo`](./06-polyglot-monorepo) | Node.js + Python | Multiple runtimes on one isolated child `PATH` from a single `runx.toml` |
| [`07-non-interactive-and-ai-agents`](./07-non-interactive-and-ai-agents) | Non-interactive shells & AI coding agents | Deterministic execution inside hookless subshells (`sh -c`) + `AGENTS.md` template |
| [`08-github-actions-ci`](./08-github-actions-ci) | GitHub Actions CI | Reusable CI workflow using [`aryankahar31/setup-runx`](https://github.com/marketplace/actions/setup-runx) with cache and `--locked` |

## Supported Runtimes

Runx manages **Node.js, Python, Bun, Go, Deno, and Java (Temurin 9+)**. For languages outside that set (such as Rust via `rustup`), Runx focuses strictly on provisioning the companion runtimes it supports.

## License

MIT — see [LICENSE](./LICENSE).
