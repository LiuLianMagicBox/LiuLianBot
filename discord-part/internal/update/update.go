// Package update builds a verified Git revision while the existing bot is running.
package update

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/config"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/fileutil"
)

var repoName = regexp.MustCompile(`^[a-zA-Z0-9_.-]+/[a-zA-Z0-9_.-]+$`)
var revision = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
var ErrBusy = errors.New("an update is already running")

type Updater struct {
	Root string
	lock sync.Mutex
}

func binary() string {
	if runtime.GOOS == "windows" {
		return "liulianbot.exe"
	}
	return "liulianbot"
}

func release(root, sha string) string { return filepath.Join(root, "build", "releases", sha, binary()) }
func Next(root, current string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "build", "active"))
	if os.IsNotExist(err) {
		return current, nil
	}
	if err != nil {
		return "", err
	}
	sha := strings.TrimSpace(string(data))
	if !revision.MatchString(sha) {
		return "", errors.New("invalid active revision")
	}
	// An explicit checkout change followed by a manual build selects that checkout.
	if head, e := run(context.Background(), root, nil, "git", "rev-parse", "HEAD"); e == nil && head != sha {
		return current, nil
	}
	path := release(root, sha)
	_, err = os.Stat(path)
	return path, err
}

func run(ctx context.Context, dir string, env []string, program string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", program, args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (u *Updater) Prepare(ctx context.Context, c config.Updater) (string, error) {
	if !u.lock.TryLock() {
		return "", ErrBusy
	}
	defer u.lock.Unlock()
	if !repoName.MatchString(c.Repo) || strings.Contains(c.Repo, "..") {
		return "", errors.New("invalid GitHub repository")
	}
	if c.Branch == "" {
		c.Branch = "master"
	}
	git := func(args ...string) (string, error) { return run(ctx, u.Root, nil, "git", args...) }
	if _, err := git("check-ref-format", "--branch", c.Branch); err != nil {
		return "", err
	}
	var err error
	clean := func() error {
		out, err := git("status", "--porcelain")
		if err != nil {
			return err
		}
		if out != "" {
			return errors.New("working tree contains uncommitted changes")
		}
		return nil
	}
	if err = clean(); err != nil {
		return "", err
	}
	old, err := git("rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	remote := "https://github.com/" + c.Repo + ".git"
	env := []string{"GIT_TERMINAL_PROMPT=0"}
	if c.Token != "" {
		count := 0
		if raw := os.Getenv("GIT_CONFIG_COUNT"); raw != "" {
			count, err = strconv.Atoi(raw)
			if err != nil || count < 0 {
				return "", errors.New("invalid GIT_CONFIG_COUNT")
			}
		}
		index := strconv.Itoa(count)
		cred := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + c.Token))
		env = append(env, "GIT_CONFIG_COUNT="+strconv.Itoa(count+1), "GIT_CONFIG_KEY_"+index+"=http.https://github.com/.extraHeader", "GIT_CONFIG_VALUE_"+index+"=Authorization: Basic "+cred)
	}
	if _, err = run(ctx, u.Root, env, "git", "fetch", "--no-tags", remote, "refs/heads/"+c.Branch); err != nil {
		return "", err
	}
	sha, err := git("rev-parse", "--verify", "FETCH_HEAD^{commit}")
	if err != nil || !revision.MatchString(sha) {
		return "", errors.New("cannot resolve fetched commit")
	}
	if _, err = git("verify-commit", sha); err != nil {
		return "", fmt.Errorf("release signature verification failed: %w", err)
	}
	if _, err = git("merge-base", "--is-ancestor", old, sha); err != nil {
		return "", errors.New("update must be a fast-forward")
	}
	temp, err := os.MkdirTemp("", "liulian-build-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temp)
	work := filepath.Join(temp, "src")
	if _, err = git("worktree", "add", "--detach", work, sha); err != nil {
		return "", err
	}
	defer run(context.Background(), u.Root, nil, "git", "worktree", "remove", "--force", work)
	dest := release(u.Root, sha)
	if err = os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(filepath.Dir(dest), ".build-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	candidate := filepath.Join(stage, binary())
	// Keeping Go's temporary linker output and the release on the same volume
	// also works on ACL-managed shares that report a POSIX mode of zero.
	if _, err = run(ctx, work, []string{"GOTMPDIR=" + stage}, "go", "build", "-mod=readonly", "-trimpath", "-o", candidate, "./discord-part/cmd/liulianbot"); err != nil {
		return "", fmt.Errorf("building verified revision: %w", err)
	}
	if err = os.Chmod(candidate, 0755); err != nil {
		return "", err
	}
	if err = clean(); err != nil {
		return "", err
	}
	if head, e := git("rev-parse", "HEAD"); e != nil || head != old {
		return "", errors.New("checkout changed during build")
	}
	if _, err = os.Stat(dest); os.IsNotExist(err) {
		if err = os.Rename(candidate, dest); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	if _, err = git("merge", "--ff-only", sha); err != nil {
		return "", err
	}
	if err = fileutil.Write(filepath.Join(u.Root, "build", "active"), []byte(sha+"\n"), 0644); err != nil {
		return "", err
	}
	return sha, nil
}
