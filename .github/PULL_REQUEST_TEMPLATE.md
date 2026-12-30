> [!IMPORTANT]
> **Target the `develop` branch (not `main`)** — `main` is reserved exclusively for release merges from `develop`. All feature, bugfix, documentation, and dependency PRs must target `develop`.
> **请将目标分支设为 `develop`（而非 `main`）** — `main` 仅用于从 `develop` 合并发布正式版本。

## Summary

<!-- Describe what this PR changes and why. -->

## Verification Checklist

- [ ] Target branch is set to `develop` (not `main`)
- [ ] `go.mod` maintains zero external `require` dependencies
- [ ] `./scripts/build-index.sh` builds all plugins cleanly (`GOOS=wasip1 GOARCH=wasm`)
- [ ] For release version bumps, `index.json` has been regenerated with the pinned `go.mod` toolchain and committed
