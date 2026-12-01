package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/platform-kit-org/kit/release"
)

// GoReleaserFiles are the names of the settings of GoReleaser. A component
// with one of them has programs.
var GoReleaserFiles = []string{".goreleaser.yaml", ".goreleaser.yml"}

type releaseFlags struct {
	dir, dist, version, component, repository string
	snapshot                                  bool
}

func (f *releaseFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&f.dir, "dir", ".", "the root of the repository of the component")
	fs.StringVar(&f.dist, "dist", "dist", "the folder of the files of the release, from --dir")
	fs.StringVar(&f.version, "version", "", "the version, for example v0.2.0 (default: the newest notes file above the newest tag)")
	fs.StringVar(&f.component, "component", "", "the name of the component (default: name in docs/site.yaml)")
	fs.StringVar(&f.repository, "repository", "", "the GitHub repository (default: repo in docs/site.yaml, then $GITHUB_REPOSITORY)")
	fs.BoolVar(&f.snapshot, "snapshot", false, "a build that is never published: it takes a version without notes and an existing tag")
}

// state is what each step of a release reads from the repository.
type state struct {
	flags    *releaseFlags
	site     siteFile
	plan     release.Plan
	commit   string
	programs bool
}

type siteFile struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
	Repo string `yaml:"repo"`
}

