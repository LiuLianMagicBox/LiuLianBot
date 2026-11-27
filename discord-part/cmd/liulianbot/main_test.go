package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The first worker requests an update. Its replacement must receive EOF when the
// supervisor stops, including on Windows where a Unix signal is unavailable.
func TestSupervisedRestartAndGracefulStop(t *testing.T) {
	root := t.TempDir()
	name := "liulianbot"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	sha := strings.Repeat("a", 40)
	release := filepath.Join(root, "build", "releases", sha, name)
	if err := os.MkdirAll(filepath.Dir(release), 0755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "worker.go")
	const worker = `package main
import ("io"; "os"; "path/filepath"; "strings")
func main() {
  if len(os.Args) != 4 || os.Args[1] != "-root" || os.Args[3] != "serve" || os.Getenv("LIULIAN_SUPERVISED") != "1" { os.Exit(2) }
  root := os.Args[2]
  write := func(name, data string) { if os.WriteFile(filepath.Join(root,name), []byte(data), 0600) != nil { os.Exit(3) } }
  if filepath.Base(filepath.Dir(os.Args[0])) != strings.Repeat("a",40) {
    write("build/active", strings.Repeat("a",40))
    os.Exit(75)
  }
  write("ready", "yes")
  if _, err := io.Copy(io.Discard, os.Stdin); err != nil { os.Exit(4) }
  write("stopped", "yes")
}`
	if err := os.WriteFile(src, []byte(worker), 0600); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(root, "build", name)
	if out, err := exec.Command("go", "build", "-o", old, src).CombinedOutput(); err != nil {
		t.Fatalf("build test worker: %v\n%s", err, out)
	}
	if err := os.Link(old, release); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(context.Background(), 15*time.Second)
	defer stop()
	done := make(chan error, 1)
	go func() { _, err := supervise(ctx, root, old); done <- err }()
	for {
		if _, err := os.Stat(filepath.Join(root, "ready")); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("supervisor stopped before launching release: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(20 * time.Millisecond):
		}
	}
	stop()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "stopped")); err != nil {
		t.Fatal("release did not shut down cleanly", err)
	}
}
