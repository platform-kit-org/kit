#!/usr/bin/env bash
# The steps of a release of a component of platform-kit. The release workflow
# of kit (.github/workflows/release.yml) runs each step in its job, and the
# task release:snapshot runs the steps that need no GitHub. Run it in the root
# of the repository of the component, from the tree of kit at the commit of
# kit.ref (.config/mise/kit.sh release <step> does that).
#
#   release.sh snapshot [<version>]   all files of a release into dist/, no signature, no upload
#   release.sh plan [flags]           the version and the facts of the release, as key=value
#   release.sh build [flags]          programs, archives, SBOMs, source archive, OpenVEX into dist/
#   release.sh index [flags]          release.json and checksums.txt into dist/
#   release.sh ci-passed              fail unless the workflow ci passed on the commit (GitHub)
#   release.sh draft [flags]          make the draft release with the notes and the files (GitHub)
#   release.sh publish [flags]        check the draft, sign the checksums, publish (GitHub)
#   release.sh lint-notes [<file>...] check notes files against the writer rules
#   release.sh pk-kit <args>          run pk-kit of this tree of kit
#
# The flags are the flags of pk-kit release: --version, --snapshot, and for
# index --go, --run, --image. The page reference/release-workflow of kit
# describes the steps and the files.
set -euo pipefail

kit=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)

