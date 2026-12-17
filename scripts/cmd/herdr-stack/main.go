// Command herdr-stack rebuilds herdr's patch stack as a git branch and writes
// it back as patch files. The patch files under home-manager/patches/ are the
// source of truth; the stack branch is a disposable working copy.
//
//	herdr-stack build  --repo <herdr git repo> --worktree <new dir> --branch <new branch>
//	herdr-stack export --worktree <stack worktree>
//
// build checks out the flake.lock-pinned herdr rev and applies the herdr.nix
// patch list one patch per commit (commit subject = patch file name). Edit or
// add commits on top, then export regenerates every patch file from the stack.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/sunagawasei/dotfiles/scripts/internal/herdrdeploy"
	"github.com/sunagawasei/dotfiles/scripts/internal/herdrstack"
)

const (
	exitOK    = 0
	exitNG    = 1
	exitInput = 2
)

// gitRunner runs git in dir and returns stdout. It is a field of env so tests
// can replace it.
type gitRunner func(dir string, args ...string) ([]byte, error)

type env struct {
	git    gitRunner
	flake  string
	stdout io.Writer
	stderr io.Writer
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "herdr-stack: cannot resolve home directory:", err)
		os.Exit(exitInput)
	}
	e := &env{git: runGit, flake: filepath.Join(home, ".config"), stdout: os.Stdout, stderr: os.Stderr}
	os.Exit(e.run(os.Args[1:]))
}

func runGit(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return out.Bytes(), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errBuf.String()))
	}
	return out.Bytes(), nil
}

// absolute resolves paths against the current directory once, because the git
// commands below run in different directories and would read a relative path
// from different bases.
func absolute(paths ...*string) error {
	for _, p := range paths {
		if *p == "" {
			continue
		}
		abs, err := filepath.Abs(*p)
		if err != nil {
			return err
		}
		*p = abs
	}
	return nil
}

func (e *env) run(args []string) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(e.stderr, "usage: herdr-stack build|export [flags]")
		return exitInput
	}
	switch args[0] {
	case "build":
		return e.build(args[1:])
	case "export":
		return e.export(args[1:])
	default:
		_, _ = fmt.Fprintf(e.stderr, "herdr-stack: unknown command %q\n", args[0])
		return exitInput
	}
}

// config reads the pinned rev and the ordered patch list.
func (e *env) config() (rev string, patches []string, err error) {
	lock, err := os.ReadFile(filepath.Join(e.flake, "flake.lock"))
	if err != nil {
		return "", nil, err
	}
	if rev, err = herdrdeploy.LockedRev(lock, "herdr"); err != nil {
		return "", nil, err
	}
	nix, err := os.ReadFile(filepath.Join(e.flake, "home-manager", "herdr.nix"))
	if err != nil {
		return "", nil, err
	}
	patches, err = herdrstack.ParsePatchList(nix)
	return rev, patches, err
}

func (e *env) build(args []string) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	repo := fs.String("repo", os.Getenv("HERDR_SRC_REPO"), "herdr の git リポジトリ(環境変数 HERDR_SRC_REPO でも指定可)")
	worktree := fs.String("worktree", "", "作成する worktree のパス(未作成であること)")
	branch := fs.String("branch", "", "作成する stack ブランチ名")
	fs.StringVar(&e.flake, "flake", e.flake, "設定リポジトリのパス")
	if fs.Parse(args) != nil {
		return exitInput
	}
	if *repo == "" || *worktree == "" || *branch == "" {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack build: --repo / --worktree / --branch が必要")
		return exitInput
	}
	if err := absolute(repo, worktree, &e.flake); err != nil {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack build:", err)
		return exitInput
	}
	rev, patches, err := e.config()
	if err != nil {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack build:", err)
		return exitInput
	}
	if _, err := e.git(*repo, "worktree", "add", "-b", *branch, *worktree, rev); err != nil {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack build:", err)
		return exitNG
	}
	for i, name := range patches {
		file := filepath.Join(e.flake, "home-manager", "patches", name)
		if _, err := e.git(*worktree, "apply", "--index", "--whitespace=nowarn", file); err != nil {
			_, _ = fmt.Fprintf(e.stderr, "herdr-stack build: patch %d/%d (%s) failed; worktree kept at %s\n  %v\n", i+1, len(patches), name, *worktree, err)
			return exitNG
		}
		if _, err := e.git(*worktree,
			"-c", "user.name=herdr-stack", "-c", "user.email=herdr-stack@localhost", "-c", "commit.gpgsign=false",
			"commit", "--quiet", "--no-verify", "-m", name); err != nil {
			_, _ = fmt.Fprintf(e.stderr, "herdr-stack build: commit of %s failed: %v\n", name, err)
			return exitNG
		}
	}
	_, _ = fmt.Fprintf(e.stdout, "built %d patches on %s at %s (base %s)\n", len(patches), *branch, *worktree, rev)
	return exitOK
}

