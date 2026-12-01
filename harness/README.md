# The harness

The harness is the set of files that each repository of platform-kit has
from kit, and the check of the structure that each repository follows.

| Folder or file | What it is |
| --- | --- |
| `common/` | Files of each repository: the license, `CLAUDE.md`, the agent hooks and their settings, the release skill, the pull request template, the settings of zizmor, the tasks `kit:*`, `lint:shell`, `lint:actions`, `pr:check` and `release:*`. |
| `go/` | Files of a repository with a Go module: `.golangci.yml`, the Go tools, the tasks `lint:go` and `lint:vuln`. |
| `docs/` | Files of a repository with a site: the Vale and TypeScript settings, the icon, the Node and Vale tools, the tasks `docs:*`. |
| `blocks/` | Text for a file that the repository owns: `agents.md` for `AGENTS.md`, `commits.md` (the rules for commits and pull requests) for `CONTRIBUTING.md`. The text goes between the lines `<!-- kit:begin <name> -->` and `<!-- kit:end <name> -->`. |
| `template/` | The first version of the files that a repository owns. `sync.sh init <name>` copies each one that is missing. |
| `sync.sh` | `sync`, `check`, `update <commit>` and `init <name>`. A repository runs it through the tasks `kit:sync`, `kit:check` and `kit:update`. |
| `structure.sh` | The rules of the repository structure. `sync.sh check` reads it. |
| `test.sh` | The tests of the harness (`mise run harness:test`). |
| `release.sh` | The steps of a release. The release workflow runs them, and a repository runs them through `kit.sh release <step>` (the tasks `release:*`). |
| `goreleaser.example.yaml` | The settings of GoReleaser that a component copies to `.goreleaser.yaml`. |
| `release-test.sh` | The test of the release steps (`mise run release:test`): a snapshot of a component with a program. |

A file below `common/`, `go/` and `docs/` goes to the same path in the
repository, byte for byte. kit uses its own harness: `mise run kit:sync`
copies the files to the root of this repository.

The page `reference/harness` of the site of kit lists each file and each
rule.
