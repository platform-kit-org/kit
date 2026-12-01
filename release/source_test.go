package release

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=test", "-c", "user.email=test@example.org", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE=2026-12-01T10:00:00Z", "GIT_AUTHOR_DATE=2026-12-01T10:00:00Z")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return string(bytes.TrimSpace(out))
}

func entries(t *testing.T, file string) map[string]*tar.Header {
	t.Helper()
	f, err := os.Open(file)
	require.NoError(t, err)
	defer f.Close()
	gz, err := gzip.NewReader(f)
	require.NoError(t, err)
	tr := tar.NewReader(gz)
	out := map[string]*tar.Header{}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out
		}
		require.NoError(t, err)
		out[h.Name] = h
	}
}

// The source archive holds the commit and the vendored modules, and it is
// the same file each time.
func TestSourceArchive(t *testing.T) {
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	write(t, filepath.Join(dir, "go.mod"), "module example.org/app\n\ngo 1.26\n\nrequire example.org/dep v0.0.0\n\nreplace example.org/dep => ./dep\n")
	write(t, filepath.Join(dir, "main.go"), "package main\n\nimport \"example.org/dep\"\n\nfunc main() { dep.Hello() }\n")
	write(t, filepath.Join(dir, "dep", "go.mod"), "module example.org/dep\n\ngo 1.26\n")
	write(t, filepath.Join(dir, "dep", "dep.go"), "package dep\n\nfunc Hello() {}\n")
	write(t, filepath.Join(dir, "run.sh"), "#!/bin/sh\n")
	require.NoError(t, os.Chmod(filepath.Join(dir, "run.sh"), 0o755))
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "first")
	head := git(t, dir, "rev-parse", "HEAD")
	write(t, filepath.Join(dir, "untracked.txt"), "not in the commit")

	a, b := filepath.Join(t.TempDir(), "a.tar.gz"), filepath.Join(t.TempDir(), "b.tar.gz")
	require.NoError(t, SourceArchive(dir, head, "app-0.1.0", a))
	require.NoError(t, SourceArchive(dir, head, "app-0.1.0", b))
	da, err := os.ReadFile(a)
	require.NoError(t, err)
	db, err := os.ReadFile(b)
	require.NoError(t, err)
	assert.Equal(t, da, db, "two archives of one commit are the same")

	got := entries(t, a)
	for _, name := range []string{"app-0.1.0/", "app-0.1.0/go.mod", "app-0.1.0/main.go", "app-0.1.0/vendor/modules.txt", "app-0.1.0/vendor/example.org/dep/dep.go"} {
		assert.Contains(t, got, name)
	}
	assert.NotContains(t, got, "app-0.1.0/untracked.txt")
	assert.Equal(t, int64(0o755), got["app-0.1.0/run.sh"].Mode)
	assert.Equal(t, int64(0o644), got["app-0.1.0/main.go"].Mode)
	assert.Equal(t, "2026-12-01T10:00:00Z", got["app-0.1.0/main.go"].ModTime.UTC().Format("2006-01-02T15:04:05Z"))
}
