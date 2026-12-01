package release

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const commit = "4be1c0d0123456789abcdef0123456789abcdef0"

// component writes a repository of a component with programs: the notes of
// v0.2.0, go.mod, packaging.yaml and the files of the build in dist.
func component(t *testing.T) (*Release, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	notes, err := os.ReadFile("testdata/style-a.md")
	require.NoError(t, err)
	write(t, filepath.Join(dir, NotesDir, "v0.2.0.md"), string(notes))
	write(t, filepath.Join(dir, "go.mod"), `module github.com/platform-kit-org/metal

go 1.27

require (
	github.com/platform-kit-org/kit v0.1.0
	github.com/platform-kit-org/lab v0.0.0-20261130155843-8e41d07aaaaa
	github.com/spf13/cobra v1.10.2
)
`)
	write(t, filepath.Join(dir, PackagingFile), "requires:\n  - name: pk-lab\n    version: \">= 0.1.0\"\nrecommends:\n  - name: qemu-system\n")
	p, err := Choose("", []Version{{Minor: 2}}, []string{"v0.1.0"}, false)
	require.NoError(t, err)
	pkg, err := ReadPackaging(filepath.Join(dir, PackagingFile))
	require.NoError(t, err)
	r := &Release{
		Dir: dir, Dist: filepath.Join(dir, "dist"), Component: "pk-metal", Repository: "platform-kit-org/metal",
		SiteURL: "https://metal.platform-kit.org", Plan: p, Commit: commit,
		Date: time.Date(2027, 1, 12, 10, 42, 0, 5, time.UTC), Go: "go1.27.3", Kit: strings.Repeat("3f2a9c1", 6)[:40],
		Run: "https://github.com/platform-kit-org/metal/actions/runs/1/attempts/1", Packaging: pkg,
		Image: &Image{Name: "ghcr.io/platform-kit-org/pk-metal", Digest: "sha256:" + strings.Repeat("9c", 32), Tag: "v0.2.0", Platforms: []string{"linux/amd64", "linux/arm64"}},
	}
	n := r.Names()
	files := map[string]string{n.Source(): "source", n.OpenVEX(): "{}", n.Prefix() + "_install.yaml": "kind: List\n"}
	for _, arch := range Arches {
		files[n.Archive(arch)] = "archive " + arch
		files[n.SPDX(arch)] = "{}"
		files[n.CycloneDX(arch)] = "{}"
	}
	files["artifacts.json"] = "[]"
	for name, text := range files {
		write(t, filepath.Join(r.Dist, name), text)
	}
	return r, files
}

func write(t *testing.T, file, text string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
	require.NoError(t, os.WriteFile(file, []byte(text), 0o644))
}

