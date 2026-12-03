# Agent Instructions

## Bump Go Modules, Open PR, and Merge

When asked to bump/update Go modules, follow these steps:

### 1. Update modules

```sh
git checkout main && git pull
go get -u ./...
go mod tidy
go build ./...
```

All three commands must succeed before proceeding.

### 2. Create branch, commit, and open PR

- Branch name: `chore/bump-go-packages`
- Commit message format: `chore: bump go packages` with a body listing each upgraded module (e.g. `- golang.org/x/crypto v0.50.0 => v0.54.0`)
- Push and open a PR with the same title. Include the module list in the PR body.

```sh
git checkout -b chore/bump-go-packages
git add go.mod go.sum
git commit -m "chore: bump go packages ..."
git push -u origin HEAD
gh pr create --title "chore: bump go packages" --body "..."
```

### 3. Squash merge the PR

```sh
gh pr merge <number> --squash --delete-branch
```

### 4. Release

Do not create tags or releases by hand for normal merges.

Every push to `main` triggers the [release workflow](.github/workflows/goreleaser.yaml).
It patch-bumps the latest stable `vMAJOR.MINOR.PATCH` tag, publishes a GitHub
release, and runs GoReleaser. Release runs are serialized so close merges get
distinct ordered versions.

After merge, verify the new release:

```sh
gh run list --workflow=goreleaser.yaml --limit 1
gh release list --limit 1
```

Manual `vMAJOR.MINOR.PATCH` tag pushes remain supported for exceptional cases.

### Conventions

- Versioning: semver (`vMAJOR.MINOR.PATCH`), default to patch bump on each main push.
- Commit style: conventional commits (`chore:`, `feat:`, `fix:`, etc.).
- Go version comes from `go.mod` via `go-version-file` in the release workflow.
  Bump `go` in `go.mod` when a newer toolchain is required; no separate workflow pin.
