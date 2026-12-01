package release

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// NotesDir is the folder of the notes files, from the repository root. The
// notes of v0.2.0 are NotesDir/v0.2.0.md: a page of the site of the
// component, under Project, Releases.
const NotesDir = "docs/src/content/docs/project/releases"

// NotesPath is the notes file of a version.
func NotesPath(v Version) string { return path.Join(NotesDir, v.String()+".md") }

// NotesSlug is the slug of the notes page of a version: the address of the
// page on the site, without the base. The front matter of the notes file sets
// it, because the site would take the dots out of the file name.
func NotesSlug(v Version) string { return "project/releases/" + v.String() }

// The sections of the notes in style A, in this order. Each one is there only
// when it has content.
var styleASections = []string{"Before you upgrade", "Security", "What changes for you", "New", "Fixed"}

// The limits of the writer rules.
const (
	// MaxWords is the hard limit of the words of the body. The rule is
	// "about 300"; a longer upgrade gets its own page on the docs site.
	MaxWords = 350
	// MaxSteps is the limit of the actions in "Before you upgrade".
	MaxSteps = 5
)

// Words that give advice on when to upgrade, or that judge a change. The
// reader decides.
var judgeWords = regexp.MustCompile(`(?i)\b(soon|important|importantly|critical|critically|urgent|urgently|asap)\b`)

// Notes is a parsed notes file.
type Notes struct {
	Title string
	// Description is the summary line: one sentence. The site, the feeds and
	// release.json use it.
	Description string
	// Slug is the slug of the front matter.
	Slug string
	// Body is the Markdown text after the front matter. It is the body of
	// the GitHub release and the CHANGELOG.md of each archive.
	Body string
	// Sections are the level-2 headings of the body, in order.
	Sections []string
	// Steps are the list items of "Before you upgrade", as Markdown.
	Steps []string
	// Words is the number of words of the body, without code blocks and
	// link addresses.
	Words int
	// Links are the addresses of the links of the body.
	Links []string
}

// Security reports whether the notes have a Security section.
func (n *Notes) Security() bool { return slices.Contains(n.Sections, "Security") }

// ParseNotes reads a notes file: front matter between two lines "---", then
// Markdown.
func ParseNotes(data []byte) (*Notes, error) {
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return nil, fmt.Errorf("the notes file has no front matter: the first line must be ---")
	}
	end := strings.Index(text[4:], "\n---\n")
	if end < 0 {
		return nil, fmt.Errorf("the front matter of the notes file has no end line ---")
	}
	front, body := text[4:4+end], text[4+end+5:]
	var fm struct {
		Title       string `yaml:"title"`
		Description string `yaml:"description"`
		Slug        string `yaml:"slug"`
	}
	if err := yaml.Unmarshal([]byte(front), &fm); err != nil {
		return nil, fmt.Errorf("the front matter of the notes file: %w", err)
	}
	n := &Notes{
		Title:       strings.TrimSpace(fm.Title),
		Description: strings.TrimSpace(fm.Description),
		Slug:        strings.TrimSpace(fm.Slug),
		Body:        strings.TrimLeft(body, "\n"),
	}
	if n.Title == "" {
		return nil, fmt.Errorf("the front matter of the notes file has no title")
	}
	if n.Description == "" {
		return nil, fmt.Errorf("the front matter of the notes file has no description (the summary line)")
	}
	n.scan()
	return n, nil
}

var (
	linkRE   = regexp.MustCompile(`\]\(([^)\s]*)[^)]*\)`)
	hrefRE   = regexp.MustCompile(`(?i)href="([^"]*)"`)
	listRE   = regexp.MustCompile(`^(?:[-*+]|[0-9]+[.)])\s+(.*)$`)
	wordRE   = regexp.MustCompile(`[\p{L}\p{N}]`)
	inlineRE = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
)

