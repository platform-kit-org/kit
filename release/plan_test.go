package release

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func versions(t *testing.T, ss ...string) []Version {
	t.Helper()
	var out []Version
	for _, s := range ss {
		v, err := ParseVersion(s)
		require.NoError(t, err)
		out = append(out, v)
	}
	return out
}

func TestChoose(t *testing.T) {
	for _, c := range []struct {
		name      string
		requested string
		notes     []string
		tags      []string
		snapshot  bool
		want      string
		previous  string
		first     bool
		styleB    bool
		err       string
	}{
		{name: "first release", notes: []string{"v0.1.0"}, want: "v0.1.0", first: true, styleB: true},
		{name: "newest notes file above the newest tag", notes: []string{"v0.1.0", "v0.2.0"}, tags: []string{"v0.1.0", "other"}, want: "v0.2.0", previous: "v0.1.0"},
		{name: "a release follows the release, not the pre-release", notes: []string{"v0.2.0-rc.1", "v0.2.0"}, tags: []string{"v0.1.0", "v0.2.0-rc.1"}, want: "v0.2.0", previous: "v0.1.0"},
		{name: "a pre-release follows the newest tag", requested: "v0.2.0-rc.2", notes: []string{"v0.2.0-rc.2"}, tags: []string{"v0.1.0", "v0.2.0-rc.1"}, want: "v0.2.0-rc.2", previous: "v0.2.0-rc.1"},
		{name: "a rehearsal of the first release", requested: "v0.1.0-rc.1", notes: []string{"v0.1.0-rc.1"}, want: "v0.1.0-rc.1", first: true, styleB: true},
		{name: "after a rehearsal the release is still the first", notes: []string{"v0.1.0-rc.1", "v0.1.0"}, tags: []string{"v0.1.0-rc.1"}, want: "v0.1.0", previous: "", first: true, styleB: true},
		{name: "v1.0.0 has style B", notes: []string{"v1.0.0"}, tags: []string{"v0.9.0"}, want: "v1.0.0", previous: "v0.9.0", styleB: true},
		{name: "no notes file", requested: "v0.3.0", notes: []string{"v0.2.0"}, tags: []string{"v0.2.0"}, err: "has no notes file"},
		{name: "no new notes file", notes: []string{"v0.2.0"}, tags: []string{"v0.2.0"}, err: "no notes file is above the newest tag v0.2.0"},
		{name: "the tag exists", requested: "v0.2.0", notes: []string{"v0.2.0"}, tags: []string{"v0.2.0"}, err: "the tag v0.2.0 exists"},
		{name: "not a version", requested: "0.2.0", err: "is not vMAJOR"},
		{name: "a snapshot without notes", snapshot: true, want: "v0.0.0-snapshot", first: true, styleB: true},
		{name: "a snapshot of an existing tag", requested: "v0.2.0", notes: []string{"v0.2.0"}, tags: []string{"v0.1.0", "v0.2.0"}, snapshot: true, want: "v0.2.0", previous: "v0.1.0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, err := Choose(c.requested, versions(t, c.notes...), c.tags, c.snapshot)
			if c.err != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), c.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, p.Version.String())
			assert.Equal(t, c.previous, p.Previous)
			assert.Equal(t, c.first, p.First, "first")
			assert.Equal(t, c.styleB, p.StyleB, "style B")
		})
	}
}
