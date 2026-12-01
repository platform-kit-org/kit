# shellcheck shell=bash
# The structure that each repository of platform-kit follows. sync.sh check
# reads this file; it uses err and is_kit from there.
#
# Each repository has the common files. The other parts are optional, and a
# part that is there has a fixed place:
#   Go module       go.mod, cmd/, internal/ and the public packages at the root
#   site            docs/ (Astro, Starlight and the docs system of kit)
#   operator        api/, config/, spec/, test/, hack/ at the root (needs a Go module)
#   another part    one folder at the root with the name of the part

for f in README.md LICENSE CONTRIBUTING.md SECURITY.md AGENTS.md CLAUDE.md mise.toml .gitignore .github/workflows/ci.yml .github/dependabot.yml; do
  [ -f "$f" ] || err "$f is missing. Each repository has it."
done

# One Go module, at the root.
while IFS= read -r mod; do
  [ "$mod" = go.mod ] || err "$mod: a Go module is at the repository root, and a repository has one module."
done < <(git ls-files 'go.mod' '*/go.mod')
if [ -f go.mod ]; then
  module=$(awk '$1 == "module" { print $2; exit }' go.mod)
  [[ $module =~ ^github\.com/platform-kit-org/[a-z0-9-]+$ ]] || err "go.mod: the module path is github.com/platform-kit-org/<repository>, not $module."
else
  for d in cmd internal api config; do
    [ ! -d "$d" ] || err "$d/ is part of a Go module, but the repository has no go.mod."
  done
fi
if [ -d api ]; then
  for d in cmd config; do
    [ -d "$d" ] || err "$d/ is missing. An operator (api/) has it."
  done
fi

# A site is in docs/, with the docs system.
if [ -d docs ]; then
  for f in docs/site.yaml docs/astro.config.mjs docs/package.json docs/package-lock.json docs/src/content.config.ts .github/workflows/docs.yml; do
    [ -f "$f" ] || err "$f is missing. A repository with a site (docs/) has it."
  done
  [ -d docs/src/content/docs ] || err "docs/src/content/docs is missing. The pages of the site are there."
fi

# kit_tag_commit <tag>: the commit of a tag of kit. PK_KIT_REMOTE names
# another clone of kit, for example a mirror.
kit_tag_commit() {
  local out peeled direct
  out=$(git ls-remote "${PK_KIT_REMOTE:-https://github.com/platform-kit-org/kit}" "refs/tags/$1" "refs/tags/$1^{}" 2>&1) || {
    echo "git ls-remote: $out"
    return 1
  }
  # The commit of an annotated tag is on the line that ends with ^{}.
  peeled=$(awk -v r="refs/tags/$1^{}" '$2 == r { print $1 }' <<<"$out")
  direct=$(awk -v r="refs/tags/$1" '$2 == r { print $1 }' <<<"$out")
  echo "${peeled:-$direct}"
}

# One commit of kit for all that the repository takes from it.
if ! is_kit; then
  if [ ! -f kit.ref ]; then
    err "kit.ref is missing. It holds the commit of platform-kit-org/kit."
  else
    ref=$(grep -v '^#' kit.ref | head -n 1 | tr -d '[:space:]')
    [[ $ref =~ ^[0-9a-f]{40}$ ]] || err "kit.ref must hold a full commit id (40 hex digits)."
    hint="Run mise run kit:update $ref."
    if [ -f go.mod ]; then
      version=$(awk '$1 == "github.com/platform-kit-org/kit" { print $2 } $2 == "github.com/platform-kit-org/kit" { print $3 }' go.mod | head -n 1)
      case "$version" in
        '' | *-"${ref:0:12}") ;;
        *)
          # A tag of kit: go get writes the tag when the commit has one.
          tagged=
          if [[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] && [[ ! $version =~ [0-9]{14}-[0-9a-f]{12}$ ]]; then
            if ! tagged=$(kit_tag_commit "$version"); then
              err "go.mod: github.com/platform-kit-org/kit is at $version, and the commit of this tag is not known ($tagged)."
              tagged=$ref
            fi
          fi
          [ "$tagged" = "$ref" ] || err "go.mod: github.com/platform-kit-org/kit is at $version, not at the commit of kit.ref. $hint"
          ;;
      esac
    fi
    if [ -f docs/package.json ]; then
      dep=$(grep -o '"@platform-kit/docs": *"[^"]*"' docs/package.json || true)
      case "$dep" in
        '' | *"$ref"*) ;;
        *) err "docs/package.json: @platform-kit/docs is not at the commit of kit.ref. $hint" ;;
      esac
    fi
    while IFS= read -r use; do
      err "${use%%:*}: a workflow or an action of kit is not at the commit of kit.ref. $hint"
    done < <(grep -rnE 'platform-kit-org/kit/[^@ ]*@' .github 2>/dev/null | grep -v "@$ref" || true)
  fi
fi

# A repository that calls the release workflow names its contract surfaces in
# .claude/release-surfaces. The release skill compares each one between the
# last tag and the commit of the release. One surface on each line:
#   <name>: <glob> [<glob>...]   files of the repository; each glob matches a file
#   <name>: $ <command>          the output of a command
# A comment that names the workflow is not a caller.
if grep -qsE '^[^#]*uses: *(platform-kit-org/kit/|\./)\.github/workflows/release\.yml' .github/workflows/*.yml .github/workflows/*.yaml; then
  [ -f .claude/release-surfaces ] || err ".claude/release-surfaces is missing. A repository with a release workflow names its contract surfaces there (the page reference/release-workflow of kit)."
fi
if [ -f .claude/release-surfaces ]; then
  surfaces=
  n=0
  while IFS= read -r line || [ -n "$line" ]; do
    n=$((n + 1))
    case "$line" in '' | '#'*) continue ;; esac
    if [[ ! $line =~ ^([^:#$][^:]*):\ +(.+)$ ]]; then
      err ".claude/release-surfaces:$n: '$line' is not '<name>: <glob>...' or '<name>: \$ <command>'."
      continue
    fi
    name=${BASH_REMATCH[1]}
    value=${BASH_REMATCH[2]}
    case $'\n'"$surfaces" in *$'\n'"$name"$'\n'*) err ".claude/release-surfaces:$n: the name '$name' is there two times." ;; esac
    surfaces+="$name"$'\n'
    [[ $value == '$ '* ]] && continue
    read -r -a globs <<<"$value"
    for glob in "${globs[@]}"; do
      [ -n "$(git ls-files -- ":(glob)$glob" | head -n 1)" ] || err ".claude/release-surfaces:$n: no file of the repository matches '$glob'."
    done
  done <.claude/release-surfaces
  [ -n "$surfaces" ] || err ".claude/release-surfaces names no surface."
fi
