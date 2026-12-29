# headword

> Look up the terms of a repository's glossary, and check the glossary in CI

## Install

```sh
go install github.com/akira-toriyama/headword/apps/cli/cmd/headword@latest
nix run github:akira-toriyama/headword -- --version  # without installing it
```

Both build from source. The first reports the version that it installed, and the second reports `dev`.

## The contract is `headword --help`

It lists the flags, the form of an error and the exit codes of the build you have.

## Development

```sh
sh scripts/check.sh                   # build / vet / gofmt / test -race / lint / smoke
nix build                             # the same tool, built by flake.nix
nix develop                           # optional: go, golangci-lint, govulncheck, goreleaser
glyph lint --range origin/main..HEAD  # before pushing: the check CI runs
```

Commits follow the fleet
[commit convention](https://github.com/akira-toriyama/.github/blob/main/CONTRIBUTING.md);
this repository's `glyph.toml` is its machine-readable form.

## License

[MIT](LICENSE)
