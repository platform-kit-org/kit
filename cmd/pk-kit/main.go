// Command pk-kit holds the steps of the common workflows of platform-kit that
// need more than a line of shell: the steps of the release workflow, and the
// check of a pull request text. The release workflow of kit and the task
// release:snapshot run it from the tree of kit at the commit of kit.ref.
//
//	pk-kit release plan       find the version, and check the notes and the tag
//	pk-kit release notes      write the body of the notes (no front matter)
//	pk-kit release lint-notes check notes files against the writer rules
//	pk-kit release source     write the source archive, with vendor/
//	pk-kit release check      check the files of a release with programs
//	pk-kit release index      write release.json and checksums.txt
//	pk-kit release validate   check release.json or packaging.yaml files
//	pk-kit pr-text            check the title and the text of a pull request
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "pk-kit:", err)
		os.Exit(1)
	}
}

const usage = `usage:
  pk-kit release plan|notes|lint-notes|source|check|index|validate [flags]
  pk-kit pr-text [--title <title>] [--body-file <file>]`

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("%s", usage)
	}
	switch args[0] {
	case "release":
		return releaseCmd(args[1:], stdout, stderr)
	case "pr-text":
		return prTextCmd(args[1:], stdout)
	case "-h", "--help", "help":
		fmt.Fprintln(stdout, usage)
		return nil
	}
	return fmt.Errorf("unknown command %q\n%s", args[0], usage)
}
