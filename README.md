# kit

kit holds the parts that all components of
[platform-kit](https://platform-kit.org/) share. A component is a repository
of the [platform-kit-org](https://github.com/platform-kit-org) organization,
for example [metal](https://github.com/platform-kit-org/metal) or
[lab](https://github.com/platform-kit-org/lab).

| Part | Folder | What it is |
| --- | --- | --- |
| Go packages | [`bmc/`](bmc), [`poll/`](poll), [`testpki/`](testpki) | The Go module `github.com/platform-kit-org/kit`: the BMC port types that the Redfish client and the simulator share, a wait loop, and test certificates. |
| Docs system | [`docs-system/`](docs-system) | The npm package `@platform-kit/docs`: an Astro and Starlight theme, category links, links between sites, a glossary, page types, the checks of a built site and the STE style for Vale. |
| Harness | [`harness/`](harness) | The files that each repository has: agent rules and hooks, lint settings, common mise tasks, a repository template, and the check of the repository structure. |
| CI | [`.github/`](.github) | The `setup` action and the `docs` workflow that the other repositories call. |
| Site | [`docs/`](docs) | The documentation of kit. It uses the docs system, and it is the first test of each change to it. |

## Status

Experimental. There is no release: a repository uses kit at a commit.

## Use kit in a repository

A repository names one commit of kit in the file `kit.ref`. The Go module,
the docs package, the workflows and the common files all use that commit.

```sh
mise run kit:update <commit>   # take a newer commit of kit
mise run kit:check             # the common files and the structure are correct
```

The site of kit has the procedures:

- Add the docs system to a repository: [`docs/src/content/docs/use/docs-system.mdx`](docs/src/content/docs/use/docs-system.mdx)
- Link to a page of another site: [`docs/src/content/docs/use/link-between-sites.mdx`](docs/src/content/docs/use/link-between-sites.mdx)
- Add the harness to a repository: [`docs/src/content/docs/use/harness.mdx`](docs/src/content/docs/use/harness.mdx)

## Work on kit

1. Install [mise](https://mise.jdx.dev/).
2. Run `mise trust` and then `mise install` in the repository root.
3. Run `mise tasks` to see every task.

[CONTRIBUTING.md](CONTRIBUTING.md) has the rules. The code is under the
Apache License 2.0 ([LICENSE](LICENSE)).
