package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/platform-kit-org/kit/internal/prtext"
)

// prTextCmd checks a pull request. The title and the text come from the
// flags, or from the variables PR_TITLE and PR_BODY.
func prTextCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("pr-text", flag.ContinueOnError)
	title := fs.String("title", os.Getenv("PR_TITLE"), "the title of the pull request")
	bodyFile := fs.String("body-file", "", "a file with the text of the pull request (default: the variable PR_BODY)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	body := os.Getenv("PR_BODY")
	if *bodyFile != "" {
		data, err := os.ReadFile(*bodyFile)
		if err != nil {
			return err
		}
		body = string(data)
	}
	problems := prtext.Check(*title, body)
	if len(problems) == 0 {
		fmt.Fprintln(stdout, "pr-text: the title and the text keep the rules")
		return nil
	}
	for _, p := range problems {
		fmt.Fprintln(stdout, "- "+p)
	}
	return fmt.Errorf("the pull request text has %d problem(s). The rules are in the block commits of CONTRIBUTING.md:\n%s", len(problems), strings.Join(problems, "\n"))
}