func (f *releaseFlags) state() (*state, error) {
	s := &state{flags: f}
	data, err := os.ReadFile(filepath.Join(f.dir, "docs", "site.yaml"))
	switch {
	case err == nil:
		if err := yaml.Unmarshal(data, &s.site); err != nil {
			return nil, fmt.Errorf("docs/site.yaml: %w", err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}
	if f.component == "" {
		f.component = s.site.Name
	}
	if f.component == "" {
		return nil, fmt.Errorf("the name of the component is not known: give --component, or name in docs/site.yaml")
	}
	// A job can make a snapshot of a checkout of another repository, so the
	// repository of docs/site.yaml comes first. A release runs only in it.
	if f.repository == "" {
		f.repository = s.site.Repo
		if gh := os.Getenv("GITHUB_REPOSITORY"); f.repository == "" {
			f.repository = gh
		} else if gh != "" && gh != f.repository && !f.snapshot {
			return nil, fmt.Errorf("docs/site.yaml names the repository %s, but the job runs in %s", f.repository, gh)
		}
	}
	if f.repository == "" {
		return nil, fmt.Errorf("the repository is not known: give --repository, or repo in docs/site.yaml")
	}
	notes, err := release.NotesVersions(f.dir)
	if err != nil {
		return nil, err
	}
	tags, err := gitTags(f.dir)
	if err != nil {
		return nil, err
	}
	if s.plan, err = release.Choose(f.version, notes, tags, f.snapshot); err != nil {
		return nil, err
	}
	out, err := exec.Command("git", "-C", f.dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return nil, fmt.Errorf("git rev-parse HEAD: %w", err)
	}
	s.commit = strings.TrimSpace(string(out))
	for _, name := range GoReleaserFiles {
		if _, err := os.Stat(filepath.Join(f.dir, name)); err == nil {
			s.programs = true
		}
	}
	return s, nil
}

// gitTags lists the tags of the repository: the local ones and, when the
// repository has the remote origin, the ones there.
func gitTags(dir string) ([]string, error) {
	out, err := exec.Command("git", "-C", dir, "tag", "--list").Output()
	if err != nil {
		return nil, fmt.Errorf("git tag: %w", err)
	}
	tags := strings.Fields(string(out))
	if exec.Command("git", "-C", dir, "remote", "get-url", "origin").Run() == nil {
		remote, err := exec.Command("git", "-C", dir, "ls-remote", "--tags", "--refs", "origin").Output()
		if err != nil {
			return nil, fmt.Errorf("git ls-remote --tags origin: %w", err)
		}
		for _, line := range strings.Split(string(remote), "\n") {
			if _, ref, ok := strings.Cut(line, "\t"); ok {
				tags = append(tags, strings.TrimPrefix(ref, "refs/tags/"))
			}
		}
	}
	return tags, nil
}

func (s *state) release() *release.Release {
	return &release.Release{
		Dir: s.flags.dir, Dist: filepath.Join(s.flags.dir, s.flags.dist),
		Component: s.flags.component, Repository: s.flags.repository, SiteURL: s.site.URL,
		Plan: s.plan, Commit: s.commit,
	}
}

func releaseCmd(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("%s", usage)
	}
	cmd, args := args[0], args[1:]
	fs := flag.NewFlagSet("release "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var f releaseFlags
	switch cmd {
	case "plan":
		f.register(fs)
		if err := fs.Parse(args); err != nil {
			return err
		}
		return planCmd(&f, stdout, stderr)
	case "notes":
		f.register(fs)
		out := fs.String("out", "", "the file to write (default: standard output)")
		if err := fs.Parse(args); err != nil {
			return err
		}
		s, err := f.state()
		if err != nil {
			return err
		}
		n, err := s.release().ReadNotes()
		if err != nil {
			return err
		}
		if *out == "" {
			_, err = io.WriteString(stdout, n.Body)
			return err
		}
		return os.WriteFile(*out, []byte(n.Body), 0o644)
	case "lint-notes":
		f.register(fs)
		if err := fs.Parse(args); err != nil {
			return err
		}
		return lintNotesCmd(&f, fs.Args(), stdout)
	case "source":
		f.register(fs)
		if err := fs.Parse(args); err != nil {
			return err
		}
		s, err := f.state()
		if err != nil {
			return err
		}
		r := s.release()
		if err := os.MkdirAll(r.Dist, 0o755); err != nil {
			return err
		}
		out := filepath.Join(r.Dist, r.Names().Source())
		if err := release.SourceArchive(f.dir, s.commit, f.component+"-"+s.plan.Version.Number(), out); err != nil {
			return err
		}
		fmt.Fprintln(stdout, out)
		return nil
	case "check":
		f.register(fs)
		if err := fs.Parse(args); err != nil {
			return err
		}
		s, err := f.state()
		if err != nil {
			return err
		}
		r := s.release()
		if !s.programs {
			return nil
		}
		return release.CheckPrograms(r.Dist, r.Names())
	case "index":
		f.register(fs)
		goVersion := fs.String("go", "", "the Go release of the build, for example go1.27.3")
		kit := fs.String("kit", os.Getenv("PK_KIT_REF"), "the commit of kit (default: $PK_KIT_REF)")
		run := fs.String("run", "", "the address of the workflow run")
		image := fs.String("image", "", "the image of the release by digest: ghcr.io/<owner>/<name>@sha256:<digest>")
		platforms := fs.String("image-platforms", "linux/amd64,linux/arm64", "the platforms of the image")
		if err := fs.Parse(args); err != nil {
			return err
		}
		s, err := f.state()
		if err != nil {
			return err
		}
		r := s.release()
		r.Kit, r.Run, r.Date = *kit, *run, time.Now()
		if s.programs {
			if *goVersion == "" {
				return fmt.Errorf("the component has programs: give --go with the Go release of the build")
			}
			r.Go = *goVersion
		}
		if *image != "" {
			name, digest, ok := strings.Cut(*image, "@")
			if !ok {
				return fmt.Errorf("--image %q has no digest: give <name>@sha256:<digest>", *image)
			}
			r.Image = &release.Image{Name: name, Digest: digest, Tag: s.plan.Version.String(), Platforms: strings.Split(*platforms, ",")}
		}
		if r.Packaging, err = release.ReadPackaging(filepath.Join(f.dir, release.PackagingFile)); err != nil {
			return err
		}
		if s.programs {
			if err := release.CheckPrograms(r.Dist, r.Names()); err != nil {
				return err
			}
		}
		idx, err := r.Assemble()
		if err != nil {
			return err
		}
		for _, a := range idx.Assets {
			if release.Checksummed(a.Kind) {
				fmt.Fprintln(stdout, filepath.Join(r.Dist, a.Name))
			}
		}
		fmt.Fprintln(stdout, filepath.Join(r.Dist, r.Names().Checksums()))
		return nil
	case "validate":
		if err := fs.Parse(args); err != nil {
			return err
		}
		return validateCmd(fs.Args(), stdout)
	}
	return fmt.Errorf("unknown command release %q\n%s", cmd, usage)
}

// planCmd writes the plan as lines key=value, for $GITHUB_OUTPUT. It fails
// when the notes break a writer rule, unless the build is a snapshot.
func planCmd(f *releaseFlags, stdout, stderr io.Writer) error {
	s, err := f.state()
	if err != nil {
		return err
	}
	if !s.plan.NotesMissing {
		n, err := s.release().ReadNotes()
		if err != nil {
			return err
		}
		if problems := n.Lint(f.component, s.plan.Version, s.plan.StyleB); len(problems) > 0 {
			msg := fmt.Sprintf("%s does not keep the writer rules of the release skill:\n- %s", release.NotesPath(s.plan.Version), strings.Join(problems, "\n- "))
			if !f.snapshot {
				return errors.New(msg)
			}
			fmt.Fprintln(stderr, "warning:", msg)
		}
	}
	style := "A"
	if s.plan.StyleB {
		style = "B"
	}
	v := s.plan.Version
	for _, kv := range [][2]string{
		{"component", f.component},
		{"repository", f.repository},
		{"version", v.String()},
		{"number", v.Number()},
		{"prerelease", fmt.Sprint(v.Prerelease())},
		{"first", fmt.Sprint(s.plan.First)},
		{"previous", s.plan.Previous},
		{"style", style},
		{"notes", release.NotesPath(v)},
		{"programs", fmt.Sprint(s.programs)},
		{"snapshot", fmt.Sprint(s.plan.Snapshot)},
		{"commit", s.commit},
		{"prefix", release.Names{Component: f.component, Version: v}.Prefix()},
	} {
		fmt.Fprintf(stdout, "%s=%s\n", kv[0], kv[1])
	}
	return nil
}

// lintNotesCmd checks notes files. A file of a version below the newest tag
// is the record of a past release, and it is left as it is.
func lintNotesCmd(f *releaseFlags, files []string, stdout io.Writer) error {
	if len(files) == 0 {
		var err error
		if files, err = filepath.Glob(filepath.Join(f.dir, release.NotesDir, "v*.md")); err != nil {
			return err
		}
	}
	var all []string
	for _, file := range files {
		v, err := release.ParseVersion(strings.TrimSuffix(filepath.Base(file), ".md"))
		if err != nil {
			return fmt.Errorf("%s: the name of a notes file is the version: %w", file, err)
		}
		lf := *f
		lf.version, lf.snapshot = v.String(), true
		s, err := lf.state()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		n, err := release.ParseNotes(data)
		if err != nil {
			all = append(all, fmt.Sprintf("%s: %v", file, err))
			continue
		}
		for _, p := range n.Lint(lf.component, v, s.plan.StyleB) {
			all = append(all, fmt.Sprintf("%s: %s", file, p))
		}
		fmt.Fprintf(stdout, "%s: %d words, %d actions, style %s\n", file, n.Words, len(n.Steps), map[bool]string{true: "B", false: "A"}[s.plan.StyleB])
	}
	if len(all) > 0 {
		return fmt.Errorf("the notes do not keep the writer rules:\n%s", strings.Join(all, "\n"))
	}
	return nil
}

func validateCmd(files []string, stdout io.Writer) error {
	if len(files) == 0 {
		return fmt.Errorf("usage: pk-kit release validate <file>... (release.json or packaging.yaml files)")
	}
	for _, file := range files {
		switch {
		case strings.HasSuffix(file, "release.json"):
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			if err := release.ValidateIndexJSON(data); err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
		case strings.HasSuffix(file, ".yaml") || strings.HasSuffix(file, ".yml"):
			if _, err := os.Stat(file); err != nil {
				return err
			}
			if _, err := release.ReadPackaging(file); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s: the name tells no schema: a file *release.json, or packaging.yaml", file)
		}
		fmt.Fprintf(stdout, "%s: valid\n", file)
	}
	return nil
}