# The tools of the build, at fixed versions. mise installs each one when a
# step needs it, and checks its checksum and its attestation. With
# PK_TOOLS=path, the step uses the tools on PATH instead.
GORELEASER=aqua:goreleaser/goreleaser@2.20.3
SYFT=aqua:anchore/syft@1.57.2
GOVULNCHECK=golang.org/x/vuln/cmd/govulncheck@v1.10.0
# The Go vulnerability database. PK_VULNDB names a mirror or a local copy.
VULNDB=${PK_VULNDB:-https://vuln.go.dev}

die() {
  echo "release: $*" >&2
  exit 1
}

tools() {
  if [ "${PK_TOOLS:-}" = path ]; then
    "$@"
  else
    # mise exec can put a different Go first on PATH and keep GOROOT. Then go
    # and compile have two versions, and the build fails. The tools use the Go
    # of the step.
    local goroot
    goroot=$(go env GOROOT)
    # shellcheck disable=SC2016 # bash -c expands the variables.
    mise exec "$GORELEASER" "$SYFT" -- \
      bash -c 'export GOROOT=$1 PATH=$1/bin:$PATH; shift; exec "$@"' tools "$goroot" "$@"
  fi
}

# pk-kit, built once from the tree of kit with the Go of the component.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
pkkit() {
  if [ ! -x "$work/pk-kit" ]; then
    GOWORK=off GOFLAGS='' go -C "$kit" build -o "$work/pk-kit" ./cmd/pk-kit
  fi
  "$work/pk-kit" "$@"
}

# plan_value <key> <flags...>: one value of the plan.
plan_value() {
  local key=$1
  shift
  pkkit release plan "$@" | sed -n "s/^$key=//p"
}

build() {
  local version prefix
  version=$(plan_value version "$@")
  prefix=$(plan_value prefix "$@")
  rm -rf dist
  mkdir -p dist
  if [ "$(plan_value programs "$@")" != true ]; then
    echo "release: no .goreleaser.yaml, so the release has notes and no programs"
    return
  fi
  # The notes go into each archive as CHANGELOG.md. GoReleaser empties
  # dist/ first, so the file is outside of it.
  pkkit release notes "$@" --out "$work/CHANGELOG.md"
  GORELEASER_CURRENT_TAG=$version PK_RELEASE_NOTES=$work/CHANGELOG.md \
    tools goreleaser release --clean --skip=publish,announce,validate
  pkkit release source "$@" >/dev/null
  # govulncheck writes "Unknown Author": the repository is the author.
  go run "$GOVULNCHECK" -db "$VULNDB" -format openvex ./... |
    jq --arg author "https://github.com/$(plan_value repository "$@")" '.author = $author' >"dist/$prefix.openvex.json"
  pkkit release check "$@"
  echo "release: the programs of $version are in dist/"
}

# pk-kit writes the Go release only for a component with programs.
index() {
  pkkit release index --go "$(go env GOVERSION)" "$@"
}

snapshot() {
  local version_flag=()
  [ $# -eq 0 ] || version_flag=(--version "$1")
  local kit_ref
  kit_ref=$(grep -v '^#' kit.ref 2>/dev/null | head -n 1 | tr -d '[:space:]' || true)
  [ -n "$kit_ref" ] || kit_ref=$(git -C "$kit" rev-parse HEAD 2>/dev/null || basename "$kit" | sed 's/^kit-//')
  pkkit release plan --snapshot "${version_flag[@]}"
  build --snapshot "${version_flag[@]}"
  PK_KIT_REF=$kit_ref index --snapshot "${version_flag[@]}" >/dev/null
  echo "release: the snapshot is in dist/:"
  find dist -maxdepth 1 -type f -name "$(plan_value prefix --snapshot "${version_flag[@]}")*" | sort
}

# The steps below run in the release workflow. They use gh with GH_TOKEN and
# the variables of GitHub Actions.

need_github() {
  [ -n "${GITHUB_REPOSITORY:-}" ] && [ -n "${GH_TOKEN:-}" ] || die "this step runs in the release workflow: it needs GITHUB_REPOSITORY and GH_TOKEN"
}

ci_passed() {
  need_github
  local sha count
  sha=$(git rev-parse HEAD)
  count=$(gh api "repos/$GITHUB_REPOSITORY/actions/workflows/ci.yml/runs?head_sha=$sha&status=success&per_page=1" --jq .total_count)
  [ "$count" -gt 0 ] || die "the workflow ci has no successful run on $sha. Release a commit of main whose checks passed."
  echo "release: the workflow ci passed on $sha"
}

# The draft release of a tag, as JSON, or nothing.
find_draft() {
  gh api --paginate "repos/$GITHUB_REPOSITORY/releases?per_page=100" \
    --jq ".[] | select(.draft and .tag_name == \"$1\") | {id, html_url, tag_name, target_commitish}"
}

draft() {
  need_github
  local version component sha prerelease latest id old url file
  version=$(plan_value version "$@")
  component=$(plan_value component "$@")
  prerelease=$(plan_value prerelease "$@")
  sha=$(git rev-parse HEAD)
  latest=true
  [ "$prerelease" = false ] || latest=false
  # A run again replaces the draft of the run before.
  for old in $(find_draft "$version" | jq -r .id); do
    gh api -X DELETE "repos/$GITHUB_REPOSITORY/releases/$old" >/dev/null
  done
  pkkit release notes "$@" --out "$work/body.md"
  id=$(gh api -X POST "repos/$GITHUB_REPOSITORY/releases" \
    -f tag_name="$version" -f target_commitish="$sha" -f name="$component $version" \
    -F draft=true -F prerelease="$prerelease" -f make_latest="$latest" -F body=@"$work/body.md" --jq .id)
  for file in dist/*; do
    [ -f "$file" ] || continue
    gh api -X POST "https://uploads.github.com/repos/$GITHUB_REPOSITORY/releases/$id/assets?name=$(basename "$file")" \
      -H 'Content-Type: application/octet-stream' --input "$file" --jq .name >/dev/null
  done
  url=$(gh api "repos/$GITHUB_REPOSITORY/releases/$id" --jq .html_url)
  echo "release-id=$id"
  echo "url=$url"
}

# sign <file>: an OpenPGP signature <file>.asc by the release subkey.
sign() {
  [ -n "${PK_RELEASE_SIGNING_KEY:-}" ] || die "the secret PK_RELEASE_SIGNING_KEY of the environment release is empty"
  local home user=()
  home=$(mktemp -d)
  chmod 700 "$home"
  export GNUPGHOME=$home
  printf '%s\n' "$PK_RELEASE_SIGNING_KEY" | gpg --batch --quiet --import
  [ -z "${PK_RELEASE_SIGNING_FINGERPRINT:-}" ] || user=(--local-user "$PK_RELEASE_SIGNING_FINGERPRINT!")
  printf '%s' "${PK_RELEASE_SIGNING_PASSPHRASE:-}" |
    gpg --batch --yes --pinentry-mode loopback --passphrase-fd 0 "${user[@]}" --armor --detach-sign --output "$1.asc" "$1"
  gpg --batch --verify "$1.asc" "$1"
  rm -rf "$home"
  unset GNUPGHOME
}

publish() {
  need_github
  local version sha id release name asset checksums immutable latest
  version=$(plan_value version "$@")
  checksums=dist/$(plan_value prefix "$@")_checksums.txt
  sha=$(git rev-parse HEAD)
  id=${PK_RELEASE_ID:?the id of the draft release}
  release=$(gh api "repos/$GITHUB_REPOSITORY/releases/$id")
  [ "$(jq -r .draft <<<"$release")" = true ] || die "the release $id is not a draft"
  [ "$(jq -r .tag_name <<<"$release")" = "$version" ] || die "the draft $id is not the draft of $version"
  [ "$(jq -r .target_commitish <<<"$release")" = "$sha" ] || die "the draft $id is not at the commit $sha"
  if gh api "repos/$GITHUB_REPOSITORY/git/ref/tags/$version" >/dev/null 2>&1; then
    die "the tag $version exists"
  fi
  # The files of the draft are the files of this run, byte for byte.
  mkdir -p "$work/draft"
  while IFS=$'\t' read -r asset name; do
    gh api -H 'Accept: application/octet-stream' "repos/$GITHUB_REPOSITORY/releases/assets/$asset" >"$work/draft/$name"
  done < <(jq -r '.assets[] | [.id, .name] | @tsv' <<<"$release")
  diff <(cd dist && find . -maxdepth 1 -type f | sort) <(cd "$work/draft" && find . -maxdepth 1 -type f | sort) ||
    die "the draft has other files than the run"
  for name in dist/*; do
    cmp -s "$name" "$work/draft/$(basename "$name")" || die "$(basename "$name") of the draft is not the file of the run"
  done
  (cd dist && sha256sum --check --strict --quiet "$(basename "$checksums")")
  sign "$checksums"
  gh api -X POST "https://uploads.github.com/repos/$GITHUB_REPOSITORY/releases/$id/assets?name=$(basename "$checksums").asc" \
    -H 'Content-Type: application/pgp-signature' --input "$checksums.asc" --jq .name >/dev/null
  latest=$(jq -r 'if .prerelease then "false" else "true" end' <<<"$release")
  gh api -X PATCH "repos/$GITHUB_REPOSITORY/releases/$id" -F draft=false -f make_latest="$latest" >/dev/null
  release=$(gh api "repos/$GITHUB_REPOSITORY/releases/$id")
  echo "url=$(jq -r .html_url <<<"$release")"
  immutable=$(jq -r '.immutable // false' <<<"$release")
  [ "$immutable" = true ] || die "the release $version is published, but it is not immutable. Turn on immutable releases for the organization, then release a new version."
}

step=${1:-}
[ $# -eq 0 ] || shift
case "$step" in
  snapshot) snapshot "$@" ;;
  plan) pkkit release plan "$@" ;;
  build) build "$@" ;;
  index) index "$@" ;;
  ci-passed) ci_passed ;;
  draft) draft "$@" ;;
  publish) publish "$@" ;;
  lint-notes) pkkit release lint-notes "$@" ;;
  pk-kit) pkkit "$@" ;;
  *) die "usage: release.sh snapshot [<version>] | plan | build | index | ci-passed | draft | publish | lint-notes | pk-kit [flags]" ;;
esac
