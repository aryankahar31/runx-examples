# 07 — Non-Interactive Subshells & AI Coding Agents

Demonstrates why zero shell hooks matter: invoke `runx` inside a stripped, non-interactive `sh -c` subshell with no profile loaded.

```sh
sh -c 'runx check'
```
