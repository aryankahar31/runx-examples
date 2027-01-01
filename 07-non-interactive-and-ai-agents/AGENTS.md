# AGENTS.md — Deterministic Runtime Execution with Runx

AI coding agents execute commands in non-interactive subshells where shell
profile hooks (`~/.zshrc`, `nvm`, `mise activate`) do not load.

Use Runx so every agent command runs with the exact pinned runtime:

```sh
runx check
# In CI or locked environments:
runx --locked check
# In air-gapped sandboxes with pre-warmed RUNX_HOME:
runx --offline check
```
