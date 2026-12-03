# kit

kit holds the parts that all components of
[platform-kit](https://platform-kit.org/) share. A component is a repository
of the [platform-kit-org](https://github.com/platform-kit-org) organization,
for example [metal](https://github.com/platform-kit-org/metal) or
[lab](https://github.com/platform-kit-org/lab).

The documentation is on <https://kit.platform-kit.org/>.

| Part | Folder | What it is |
| --- | --- | --- |
| Go packages | [`bmc/`](bmc), [`poll/`](poll), [`testpki/`](testpki) | The Go module `github.com/platform-kit-org/kit`: the BMC port types that the Redfish client and the simulator share, a wait loop, and test certificates. |
| Docs system | [`docs-system/`](docs-system) | The npm package `@platform-kit/docs`: an Astro and Starlight theme, category links, links between sites, a glossary, page types, the checks of a built site and the STE style for Vale. |
| Harness | [`harness/`](harness) | The files that each repository has: agent rules and hooks, lint settings, common mise tasks, a repository template, and the check of the repository structure. |
| CI | [`.github/`](.github) | The `setup` action and the `docs`, `release` and `pr-text` workflows that the other repositories call. |
| Release | [`release/`](release), [`cmd/pk-kit/`](cmd/pk-kit), [`harness/release.sh`](harness/release.sh) | The steps of the release workflow, the names of the release files, and the schemas of `release.json` and `packaging.yaml`. |
| Site | [`docs/`](docs) | The documentation of kit. It uses the docs system, and it is the first test of each change to it. |

## Status

Experimental. A repository uses kit at a commit. A release of kit has notes
only, and a repository takes it at its commit too.

The release docs of platform-kit are at
[platform-kit.org/docs](https://platform-kit.org/docs/): how a release
works, how to install the packages and how to verify a release.

## Use kit in a repository

A repository names one commit of kit in the file `kit.ref`. The Go module,
the docs package, the workflows and the common files all use that commit.

```sh
mise run kit:update <commit>   # take a newer commit of kit
mise run kit:check             # the common files and the structure are correct
```

The site of kit has the procedures and the rules:

- [The design system](https://kit.platform-kit.org/concepts/design-system/): the look, the words and the page rules of each site
- [Add the docs system to a repository](https://kit.platform-kit.org/use/docs-system/)
- [Link to a page of another site](https://kit.platform-kit.org/use/link-between-sites/)
- [Add the harness to a repository](https://kit.platform-kit.org/use/harness/)
- [Release a component](https://kit.platform-kit.org/use/release-a-component/)

## Work on kit

1. Install [mise](https://mise.jdx.dev/).
2. Run `mise trust` and then `mise install` in the repository root.
3. Run `mise tasks` to see every task.

[CONTRIBUTING.md](CONTRIBUTING.md) has the rules. The code is under the
Apache License 2.0 ([LICENSE](LICENSE)).
