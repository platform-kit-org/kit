// Package release holds the contract between a component of platform-kit and
// the sites that read its releases: the version rules, the notes file, the
// file names of a release, release.json and packaging.yaml. The command
// pk-kit and the release workflow of kit write the files with it. A site
// reads them with it.
package release

import "time"

// Format is the version of the format of release.json. A change that a
// reader of an older format cannot read raises it.
const Format = 1

// Index is release.json: the index of one release for machines. The schema
// is schema/release.schema.json.
type Index struct {
	Format     int    `json:"format"`
	Component  string `json:"component"`
	Repository string `json:"repository"`
	Version    string `json:"version"`
	Number     string `json:"number"`
	Prerelease bool   `json:"prerelease"`
	// First is true for the first release of a component.
	First bool `json:"first"`
	// Previous is the tag of the release before, or empty.
	Previous string     `json:"previous"`
	Date     time.Time  `json:"date"`
	Commit   string     `json:"commit"`
	Summary  string     `json:"summary"`
	Notes    IndexNotes `json:"notes"`
	// History is the address of the full history on GitHub.
	History      string       `json:"history"`
	Build        Build        `json:"build"`
	Dependencies []Dependency `json:"dependencies"`
	Assets       []Asset      `json:"assets"`
	Evidence     Evidence     `json:"evidence"`
	Image        *Image       `json:"image"`
	Package      *Packaging   `json:"package"`
}

// IndexNotes are the notes of the release.
type IndexNotes struct {
	Path     string   `json:"path"`
	URL      string   `json:"url"`
	Markdown string   `json:"markdown"`
	Sections []string `json:"sections"`
	Security bool     `json:"security"`
	Steps    []string `json:"steps"`
	Words    int      `json:"words"`
}

// Build tells how the files were made.
type Build struct {
	// Go is the Go release of the build, for example go1.27.3, or empty
	// when the release has no programs.
	Go string `json:"go"`
	// Kit is the commit of platform-kit-org/kit whose workflow and tools
	// made the files.
	Kit      string `json:"kit"`
	Workflow string `json:"workflow"`
	// Run is the address of the workflow run, or empty for a snapshot.
	Run      string `json:"run"`
	Snapshot bool   `json:"snapshot"`
}

// Dependency is a Go module of platform-kit that the release uses.
type Dependency struct {
	Module  string `json:"module"`
	Version string `json:"version"`
	// Commit is the short commit of a pseudo-version, or empty for a tag.
	Commit string `json:"commit"`
}

// Asset is one file of the release.
type Asset struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	// OS and Arch are set for an archive and its SBOMs.
	OS   string `json:"os,omitempty"`
	Arch string `json:"arch,omitempty"`
	Size int64  `json:"size,omitempty"`
	// SHA256 is the digest of a file of checksums.txt. It is empty for the
	// files that are made after checksums.txt: checksums.txt, its
	// signature and the Sigstore bundles.
	SHA256 string `json:"sha256,omitempty"`
	URL    string `json:"url"`
}

// Evidence names the files that prove the release.
type Evidence struct {
	Checksums  string   `json:"checksums"`
	Signature  string   `json:"signature"`
	Provenance string   `json:"provenance"`
	SBOMs      []string `json:"sboms"`
	// SBOMAttestations is the file of the Sigstore bundles of the SBOM
	// attestations, one bundle on each line, or empty.
	SBOMAttestations string `json:"sbom_attestations"`
	OpenVEX          string `json:"openvex"`
}

// Image is the container image of the release.
type Image struct {
	Name      string   `json:"name"`
	Digest    string   `json:"digest"`
	Tag       string   `json:"tag"`
	Platforms []string `json:"platforms"`
}
