# 06 — Polyglot Monorepo (Node.js + Python)

Resolves both Node.js `20.11.0` and Python `3.11.9` onto one isolated child `PATH` so a single `runx verify` command tests both packages reproducibly.

```sh
runx web
runx api
runx verify
```
