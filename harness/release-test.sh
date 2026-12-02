#!/usr/bin/env bash
# The test of the release steps (mise run release:test): a snapshot of a
# component with a program, built with harness/goreleaser.example.yaml, and a
# snapshot of a component with notes only. It needs the tools of the build
# (GoReleaser, syft, govulncheck), so it is not a part of harness:test.
set -euo pipefail

harness=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failed=0
fail() {
  echo "FAIL  $*"
  failed=1
}
ok() { echo "ok    $*"; }

export GOTOOLCHAIN=local

git_c() { git -c user.name=test -c user.email=test@example.org -c commit.gpgsign=false "$@"; }

# A component with one program, its notes of v0.1.0 and packaging.yaml.
mkdir -p "$tmp/example/cmd/pk-example" "$tmp/example/docs/src/content/docs/project/releases"
cd "$tmp/example"
git init -q .
cp "$harness/common/LICENSE" LICENSE
printf '# pk-example\n' >README.md
printf 'name: pk-example\nurl: https://example.platform-kit.org\nrepo: platform-kit-org/example\n' >docs/site.yaml
printf 'module github.com/platform-kit-org/example\n\ngo 1.26\n' >go.mod
cat >cmd/pk-example/main.go <<'GO'
package main

import "fmt"

var version, commit = "dev", ""

func main() { fmt.Println("pk-example", version, commit) }
GO
sed 's/pk-example/pk-example/g' "$harness/goreleaser.example.yaml" >.goreleaser.yaml
printf 'recommends:\n  - name: qemu-system\n    version: ">= 8.2"\n' >packaging.yaml
cat >docs/src/content/docs/project/releases/v0.1.0.md <<'MD'
---
title: "pk-example v0.1.0: one program"
description: The first release of the example.
slug: project/releases/v0.1.0
---

pk-example prints its version.

## What you get

- One program, `pk-example`.

All changes: [v0.1.0](https://github.com/platform-kit-org/example/commits/v0.1.0)
MD
printf 'dist/\n' >.gitignore
git add -A
git_c commit -q -m "feat: first"
# GoReleaser needs the remote origin. A bare repository stands for GitHub.
git init -q --bare "$tmp/example.git"
git remote add origin "$tmp/example.git"
git push -q origin HEAD 2>/dev/null
mkdir -p "$tmp/home"

if out=$("$harness/release.sh" snapshot 2>&1); then
  ok "a snapshot of a component with a program"
else
  fail "the snapshot failed:"
  echo "$out" | sed 's/^/        /'
  exit 1
fi
p=pk-example_0.1.0
for f in ${p}_linux_amd64.tar.gz ${p}_linux_arm64.tar.gz ${p}_linux_amd64.spdx.json ${p}_linux_amd64.cdx.json \
  ${p}_linux_arm64.spdx.json ${p}_linux_arm64.cdx.json ${p}_source.tar.gz ${p}.openvex.json ${p}_release.json ${p}_checksums.txt; do
  [ -f "dist/$f" ] || fail "the snapshot has no $f"
done
(cd dist && sha256sum --check --strict --quiet ${p}_checksums.txt) && ok "checksums.txt is correct" || fail "checksums.txt is not correct"
[ "$(grep -c . dist/${p}_checksums.txt)" = 9 ] || fail "checksums.txt has not 9 files: $(cat dist/${p}_checksums.txt)"
tar -tzf dist/${p}_linux_arm64.tar.gz | sort | tr '\n' ' ' | grep -qx 'CHANGELOG.md LICENSE README.md pk-example ' &&
  ok "an archive has the program, the license, the readme and the notes" || fail "the archive has: $(tar -tzf dist/${p}_linux_arm64.tar.gz | tr '\n' ' ')"
tar -xzOf dist/${p}_linux_amd64.tar.gz CHANGELOG.md | grep -q '^pk-example prints its version.$' || fail "CHANGELOG.md is not the body of the notes"
tar -tzf dist/${p}_source.tar.gz | grep -qx 'pk-example-0.1.0/cmd/pk-example/main.go' && ok "the source archive has the source" || fail "the source archive has no cmd/pk-example/main.go"
jq -e '.version == "v0.1.0" and .first and .build.snapshot and .package.recommends[0].name == "qemu-system" and (.assets | length) == 13' dist/${p}_release.json >/dev/null &&
  ok "release.json has the facts of the release" || fail "release.json: $(jq -c '{version, first, build, package, n: (.assets | length)}' dist/${p}_release.json)"
jq -e '(.["@context"] | startswith("https://openvex.dev/")) and .author == "https://github.com/platform-kit-org/example"' dist/${p}.openvex.json >/dev/null && ok "the OpenVEX file is an OpenVEX document" || fail "the OpenVEX file is not OpenVEX"
jq -e '.spdxVersion' dist/${p}_linux_amd64.spdx.json >/dev/null && jq -e '.bomFormat == "CycloneDX"' dist/${p}_linux_amd64.cdx.json >/dev/null &&
  ok "the SBOMs are SPDX and CycloneDX" || fail "an SBOM has the wrong format"
"$harness/release.sh" pk-kit release validate dist/${p}_release.json packaging.yaml >/dev/null && ok "release.json and packaging.yaml match the schemas" || fail "validate"
# The evidence job gives index the flags --run and --image. release.json
# still names the Go release of the build.
PK_KIT_REF=$(git -C "$harness" rev-parse HEAD) "$harness/release.sh" index --snapshot --version v0.1.0 \
  --run https://github.com/platform-kit-org/example/actions/runs/1 >/dev/null &&
  jq -e '(.build.go | startswith("go")) and .build.run != ""' dist/${p}_release.json >/dev/null &&
  ok "index with --run names the Go release" || fail "index with --run: $(jq -c .build dist/${p}_release.json)"

# The same commit gives the same files, except release.json (its date) and the
# OpenVEX file (its time), and so checksums.txt.
mkdir -p "$tmp/first" && cp dist/${p}_* "$tmp/first/"
"$harness/release.sh" snapshot >/dev/null 2>&1 || fail "the second snapshot failed"
for f in ${p}_linux_amd64.tar.gz ${p}_linux_arm64.tar.gz ${p}_source.tar.gz; do
  cmp -s "dist/$f" "$tmp/first/$f" || fail "$f is not the same in a second build"
done
[ "$failed" -ne 0 ] || ok "a second build of the commit gives the same archives"

# A component with notes and no program.
mkdir -p "$tmp/notes/docs/src/content/docs/project/releases"
cd "$tmp/notes"
git init -q .
printf 'name: pk-notes\nrepo: platform-kit-org/notes\n' >docs/site.yaml
sed 's/pk-example/pk-notes/g; s|platform-kit-org/example|platform-kit-org/notes|' "$tmp/example/docs/src/content/docs/project/releases/v0.1.0.md" >docs/src/content/docs/project/releases/v0.1.0.md
git add -A
git_c commit -q -m "docs: notes"
if "$harness/release.sh" snapshot >/dev/null 2>&1 && [ "$(find dist -type f | wc -l)" = 2 ]; then
  ok "a snapshot of a component with notes only has release.json and checksums.txt"
else
  fail "a snapshot of a component with notes only: $(find dist -type f 2>/dev/null | tr '\n' ' ')"
fi

if [ "$failed" -ne 0 ]; then
  echo "release:test: failed" >&2
  exit 1
fi
echo "release:test: all cases passed"