// scan reads the sections, the steps, the links and the words of the body.
func (n *Notes) scan() {
	var section string
	fence := false
	var plain bytes.Buffer
	for _, line := range strings.Split(n.Body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		for _, m := range linkRE.FindAllStringSubmatch(line, -1) {
			n.Links = append(n.Links, m[1])
		}
		for _, m := range hrefRE.FindAllStringSubmatch(line, -1) {
			n.Links = append(n.Links, m[1])
		}
		if h, ok := strings.CutPrefix(line, "## "); ok {
			section = strings.TrimSpace(h)
			n.Sections = append(n.Sections, section)
		}
		if section == "Before you upgrade" {
			if m := listRE.FindStringSubmatch(line); m != nil && line == strings.TrimLeft(line, " \t") {
				n.Steps = append(n.Steps, strings.TrimSpace(m[1]))
			} else if trimmed != "" && len(n.Steps) > 0 && line != trimmed && !strings.HasPrefix(line, "## ") {
				// A continuation line of the last step.
				n.Steps[len(n.Steps)-1] += " " + trimmed
			}
		}
		plain.WriteString(inlineRE.ReplaceAllString(line, "$1"))
		plain.WriteByte('\n')
	}
	for _, f := range strings.Fields(plain.String()) {
		if wordRE.MatchString(f) {
			n.Words++
		}
	}
}

// Lint checks the notes against the writer rules of the release skill. first
// is true for a notes file in style B: the first release of a component, and
// v1.0.0. The result is empty when the notes keep the rules.
func (n *Notes) Lint(component string, v Version, first bool) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	if want := component + " " + v.String(); n.Title != want && !strings.HasPrefix(n.Title, want+":") {
		add("the title is %q: it must be %q, or start with %q in a first release", n.Title, want, want+":")
	}
	if want := NotesSlug(v); n.Slug != want {
		add("the front matter has the slug %q: it must be %q, so that the address of the page keeps the dots of the version", n.Slug, want)
	}
	if strings.Contains(n.Description, "\n") {
		add("the description is more than one line: write one sentence")
	}
	if len(n.Description) > 200 {
		add("the description has %d characters: write one sentence of at most 200", len(n.Description))
	}
	for _, line := range strings.Split(n.Body, "\n") {
		if strings.HasPrefix(line, "# ") {
			add("the body has a level-1 heading %q: the title comes from the front matter", line)
		}
	}
	if !first {
		last := -1
		for _, s := range n.Sections {
			i := slices.Index(styleASections, s)
			switch {
			case i < 0:
				add("the section %q is not a section of style A (%s)", s, strings.Join(styleASections, ", "))
			case i < last:
				add("the section %q is out of order: the order is %s", s, strings.Join(styleASections, ", "))
			default:
				last = i
			}
		}
	}
	if len(n.Steps) > MaxSteps {
		add("\"Before you upgrade\" has %d actions: at most %d. A longer upgrade gets its own page on the docs site", len(n.Steps), MaxSteps)
	}
	if n.Words > MaxWords {
		add("the body has %d words: at most about 300 (the limit is %d)", n.Words, MaxWords)
	}
	history := false
	for _, l := range n.Links {
		if !strings.HasPrefix(l, "https://") {
			add("the link %q is not absolute: the notes are also on GitHub and on platform-kit.org, so each link starts with https://", l)
		}
		if strings.Contains(l, "/pull/") || strings.Contains(l, "/issues/") {
			add("the link %q goes to a pull request or an issue: the notes have one link to the full history only", l)
		}
		if strings.HasPrefix(l, "https://github.com/") && (strings.Contains(l, "/compare/") || strings.Contains(l, "/commits/")) {
			history = true
		}
	}
	if !history {
		add("the notes have no link to the full history (https://github.com/<repository>/compare/<previous>...<version>, or /commits/<version> for a first release)")
	}
	if m := regexp.MustCompile(`(^|[\s(])#[0-9]+\b`).FindString(stripCode(n.Body)); m != "" {
		add("the body names a pull request or an issue (%s): leave out the numbers", strings.TrimSpace(m))
	}
	for _, w := range uniq(judgeWords.FindAllString(stripCode(n.Body+"\n"+n.Description), -1)) {
		add("the word %q gives advice or a judgment: give the facts, and let the reader decide", w)
	}
	return problems
}

var codeRE = regexp.MustCompile("(?s)```.*?```|`[^`\n]*`")

func stripCode(s string) string { return codeRE.ReplaceAllString(s, "") }

func uniq(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		k := strings.ToLower(s)
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}
