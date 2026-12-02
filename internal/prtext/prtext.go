// Package prtext checks the title and the text of a pull request against the
// rules of the block commits of CONTRIBUTING.md. A pull request text is a
// record for a reader in a year and for the agent that writes the release
// notes. It is not a message to the reviewer of today.
package prtext

import (
	"fmt"
	"regexp"
	"strings"
)

// Types are the commit types of the rules.
var Types = []string{"feat", "fix", "docs", "test", "ci", "chore", "build", "refactor", "perf", "revert"}

var titleRE = regexp.MustCompile(`^(` + strings.Join(Types, "|") + `)(\([a-z0-9][a-z0-9./_-]*\))?!?: (.+)$`)

// EffectSection is the section that the release notes come from.
const EffectSection = "Effect for users"

type rule struct {
	re     *regexp.Regexp
	reason string
}

var (
	commentRE = regexp.MustCompile(`(?s)<!--.*?-->`)
	fenceRE   = regexp.MustCompile("(?s)```.*?```|~~~.*?~~~")
	inlineRE  = regexp.MustCompile("`[^`\n]*`")
	checkRE   = regexp.MustCompile(`(?m)^\s*(?:[-*+]|[0-9]+[.)])\s+\[[ xX]\]`)

	// Attribution of an AI agent or of a tool.
	attribution = []rule{
		{regexp.MustCompile(`(?i)\bgenerated (with|by)\s+\[?(claude|copilot|chatgpt|openai|gemini|cursor|devin|codex|an? (ai|agent|llm|language model))`), "a line that names the tool that wrote the text"},
		{regexp.MustCompile(`(?im)^\s*co-authored-by:.*\b(claude|anthropic|copilot|openai|gpt|gemini|cursor|devin|bot)\b`), "a co-author line of an agent"},
		{regexp.MustCompile(`(?i)\bclaude-session:`), "a session line of an agent"},
		{regexp.MustCompile(`(?i)\b(claude\.ai|chatgpt\.com|chat\.openai\.com|gemini\.google\.com|copilot\.microsoft\.com)/\S*`), "a link to a chat or a session"},
		{regexp.MustCompile(`🤖`), "the robot badge of an agent"},
		{regexp.MustCompile(`(?i)noreply@anthropic\.com`), "the address of an agent"},
	}
	// Text about the work, not about the change.
	process = []rule{
		{regexp.MustCompile(`(?i)\bstep [a-z]?[0-9]+\b`), "a step number of a plan"},
		{regexp.MustCompile(`(?i)\bphase [0-9]+\b`), "a phase number of a plan"},
		{regexp.MustCompile(`(?i)\bpart [0-9]+ of [0-9]+\b`), "a part number of a series"},
		{regexp.MustCompile(`(?i)\bmerge\b[^.\n]{0,80}\bfirst\b`), "a merge order: write it in a comment of the pull request"},
		{regexp.MustCompile(`(?i)\bnotes? for the review(er)?s?\b`), "notes for the reviewer: write them in a comment of the pull request"},
		{regexp.MustCompile(`(?i)\bas discussed\b`), "a reference to a discussion that the reader cannot see"},
	}
)

// Check returns the problems of a title and a text. The result is empty
// when both keep the rules.
func Check(title, body string) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	title = strings.TrimSpace(title)
	if m := titleRE.FindStringSubmatch(title); m == nil {
		add("the title %q is not a Conventional Commit: type(scope): subject, with a type of %s", title, strings.Join(Types, ", "))
	} else {
		subject := m[3]
		if strings.HasSuffix(subject, ".") {
			add("the title ends with a full stop")
		}
		if first := subject[:1]; first != strings.ToLower(first) {
			add("the subject of the title starts with a capital letter: write it in lower case")
		}
	}

	text := strings.ReplaceAll(body, "\r\n", "\n")
	text = commentRE.ReplaceAllString(text, "")
	prose := inlineRE.ReplaceAllString(fenceRE.ReplaceAllString(text, ""), "")

	if effect, ok := section(text, EffectSection); !ok {
		add("the text has no section %q. Write what a person who runs the component sees or must do now, or \"None.\" for an internal change", "## "+EffectSection)
	} else if strings.TrimSpace(effect) == "" {
		add("the section %q is empty. Write the effect, or \"None.\" for an internal change", "## "+EffectSection)
	}
	if checkRE.MatchString(prose) {
		add("the text has a checkbox list: write the facts as a list or a table")
	}
	for _, r := range attribution {
		if m := r.re.FindString(prose); m != "" {
			add("the text has %s (%q): the person who opens the pull request is its author", r.reason, strings.TrimSpace(m))
		}
	}
	for _, r := range process {
		if m := r.re.FindString(prose); m != "" {
			add("the text has %s (%q): the text tells the change and its effect, for a reader without the plan", r.reason, strings.TrimSpace(m))
		}
	}
	return problems
}

// section returns the text of a level-2 section, up to the next heading of
// level 1 or 2.
func section(text, name string) (string, bool) {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if strings.TrimSpace(strings.TrimPrefix(l, "## ")) != name || !strings.HasPrefix(l, "## ") {
			continue
		}
		var b strings.Builder
		for _, next := range lines[i+1:] {
			if strings.HasPrefix(next, "# ") || strings.HasPrefix(next, "## ") {
				break
			}
			b.WriteString(next)
			b.WriteByte('\n')
		}
		return b.String(), true
	}
	return "", false
}
