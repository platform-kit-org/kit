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
