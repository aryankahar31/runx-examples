# 05 — Rust Repo with Pinned Node.js Companion Tooling

Runx does not replace `rustup` for `rustc`/`cargo`. Instead, Rust repositories that also build docs, WASM bindings, or web assets can use Runx to pin Node.js/Python scripts without requiring contributors to install `nvm` or `pyenv`.

```sh
runx assets
```
