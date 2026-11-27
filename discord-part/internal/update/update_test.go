package update

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/config"
)

func TestSignedBuildActivationAndFailureRecovery(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(tmp, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_COUNT", "0")
	runIn := func(dir, program string, args ...string) string {
		t.Helper()
		cmd := exec.Command(program, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %s: %s", program, args[0], out)
		}
		return strings.TrimSpace(string(out))
	}
	write := func(p, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	key := filepath.Join(tmp, "key")
	runIn(tmp, "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key)
	pub, err := os.ReadFile(key + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	signers := filepath.Join(tmp, "allowed_signers")
	write(signers, "tester "+string(pub))
	upstream := filepath.Join(tmp, "upstream")
	runIn(tmp, "git", "init", "-b", "main", upstream)
	git := func(dir string, args ...string) string { return runIn(dir, "git", args...) }
	for k, v := range map[string]string{"user.name": "Test", "user.email": "test@example.invalid", "gpg.format": "ssh", "user.signingkey": key, "commit.gpgsign": "true"} {
		git(upstream, "config", k, v)
	}
	write(filepath.Join(upstream, "go.mod"), "module example.invalid/bot\n\ngo 1.26.0\n")
	write(filepath.Join(upstream, ".gitignore"), "/build/\n/shared/r6/runtime/\n")
	main := filepath.Join(upstream, "discord-part", "cmd", "liulianbot", "main.go")
	write(main, "package main\nfunc main(){}\n")
	git(upstream, "add", ".")
	git(upstream, "commit", "-m", "initial")
	root := filepath.Join(tmp, "checkout")
	git(tmp, "clone", upstream, root)
	git(root, "config", "gpg.ssh.allowedSignersFile", signers)
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url."+filepath.ToSlash(upstream)+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", "https://github.com/example/bot.git")
	write(main, "package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"updated\")}\n")
	git(upstream, "commit", "-am", "release")
	// A successful local R6 refresh may precede a signed code update.
	write(filepath.Join(root, "shared", "r6", "runtime", "maplist.json"), "{}")
	u := Updater{Root: root}
	c := config.Updater{Repo: "example/bot", Branch: "main", Token: "private-test-token"}
	ctx := context.Background()
	sha, err := u.Prepare(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if sha != git(upstream, "rev-parse", "HEAD") || git(root, "rev-parse", "HEAD") != sha {
		t.Fatal("incorrect release")
	}
	path, err := Next(root, "old")
	if err != nil || runIn(root, path) != "updated" {
		t.Fatal(path, err)
	}
	previous := sha
	failed := func() {
		t.Helper()
		_, err := u.Prepare(ctx, c)
		if err == nil || strings.Contains(err.Error(), c.Token) {
			t.Fatalf("unexpected update outcome: %v", err)
		}
		if git(root, "rev-parse", "HEAD") != previous {
			t.Fatal("changed checkout on failure")
		}
		p, err := Next(root, "old")
		if err != nil || p != path || runIn(root, p) != "updated" {
			t.Fatal("lost working binary", err)
		}
	}
	write(main, "package main\nfunc broken(\n")
	git(upstream, "commit", "-am", "broken release")
	failed()
	write(main, "package main\nfunc main(){}\n")
	git(upstream, "-c", "commit.gpgsign=false", "commit", "-am", "unsigned")
	failed()
	dirty := filepath.Join(root, "local-work")
	write(dirty, "pending")
	failed()
	os.Remove(dirty)
	u.lock.Lock()
	if _, err = u.Prepare(ctx, c); err != ErrBusy {
		t.Fatal(err)
	}
	u.lock.Unlock()
	git(upstream, "checkout", "--orphan", "unrelated")
	git(upstream, "commit", "-m", "different history")
	c.Branch = "unrelated"
	failed()
}
