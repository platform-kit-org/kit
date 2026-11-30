#!/usr/bin/env bash
# The harness of platform-kit: the files that each repository has from
# platform-kit-org/kit, and the structure that each repository follows.
#
#   sync.sh sync             copy the common files into the repository
#   sync.sh check            fail if a common file differs, or the structure does
#   sync.sh update <commit>  take another commit of kit, then sync
#   sync.sh init <name>      start a new repository: the template files, then sync
#
# Run it in the root of the repository (the tasks kit:sync, kit:check and
# kit:update do that through .config/mise/kit.sh). The script works on the
# tree of kit that it is in.
#
# Parts. A repository gets the files of each part that it has:
#   common   each repository
#   go       a Go module (go.mod at the root)
#   docs     a documentation site (docs/site.yaml)
# Blocks. harness/blocks/<name>.md is the text between the lines
# "<!-- kit:begin <name> -->" and "<!-- kit:end <name> -->" of a file that the
# repository owns (the table below).
set -euo pipefail

harness=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
mode=${1:-sync}
[ $# -gt 0 ] && shift

# The file that holds each block.
block_file() {
  case "$1" in
    agents) echo AGENTS.md ;;
    commits) echo CONTRIBUTING.md ;;
    *) echo "sync: no file is known for the block $1" >&2; exit 1 ;;
  esac
}

# Is the repository kit itself? Then it has no kit.ref: its harness is its own tree.
is_kit() { [ "$(cd harness 2>/dev/null && pwd -P)" = "$(cd "$harness" && pwd -P)" ]; }

parts() {
  echo common
  [ -f go.mod ] && echo go
  [ -f docs/site.yaml ] && echo docs
  return 0
}

# The paths of the common files of this repository, sorted.
files() {
  local part
  for part in $(parts); do
    (cd "$harness/$part" && find . -type f | sed 's|^\./||')
  done | sort -u
}

# The source of a path: the last part that has it.
source_of() {
  local part found=
  for part in $(parts); do
    [ -f "$harness/$part/$1" ] && found=$harness/$part/$1
  done
  echo "$found"
}

# block <name>: the file with the block replaced by the text of kit, on stdout.
block() {
  local name=$1 file
  file=$(block_file "$1")
  awk -v begin="<!-- kit:begin $name -->" -v end="<!-- kit:end $name -->" -v text="$harness/blocks/$name.md" '
    $0 == begin { print; while ((getline line < text) > 0) print line; skip = 1; found = 1; next }
    $0 == end { skip = 0 }
    !skip { print }
    END { if (!found) exit 3 }
  ' "$file"
}

write_ref() {
  {
    echo "# The commit of platform-kit-org/kit that this repository uses: the common"
    echo "# files, the Go module, the docs system and the workflows. Change it with"
    echo "# mise run kit:update <commit>."
    echo "$1"
  } >kit.ref
}

errors=0
err() {
  echo "kit: $*" >&2
  errors=$((errors + 1))
}

