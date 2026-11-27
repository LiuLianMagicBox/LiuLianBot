package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/bot"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/config"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/r6"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/update"
	dg "github.com/bwmarrin/discordgo"
)

const restartCode = 75

func main() {
	code, err := entry()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(code)
}

func entry() (int, error) {
	dir := flag.String("root", "", "repository root containing discord-part and shared")
	flag.Parse()
	args := flag.Args()
	action := "run"
	if len(args) > 0 {
		action = args[0]
	}
	switch action {
	case "version":
		fmt.Println("LiuLianBot", runtime.Version(), "DiscordGo", dg.VERSION)
		return 0, nil
	case "commands":
		return 0, bot.CommandDocs(os.Stdout)
	case "run", "serve", "r6":
	default:
		return 1, fmt.Errorf("usage: liulianbot [-root directory] [run|version|commands|r6 maps|operators|all]")
	}
	root, err := findRoot(*dir)
	if err != nil {
		return 1, err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	switch action {
	case "run":
		self, err := os.Executable()
		if err != nil {
			return 1, err
		}
		return supervise(ctx, root, self)
	case "r6":
		if len(args) != 2 || !slices.Contains([]string{"maps", "operators", "all"}, args[1]) {
			return 1, errors.New("usage: liulianbot r6 maps|operators|all")
		}
		catalog, err := r6.Open(filepath.Join(root, "shared", "r6"))
		if err != nil {
			return 1, err
		}
		kinds := []string{args[1]}
		if args[1] == "all" {
			kinds = []string{"maps", "operators"}
		}
		var errs []error
		for _, kind := range kinds {
			n, e := catalog.Refresh(ctx, kind)
			if e != nil {
				errs = append(errs, fmt.Errorf("%s: %w", kind, e))
			} else {
				fmt.Printf("%s: %d\n", kind, n)
			}
		}
		return 0, errors.Join(errs...)
	}
	if os.Getenv("LIULIAN_SUPERVISED") == "1" {
		go func() { _, _ = io.Copy(io.Discard, os.Stdin); cancel() }()
	}
	cfgFile := os.Getenv("DISCORD_CONFIG_PATH")
	if cfgFile == "" {
		cfgFile = filepath.Join(root, "discord-part", "config.json")
	}
	cs, err := config.Open(cfgFile)
	if err != nil {
		return 1, err
	}
	cfg, err := cs.Current()
	if err != nil {
		return 1, err
	}
	if cfg.Token == "" || cfg.Token == "your-token-here" {
		return 1, errors.New("set token in the Discord bot configuration")
	}
	var loglevel slog.Level
	switch strings.ToUpper(cfg.LoggingLevel) {
	case "DEBUG":
		loglevel = slog.LevelDebug
	case "INFO":
		loglevel = slog.LevelInfo
	case "ERROR", "CRITICAL":
		loglevel = slog.LevelError
	default:
		loglevel = slog.LevelWarn
	}
	writer := io.Writer(os.Stderr)
	if os.Getenv("LIULIAN_LOG_REDIRECT") != "1" {
		logs := filepath.Join(root, "logs")
		if err = os.MkdirAll(logs, 0750); err != nil {
			return 1, err
		}
		file, err := os.OpenFile(filepath.Join(logs, "bot_"+time.Now().Format("20060102")+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return 1, err
		}
		defer file.Close()
		writer = io.MultiWriter(os.Stderr, file)
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(writer, &slog.HandlerOptions{Level: loglevel})))
	catalog, err := r6.Open(filepath.Join(root, "shared", "r6"))
	if err != nil {
		return 1, err
	}
	db, err := storage.Open(ctx, filepath.Join(root, "shared", "database", "config.json"))
	if err != nil {
		return 1, err
	}
	defer db.Close()
	slog.Info("MySQL migrations completed")
	b, err := bot.New(root, cs, db, catalog)
	if err != nil {
		return 1, err
	}
	restart, err := b.Run(ctx)
	if restart {
		return restartCode, err
	}
	return 0, err
}

func findRoot(dir string) (string, error) {
	if dir != "" {
		return filepath.Abs(dir)
	}
	cwd, _ := os.Getwd()
	exe, _ := os.Executable()
	for _, start := range []string{cwd, filepath.Dir(exe)} {
		for d := start; d != ""; d = filepath.Dir(d) {
			if _, err := os.Stat(filepath.Join(d, "discord-part", "default_config.json")); err == nil {
				return d, nil
			}
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	return "", errors.New("repository root not found, pass -root")
}

func supervise(ctx context.Context, root, self string) (int, error) {
	for ctx.Err() == nil {
		path, err := update.Next(root, self)
		if err != nil {
			return 1, err
		}
		cmd := exec.Command(path, "-root", root, "serve")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "LIULIAN_SUPERVISED=1")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		pipe, err := cmd.StdinPipe()
		if err != nil {
			return 1, err
		}
		if err = cmd.Start(); err != nil {
			pipe.Close()
			return 1, err
		}
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-ctx.Done():
			pipe.Close()
			select {
			case <-done:
			case <-time.After(20 * time.Second):
				_ = cmd.Process.Kill()
				<-done
			}
			return 0, nil
		case err = <-done:
			pipe.Close()
			if err == nil {
				return 0, nil
			}
			var e *exec.ExitError
			if errors.As(err, &e) && e.ExitCode() == restartCode {
				continue
			}
			return 1, err
		}
	}
	return 0, nil
}
