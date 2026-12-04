package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// projectFolder holds a project archive at the top of a repository. Its
// .gitattributes is the marker that tells it apart from an unrelated folder.
const projectFolder = "zettelkasten"

// repository returns the toplevel and absolute Git directory around dir.
func repository(dir string) (top, gitDir string, err error) {
	out, err := runGit(dir, "rev-parse", "--show-toplevel", "--absolute-git-dir")
	if err != nil {
		return "", "", err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		return "", "", fmt.Errorf("unexpected git rev-parse output %q", out)
	}
	return filepath.Clean(strings.TrimSpace(lines[0])), filepath.Clean(strings.TrimSpace(lines[1])), nil
}

func findProject(wd string) (archive, bool) {
	top, gitDir, err := repository(wd)
	if err != nil {
		return archive{}, false
	}
	dir := filepath.Join(top, projectFolder)
	if _, err := os.Stat(filepath.Join(dir, ".gitattributes")); err != nil {
		return archive{}, false
	}
	return archive{dir: dir, gitDir: gitDir, project: true}, true
}

// initProject marks <toplevel>/zettelkasten as a project archive.
func initProject(wd string) (archive, error) {
	top, gitDir, err := repository(wd)
	if err != nil {
		return archive{}, fmt.Errorf("not inside a Git repository: %w", err)
	}
	a := archive{dir: filepath.Join(top, projectFolder), gitDir: gitDir, project: true}
	marker := filepath.Join(a.dir, ".gitattributes")
	if _, err := os.Stat(marker); err == nil {
		return a, nil
	}
	if entries, err := os.ReadDir(a.dir); err == nil && len(entries) > 0 {
		return archive{}, fmt.Errorf("%s already exists and is not a project archive; move it first (the zettel-migrate skill does this for a v1 journal)", a.dir)
	}
	if err := os.MkdirAll(a.dir, 0o755); err != nil {
		return archive{}, err
	}
	return a, os.WriteFile(marker, []byte(attributes), 0o644)
}

// commitProject commits the archive folder and nothing else. Other staged
// work stays staged, the project's hooks run and nothing is pushed.
func (a archive) commitProject() error {
	for _, state := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge", "rebase-apply"} {
		if _, err := os.Stat(filepath.Join(a.gitDir, state)); err == nil {
			return errors.New("the project is in the middle of a merge or rebase; notes will be committed by a later `zettel sync`")
		}
	}
	if _, err := a.git("add", "--all", "--", "."); err != nil {
		return err
	}
	staged, err := a.git("diff", "--cached", "--name-only", "--", ".")
	if err != nil || staged == "" {
		return err
	}
	_, err = a.git("commit", "--quiet", "-m", "Update zettelkasten", "--", ".")
	return err
}

// propagate mirrors the project's notes into the user archive and syncs it.
// Without a user archive there is nothing to do.
func (a archive) propagate() error {
	u, err := openUserArchive()
	if err != nil || sameDir(u.dir, a.dir) {
		return nil
	}
	release, err := u.lock()
	if err != nil {
		return err
	}
	defer release()
	if _, err := a.mirror(u); err != nil {
		return err
	}
	return u.syncLocked()
}

// mirror copies every note that is missing or different in u. The project
// copy wins; notes deleted from the project stay in u.
func (a archive) mirror(u archive) (int, error) {
	copied := 0
	root := filepath.Join(a.dir, "zettels")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if path == root && errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		t, err := parseID(strings.TrimSuffix(entry.Name(), ".md"))
		if err != nil || a.notePath(t) != path {
			return nil // check reports it
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		target := u.notePath(t)
		if old, err := os.ReadFile(target); err == nil && bytes.Equal(old, data) {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
		copied++
		return nil
	})
	return copied, err
}

func sameDir(a, b string) bool {
	x, errX := os.Stat(a)
	y, errY := os.Stat(b)
	return errX == nil && errY == nil && os.SameFile(x, y)
}
