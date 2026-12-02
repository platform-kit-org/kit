package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/platform-kit-org/kit/release"
)

func write(t *testing.T, file, text string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
	require.NoError(t, os.WriteFile(file, []byte(text), 0o644))
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

const notes = `---
title: kit v0.1.0
description: The shared parts at a version.
slug: project/releases/v0.1.0
---

kit holds the parts that all components share.

## What you get

- The release workflow.

All changes: [v0.1.0](https://github.com/platform-kit-org/kit/commits/v0.1.0)
`

// repo makes a repository of a component without programs, with the notes
// of v0.1.0.
func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	write(t, filepath.Join(dir, "docs", "site.yaml"), "name: kit\nurl: https://kit.platform-kit.org\nrepo: platform-kit-org/kit\n")
	write(t, filepath.Join(dir, release.NotesDir, "v0.1.0.md"), notes)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "first")
	return dir
}

func pkkit(t *testing.T, args ...string) (string, error) {
	t.Helper()
	t.Setenv("GITHUB_REPOSITORY", "")
	var out, errOut bytes.Buffer
	err := run(args, &out, &errOut)
	return out.String() + errOut.String(), err
}

func TestPlan(t *testing.T) {
	dir := repo(t)
	out, err := pkkit(t, "release", "plan", "--dir", dir)
	require.NoError(t, err, out)
	for _, line := range []string{"component=kit", "repository=platform-kit-org/kit", "version=v0.1.0", "number=0.1.0", "prerelease=false", "first=true", "previous=", "style=B", "programs=false", "snapshot=false", "prefix=kit_0.1.0", "notes=docs/src/content/docs/project/releases/v0.1.0.md"} {
		assert.Contains(t, strings.Split(out, "\n"), line)
	}

	git(t, dir, "tag", "v0.1.0")
	_, err = pkkit(t, "release", "plan", "--dir", dir)
	require.Error(t, err, "no new notes file after the tag")
	_, err = pkkit(t, "release", "plan", "--dir", dir, "--version", "v0.1.0")
	require.ErrorContains(t, err, "the tag v0.1.0 exists")
	out, err = pkkit(t, "release", "plan", "--dir", dir, "--snapshot")
	require.NoError(t, err, out)
	assert.Contains(t, out, "version=v0.0.0-snapshot")
}

func TestPlanRefusesNotesThatBreakTheRules(t *testing.T) {
	dir := repo(t)
	write(t, filepath.Join(dir, release.NotesDir, "v0.1.0.md"), strings.Replace(notes, "kit holds", "This important release: kit holds", 1))
	_, err := pkkit(t, "release", "plan", "--dir", dir)
	require.ErrorContains(t, err, `the word "important"`)
	out, err := pkkit(t, "release", "plan", "--dir", dir, "--snapshot")
	require.NoError(t, err, "a snapshot only warns")
	assert.Contains(t, out, "warning:")
	_, err = pkkit(t, "release", "lint-notes", "--dir", dir)
	require.ErrorContains(t, err, `the word "important"`)
}

func TestNotesIndexAndValidate(t *testing.T) {
	dir := repo(t)
	out, err := pkkit(t, "release", "notes", "--dir", dir)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out, "kit holds"), "the body has no front matter: %q", out)

	require.NoError(t, os.MkdirAll(filepath.Join(dir, "dist"), 0o755))
	out, err = pkkit(t, "release", "index", "--dir", dir, "--kit", strings.Repeat("a", 40), "--run", "https://github.com/platform-kit-org/kit/actions/runs/1", "--go", "go1.27.4")
	require.NoError(t, err, out)
	index := filepath.Join(dir, "dist", "kit_0.1.0_release.json")
	assert.Contains(t, out, index)
	data, err := os.ReadFile(index)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"go": ""`, "a release without programs has no Go release")
	assert.FileExists(t, filepath.Join(dir, "dist", "kit_0.1.0_checksums.txt"))

	out, err = pkkit(t, "release", "validate", index)
	require.NoError(t, err, out)
	write(t, filepath.Join(dir, "packaging.yaml"), "requires:\n  - name: Bad\n")
	_, err = pkkit(t, "release", "validate", filepath.Join(dir, "packaging.yaml"))
	require.Error(t, err)
}

func TestSourceAndCheckOfAComponentWithPrograms(t *testing.T) {
	dir := repo(t)
	write(t, filepath.Join(dir, ".goreleaser.yaml"), "version: 2\n")
	write(t, filepath.Join(dir, "go.mod"), "module github.com/platform-kit-org/kit\n\ngo 1.26\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "programs")
	out, err := pkkit(t, "release", "source", "--dir", dir)
	require.NoError(t, err, out)
	assert.FileExists(t, filepath.Join(dir, "dist", "kit_0.1.0_source.tar.gz"))
	_, err = pkkit(t, "release", "check", "--dir", dir)
	require.ErrorContains(t, err, "kit_0.1.0_linux_amd64.tar.gz")
	_, err = pkkit(t, "release", "index", "--dir", dir, "--kit", strings.Repeat("a", 40), "--run", "https://github.com/platform-kit-org/kit/actions/runs/1")
	require.ErrorContains(t, err, "--go", "release.json of a component with programs names the Go release")
	_, err = pkkit(t, "release", "index", "--dir", dir, "--kit", strings.Repeat("a", 40), "--go", "go1.27.4")
	require.Error(t, err, "release.json needs the archives of a component with programs")
}

// A job of one repository can make a snapshot of a checkout of another
// repository. The plan then names the repository of docs/site.yaml.
func TestPlanTakesTheRepositoryOfTheSiteFile(t *testing.T) {
	dir := repo(t)
	t.Setenv("GITHUB_REPOSITORY", "platform-kit-org/site")
	var out bytes.Buffer
	require.NoError(t, run([]string{"release", "plan", "--dir", dir, "--snapshot"}, &out, &out), out.String())
	assert.Contains(t, strings.Split(out.String(), "\n"), "repository=platform-kit-org/kit")

	out.Reset()
	err := run([]string{"release", "plan", "--dir", dir}, &out, &out)
	require.ErrorContains(t, err, "platform-kit-org/site", "a release runs in the repository of docs/site.yaml")
}

func TestPRText(t *testing.T) {
	body := filepath.Join(t.TempDir(), "body.md")
	write(t, body, "The check runs on each pull request.\n\n## Effect for users\n\nNone.\n")
	out, err := pkkit(t, "pr-text", "--title", "ci: check the pull request texts", "--body-file", body)
	require.NoError(t, err, out)
	t.Setenv("PR_TITLE", "Fix the check.")
	t.Setenv("PR_BODY", "- [ ] done")
	out, err = pkkit(t, "pr-text")
	require.Error(t, err)
	assert.Contains(t, out, "checkbox list")
	assert.Contains(t, out, "not a Conventional Commit")
}