sync() {
  local path src name file tmp
  # A file that an earlier commit of kit gave, and this one does not, goes away.
  if [ -f .claude/kit-files ]; then
    while IFS= read -r path; do
      case "$path" in '' | '#'* | .claude/kit-files) continue ;; esac
      [ -n "$(source_of "$path")" ] || rm -f "$path"
    done <.claude/kit-files
  fi
  for path in $(files); do
    src=$(source_of "$path")
    mkdir -p "$(dirname "$path")"
    cmp -s "$src" "$path" 2>/dev/null || cp -p "$src" "$path"
  done
  mkdir -p .claude
  {
    echo "# The files of this repository that come from platform-kit-org/kit."
    echo "# mise run kit:sync writes this list. Do not change these files here."
    files
    echo .claude/kit-files
  } >.claude/kit-files
  for src in "$harness"/blocks/*.md; do
    name=$(basename "$src" .md)
    file=$(block_file "$name")
    [ -f "$file" ] || { err "$file is missing. It holds the block kit:$name."; continue; }
    tmp=$(mktemp)
    if block "$name" >"$tmp"; then
      cmp -s "$tmp" "$file" || cat "$tmp" >"$file"
    else
      err "$file has no block kit:$name. Add the lines '<!-- kit:begin $name -->' and '<!-- kit:end $name -->' where the common text goes."
    fi
    rm -f "$tmp"
  done
}

check() {
  local path src name file hint="Run mise run kit:sync."
  for path in $(files); do
    src=$(source_of "$path")
    if [ ! -f "$path" ]; then
      err "$path is missing. $hint"
    elif ! cmp -s "$src" "$path"; then
      err "$path is not the file of kit. Change it in kit (harness/), not here. $hint"
    fi
  done
  if [ ! -f .claude/kit-files ]; then
    err ".claude/kit-files is missing. $hint"
  elif ! diff -q <(grep -v '^#' .claude/kit-files) <(files; echo .claude/kit-files) >/dev/null; then
    err ".claude/kit-files is not the list of the common files. $hint"
  fi
  for src in "$harness"/blocks/*.md; do
    name=$(basename "$src" .md)
    file=$(block_file "$name")
    [ -f "$file" ] || continue # the structure check reports the file
    if ! block "$name" >/dev/null; then
      err "$file has no block kit:$name."
    elif ! block "$name" | cmp -s - "$file"; then
      err "$file: the block kit:$name is not the text of kit. $hint"
    fi
  done
  # shellcheck source=structure.sh
  . "$harness/structure.sh"
}

update() {
  local ref=${1:-}
  is_kit && { echo "kit: kit has no kit.ref to update" >&2; exit 1; }
  [[ $ref =~ ^[0-9a-f]{40}$ ]] || { echo "usage: mise run kit:update <commit>   (a full commit id of platform-kit-org/kit)" >&2; exit 1; }
  write_ref "$ref"
  if [ -f go.mod ] && grep -q 'github.com/platform-kit-org/kit ' go.mod; then
    go get "github.com/platform-kit-org/kit@$ref"
    go mod tidy
  fi
  if [ -f docs/package.json ] && grep -q '"@platform-kit/docs"' docs/package.json; then
    (cd docs && npm install --no-audit --no-fund --save-exact "@platform-kit/docs@github:platform-kit-org/kit#$ref")
  fi
  if [ -d .github ]; then
    grep -rlE 'platform-kit-org/kit/[^@ ]*@[0-9a-f]{40}' .github | while IFS= read -r file; do
      sed -i -E "s|(platform-kit-org/kit/[^@ ]*@)[0-9a-f]{40}|\1$ref|g" "$file"
    done
  fi
  # The new commit has its own harness: let it copy its files.
  PK_KIT_DIR='' exec .config/mise/kit.sh sync
}

init() {
  local name=${1:-} path
  [ -n "$name" ] || { echo "usage: sync.sh init <name>   (the name of the component, for example pk-net)" >&2; exit 1; }
  (cd "$harness/template" && find . -type f | sed 's|^\./||') | while IFS= read -r path; do
    [ -e "$path" ] && continue
    mkdir -p "$(dirname "$path")"
    sed "s|@NAME@|$name|g; s|@REPO@|$(basename "$PWD")|g" "$harness/template/$path" >"$path"
  done
  if [ ! -f kit.ref ] && ! is_kit; then
    # The commit of this tree of kit: from git, or from the name of the cache folder.
    ref=$(git -C "$harness" rev-parse HEAD 2>/dev/null || basename "$(dirname "$harness")" | sed 's/^kit-//')
    write_ref "$ref"
  fi
  sync
}

case "$mode" in
  sync) sync ;;
  check) check ;;
  update) update "$@" ;;
  init) init "$@" ;;
  *) echo "usage: sync.sh sync|check|update <commit>|init <name>" >&2; exit 2 ;;
esac
if [ "$errors" -gt 0 ]; then
  echo "kit: $errors problem(s)" >&2
  exit 1
fi
[ "$mode" != check ] || echo "kit: the common files and the structure are correct"
