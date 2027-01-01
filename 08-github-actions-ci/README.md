# 08 — GitHub Actions CI

Shows how to install Runx and cache `~/.runx/runtimes` in GitHub Actions using the official [**Setup Runx**](https://github.com/marketplace/actions/setup-runx) Action ([`aryankahar31/setup-runx`](https://github.com/aryankahar31/setup-runx), `v1.0.0`).

```yaml
- uses: aryankahar31/setup-runx@v1
  with:
    version: '0.7.4'
    cache: true
```

For immutable supply-chain pinning, reference the verified commit SHA (`ecaa50af51dd0f4f4b0fd0daf44ea0cfa9768a8e`), as shown in [`ci-example.yml`](./ci-example.yml). Generate and commit `runx.lock` with `runx lock`, then set `locked: true` to fail on version drift.

> **Backward compatibility:** Existing workflows referencing `aryankahar31/runx/setup-runx@main` continue to work without breaking changes.
