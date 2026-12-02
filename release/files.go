package release

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The architectures of the programs of a release. Each release of a
// component with programs has an archive for each one.
var Arches = []string{"amd64", "arm64"}

// Names gives the names of the files of one release. Each name starts with
// <component>_<number>.
type Names struct {
	Component string
	Version   Version
}

// Prefix is <component>_<number>, for example pk-metal_0.2.0.
func (n Names) Prefix() string { return n.Component + "_" + n.Version.Number() }

// Archive is the archive of the programs for linux and arch.
func (n Names) Archive(arch string) string { return n.Prefix() + "_linux_" + arch + ".tar.gz" }

// SPDX is the SBOM of an archive in SPDX.
func (n Names) SPDX(arch string) string { return n.Prefix() + "_linux_" + arch + ".spdx.json" }

// CycloneDX is the SBOM of an archive in CycloneDX.
func (n Names) CycloneDX(arch string) string { return n.Prefix() + "_linux_" + arch + ".cdx.json" }

// Source is the source archive, with the Go modules in vendor/.
func (n Names) Source() string { return n.Prefix() + "_source.tar.gz" }

// OpenVEX is the OpenVEX document of the release day.
func (n Names) OpenVEX() string { return n.Prefix() + ".openvex.json" }

// Index is release.json.
func (n Names) Index() string { return n.Prefix() + "_release.json" }

// Checksums is the SHA-256 list of the files.
func (n Names) Checksums() string { return n.Prefix() + "_checksums.txt" }

// Signature is the OpenPGP signature of the checksums.
func (n Names) Signature() string { return n.Checksums() + ".asc" }

// Provenance is the Sigstore bundle of the SLSA provenance.
func (n Names) Provenance() string { return n.Prefix() + "_provenance.sigstore.json" }

// SBOMAttestations is the file of the Sigstore bundles of the SBOM
// attestations, one bundle on each line.
func (n Names) SBOMAttestations() string { return n.Prefix() + "_sbom.sigstore.json" }

// Classify gives the kind of a file of the release from its name. It returns
// an error for a name that is not a name of the contract.
func (n Names) Classify(name string) (Asset, error) {
	a := Asset{Name: name}
	p := n.Prefix()
	for _, arch := range Arches {
		switch name {
		case n.Archive(arch):
			a.Kind, a.OS, a.Arch = "archive", "linux", arch
		case n.SPDX(arch):
			a.Kind, a.OS, a.Arch = "sbom-spdx", "linux", arch
		case n.CycloneDX(arch):
			a.Kind, a.OS, a.Arch = "sbom-cyclonedx", "linux", arch
		}
	}
	if a.Kind != "" {
		return a, nil
	}
	switch name {
	case n.Source():
		a.Kind = "source"
	case n.OpenVEX():
		a.Kind = "openvex"
	case n.Index():
		a.Kind = "index"
	case n.Checksums():
		a.Kind = "checksums"
	case n.Signature():
		a.Kind = "signature"
	case n.Provenance():
		a.Kind = "provenance"
	case n.SBOMAttestations():
		a.Kind = "sbom-attestations"
	default:
		rest, ok := strings.CutPrefix(name, p+"_")
		if ok && !strings.Contains(rest, "_") && (strings.HasSuffix(rest, ".yaml") || strings.HasSuffix(rest, ".yml")) {
			a.Kind = "manifest"
			return a, nil
		}
		return a, fmt.Errorf("%s is not a file name of a release of %s %s", name, n.Component, n.Version)
	}
	return a, nil
}

// Checksummed reports whether a kind of file is in checksums.txt. The files
// that are made after checksums.txt are not.
func Checksummed(kind string) bool {
	return !slices.Contains([]string{"checksums", "signature", "provenance", "sbom-attestations"}, kind)
}

// ScanDist lists the files of the release in dir: each file whose name
// starts with the prefix of the release. Other files (the work files of
// GoReleaser) stay out. It reads the size and the SHA-256 of each file.
func ScanDist(dir string, n Names) ([]Asset, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Asset
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasPrefix(e.Name(), n.Prefix()) {
			continue
		}
		a, err := n.Classify(e.Name())
		if err != nil {
			return nil, err
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		a.Size = info.Size()
		if a.SHA256, err = fileSHA256(filepath.Join(dir, e.Name())); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	slices.SortFunc(out, func(a, b Asset) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// CheckPrograms checks that dir has the files of a release with programs:
// for each architecture an archive and its two SBOMs, and the source
// archive. GoReleaser writes the first ones with the settings of the
// component, so this check finds a setting that gives other names.
func CheckPrograms(dir string, n Names) error {
	want := []string{n.Source()}
	for _, arch := range Arches {
		want = append(want, n.Archive(arch), n.SPDX(arch), n.CycloneDX(arch))
	}
	var missing []string
	for _, name := range want {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s has no %s. Read the settings of .goreleaser.yaml on the page reference/release-workflow of kit", dir, strings.Join(missing, ", "))
	}
	return nil
}

// WriteChecksums writes checksums.txt for each file in assets that is in the
// list (see Checksummed), sorted by name, in the format of sha256sum.
func WriteChecksums(dir string, n Names, assets []Asset) error {
	var b strings.Builder
	for _, a := range assets {
		if !Checksummed(a.Kind) {
			continue
		}
		sum := a.SHA256
		if sum == "" {
			var err error
			if sum, err = fileSHA256(filepath.Join(dir, a.Name)); err != nil {
				return err
			}
		}
		fmt.Fprintf(&b, "%s  %s\n", sum, a.Name)
	}
	return os.WriteFile(filepath.Join(dir, n.Checksums()), []byte(b.String()), 0o644)
}

// ReadChecksums reads a file in the format of sha256sum: name to digest.
func ReadChecksums(file string) (map[string]string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		sum, name, ok := strings.Cut(s.Text(), "  ")
		if !ok || len(sum) != 64 {
			return nil, fmt.Errorf("%s: %q is not a line of sha256sum", file, s.Text())
		}
		out[name] = sum
	}
	return out, s.Err()
}

// DownloadURL is the address of a file of a GitHub release.
func DownloadURL(repository, tag, name string) string {
	return "https://github.com/" + repository + "/releases/download/" + tag + "/" + name
}

func fileSHA256(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
