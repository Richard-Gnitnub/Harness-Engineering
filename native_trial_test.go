//go:build trial

package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func (x *fixture) native(t *testing.T, bucket string) (Repo, []string) {
	t.Helper()
	r, err := loadRepo(x.config, "Elm")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(x.root, bucket)
	if err = os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, filepath.Base(x.main))
	return r, []string{"-c", "safe.bareRepository=explicit", "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=", "worktree", "add", "--detach", dest, "refs/heads/main"}
}

func TestNativeAdmission(t *testing.T) {
	x := setup(t)
	x.claim("first")
	x.claim("second")
	r, desk := x.native(t, "task-slug")
	_, cli := x.native(t, "a0b3")
	cli = append(cli[:9], "--no-checkout", cli[9], testGit(t, x.main, "rev-parse", "HEAD"))
	done := make(chan nativeEvent, 2)
	var wg sync.WaitGroup
	for _, args := range [][]string{desk, cli} {
		wg.Add(1)
		go func() { defer wg.Done(); done <- r.admitNative(x.main, args) }()
	}
	wg.Wait()
	close(done)
	decisions := map[string]int{}
	for v := range done {
		decisions[v.Decision]++
		switch v.Decision {
		case "reserved":
			if v.Before != 2 || v.After != 3 || v.GitDir == "" || v.Head != testGit(t, x.main, "rev-parse", "HEAD") {
				t.Fatal(v)
			}
			x.verifyPath(v.Path, true)
		case "capacity":
			if v.Before != 3 || v.After != 3 || v.Forwarded {
				t.Fatal(v)
			}
			x.verifyPath(v.Path, false)
		default:
			t.Fatal(v)
		}
	}
	if decisions["reserved"] != 1 || decisions["capacity"] != 1 {
		t.Fatal(decisions)
	}
	x.must("verify", "first")
}

func TestNativeLocationAndIdentity(t *testing.T) {
	for _, risk := range []string{"outside", "nested", "wrong-name", "symlink", "existing", "bad-revision", "untrusted-options", "alias", "parent-checkout", "reserved-folder", "branch", "wrong-cwd", "retarget", "broken-registration", "manual-over-cap"} {
		t.Run(risk, func(t *testing.T) {
			x := setup(t)
			r, argv := x.native(t, "abcd")
			dest := argv[9]
			cwd := x.main
			switch risk {
			case "outside":
				argv[9] = filepath.Join(x.dir, "elsewhere")
			case "nested":
				argv[9] = filepath.Join(x.root, "one", "two", filepath.Base(x.main))
			case "wrong-name":
				argv[9] = filepath.Join(filepath.Dir(dest), "different")
			case "symlink":
				if e := os.Rename(filepath.Dir(dest), filepath.Join(x.dir, "other")); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink(filepath.Join(x.dir, "other"), filepath.Dir(dest)); e != nil {
					t.Fatal(e)
				}
			case "existing":
				if e := os.Mkdir(dest, 0700); e != nil {
					t.Fatal(e)
				}
			case "bad-revision":
				argv[10] = strings.Repeat("a", 40)
			case "untrusted-options":
				argv[1] = "core.worktree=" + x.dir
			case "alias":
				argv = []string{"-c", "alias.make=worktree add --detach", "make", dest, "refs/heads/main"}
			case "parent-checkout":
				if e := os.Remove(filepath.Dir(dest)); e != nil {
					t.Fatal(e)
				}
				testGit(t, x.main, "worktree", "add", "--detach", "-q", x.root)
				if e := os.Mkdir(filepath.Dir(dest), 0700); e != nil {
					t.Fatal(e)
				}
			case "reserved-folder":
				testGit(t, x.main, "worktree", "add", "--detach", "-q", filepath.Join(filepath.Dir(dest), "other"))
			case "branch":
				argv[8] = "-b"
			case "wrong-cwd":
				cwd = x.dir
			case "retarget":
				x.project["target"] = "refs/heads/fallback"
				x.save()
			case "broken-registration":
				if e := os.MkdirAll(filepath.Join(r.Common, "worktrees", "unknown"), 0700); e != nil {
					t.Fatal(e)
				}
			case "manual-over-cap":
				for _, n := range []string{"a", "b", "c", "d"} {
					testGit(t, x.main, "worktree", "add", "--detach", "-q", filepath.Join(x.dir, n))
				}
			}
			before := testGit(t, x.main, "worktree", "list", "--porcelain")
			v := r.admitNative(cwd, argv)
			if v.Forwarded || v.Decision == "reserved" || v.Reason == "" {
				t.Fatal(v)
			}
			if testGit(t, x.main, "worktree", "list", "--porcelain") != before {
				t.Fatal("Git mutated on refusal")
			}
		})
	}
}

func TestNativeDetachedCheckout(t *testing.T) {
	for _, mode := range []string{"desktop-shape", "cli-shape"} {
		t.Run(mode, func(t *testing.T) {
			x := setup(t)
			r, args := x.native(t, "auto-4567")
			dest := args[9]
			head := testGit(t, x.main, "rev-parse", "HEAD")
			if mode == "cli-shape" {
				args = append(args[:9], "--no-checkout", dest, head)
			}
			v := r.admitNative(x.main, args)
			if v.Decision != "reserved" || v.Before != 0 || v.After != 1 || !v.Forwarded || v.Path != dest || v.Head != head {
				t.Fatal(v)
			}
			x.verifyPath(filepath.Join(dest, "tracked"), mode == "desktop-shape")
			if testGit(t, dest, "branch", "--show-current") != "" {
				t.Fatal("wrong branch")
			}
			x.must("sweep", "")
			x.verifyPath(dest, true)
			if _, e := x.call("verify", "auto-4567"); e == nil {
				t.Fatal("reservation became ownership")
			}
		})
	}
}

func TestNativeRemovalEvidence(t *testing.T) {
	x := setup(t)
	r, args := x.native(t, "a92d")
	dest := args[9]
	dir := filepath.Dir(dest)
	before := testGit(t, x.main, "worktree", "list", "--porcelain")
	remove := append(args[:6:6], "worktree", "remove", "--force", dest)
	v := r.admitNative(dir, remove)
	if v.Operation != "remove" || !v.Force || v.Source != dir || v.Path != dest ||
		v.Decision != "denied" || v.Forwarded || v.Before != -1 || v.After != -1 {
		t.Fatal(v)
	}
	for _, invalid := range [][]string{
		append(append([]string{}, remove...), "extra"),
		{"worktree", "remove", "--force", "/private/do-not-log"},
		{"-c", "unknown=secret", "worktree", "remove", "--force", dest},
		{"worktree", "add", "--detach", "/private/do-not-log", "HEAD"},
	} {
		bad := r.admitNative(dir, invalid)
		if bad.Forwarded || bad.Decision != "denied" || bad.Path != "" || bad.Source != "" {
			t.Fatal(bad)
		}
	}
	if bad := r.admitNative(x.dir, remove); bad.Source != "" || bad.Forwarded {
		t.Fatal(bad)
	}
	if got := testGit(t, x.main, "worktree", "list", "--porcelain"); got != before {
		t.Fatal("denied removal changed registrations")
	}
	// A request against an existing registered checkout must also stay denied.
	if v = r.admitNative(x.main, args); v.Decision != "reserved" || v.Operation != "add" || v.Source != x.main || v.Force {
		t.Fatal(v)
	}
	if v = r.admitNative(dir, remove); v.Decision != "denied" || v.Forwarded {
		t.Fatal(v)
	}
	x.verifyPath(filepath.Join(dest, "tracked"), true)
}
