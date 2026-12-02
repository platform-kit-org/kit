package release

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClassifyKnowsEachFileOfTheContract(t *testing.T) {
	n := Names{Component: "pk-metal", Version: Version{Minor: 2}}
	for name, kind := range map[string]string{
		"pk-metal_0.2.0_linux_amd64.tar.gz":       "archive",
		"pk-metal_0.2.0_linux_arm64.tar.gz":       "archive",
		"pk-metal_0.2.0_linux_amd64.spdx.json":    "sbom-spdx",
		"pk-metal_0.2.0_linux_arm64.cdx.json":     "sbom-cyclonedx",
		"pk-metal_0.2.0_source.tar.gz":            "source",
		"pk-metal_0.2.0.openvex.json":             "openvex",
		"pk-metal_0.2.0_install.yaml":             "manifest",
		"pk-metal_0.2.0_release.json":             "index",
		"pk-metal_0.2.0_checksums.txt":            "checksums",
		"pk-metal_0.2.0_checksums.txt.asc":        "signature",
		"pk-metal_0.2.0_provenance.sigstore.json": "provenance",
		"pk-metal_0.2.0_sbom.sigstore.json":       "sbom-attestations",
	} {
		a, err := n.Classify(name)
		require.NoError(t, err, name)
		assert.Equal(t, kind, a.Kind, name)
	}
	for _, name := range []string{"pk-metal_0.2.0_linux_386.tar.gz", "pk-metal_0.2.0_darwin_amd64.tar.gz", "pk-metal_0.2.0_linux_amd64.tar.gz.spdx.json", "pk-metal_0.2.0_a_b.yaml", "pk-metal_0.2.0_notes.md"} {
		_, err := n.Classify(name)
		assert.Error(t, err, name)
	}
}

func TestScanDistLeavesOutTheWorkFiles(t *testing.T) {
	dir := t.TempDir()
	n := Names{Component: "pk-lab", Version: Version{Minor: 1}}
	for _, f := range []string{n.Archive("amd64"), "artifacts.json", "metadata.json", "config.yaml"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, f), []byte(f), 0o644))
	}
	require.NoError(t, os.Mkdir(filepath.Join(dir, "pk-lab_linux_amd64_v1"), 0o755))
	assets, err := ScanDist(dir, n)
	require.NoError(t, err)
	require.Len(t, assets, 1)
	assert.Equal(t, n.Archive("amd64"), assets[0].Name)
	assert.Len(t, assets[0].SHA256, 64)

	err = CheckPrograms(dir, n)
	require.Error(t, err)
	assert.Contains(t, err.Error(), n.Archive("arm64"))
	assert.NotContains(t, err.Error(), n.Archive("amd64"))
}

func TestWriteChecksumsLeavesOutTheLaterFiles(t *testing.T) {
	dir := t.TempDir()
	n := Names{Component: "kit", Version: Version{Minor: 1}}
	for _, f := range []string{n.Index(), n.Provenance(), n.Signature()} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, f), []byte(f), 0o644))
	}
	assets, err := ScanDist(dir, n)
	require.NoError(t, err)
	require.NoError(t, WriteChecksums(dir, n, assets))
	sums, err := ReadChecksums(filepath.Join(dir, n.Checksums()))
	require.NoError(t, err)
	assert.Len(t, sums, 1)
	assert.Contains(t, sums, n.Index())
}