func TestAssembleWritesTheIndexAndTheChecksums(t *testing.T) {
	r, files := component(t)
	n := r.Names()
	require.NoError(t, CheckPrograms(r.Dist, n))
	idx, err := r.Assemble()
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(r.Dist, n.Index()))
	require.NoError(t, err)
	require.NoError(t, ValidateIndexJSON(data))
	var back Index
	require.NoError(t, json.Unmarshal(data, &back))
	assert.Equal(t, *idx, back)

	assert.Equal(t, "v0.2.0", idx.Version)
	assert.Equal(t, "0.2.0", idx.Number)
	assert.Equal(t, "v0.1.0", idx.Previous)
	assert.Equal(t, "2027-01-12T10:42:00Z", idx.Date.Format(time.RFC3339Nano))
	assert.Equal(t, "https://github.com/platform-kit-org/metal/compare/v0.1.0...v0.2.0", idx.History)
	assert.Equal(t, "https://metal.platform-kit.org/project/releases/v0.2.0/", idx.Notes.URL)
	assert.True(t, idx.Notes.Security)
	assert.Len(t, idx.Notes.Steps, 4)
	assert.Equal(t, []Dependency{
		{Module: "github.com/platform-kit-org/kit", Version: "v0.1.0"},
		{Module: "github.com/platform-kit-org/lab", Version: "v0.0.0-20261130155843-8e41d07aaaaa", Commit: "8e41d07aaaaa"},
	}, idx.Dependencies)
	assert.Equal(t, &Packaging{Requires: []Relation{{Name: "pk-lab", Version: ">= 0.1.0"}}, Recommends: []Relation{{Name: "qemu-system"}}}, idx.Package)
	assert.Equal(t, n.SBOMAttestations(), idx.Evidence.SBOMAttestations)
	assert.Len(t, idx.Evidence.SBOMs, 4)

	sums, err := ReadChecksums(filepath.Join(r.Dist, n.Checksums()))
	require.NoError(t, err)
	kinds := map[string]bool{}
	for _, a := range idx.Assets {
		kinds[a.Kind] = true
		assert.Equal(t, "https://github.com/platform-kit-org/metal/releases/download/v0.2.0/"+a.Name, a.URL)
		if a.Kind == "index" {
			assert.Empty(t, a.SHA256, "release.json cannot hold its own digest")
			assert.Contains(t, sums, a.Name, "checksums.txt covers release.json")
			continue
		}
		if Checksummed(a.Kind) {
			assert.Equal(t, sums[a.Name], a.SHA256, a.Name)
		} else {
			assert.NotContains(t, sums, a.Name)
		}
	}
	for name := range files {
		if name != "artifacts.json" {
			assert.Contains(t, sums, name)
		}
	}
	assert.NotContains(t, sums, "artifacts.json")
	assert.Len(t, kinds, 11)
}

func TestAssembleANotesOnlyRelease(t *testing.T) {
	dir := t.TempDir()
	notes, err := os.ReadFile("testdata/style-b.md")
	require.NoError(t, err)
	write(t, filepath.Join(dir, NotesDir, "v0.1.0.md"), strings.ReplaceAll(string(notes), "pk-lab", "kit"))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "dist"), 0o755))
	p, err := Choose("", []Version{{Minor: 1}}, nil, false)
	require.NoError(t, err)
	r := &Release{Dir: dir, Dist: filepath.Join(dir, "dist"), Component: "kit", Repository: "platform-kit-org/kit", Plan: p, Commit: commit, Date: time.Now(), Kit: commit}
	idx, err := r.Assemble()
	require.NoError(t, err)
	assert.True(t, idx.First)
	assert.Equal(t, "https://github.com/platform-kit-org/kit/commits/v0.1.0", idx.History)
	assert.Empty(t, idx.Notes.URL)
	assert.Nil(t, idx.Image)
	assert.Nil(t, idx.Package)
	assert.Empty(t, idx.Evidence.SBOMAttestations)
	var names []string
	for _, a := range idx.Assets {
		names = append(names, a.Name)
	}
	assert.Equal(t, []string{"kit_0.1.0_checksums.txt", "kit_0.1.0_checksums.txt.asc", "kit_0.1.0_provenance.sigstore.json", "kit_0.1.0_release.json"}, names)
}

func TestAssembleASnapshotWithoutNotes(t *testing.T) {
	r, _ := component(t)
	require.NoError(t, os.RemoveAll(filepath.Join(r.Dir, NotesDir)))
	p, err := Choose("", nil, nil, true)
	require.NoError(t, err)
	r.Plan, r.Run, r.Image = p, "", nil
	require.NoError(t, os.RemoveAll(r.Dist))
	require.NoError(t, os.MkdirAll(r.Dist, 0o755))
	idx, err := r.Assemble()
	require.NoError(t, err)
	assert.True(t, idx.Build.Snapshot)
	assert.Equal(t, "v0.0.0-snapshot", idx.Version)
	assert.Contains(t, idx.Notes.Markdown, "It is not a release.")
}

func TestAssembleRefusesAFileOutsideTheContract(t *testing.T) {
	r, _ := component(t)
	write(t, filepath.Join(r.Dist, r.Names().Prefix()+"_linux_amd64.zip"), "zip")
	_, err := r.Assemble()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "is not a file name of a release")
}