func (e *env) export(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	worktree := fs.String("worktree", "", "stack worktree のパス")
	overwrite := fs.Bool("overwrite", false, "git で未 commit の正本パッチも上書きする")
	fs.StringVar(&e.flake, "flake", e.flake, "設定リポジトリのパス")
	if fs.Parse(args) != nil {
		return exitInput
	}
	if *worktree == "" {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack export: --worktree が必要")
		return exitInput
	}
	if err := absolute(worktree, &e.flake); err != nil {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
		return exitInput
	}
	rev, listed, err := e.config()
	if err != nil {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
		return exitInput
	}
	if status, err := e.git(*worktree, "status", "--porcelain"); err != nil || len(bytes.TrimSpace(status)) > 0 {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack export: worktree に未 commit の変更がある(commit してから実行する)")
		return exitNG
	}
	log, err := e.git(*worktree, "log", "--reverse", "--format=%H %s", rev+"..HEAD")
	if err != nil {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
		return exitNG
	}
	var shas, subjects []string
	for line := range strings.SplitSeq(strings.TrimSpace(string(log)), "\n") {
		sha, subject, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		if err := herdrstack.ValidateSubject(subject); err != nil {
			_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
			return exitNG
		}
		shas = append(shas, sha)
		subjects = append(subjects, subject)
	}
	if err := herdrstack.CheckStack(subjects, listed); err != nil {
		_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
		return exitNG
	}
	// Render everything before writing so a failure leaves the patch directory untouched.
	rendered := make([][]byte, len(shas))
	for i, sha := range shas {
		if rendered[i], err = e.git(*worktree, "diff", "--no-color", "--no-ext-diff", "--abbrev=8", sha+"^", sha); err != nil {
			_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
			return exitNG
		}
	}
	dir := filepath.Join(e.flake, "home-manager", "patches")
	type pending struct {
		name    string
		path    string
		content []byte
		exists  bool
	}
	var todo []pending
	for i, name := range subjects {
		path := filepath.Join(dir, name)
		content := rendered[i]
		old, err := os.ReadFile(path)
		switch {
		case err == nil:
			// 先頭の手書きコメント(diff --git より前)は stack に載らないため引き継ぐ。
			content = append(leadingComment(old), content...)
			if bytes.Equal(old, content) {
				continue
			}
		case !errors.Is(err, os.ErrNotExist):
			_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
			return exitNG
		}
		todo = append(todo, pending{name, path, content, err == nil})
	}
	// 正本を別の作業で編集中なら、上書きで失われる。書き始める前に全件を確認する。
	if !*overwrite {
		for _, t := range todo {
			if !t.exists {
				continue
			}
			status, err := e.git(e.flake, "status", "--porcelain", "--untracked-files=all", "--", t.path)
			if err != nil {
				_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
				return exitNG
			}
			if len(bytes.TrimSpace(status)) > 0 {
				_, _ = fmt.Fprintf(e.stderr, "herdr-stack export: %s に未 commit の変更がある(上書きするなら --overwrite)\n", t.name)
				return exitNG
			}
		}
	}
	for _, t := range todo {
		if err := os.WriteFile(t.path, t.content, 0o644); err != nil {
			_, _ = fmt.Fprintln(e.stderr, "herdr-stack export:", err)
			return exitNG
		}
		_, _ = fmt.Fprintln(e.stdout, "wrote", t.name)
	}
	changed := len(todo)
	_, _ = fmt.Fprintf(e.stdout, "exported %d patches (%d changed)\n", len(subjects), changed)
	return exitOK
}

// leadingComment returns the bytes of a patch file before its first
// "diff --git" line (hand-written explanation that a commit cannot carry).
func leadingComment(patch []byte) []byte {
	if bytes.HasPrefix(patch, []byte("diff --git")) {
		return nil
	}
	if before, _, ok := bytes.Cut(patch, []byte("\ndiff --git")); ok {
		return append(before, '\n')
	}
	return nil
}
