package release

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// SourceArchive writes the source archive of a commit: the files of the
// commit (git archive) and, for a Go module, each module of go.mod in
// vendor/ (go mod vendor). The archive is the same for the same commit and
// the same modules: each entry has the time of the commit, owner 0 and mode
// 0644 or 0755, in the order of the names. Each path starts with prefix/.
//
// The site builds the packages from this archive: it is the .orig.tar.gz of
// Debian and the Source0 of Fedora.
func SourceArchive(dir, commit, prefix, out string) error {
	tmp, err := os.MkdirTemp("", "pk-source-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	tree := filepath.Join(tmp, prefix)
	if err := os.MkdirAll(tree, 0o755); err != nil {
		return err
	}
	var archive bytes.Buffer
	git := exec.Command("git", "-C", dir, "archive", "--format=tar", commit)
	git.Stdout, git.Stderr = &archive, os.Stderr
	if err := git.Run(); err != nil {
		return fmt.Errorf("git archive %s: %w", commit, err)
	}
	if err := untar(&archive, tree); err != nil {
		return err
	}
	when, err := commitTime(dir, commit)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(tree, "go.mod")); err == nil {
		vendor := exec.Command("go", "mod", "vendor")
		vendor.Dir = tree
		vendor.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
		vendor.Stdout, vendor.Stderr = os.Stderr, os.Stderr
		if err := vendor.Run(); err != nil {
			return fmt.Errorf("go mod vendor: %w", err)
		}
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	if err := writeTarGz(f, tmp, prefix, when); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func commitTime(dir, commit string) (time.Time, error) {
	out, err := exec.Command("git", "-C", dir, "log", "-1", "--format=%cI", commit).Output()
	if err != nil {
		return time.Time{}, fmt.Errorf("git log %s: %w", commit, err)
	}
	return time.Parse(time.RFC3339, strings.TrimSpace(string(out)))
}

// untar writes the regular files, the folders and the symbolic links of a
// tar stream below dir.
func untar(r io.Reader, dir string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.Clean(h.Name)
		if name == "." || strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			continue
		}
		target := filepath.Join(dir, name)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(0o644)
			if h.Mode&0o111 != 0 {
				mode = 0o755
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(h.Linkname, target); err != nil {
				return err
			}
		}
	}
}

// writeTarGz writes the tree root/prefix as a gzip tar with fixed metadata.
func writeTarGz(w io.Writer, root, prefix string, when time.Time) error {
	var paths []string
	err := filepath.WalkDir(filepath.Join(root, prefix), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return err
	}
	slices.Sort(paths)
	gz, err := gzip.NewWriterLevel(w, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	when = when.UTC().Truncate(time.Second)
	for _, rel := range paths {
		p := filepath.Join(root, rel)
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		h := &tar.Header{Name: rel, ModTime: when, Format: tar.FormatPAX, Uid: 0, Gid: 0}
		switch {
		case info.IsDir():
			h.Typeflag, h.Name, h.Mode = tar.TypeDir, rel+"/", 0o755
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			h.Typeflag, h.Linkname, h.Mode = tar.TypeSymlink, link, 0o777
		case info.Mode().IsRegular():
			h.Typeflag, h.Size, h.Mode = tar.TypeReg, info.Size(), 0o644
			if info.Mode()&0o111 != 0 {
				h.Mode = 0o755
			}
		default:
			continue
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if h.Typeflag == tar.TypeReg {
			f, err := os.Open(p)
			if err != nil {
				return err
			}
			_, err = io.Copy(tw, f)
			f.Close()
			if err != nil {
				return err
			}
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}
