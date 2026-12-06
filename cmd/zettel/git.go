package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	gitTimeout   = 60 * time.Second
	lockTimeout  = 2 * time.Minute
	syncAttempts = 8
	attributes   = "* text=auto eol=lf\n*/zettels/** merge=union\n*/topics/** merge=union\n*/project.toml merge=union\n"
)

func runGit(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.WaitDelay = 2 * time.Second
	for _, v := range os.Environ() {
		// A caller inside a Git hook would otherwise redirect us to its repository.
		name, _, _ := strings.Cut(v, "=")
		switch name {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_PREFIX", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY":
			continue
		}
		cmd.Env = append(cmd.Env, v)
	}
	cmd.Env = append(cmd.Env, "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never", "GIT_EDITOR=true")
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		return stdout.String(), fmt.Errorf("git %s: %w: %s", args[0], err, detail)
	}
	return stdout.String(), nil
}

func (a archive) git(args ...string) (string, error) { return runGit(a.dir, args...) }

func (a archive) lock() (func(), error) {
	path := filepath.Join(a.gitDir, "zettel.lock")
	for deadline := time.Now().Add(lockTimeout); ; {
		release, busy, err := tryLock(path)
		if err == nil {
			var once sync.Once
			return func() { once.Do(release) }, nil
		}
		if !busy {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, errors.New("another zettel process has held the archive lock for too long")
		}
		time.Sleep(20*time.Millisecond + rand.N(30*time.Millisecond))
	}
}

func (a archive) sync() error { return a.syncWith(false) }

// syncRead is the sync before a read: it fetches only when the last fetch
// is older than fetchFresh.
func (a archive) syncRead() error { return a.syncWith(true) }

func (a archive) syncWith(read bool) error {
	release, err := a.lock()
	if err != nil {
		return err
	}
	defer release()
	return a.syncLocked(read)
}

// fetches counts fetches, for tests.
var fetches atomic.Int64

// syncLocked tidies what changed, commits, merges the remote branch, tidies
// what the merge brought and pushes. An error never loses work: whatever
// was committed stays committed.
func (a archive) syncLocked(read bool) error {
	if _, err := os.Stat(filepath.Join(a.gitDir, "MERGE_HEAD")); err == nil {
		return errors.New("a merge is in progress in the archive; finish it with `git commit` or cancel it with `git merge --abort`")
	}
	ref, err := a.git("symbolic-ref", "--short", "HEAD")
	if err != nil {
		return fmt.Errorf("the archive is not on a branch: %w", err)
	}
	branch := strings.TrimSpace(ref)
	remotes, err := a.git("remote")
	if err != nil {
		return err
	}
	hasOrigin := false
	for _, name := range strings.Fields(remotes) {
		hasOrigin = hasOrigin || name == "origin"
	}
	upstream := "refs/remotes/origin/" + branch
	if err := a.ensureSetup(); err != nil {
		return err
	}
	changed, err := a.changedFiles()
	if err != nil {
		return err
	}
	if err := a.tidy(changed, time.Now()); err != nil {
		return err
	}

	var lastErr error
	for attempt := range syncAttempts {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt)*50*time.Millisecond + rand.N(100*time.Millisecond))
		}
		if err := a.commit(); err != nil {
			return err
		}
		if !hasOrigin || (read && attempt == 0 && a.fetchIsFresh(time.Now())) {
			return nil
		}
		fetches.Add(1)
		if _, err := a.git("fetch", "--quiet", "origin"); err != nil {
			return err
		}
		if _, err := a.git("rev-parse", "--verify", "--quiet", upstream); err == nil {
			before, _ := a.git("rev-parse", "--verify", "--quiet", "HEAD")
			retry, err := a.merge(upstream)
			if err != nil && !retry {
				return err
			}
			if err != nil {
				lastErr = err
				continue
			}
			after, _ := a.git("rev-parse", "--verify", "--quiet", "HEAD")
			if before != after {
				brought, err := a.broughtFiles(strings.TrimSpace(before), strings.TrimSpace(after))
				if err != nil {
					return err
				}
				if err := a.tidy(brought, time.Now()); err != nil {
					return err
				}
				if err := a.commit(); err != nil {
					return err
				}
			}
		}
		if _, err := a.git("rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
			return nil // nothing has ever been committed
		}
		if _, lastErr = a.git("push", "--quiet", "origin", "HEAD:refs/heads/"+branch); lastErr == nil {
			return nil
		}
	}
	return lastErr
}

