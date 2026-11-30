# Contributing to kit

Read the [project status](README.md#status) first, and open an issue before
you start a large change. The code is under the Apache License 2.0
([LICENSE](LICENSE)). A contribution is under the same license.

Each component of platform-kit uses kit at a commit. A change here reaches a
component when that component takes the commit, so a change must keep the
sites and the tests of the components correct.

## Set up

1. Install [mise](https://mise.jdx.dev/).
2. Run `mise trust` and then `mise install` in the repository root.
3. Run `mise tasks` to see every task.

mise pins Go, golangci-lint, Node and Vale, each to its minor version.
shellcheck is a system package.

Development happens on the `main` branch. Start your branch from it.

## Before you open a pull request

| You changed | Run |
| --- | --- |
| A Go package | `mise run test` and `mise run lint:go` |
| The docs system (`docs-system/`) or a page (`docs/`) | `mise run docs:check` |
| The harness (`harness/`) | `mise run kit:sync`, then `mise run harness:test` and `mise run kit:check` |
| A shell script | `mise run lint:shell` |

<!-- kit:begin commits -->
## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/):
`type(scope): subject`.

- Types in use: `feat`, `fix`, `docs`, `test`, `ci`, `chore`, `build`,
  `refactor`, `perf`.
- The scope is the part you changed, for example a package, a command or
  `site` (for the documentation site).
- Write the subject in the imperative, in lower case, without a full stop.
- Write the body as short bullets that say what changed and why.
- Make one logical change in each commit. Include its tests and its generated
  files.
- A number of a pull request or an issue of another repository has the
  repository before it: `platform-kit-org/metal#44`.

A pull request merges with a merge commit, so each commit stays in the
history.
<!-- kit:end commits -->

## Security

Do not open a public issue for a vulnerability. Read [SECURITY.md](SECURITY.md).
