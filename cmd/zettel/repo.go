package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	schemeURL = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)
	scpLike   = regexp.MustCompile(`^(?:[^@/]+@)?([^:/]{2,}):(.*)$`)
)

// normalizeRemote turns a Git remote URL into `host/path`: no scheme, user,
// port, trailing `/` or `.git`; a lower-case host; `@` in the path as `%40`.
// url.*.insteadOf rewrites are not applied.
func normalizeRemote(remote string) string {
	r := strings.TrimSpace(remote)
	var host, path string
	switch {
	case schemeURL.MatchString(r):
		rest := r[strings.Index(r, "://")+3:]
		authority, p, _ := strings.Cut(rest, "/")
		if i := strings.LastIndex(authority, "@"); i >= 0 {
			authority = authority[i+1:]
		}
		if h, port, found := strings.Cut(authority, ":"); found && isDigits(port) {
			authority = h
		}
		host, path = authority, p
	case scpLike.MatchString(r) && !strings.Contains(strings.SplitN(r, ":", 2)[0], "/"):
		m := scpLike.FindStringSubmatch(r)
		host, path = m[1], m[2]
	default: // a local path
		path = strings.ReplaceAll(r, `\`, "/") // on every platform, as remotes travel
	}
	path = strings.Trim(path, "/")
	path = strings.TrimSuffix(path, ".git")
	path = strings.TrimRight(path, "/")
	path = strings.ReplaceAll(path, "@", "%40")
	if host == "" {
		return path
	}
	return strings.ToLower(host) + "/" + path
}

func isDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// repoValue is the `repo` key: the normalized remote, then `@` and the
// branch unless HEAD is detached.
func repoValue(remote, branch string) string {
	if remote == "" {
		return ""
	}
	if branch == "" {
		return remote
	}
	return remote + "@" + branch
}

// parseRepo splits a `repo` value at its first `@`; a normalized remote has
// none, and a branch may.
func parseRepo(value string) (remote, branch string) {
	remote, branch, _ = strings.Cut(value, "@")
	return remote, branch
}

// noteRepo is the `repo` value for a note made in the current directory. A
// directory inside the archive is the archive's own repository, not a
// subject, so it gives none.
func noteRepo(a archive) string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	if rel, err := filepath.Rel(a.dir, cwd); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return currentRepo(cwd)
}

// currentRepo returns the `repo` value for the repository containing dir, or
// "" outside a repository or without remotes. The remote is origin, else the
// first one; project entries choose it once projects resolve (section 7).
func currentRepo(dir string) string {
	if _, err := runGit(dir, "rev-parse", "--git-dir"); err != nil {
		return ""
	}
	var branch string
	if head, err := runGit(dir, "symbolic-ref", "-q", "HEAD"); err == nil { // fails when detached
		branch = strings.TrimPrefix(strings.TrimSpace(head), "refs/heads/")
	}
	urls, _ := runGit(dir, "config", "--get-regexp", `^remote\..*\.url$`)
	var first, origin string
	for _, line := range strings.Split(strings.TrimSpace(urls), "\n") {
		key, url, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		if first == "" {
			first = url
		}
		if key == "remote.origin.url" {
			origin = url
		}
	}
	if origin == "" {
		origin = first
	}
	if origin == "" {
		return ""
	}
	return repoValue(normalizeRemote(origin), branch)
}
