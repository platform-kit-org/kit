package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The site of kit serves each schema at its $id. The copy in docs/public
// must be the same file.
func TestTheSiteServesTheSchemas(t *testing.T) {
	for name, data := range SchemaFiles() {
		served, err := os.ReadFile(filepath.Join("..", "docs", "public", "schemas", name))
		require.NoError(t, err, "copy release/schema/%s to docs/public/schemas/", name)
		assert.Equal(t, string(data), string(served), "docs/public/schemas/%s is not release/schema/%s: copy it again", name, name)
	}
}

func TestPackagingSchema(t *testing.T) {
	dir := t.TempDir()
	for name, c := range map[string]struct {
		text string
		ok   bool
	}{
		"relations":        {"requires:\n  - name: pk-metal\n    version: \">= 0.3.0\"\nrecommends:\n  - name: qemu-system\n", true},
		"empty file":       {"", true},
		"unknown key":      {"conflicts:\n  - name: other\n", false},
		"no name":          {"requires:\n  - version: \">= 1.0.0\"\n", false},
		"version operator": {"requires:\n  - name: pk-metal\n    version: \"~> 0.3\"\n", false},
		"upper case name":  {"requires:\n  - name: QEMU\n", false},
	} {
		file := filepath.Join(dir, name+".yaml")
		require.NoError(t, os.WriteFile(file, []byte(c.text), 0o644))
		p, err := ReadPackaging(file)
		if c.ok {
			assert.NoError(t, err, name)
			assert.NotNil(t, p, name)
		} else {
			assert.Error(t, err, name)
		}
	}
	p, err := ReadPackaging(filepath.Join(dir, "missing.yaml"))
	assert.NoError(t, err)
	assert.Nil(t, p, "a component without packaging.yaml has no package")
}

func TestIndexSchemaRefusesAWrongIndex(t *testing.T) {
	r, _ := component(t)
	_, err := r.Assemble()
	require.NoError(t, err)
	good, err := os.ReadFile(filepath.Join(r.Dist, r.Names().Index()))
	require.NoError(t, err)
	for name, change := range map[string][2]string{
		"unknown field":   {`"format": 1,`, `"format": 1, "extra": true,`},
		"format":          {`"format": 1,`, `"format": 2,`},
		"short commit":    {`"commit": "` + commit + `"`, `"commit": "4be1c0d"`},
		"http address":    {`"history": "https://`, `"history": "http://`},
		"unknown kind":    {`"kind": "source"`, `"kind": "tarball"`},
		"no date":         {`"date": "2027-01-12T10:42:00Z",`, ``},
		"date not a time": {`"date": "2027-01-12T10:42:00Z"`, `"date": "12 January 2027"`},
	} {
		text := replaceOnce(t, string(good), change[0], change[1])
		assert.Error(t, ValidateIndexJSON([]byte(text)), name)
	}
}

func replaceOnce(t *testing.T, s, from, to string) string {
	t.Helper()
	require.Contains(t, s, from)
	return strings.Replace(s, from, to, 1)
}
