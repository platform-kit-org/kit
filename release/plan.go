package release

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// SnapshotVersion is the version of a snapshot when no notes file names one.
var SnapshotVersion = Version{Pre: "snapshot"}

// Plan is the version of a release and what follows from it.
type Plan struct {
	Version Version
	// Previous is the tag of the release before: the newest release below
	// Version, or for a pre-release the newest tag below it. It is empty for
	// the first release.
	Previous string
	// First is true when no release (no pre-release) is below Version.
	First bool
	// StyleB is true when the notes are in style B: the first release, and
	// v1.0.0.
	StyleB bool
	// Snapshot is true for a build that is never published.
	Snapshot bool
	// NotesMissing is true for a snapshot without a notes file.
	NotesMissing bool
}

// NotesVersions lists the versions of the notes files in dir/NotesDir.
func NotesVersions(dir string) ([]Version, error) {
	entries, err := os.ReadDir(filepath.Join(dir, NotesDir))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Version
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || !strings.HasPrefix(name, "v") {
			continue
		}
		v, err := ParseVersion(name)
		if err != nil {
			return nil, fmt.Errorf("%s/%s: %w", NotesDir, e.Name(), err)
		}
		out = append(out, v)
	}
	return out, nil
}

// Choose finds the version of a release. requested is the version that a
// person asked for, or empty. notes are the versions of the notes files,
// tags the tags of the repository (other tags are left out).
//
// Without a requested version, the version is the newest notes file above
// the newest tag. A version needs a notes file, and its tag must not exist.
// A snapshot takes a version without a notes file too, and an existing tag.
// Without a requested version and a new notes file, a snapshot is
// v0.0.0-snapshot: a version that no release has.
func Choose(requested string, notes []Version, tags []string, snapshot bool) (Plan, error) {
	var tagged []Version
	for _, t := range tags {
		if v, err := ParseVersion(t); err == nil {
			tagged = append(tagged, v)
		}
	}
	slices.SortFunc(tagged, Version.Compare)
	slices.SortFunc(notes, Version.Compare)
	hasNotes := func(v Version) bool {
		return slices.ContainsFunc(notes, func(n Version) bool { return n.Compare(v) == 0 })
	}
	hasTag := func(v Version) bool {
		return slices.ContainsFunc(tagged, func(t Version) bool { return t.Compare(v) == 0 })
	}

	p := Plan{Snapshot: snapshot}
	switch {
	case requested != "":
		v, err := ParseVersion(requested)
		if err != nil {
			return Plan{}, err
		}
		p.Version = v
	case len(notes) > 0 && (len(tagged) == 0 || notes[len(notes)-1].Compare(tagged[len(tagged)-1]) > 0):
		p.Version = notes[len(notes)-1]
	case snapshot:
		p.Version = SnapshotVersion
	default:
		newest := "no tag"
		if len(tagged) > 0 {
			newest = "the newest tag " + tagged[len(tagged)-1].String()
		}
		return Plan{}, fmt.Errorf("no notes file is above %s. Write the notes of the new version in %s/vX.Y.Z.md first (the release skill does it)", newest, NotesDir)
	}
	if !hasNotes(p.Version) {
		if !snapshot {
			return Plan{}, fmt.Errorf("%s has no notes file %s. Write it and merge it first", p.Version, NotesPath(p.Version))
		}
		p.NotesMissing = true
	}
	if hasTag(p.Version) && !snapshot {
		return Plan{}, fmt.Errorf("the tag %s exists. A tag is permanent: release a new version", p.Version)
	}
	for _, t := range slices.Backward(tagged) {
		if t.Compare(p.Version) < 0 && (!t.Prerelease() || p.Version.Prerelease()) {
			p.Previous = t.String()
			break
		}
	}
	p.First = !slices.ContainsFunc(tagged, func(t Version) bool { return !t.Prerelease() && t.Compare(p.Version) < 0 })
	p.StyleB = p.First || (p.Version == Version{Major: 1})
	return p, nil
}
