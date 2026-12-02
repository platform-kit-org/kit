#!/usr/bin/env bash
# Tests of the harness (mise run harness:test). Each case runs sync.sh on a
# scratch repository, and says what it expects.
set -euo pipefail

harness=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failed=0
ref=0123456789abcdef0123456789abcdef01234567

# new <name>: a scratch repository with the template, at the test commit of kit.
new() {
  mkdir -p "$tmp/$1"
  cd "$tmp/$1"
  git init -q .
  "$harness/sync.sh" init pk-test >/dev/null
  grep -qE '^[0-9a-f]{40}$' kit.ref || { echo "FAIL  init wrote no commit into kit.ref"; failed=1; }
  echo "$ref" >kit.ref
  git add -A
}

# passes <what>: check must succeed.
passes() {
  git add -A
  if out=$("$harness/sync.sh" check 2>&1); then
    echo "ok    $1"
  else
    echo "FAIL  $1: check failed:"
    echo "$out" | sed 's/^/        /'
    failed=1
  fi
}

# finds <what> <text>: check must fail with <text> in its output.
finds() {
  git add -A
  if out=$("$harness/sync.sh" check 2>&1); then
    echo "FAIL  $1: check passed"
    failed=1
  elif ! grep -qF -- "$2" <<<"$out"; then
    echo "FAIL  $1: no '$2' in:"
    echo "$out" | sed 's/^/        /'
    failed=1
  else
    echo "ok    $1"
  fi
}

new plain
passes "a new repository from the template is correct"
[ ! -e .golangci.yml ] || { echo "FAIL  a repository without go.mod got the Go files"; failed=1; }

echo "# changed" >>.claude/hooks/format-go.sh
finds "a changed common file" ".claude/hooks/format-go.sh is not the file of kit"
"$harness/sync.sh" sync
passes "sync restores a changed common file"

sed -i 's/^## Writing$/## Writing rules/' AGENTS.md
finds "a changed block" "AGENTS.md: the block kit:agents is not the text of kit"
"$harness/sync.sh" sync
passes "sync restores a changed block"
grep -q '^## Rules of this repository$' AGENTS.md || { echo "FAIL  sync changed the text outside the block"; failed=1; }

sed -i '/kit:begin commits/d' CONTRIBUTING.md
finds "a file without its block" "CONTRIBUTING.md has no block kit:commits"

new go
printf 'module github.com/platform-kit-org/test\n\ngo 1.26\n' >go.mod
"$harness/sync.sh" sync
[ -f .golangci.yml ] || { echo "FAIL  a repository with go.mod did not get .golangci.yml"; failed=1; }
passes "a repository with a Go module"
rm go.mod
"$harness/sync.sh" sync
[ ! -e .golangci.yml ] || { echo "FAIL  sync left .golangci.yml after go.mod went away"; failed=1; }
passes "sync removes the files of a part that went away"

new nested
mkdir -p tool && printf 'module github.com/platform-kit-org/test/tool\n' >tool/go.mod
finds "a Go module below the root" "tool/go.mod: a Go module is at the repository root"

new path
printf 'module github.com/someone/test\n' >go.mod
"$harness/sync.sh" sync
finds "a module path of another owner" "the module path is github.com/platform-kit-org/<repository>"

new pins
printf 'module github.com/platform-kit-org/test\n\nrequire github.com/platform-kit-org/kit v0.0.0-20261130120000-aaaaaaaaaaaa\n' >go.mod
"$harness/sync.sh" sync
finds "go.mod at another commit of kit" "go.mod: github.com/platform-kit-org/kit is at"
printf 'module github.com/platform-kit-org/test\n\nrequire github.com/platform-kit-org/kit v0.0.0-20261130120000-%s\n' "${ref:0:12}" >go.mod
passes "go.mod at the commit of kit.ref"
printf '      - uses: platform-kit-org/kit/.github/actions/setup@%s\n' "$(printf 'b%.0s' {1..40})" >>.github/workflows/ci.yml
finds "a workflow at another commit of kit" ".github/workflows/ci.yml"

# A tag of kit: go get writes v0.1.0, not a pseudo-version, when the commit of
# kit.ref has a tag. A local repository stands for platform-kit-org/kit.
new tags
remote=$tmp/kit-remote
git init -q "$remote"
git -C "$remote" -c user.name=t -c user.email=t@example.org commit -q --allow-empty -m first
git -C "$remote" tag v0.1.0
git -C "$remote" -c user.name=t -c user.email=t@example.org commit -q --allow-empty -m second
git -C "$remote" -c user.name=t -c user.email=t@example.org tag -a -m "kit v0.2.0" v0.2.0
first=$(git -C "$remote" rev-parse v0.1.0)
second=$(git -C "$remote" rev-parse 'v0.2.0^{commit}')
export PK_KIT_REMOTE=$remote
echo "$first" >kit.ref
printf 'module github.com/platform-kit-org/test\n\nrequire github.com/platform-kit-org/kit v0.1.0\n' >go.mod
"$harness/sync.sh" sync
passes "go.mod at a tag of the commit of kit.ref"
echo "$second" >kit.ref
finds "go.mod at a tag of another commit" "go.mod: github.com/platform-kit-org/kit is at v0.1.0, not at the commit of kit.ref"
printf 'module github.com/platform-kit-org/test\n\nrequire github.com/platform-kit-org/kit v0.2.0\n' >go.mod
passes "go.mod at an annotated tag of the commit of kit.ref"
printf 'module github.com/platform-kit-org/test\n\nrequire github.com/platform-kit-org/kit v0.3.0\n' >go.mod
finds "go.mod at a tag that does not exist" "is at v0.3.0, not at the commit of kit.ref"
unset PK_KIT_REMOTE

