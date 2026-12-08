package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestRunHelpAndVersion(t *testing.T) {
	var stdout, stderr strings.Builder
	h := &host{
		stdout: &stdout,
		stderr: &stderr,
		args0:  "lsg",
	}
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })

	os.Args = []string{"lsg", "--help"}
	if code := run(h); code != 0 {
		t.Fatalf("help code=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "使い方") {
		t.Fatalf("help: %s", stdout.String())
	}
	if !strings.Contains(stdout.String(), "--all") || !strings.Contains(stdout.String(), "--proj") || !strings.Contains(stdout.String(), "--wh") || !strings.Contains(stdout.String(), "--user") {
		t.Fatalf("help missing flags: %s", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	old := version
	version = "v9.9.9"
	t.Cleanup(func() { version = old })
	os.Args = []string{"lsg", "--version"}
	if code := run(h); code != 0 {
		t.Fatalf("version code=%d", code)
	}
	if stdout.String() != "lsg v9.9.9\n" {
		t.Fatalf("version: %q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	os.Args = []string{"lsg", "--nope"}
	if code := run(h); code != 2 {
		t.Fatalf("unknown code=%d", code)
	}
}

func TestRunListsRepos(t *testing.T) {
	var stdout, stderr strings.Builder
	newer := time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC)
	older := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	h := &host{
		lookPath: func(string) (string, error) { return "/bin/tool", nil },
		userHome: func() (string, error) { return "/Users/demo", nil },
		readDir: func(path string) ([]os.DirEntry, error) {
			if path != "/Users/demo/Documents/GitHub" {
				t.Fatalf("root %s", path)
			}
			return []os.DirEntry{
				memDirEntry{name: "older", dir: true},
				memDirEntry{name: "newer", dir: true},
			}, nil
		},
		stat: func(path string) (os.FileInfo, error) {
			switch path {
			case "/Users/demo/Documents/GitHub":
				return memFileInfo{name: "GitHub", dir: true}, nil
			case "/Users/demo/Documents/GitHub/older":
				return memFileInfo{name: "older", dir: true, modTime: older}, nil
			case "/Users/demo/Documents/GitHub/newer":
				return memFileInfo{name: "newer", dir: true, modTime: newer}, nil
			default:
				return nil, os.ErrNotExist
			}
		},
		capture: func(cwd, name string, args ...string) (string, error) {
			if name == "gh" {
				return `{"isPrivate":false}`, nil
			}
			if name == "git" && len(args) > 0 && args[0] == "status" {
				return "", nil
			}
			if name == "git" && len(args) > 0 && args[0] == "rev-list" {
				return "0\t0", nil
			}
			return "", nil
		},
		stdout: &stdout,
		stderr: &stderr,
		args0:  "lsg",
	}
	oldArgs := os.Args
	os.Args = []string{"lsg"}
	t.Cleanup(func() { os.Args = oldArgs })

	if code := run(h); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	out := stdout.String()
	newerIdx := strings.Index(out, "newer")
	olderIdx := strings.Index(out, "older")
	if newerIdx < 0 || olderIdx < 0 || newerIdx > olderIdx {
		t.Fatalf("order: %s", out)
	}
	if !strings.Contains(out, "Checking GitHub repositories") {
		t.Fatalf("missing progress: %s", out)
	}
}

func TestRunProjFilter(t *testing.T) {
	var stdout, stderr strings.Builder
	now := time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC)
	h := &host{
		lookPath: func(string) (string, error) { return "/bin/tool", nil },
		readDir: func(path string) ([]os.DirEntry, error) {
			return []os.DirEntry{
				memDirEntry{name: "wht-ls-github", dir: true},
				memDirEntry{name: "proj-notes", dir: true},
			}, nil
		},
		stat: func(path string) (os.FileInfo, error) {
			return memFileInfo{name: path, dir: true, modTime: now}, nil
		},
		capture: func(cwd, name string, args ...string) (string, error) {
			if name == "gh" {
				return `{"isPrivate":false}`, nil
			}
			if name == "git" && len(args) > 0 && args[0] == "rev-parse" {
				return "true", nil
			}
			if name == "git" && len(args) > 0 && args[0] == "status" {
				return "", nil
			}
			if name == "git" && len(args) > 0 && args[0] == "rev-list" {
				return "0\t0", nil
			}
			return "", nil
		},
		stdout: &stdout,
		stderr: &stderr,
		args0:  "lsg",
	}
	oldArgs := os.Args
	os.Args = []string{"lsg", "--dir", "/repos", "--proj"}
	t.Cleanup(func() { os.Args = oldArgs })

	if code := run(h); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "proj-notes") {
		t.Fatalf("missing proj: %s", out)
	}
	if strings.Contains(out, "wht-ls-github") {
		t.Fatalf("wh repo should be filtered out: %s", out)
	}
}

func TestRunUserFilter(t *testing.T) {
	var stdout, stderr strings.Builder
	now := time.Date(2026, 9, 6, 0, 0, 0, 0, time.UTC)
	h := &host{
		lookPath: func(string) (string, error) { return "/bin/tool", nil },
		readDir: func(path string) ([]os.DirEntry, error) {
			return []os.DirEntry{
				memDirEntry{name: "plain", dir: true},
				memDirEntry{name: "proj-kept", dir: true},
				memDirEntry{name: "proj-other", dir: true},
				memDirEntry{name: "scratch", dir: true},
			}, nil
		},
		stat: func(path string) (os.FileInfo, error) {
			return memFileInfo{name: path, dir: true, modTime: now}, nil
		},
		capture: func(cwd, name string, args ...string) (string, error) {
			base := strings.TrimPrefix(cwd, "/repos/")
			if name == "gh" {
				switch base {
				case "plain", "proj-kept":
					return `{"isPrivate":false,"owner":{"login":"Windhole"}}`, nil
				case "proj-other":
					return `{"isPrivate":false,"owner":{"login":"other"}}`, nil
				default:
					return "", os.ErrNotExist
				}
			}
			if name == "git" && len(args) > 0 && args[0] == "rev-parse" {
				if base == "scratch" {
					return "", os.ErrNotExist
				}
				return "true", nil
			}
			if name == "git" && len(args) > 0 && args[0] == "status" {
				return "", nil
			}
			if name == "git" && len(args) > 0 && args[0] == "rev-list" {
				return "0\t0", nil
			}
			return "", nil
		},
		stdout: &stdout,
		stderr: &stderr,
		args0:  "lsg",
	}
	oldArgs := os.Args
	os.Args = []string{"lsg", "--dir", "/repos", "--user", "windhole", "--proj"}
	t.Cleanup(func() { os.Args = oldArgs })

	if code := run(h); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "proj-kept") {
		t.Fatalf("missing owned proj repo: %s", out)
	}
	for _, hidden := range []string{"plain", "proj-other", "scratch"} {
		if strings.Contains(out, hidden) {
			t.Fatalf("%s should be hidden: %s", hidden, out)
		}
	}
}

func TestRunMissingScanDir(t *testing.T) {
	var stdout, stderr strings.Builder
	h := &host{
		lookPath: func(string) (string, error) { return "/bin/tool", nil },
		stat:     func(path string) (os.FileInfo, error) { return nil, os.ErrNotExist },
		stdout:   &stdout,
		stderr:   &stderr,
		args0:    "lsg",
	}
	oldArgs := os.Args
	os.Args = []string{"lsg", "--dir", "/missing"}
	t.Cleanup(func() { os.Args = oldArgs })

	if code := run(h); code != 1 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stderr.String(), "/missing") {
		t.Fatalf("stderr: %s", stderr.String())
	}
}
