package release

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Workflow is the reusable release workflow of kit. The provenance of each
// release names it as the builder.
const Workflow = "platform-kit-org/kit/.github/workflows/release.yml"

// Release is all that release.json needs, except the files.
type Release struct {
	// Dir is the root of the repository of the component.
	Dir string
	// Dist is the folder of the files of the release.
	Dist       string
	Component  string
	Repository string
	// SiteURL is the address of the site of the component, or empty.
	SiteURL   string
	Plan      Plan
	Commit    string
	Date      time.Time
	Go        string
	Kit       string
	Run       string
	Image     *Image
	Packaging *Packaging
}

// Names gives the file names of the release.
func (r *Release) Names() Names { return Names{Component: r.Component, Version: r.Plan.Version} }

// ReadNotes reads the notes file of the release. A snapshot without a notes
// file gets a short text in its place.
func (r *Release) ReadNotes() (*Notes, error) {
	if r.Plan.NotesMissing {
		history := "https://github.com/" + r.Repository + "/commits/" + r.Commit
		return &Notes{
			Title:       r.Component + " " + r.Plan.Version.String(),
			Description: "A snapshot. It has no notes file.",
			Body:        "A snapshot of the commit " + r.Commit + ". It is not a release.\n\nAll changes: [" + r.Commit[:12] + "](" + history + ")\n",
			Links:       []string{history},
			Words:       12,
		}, nil
	}
	data, err := os.ReadFile(filepath.Join(r.Dir, NotesPath(r.Plan.Version)))
	if err != nil {
		return nil, err
	}
	n, err := ParseNotes(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", NotesPath(r.Plan.Version), err)
	}
	return n, nil
}

// Assemble writes release.json and checksums.txt into the folder of the
// files, and returns the index. Each other file of the release must be
// there.
func (r *Release) Assemble() (*Index, error) {
	n := r.Names()
	notes, err := r.ReadNotes()
	if err != nil {
		return nil, err
	}
	deps, err := Dependencies(filepath.Join(r.Dir, "go.mod"))
	if err != nil {
		return nil, err
	}
	files, err := ScanDist(r.Dist, n)
	if err != nil {
		return nil, err
	}
	var assets []Asset
	for _, a := range files {
		if Checksummed(a.Kind) && a.Kind != "index" {
			assets = append(assets, a)
		}
	}
	programs := slices.ContainsFunc(assets, func(a Asset) bool { return a.Kind == "archive" })
	later := []Asset{{Name: n.Index(), Kind: "index"}, {Name: n.Checksums(), Kind: "checksums"}, {Name: n.Signature(), Kind: "signature"}, {Name: n.Provenance(), Kind: "provenance"}}
	if programs {
		later = append(later, Asset{Name: n.SBOMAttestations(), Kind: "sbom-attestations"})
	}
	assets = append(assets, later...)
	slices.SortFunc(assets, func(a, b Asset) int { return strings.Compare(a.Name, b.Name) })
	ev := Evidence{Checksums: n.Checksums(), Signature: n.Signature(), Provenance: n.Provenance(), SBOMs: []string{}}
	for i := range assets {
		assets[i].URL = DownloadURL(r.Repository, r.Plan.Version.String(), assets[i].Name)
		switch assets[i].Kind {
		case "sbom-spdx", "sbom-cyclonedx":
			ev.SBOMs = append(ev.SBOMs, assets[i].Name)
		case "openvex":
			ev.OpenVEX = assets[i].Name
		case "sbom-attestations":
			ev.SBOMAttestations = assets[i].Name
		}
	}
	history := "https://github.com/" + r.Repository + "/commits/" + r.Plan.Version.String()
	if r.Plan.Previous != "" {
		history = "https://github.com/" + r.Repository + "/compare/" + r.Plan.Previous + "..." + r.Plan.Version.String()
	}
	notesURL := ""
	if r.SiteURL != "" && !r.Plan.NotesMissing {
		notesURL = strings.TrimSuffix(r.SiteURL, "/") + "/" + NotesSlug(r.Plan.Version) + "/"
	}
	steps := notes.Steps
	if steps == nil {
		steps = []string{}
	}
	sections := notes.Sections
	if sections == nil {
		sections = []string{}
	}
	idx := &Index{
		Format:     Format,
		Component:  r.Component,
		Repository: r.Repository,
		Version:    r.Plan.Version.String(),
		Number:     r.Plan.Version.Number(),
		Prerelease: r.Plan.Version.Prerelease(),
		First:      r.Plan.First,
		Previous:   r.Plan.Previous,
		Date:       r.Date.UTC().Truncate(time.Second),
		Commit:     r.Commit,
		Summary:    notes.Description,
		Notes: IndexNotes{
			Path: NotesPath(r.Plan.Version), URL: notesURL, Markdown: notes.Body,
			Sections: sections, Security: notes.Security(), Steps: steps, Words: notes.Words,
		},
		History:      history,
		Build:        Build{Go: r.Go, Kit: r.Kit, Workflow: Workflow, Run: r.Run, Snapshot: r.Plan.Snapshot},
		Dependencies: deps,
		Assets:       assets,
		Evidence:     ev,
		Image:        r.Image,
		Package:      r.Packaging,
	}
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	if err := ValidateIndexJSON(data); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(r.Dist, n.Index()), data, 0o644); err != nil {
		return nil, err
	}
	all, err := ScanDist(r.Dist, n)
	if err != nil {
		return nil, err
	}
	if err := WriteChecksums(r.Dist, n, all); err != nil {
		return nil, err
	}
	return idx, nil
}

var (
	requireRE = regexp.MustCompile(`^(?:require\s+)?(github\.com/platform-kit-org/[a-z0-9-]+)\s+(v\S+)`)
	pseudoRE  = regexp.MustCompile(`-(?:0\.)?(?:[0-9]+\.)?[0-9]{14}-([0-9a-f]{12})$`)
)

// Dependencies lists the modules of platform-kit that go.mod requires. A
// repository without go.mod has none.
func Dependencies(gomod string) ([]Dependency, error) {
	f, err := os.Open(gomod)
	if os.IsNotExist(err) {
		return []Dependency{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := []Dependency{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		m := requireRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		d := Dependency{Module: m[1], Version: m[2]}
		if p := pseudoRE.FindStringSubmatch(d.Version); p != nil {
			d.Commit = p[1]
		}
		out = append(out, d)
	}
	return out, s.Err()
}
