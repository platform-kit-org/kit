package release

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseVersion(t *testing.T) {
	v, err := ParseVersion("v0.2.0-rc.1")
	require.NoError(t, err)
	assert.Equal(t, Version{Major: 0, Minor: 2, Patch: 0, Pre: "rc.1"}, v)
	assert.Equal(t, "v0.2.0-rc.1", v.String())
	assert.Equal(t, "0.2.0-rc.1", v.Number())
	assert.True(t, v.Prerelease())

	for _, bad := range []string{"0.2.0", "v1.2", "v01.2.3", "v1.2.3+build", "v1.2.3-", "v1.2.3-01", "V1.2.3", "v1.2.3 "} {
		_, err := ParseVersion(bad)
		assert.Error(t, err, bad)
	}
}

// The order of the SemVer 2.0 specification, item 11.
func TestCompareKeepsTheOrderOfSemVer(t *testing.T) {
	order := []string{"v1.0.0-alpha", "v1.0.0-alpha.1", "v1.0.0-alpha.beta", "v1.0.0-beta", "v1.0.0-beta.2", "v1.0.0-beta.11", "v1.0.0-rc.1", "v1.0.0", "v1.0.1", "v1.1.0", "v2.0.0"}
	var vs []Version
	for _, s := range slices.Backward(order) {
		v, err := ParseVersion(s)
		require.NoError(t, err)
		vs = append(vs, v)
	}
	slices.SortFunc(vs, Version.Compare)
	var got []string
	for _, v := range vs {
		got = append(got, v.String())
	}
	assert.Equal(t, order, got)
}
