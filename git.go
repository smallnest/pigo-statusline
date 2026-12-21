package main

import (
	"os/exec"
	"strings"
	"time"
)

// gitInfo holds branch and dirty state for the current working directory.
type gitInfo struct {
	Branch string
	Dirty  bool
}

// gitStatus reads branch + dirty state with `git status --porcelain` and a short
// timeout, mirroring agybar's local VCS fallback for the Claude Code payload,
// which carries no VCS information.
func gitStatus(dir string) (gitInfo, bool) {
	if dir == "" {
		return gitInfo{}, false
	}
	out, err := runGit(dir, 150*time.Millisecond, "branch", "--show-current")
	if err != nil {
		return gitInfo{}, false
	}
	branch := strings.TrimSpace(out)
	if branch == "" {
		// Detached HEAD: fall back to the short commit hash.
		if sha, err := runGit(dir, 150*time.Millisecond, "rev-parse", "--short", "HEAD"); err == nil {
			branch = strings.TrimSpace(sha)
		}
	}
	if branch == "" {
		return gitInfo{}, false
	}
	dirty := false
	if st, err := runGit(dir, 150*time.Millisecond, "status", "--porcelain"); err == nil {
		dirty = strings.TrimSpace(st) != ""
	}
	return gitInfo{Branch: branch, Dirty: dirty}, true
}

func runGit(dir string, timeout time.Duration, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir, "--no-optional-locks"}, args...)...)
	var buf strings.Builder
	cmd.Stdout = &buf
	if err := cmd.Start(); err != nil {
		return "", err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return buf.String(), err
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		return "", contextDeadline
	}
}