func (a archive) commit() error {
	if _, err := a.git("add", "--all"); err != nil {
		return err
	}
	staged, err := a.git("diff", "--cached", "--name-only", "--diff-filter=AM")
	if err != nil {
		return err
	}
	for _, path := range strings.Split(strings.TrimSpace(staged), "\n") {
		if strings.HasPrefix(path, inbox+"/topics/") {
			fmt.Fprintf(os.Stderr, "zettel: warning: %s: %s\n", path, inboxTopicAdvice)
		}
	}
	if _, err := a.git("diff", "--cached", "--quiet"); err == nil {
		return nil
	}
	_, err = a.git("commit", "--quiet", "-m", "Update zettelkasten")
	return err
}

// merge reports retry when Git refused to start, which happens when someone
// edits a file between our commit and the merge.
func (a archive) merge(upstream string) (retry bool, err error) {
	_, mergeErr := a.git("merge", "--quiet", "--no-edit", upstream)
	if mergeErr == nil {
		return false, nil
	}
	if _, err := os.Stat(filepath.Join(a.gitDir, "MERGE_HEAD")); err != nil {
		return true, mergeErr
	}
	out, err := a.git("diff", "--name-only", "--diff-filter=U", "-z")
	if err != nil {
		return false, a.abortMerge(err)
	}
	conflicts := strings.FieldsFunc(out, func(r rune) bool { return r == 0 })
	var manual []string
	for _, path := range conflicts {
		if !isSummary(path) {
			manual = append(manual, path)
		}
	}
	if len(manual) > 0 || len(conflicts) == 0 {
		return false, a.abortMerge(fmt.Errorf("resolve by hand with `git pull --no-rebase` in %s; conflicts: %s: %w",
			a.dir, strings.Join(manual, ", "), mergeErr))
	}
	for _, path := range conflicts {
		// Summaries are derived, so upstream wins, including its deletions.
		if _, err := a.git("cat-file", "-e", upstream+":"+path); err != nil {
			_, err = a.git("rm", "--quiet", "--force", "--", path)
			if err != nil {
				return false, a.abortMerge(err)
			}
			continue
		}
		if _, err := a.git("checkout", upstream, "--", path); err != nil {
			return false, a.abortMerge(err)
		}
	}
	if _, err := a.git("commit", "--quiet", "--no-edit"); err != nil {
		return false, a.abortMerge(err)
	}
	return false, nil
}

func (a archive) abortMerge(cause error) error {
	_, err := a.git("merge", "--abort")
	return errors.Join(cause, err)
}

func initArchive(dir, remote string) error {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	a := userArchive(dir)
	_, gitErr := os.Stat(filepath.Join(dir, ".git"))
	switch {
	case gitErr == nil:
		if remote != "" {
			if _, err := a.git("remote", "add", "origin", remote); err != nil {
				return err
			}
		}
	case len(entries) > 0 && remote != "":
		return fmt.Errorf("%s is not empty and is not a Git repository, so it cannot be cloned into", dir)
	case remote != "":
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return err
		}
		if _, err := runGit(filepath.Dir(dir), "clone", "--quiet", "--", remote, dir); err != nil {
			return err
		}
		if _, err := a.git("rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
			if _, err := a.git("symbolic-ref", "HEAD", "refs/heads/master"); err != nil {
				return err
			}
		}
	default:
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if _, err := a.git("init", "--quiet", "-b", "master"); err != nil {
			return err
		}
	}
	return a.ensureSetup()
}

// commitUnlessMerging saves local work when the remote could not be reached.
func (a archive) commitUnlessMerging() error {
	if _, err := os.Stat(filepath.Join(a.gitDir, "MERGE_HEAD")); err == nil {
		return nil
	}
	return a.commit()
}

// isSummary reports whether a slash-separated archive path is a summary in
// some scope.
func isSummary(path string) bool {
	parts := strings.SplitN(path, "/", 3)
	return len(parts) == 3 && parts[1] == "summaries"
}
