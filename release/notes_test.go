package release

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readNotes(t *testing.T, file string) *Notes {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	n, err := ParseNotes(data)
	require.NoError(t, err)
	return n
}

func TestParseNotesStyleA(t *testing.T) {
	n := readNotes(t, "testdata/style-a.md")
	assert.Equal(t, "pk-metal v0.2.0", n.Title)
	assert.Equal(t, "A security fix for the terminal output, and changes to flags and admission policies.", n.Description)
	assert.Equal(t, []string{"Before you upgrade", "Security", "What changes for you", "New", "Fixed"}, n.Sections)
	assert.True(t, n.Security())
	require.Len(t, n.Steps, 4)
	assert.True(t, strings.HasSuffix(n.Steps[2], "[Upgrade the operator](https://metal.platform-kit.org/operate/day-2/upgrade-operator/)"), "a continuation line belongs to its step: %q", n.Steps[2])
	assert.True(t, strings.HasPrefix(n.Body, "This release has"), "the body starts after the front matter")
	assert.Greater(t, n.Words, 150)
	assert.Empty(t, n.Lint("pk-metal", Version{Minor: 2}, false))
}

func TestParseNotesStyleB(t *testing.T) {
	n := readNotes(t, "testdata/style-b.md")
	assert.False(t, n.Security())
	assert.Empty(t, n.Steps)
	assert.Empty(t, n.Lint("pk-lab", Version{Minor: 1}, true))
	assert.NotEmpty(t, n.Lint("pk-lab", Version{Minor: 1}, false), "the sections of style B are not the sections of style A")
}

func TestParseNotesRefusesAFileWithoutFrontMatter(t *testing.T) {
	for name, text := range map[string]string{
		"no front matter": "# pk-metal v0.2.0\n",
		"no end line":     "---\ntitle: x\n",
		"no title":        "---\ndescription: x\n---\nText.\n",
		"no description":  "---\ntitle: kit v0.1.0\n---\nText.\n",
	} {
		_, err := ParseNotes([]byte(text))
		assert.Error(t, err, name)
	}
}

// Each writer rule of the release skill that a program can check.
func TestLintFindsEachBrokenRule(t *testing.T) {
	good, err := os.ReadFile("testdata/style-a.md")
	require.NoError(t, err)
	for _, c := range []struct{ name, from, to, want string }{
		{"title", "title: pk-metal v0.2.0", "title: pk-metal 0.2.0", "the title is"},
		{"slug", "slug: project/releases/v0.2.0", "slug: project/releases/v020", "it must be \"project/releases/v0.2.0\""},
		{"section", "## New", "## Other things", `the section "Other things" is not a section of style A`},
		{"order", "## Security", "## Fixed", "out of order"},
		{"relative link", "https://metal.platform-kit.org/operate/day-2/upgrade-operator/", "/operate/day-2/upgrade-operator/", "is not absolute"},
		{"pull request link", "https://metal.platform-kit.org/operate/day-2/upgrade-operator/", "https://github.com/platform-kit-org/metal/pull/48", "goes to a pull request"},
		{"pull request number", "gave code 0.", "gave code 0 (#48).", "names a pull request"},
		{"history", "compare/v0.1.0...v0.2.0", "releases", "no link to the full history"},
		{"judgment", "This release has", "This important release has", `the word "important"`},
		{"advice", "Install the shell completion again", "Upgrade soon. Install the shell completion again", `the word "soon"`},
		{"heading", "This release has", "# pk-metal v0.2.0\n\nThis release has", "level-1 heading"},
		{"steps", "- Install the shell completion", "- One.\n- Two.\n- Install the shell completion", "has 6 actions"},
		{"words", "## Fixed", strings.Repeat("word ", 200) + "\n\n## Fixed", "words: at most about 300"},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := strings.Replace(string(good), c.from, c.to, 1)
			require.NotEqual(t, string(good), text)
			n, err := ParseNotes([]byte(text))
			require.NoError(t, err)
			problems := strings.Join(n.Lint("pk-metal", Version{Minor: 2}, false), "\n")
			assert.Contains(t, problems, c.want)
		})
	}
}

func TestLintIgnoresCode(t *testing.T) {
	n, err := ParseNotes([]byte("---\ntitle: kit v0.1.0\ndescription: One line.\nslug: project/releases/v0.1.0\n---\nRun `grep -c '#1' critical.txt`.\n\n```sh\necho soon #2\n```\n\nAll changes: [v0.1.0](https://github.com/platform-kit-org/kit/commits/v0.1.0)\n"))
	require.NoError(t, err)
	assert.Empty(t, n.Lint("kit", Version{Minor: 1}, true))
}
