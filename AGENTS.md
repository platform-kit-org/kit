# Notes for coding agents

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. kit holds the parts that all
repositories of platform-kit share: Go packages, the docs system, the harness
and CI parts. Each other repository uses kit at a commit, so a change here
changes them later, when they take the commit.

## Commands

Run tasks from the repository root.

| Task | When |
| --- | --- |
| `mise run test` | Each change to a Go package (`bmc`, `poll`, `testpki`). |
| `mise run lint:go` | Before each commit with a change to Go code. |
| `mise run docs:check` | After a change to the docs system (`docs-system/`) or to a page (`docs/`). The task copies the docs system into the site again, then builds and checks the site. |
| `mise run kit:sync` | After a change below `harness/common`, `harness/go`, `harness/docs` or `harness/blocks`. It copies the files to their places in this repository. |
| `mise run harness:test` | After a change to `harness/`. It runs the harness on scratch repositories. |
| `mise run kit:check` | Before each commit. |
| `mise run lint:shell` | Before each commit with a change to a shell script. |
| `mise run lint:actions` | After a change to `.github/` or to a workflow below `harness/`. |
| `mise run release:test` | After a change to the release steps (`harness/release.sh`, `cmd/pk-kit`, `release`, `harness/goreleaser.example.yaml`). It builds a snapshot of a component with a program. It needs GoReleaser and syft through mise. |

## Rules of this repository

| Rule | Why |
| --- | --- |
| A file below `harness/common`, `harness/go` and `harness/docs` has no value of one repository. | Each repository gets the same bytes. A value of one repository goes into a file that the repository owns, for example `.claude/generated-files` or `docs/site.yaml`. |
| The docs system (`docs-system/`) has no value of one site. | The name, the address, the sidebar, the tabs and the texts of a site are in its `docs/site.yaml`. `docs-system/scripts/site.mjs` checks that file. |
| `bmc`, `poll` and `testpki` import the standard library only (`testpki` also testify). | The lab module and the metal module import them. A dependency here becomes a dependency of both. |
| A change to the docs system keeps the output of the other sites, or the pull request says what changes. | The sites take the change with the next `kit:update`. Nobody reads each page again. |
| A new common file gets a line in the page `reference/harness`. | The page is the list that people read. |
| The names of the release files, `release.json` and `packaging.yaml` are a contract with the site. A change that a reader of the old format cannot read has `!` in its commit type and a new `format` in `release.json`. The schemas in `release/schema` and their copies in `docs/public/schemas` are the same (`TestTheSiteServesTheSchemas`). | The site reads the files of each release of each component. |
| The release workflow gets each step from `harness/release.sh` and `pk-kit` at the commit of kit.ref, not from text in the YAML. | A person makes the same files with `mise run release:snapshot`, and the tests cover the steps. |
| The signing secrets of the release workflow are `required: true`, and each caller passes them by name. | A reusable workflow gets an environment secret only from its caller. The job publish of the first release of pk-lab got an empty key. GitHub stops a run with no signing secrets at the start, and actionlint checks the caller of kit. |

<!-- kit:begin agents -->
## The common files

Some files of this repository come from
[platform-kit-org/kit](https://github.com/platform-kit-org/kit): the agent
hooks, the lint settings, the common tasks and this section.
`.claude/kit-files` lists them. Do not change them here: the hook in
`.claude/settings.json` refuses such an edit, and `mise run kit:check` fails
in CI. Change the file in kit (`harness/`). Then run
`mise run kit:update <commit>` here.

| Task | When |
| --- | --- |
| `mise run kit:check` | Before each commit. It checks the common files and the structure of the repository. |
| `mise run kit:sync` | After a change of `kit.ref`. It copies the common files again. |
| `mise run kit:update <commit>` | To take a newer commit of kit. It changes `kit.ref`, `go.mod`, the docs package and the workflows together. |
| `mise run lint:actions` | After a change to `.github/`. It runs actionlint and zizmor. |
| `mise run pr:check -- --title '<title>' --body-file <file>` | Before you open a pull request. It checks the title and the text against the rules in `CONTRIBUTING.md`. |
| `mise run release:snapshot` | After a change to `.goreleaser.yaml`, `packaging.yaml` or the caller of the release workflow. It writes all files of a release into `dist/`, with no signature and no upload. |

A release starts with the skill `release` (`.claude/skills/release`). An
agent writes the notes and starts the workflow. A person merges the notes and
approves the publication.

Each repository has the same structure. A Go module is at the repository
root. A documentation site is in `docs/`. Each other part has one folder at
the root.

## How to prove a fix

1. Write the test first. It must fail on the code without the fix, for the
   reason that the fix removes. Revert the fix once, run the test, and see it
   fail; then restore the fix.
2. A test that passes either way proves nothing. A check that waits for a
   later read-back can hide an error of an earlier step.

## Writing

- Pages and commit bodies use ASD-STE100 rules: short sentences, one
  instruction for each step, the words of the STE style of the docs system.
  Vale checks the pages (`mise run docs:lint`); an error fails CI.
- Commits: Conventional Commits, one logical change for each commit, a body
  of short bullets that says what was wrong and what changed.
- A commit message has no temporary or local context: no link to a chat, a
  session or a work folder.
<!-- kit:end agents -->