# A repository with a release workflow names its contract surfaces.
new surfaces
mkdir -p .github/workflows contract
printf '# A caller has these lines:\n#   uses: platform-kit-org/kit/.github/workflows/release.yml@%s\n' "$ref" >.github/workflows/release.yml
passes "a comment that names the release workflow"
printf 'jobs:\n  release:\n    uses: platform-kit-org/kit/.github/workflows/release.yml@%s\n' "$ref" >.github/workflows/release.yml
printf 'kind: CustomResourceDefinition\n' >contract/host.yaml
finds "a release workflow without .claude/release-surfaces" ".claude/release-surfaces is missing"
printf '# The contract surfaces.\nCRDs: contract/*.yaml\nCommand tree: $ go run ./cmd/pk-test __docs\n' >.claude/release-surfaces
passes "a release workflow with .claude/release-surfaces"
printf 'CRDs: contract/*.yaml\nCRDs: contract/*.yml\n' >.claude/release-surfaces
finds "a name two times" "the name 'CRDs' is there two times"
printf 'CRDs: contract/*.json\n' >.claude/release-surfaces
finds "a glob that matches no file" "no file of the repository matches 'contract/*.json'"
printf 'contract/*.yaml\n' >.claude/release-surfaces
finds "a line without a name" "is not '<name>: <glob>...'"

new docs
mkdir -p docs
finds "a site without its files" "docs/site.yaml is missing"

new missing
rm SECURITY.md
finds "a missing common document" "SECURITY.md is missing"

# The hook that refuses an edit of a common or a generated file.
new hook
printf 'message: run the generator.
out/*.json
' >.claude/generated-files
# refuses <what> <path> <text>: the hook must refuse an edit of <path> with <text>.
refuses() {
  if out=$(printf '{"tool_input":{"file_path":"%s"}}' "$PWD/$2" | CLAUDE_PROJECT_DIR=$PWD .claude/hooks/generated-files.sh 2>&1); then
    echo "FAIL  $1: the hook allowed the edit"
    failed=1
  elif ! grep -qF -- "$3" <<<"$out"; then
    echo "FAIL  $1: no '$3' in: $out"
    failed=1
  else
    echo "ok    $1"
  fi
}
if command -v jq >/dev/null; then
  refuses "the hook refuses an edit of a common file" CLAUDE.md "comes from platform-kit-org/kit"
  refuses "the hook refuses an edit of a generated file" out/a.json "is generated: run the generator."
  if printf '{"tool_input":{"file_path":"%s"}}' "$PWD/README.md" | CLAUDE_PROJECT_DIR=$PWD .claude/hooks/generated-files.sh; then
    echo "ok    the hook allows an edit of a file of the repository"
  else
    echo "FAIL  the hook refused an edit of README.md"
    failed=1
  fi
else
  echo "skip  the hook cases need jq"
fi

# strip-pr-footer.sh with a stand-in for gh api: it deletes the footer, keeps
# the rest of the text, and starts the failed check again only when no new run
# starts after the edit.
stub=$tmp/gh-stub
mkdir -p "$stub/bin"
cat >"$stub/bin/gh" <<'GH'
#!/usr/bin/env bash
args="$*"
case "$args" in
  *"-X PATCH repos/o/r/pulls/1 "*) cat >"$GH_STUB/patched"; echo 2026-12-02T10:00:00Z ;;
  *"-X POST repos/o/r/actions/runs/7/rerun-failed-jobs"*) echo rerun >"$GH_STUB/rerun" ;;
  *"repos/o/r/pulls/1 --jq .body"*) cat "$GH_STUB/body" ;;
  *"repos/o/r/pulls/1 --jq .head.sha"*) echo abc ;;
  *"repos/o/r/actions/runs?head_sha=abc&"*) cat "$GH_STUB/run" ;;
  *) echo "gh stand-in: unexpected call: $args" >&2; exit 1 ;;
esac
GH
chmod +x "$stub/bin/gh"
strip() { GH_STUB=$stub PK_WAIT=0 PATH="$stub/bin:$PATH" "$harness/strip-pr-footer.sh" o/r/1; }
printf 'Text.\n\n- item\n\n---\n_Generated by [Claude Code](https://claude.ai/code)_\n' >"$stub/body"
echo "7 2026-12-02T09:00:00Z failure" >"$stub/run"
if out=$(strip 2>&1) && [ "$(cat "$stub/patched")" = "$(printf 'Text.\n\n- item')" ] && [ -f "$stub/rerun" ]; then
  echo "ok    strip-pr-footer deletes the footer and starts the failed check again"
else
  echo "FAIL  strip-pr-footer with an old failed check: $out"
  failed=1
fi
rm -f "$stub/patched" "$stub/rerun"
echo "8 2026-12-02T10:00:03Z in_progress" >"$stub/run"
if out=$(strip 2>&1) && [ -f "$stub/patched" ] && [ ! -f "$stub/rerun" ] && grep -q "runs again" <<<"$out"; then
  echo "ok    strip-pr-footer leaves a new run of the check alone"
else
  echo "FAIL  strip-pr-footer with a new run of the check: $out"
  failed=1
fi
rm -f "$stub/patched"
printf 'Text.\n' >"$stub/body"
if out=$(strip 2>&1) && [ ! -f "$stub/patched" ] && grep -q "no footer" <<<"$out"; then
  echo "ok    strip-pr-footer leaves a text without the footer alone"
else
  echo "FAIL  strip-pr-footer with no footer: $out"
  failed=1
fi

if [ "$failed" -ne 0 ]; then
  echo "harness:test: failed" >&2
  exit 1
fi
echo "harness:test: all cases passed"
