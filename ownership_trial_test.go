//go:build trial

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Each isolated client sees a private read-only launcher record. Both
// registries live next to the same controller-owned assignments directory.
func (x *fixture) client(t *testing.T, task, chat string) Repo {
	t.Helper()
	x.project["Native"] = true
	x.save()
	cfg := filepath.Join(x.dir, task+"-"+chat+".json")
	policy, err := os.ReadFile(x.config)
	if err != nil {
		t.Fatal(err)
	}
	put(t, cfg, string(policy))
	if chat != "" {
		data, err := json.Marshal(map[string]any{"Project": "Elm", "Common": filepath.Join(x.main, ".git"), "Task": task, "Chat": chat, "Create": true})
		if err != nil {
			t.Fatal(err)
		}
		put(t, cfg+".session", string(data))
	}
	r, err := loadRepo(cfg, "Elm")
	if err != nil {
		t.Fatalf("native project registry: %v", err)
	}
	return r
}

func runOwner(r Repo, task string, job func(string, []byte) ([]byte, error)) error {
	return delegate(r.Config, r.Name, task, strings.NewReader("change tracked to result and check it"), &bytes.Buffer{}, job)
}

func TestOwnerRestartAndEdit(t *testing.T) {
	x := setup(t)
	owners := []Repo{x.client(t, "one", "alpha"), x.client(t, "two", "beta")}
	var paths []string
	for i, r := range owners {
		_, args := x.native(t, []string{"af01", "task-slug"}[i])
		v := r.admitNative(x.main, args)
		if v.Decision != "reserved" {
			t.Fatal(v)
		}
		paths = append(paths, v.Path)
	}
	inventory := testGit(t, x.main, "worktree", "list", "--porcelain")
	for i, r := range owners {
		task := []string{"one", "two"}[i]
		for restart := 0; restart < 2; restart++ {
			err := runOwner(r, task, func(path string, _ []byte) ([]byte, error) {
				if path != paths[i] {
					t.Fatalf("wrong checkout %q", path)
				}
				if i == 0 {
					c := fenced(path, "/bin/sh", "-ec", "printf 'result\\n' > tracked; test \"$(cat tracked)\" = result")
					if out, e := c.CombinedOutput(); e != nil {
						t.Fatalf("worker %s %v", out, e)
					}
				}
				return []byte(`{"status":"PASS","summary":"checked","checks":["contents"]}`), nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	for path, want := range map[string]string{x.main: "base\n", paths[0]: "result\n", paths[1]: "base\n"} {
		data, err := os.ReadFile(filepath.Join(path, "tracked"))
		if err != nil || string(data) != want {
			t.Fatal(path, string(data), err)
		}
	}
	if testGit(t, x.main, "status", "--porcelain") != "" || testGit(t, x.main, "worktree", "list", "--porcelain") != inventory {
		t.Fatal("primary or inventory changed")
	}
	never := func(string, []byte) ([]byte, error) { t.Fatal("unauthorised edit"); return nil, nil }
	a, b := owners[0].Config+".session", owners[1].Config+".session"
	first, _ := os.ReadFile(a)
	second, _ := os.ReadFile(b)
	put(t, a, string(second))
	put(t, b, string(first))
	for i, r := range owners {
		if runOwner(r, []string{"one", "two"}[i], never) == nil {
			t.Fatal("swapped sessions")
		}
		if err := os.Remove(r.Config + ".session"); err != nil {
			t.Fatal(err)
		}
		if runOwner(r, []string{"one", "two"}[i], never) == nil {
			t.Fatal("missing session")
		}
	}
	if testGit(t, x.main, "worktree", "list", "--porcelain") != inventory {
		t.Fatal("created on mismatch")
	}
}

func TestVerifiedThirdSlot(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprintf("reverse-%v", reverse), func(t *testing.T) {
			x := setup(t)
			for _, s := range []string{"a", "b"} {
				testGit(t, x.main, "worktree", "add", "-q", "--detach", filepath.Join(x.dir, s))
			}
			missing := x.client(t, "unknown", "")
			_, bad := x.native(t, "unverified")
			if v := missing.admitNative(x.main, bad); v.Forwarded || v.Decision != "denied" {
				t.Fatal(v)
			}
			x.verifyPath(bad[9], false)
			owners := []Repo{x.client(t, "desk", "alpha"), x.client(t, "cli", "beta")}
			_, desk := x.native(t, "abc1")
			_, cli := x.native(t, "cli-4")
			cli = append(cli[:9:9], "--no-checkout", cli[9], testGit(t, x.main, "rev-parse", "HEAD"))
			inputs := [][]string{desk, cli}
			start := make(chan struct{})
			events := make(chan nativeEvent, 2)
			for n := 0; n < 2; n++ {
				i := n
				if reverse {
					i = 1 - n
				}
				go func() { <-start; events <- owners[i].admitNative(x.main, inputs[i]) }()
			}
			close(start)
			got := map[string]int{}
			for n := 0; n < 2; n++ {
				v := <-events
				got[v.Decision]++
				if v.Decision == "capacity" {
					if v.Forwarded {
						t.Fatal(v)
					}
					x.verifyPath(v.Path, false)
					loser := "cli"
					if v.Path == desk[9] {
						loser = "desk"
					}
					x.verifyPath(owners[0].record(loser), false)
				}
				if v.Decision == "reserved" && (v.Before != 2 || v.After != 3 || !v.Forwarded) {
					t.Fatal(v)
				}
			}
			if got["reserved"] != 1 || got["capacity"] != 1 {
				t.Fatal(got)
			}
			if strings.Count(testGit(t, x.main, "worktree", "list", "--porcelain"), "worktree ") != 4 {
				t.Fatal("wrong inventory")
			}
		})
	}
}

func TestNativeOwnerRejection(t *testing.T) {
	for _, risk := range []string{"missing", "different-chat", "same-chat", "wrong-common", "outside", "redirect", "missing-assignment", "interrupted", "no-checkout", "resume-only", "unsafe-session", "changed-head"} {
		t.Run(risk, func(t *testing.T) {
			x := setup(t)
			r := x.client(t, "one", "alpha")
			_, args := x.native(t, "abc1")
			session := r.Config + ".session"
			data, err := os.ReadFile(session)
			if err != nil {
				t.Fatal(err)
			}
			switch risk {
			case "missing":
				if err := os.Remove(session); err != nil {
					t.Fatal(err)
				}
			case "unsafe-session":
				if err := os.Chmod(session, 0666); err != nil {
					t.Fatal(err)
				}
			case "resume-only":
				put(t, session, strings.Replace(string(data), "true", "false", 1))
			case "wrong-common":
				other := setup(t)
				put(t, session, strings.Replace(string(data), r.Common, filepath.Join(other.main, ".git"), 1))
			case "outside":
				args[9] = filepath.Join(x.dir, "abc1", filepath.Base(x.main))
			case "redirect":
				dir := filepath.Dir(args[9])
				if err := os.Rename(dir, dir+"-other"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(dir+"-other", dir); err != nil {
					t.Fatal(err)
				}
			case "interrupted":
				// Simulate loss of contact between the durable reservation and Git.
				for _, n := range []string{"a", "b"} {
					testGit(t, x.main, "worktree", "add", "--detach", "-q", filepath.Join(x.dir, n))
				}
				if err := os.MkdirAll(r.State, 0700); err != nil {
					t.Fatal(err)
				}
				record, _ := json.Marshal(map[string]any{"Task": "lost", "Chat": "other", "Common": r.Common, "Pending": true, "Checkout": filepath.Join(x.root, "lost", filepath.Base(r.Root)), "Branch": "DETACHED", "Head": testGit(t, x.main, "rev-parse", "HEAD")})
				put(t, r.record("lost"), string(record))
			default:
				if risk == "no-checkout" {
					args = append(args[:9:9], "--no-checkout", args[9], args[10])
				}
				v := r.admitNative(x.main, args)
				if v.Decision != "reserved" {
					t.Fatal(v)
				}
				switch risk {
				case "different-chat":
					r = x.client(t, "one", "beta")
				case "same-chat":
					r = x.client(t, "two", "alpha")
				case "missing-assignment":
					if err := os.Remove(r.record("one")); err != nil {
						t.Fatal(err)
					}
					put(t, session, strings.Replace(string(data), "true", "false", 1))
				case "changed-head":
					testGit(t, v.Path, "commit", "--allow-empty", "-qm", "unexpected")
				}
				_, args = x.native(t, "other")
			}
			before := testGit(t, x.main, "worktree", "list", "--porcelain")
			v := r.admitNative(x.main, args)
			if v.Forwarded || v.Decision == "reserved" || v.Reason == "" {
				t.Fatal(v)
			}
			if risk == "interrupted" && v.Decision != "capacity" {
				t.Fatal(v)
			}
			if risk != "same-chat" {
				if err := runOwner(r, "one", func(string, []byte) ([]byte, error) { t.Fatal("writer started"); return nil, nil }); err == nil {
					t.Fatal("writer not blocked")
				}
			}
			if testGit(t, x.main, "worktree", "list", "--porcelain") != before {
				t.Fatal("changed inventory")
			}
			x.verifyPath(args[9], false)
		})
	}
}

func TestRegisteredReservationAndResumeAtCapacity(t *testing.T) {
	x := setup(t)
	testGit(t, x.main, "worktree", "add", "-q", "--detach", filepath.Join(x.dir, "old"))
	r := x.client(t, "one", "alpha")
	_, args := x.native(t, "abc1")
	dest := args[9]
	cli := append(args[:9:9], "--no-checkout", dest, args[10])
	if v := r.admitNative(x.main, cli); v.Decision != "reserved" {
		t.Fatal(v)
	}
	testGit(t, dest, "checkout", "-q", "--detach", "HEAD")
	second := x.client(t, "two", "beta")
	_, args = x.native(t, "abc2")
	if v := second.admitNative(x.main, args); v.Decision != "reserved" || v.After != 3 {
		t.Fatal("registered reservation counted twice", v)
	}
	for _, op := range []string{"claim", "verify", "claim"} {
		var out bytes.Buffer
		if err := dispatch(r.Config, op, r.Name, "one", strings.NewReader(""), &out); err != nil || !strings.Contains(out.String(), dest) {
			t.Fatal(err, out.String())
		}
	}
	_, args = x.native(t, "abc3")
	if v := r.admitNative(x.main, args); v.Forwarded || v.Decision == "reserved" {
		t.Fatal("duplicate", v)
	}
	x.verifyPath(args[9], false)
	if err := runOwner(r, "one", func(string, []byte) ([]byte, error) { return nil, os.ErrClosed }); err == nil {
		t.Fatal("lost worker reported success")
	}
	if err := runOwner(r, "one", func(string, []byte) ([]byte, error) { t.Fatal("interrupted writer resumed"); return nil, nil }); err == nil {
		t.Fatal("busy lease cleared")
	}
}

func TestGrantChangedSinceLoad(t *testing.T) {
	x := setup(t)
	first := x.client(t, "one", "alpha")
	other := x.client(t, "two", "beta")
	_, args := x.native(t, "a123")
	replacement, err := os.ReadFile(other.Config + ".session")
	if err != nil {
		t.Fatal(err)
	}
	// The caller loaded its identity before the controller acquired the lock.
	put(t, first.Config+".session", string(replacement))
	if v := first.admitNative(x.main, args); v.Forwarded || v.Decision != "denied" {
		t.Fatal("admitted replacement grant", v)
	}
	x.verifyPath(args[9], false)
	x.verifyPath(first.record("two"), false)
}

func TestInterruptedWinner(t *testing.T) {
	if cfg := os.Getenv("WT_TRIAL_CHILD"); cfg != "" {
		// Lose the launcher immediately after the durable writer lease.
		err := delegate(cfg, "Elm", "third", strings.NewReader("fixture"), &bytes.Buffer{}, func(path string, _ []byte) ([]byte, error) {
			put(t, filepath.Join(path, "recovery"), "keep")
			os.Exit(42)
			return nil, nil
		})
		t.Fatalf("lost launcher test did not reach worker: %v", err)
	}
	x := setup(t)
	first := x.client(t, "first", "alpha")
	_, args := x.native(t, "abc1")
	if v := first.admitNative(x.main, args); v.Decision != "reserved" {
		t.Fatal(v)
	}
	testGit(t, x.main, "worktree", "add", "--detach", "-q", filepath.Join(x.dir, "old"))
	winner := x.client(t, "third", "beta")
	_, args = x.native(t, "abc3")
	v := winner.admitNative(x.main, args)
	if v.Decision != "reserved" || v.After != 3 {
		t.Fatal(v)
	}
	before := testGit(t, x.main, "worktree", "list", "--porcelain")
	child := exec.Command(os.Args[0], "-test.run=^TestInterruptedWinner$")
	child.Env = append(os.Environ(), "WT_TRIAL_CHILD="+winner.Config)
	out, err := child.CombinedOutput()
	if err == nil || child.ProcessState == nil || child.ProcessState.ExitCode() != 42 {
		t.Fatalf("launcher: %v %s", err, out)
	}
	if err := runOwner(winner, "third", func(string, []byte) ([]byte, error) { t.Fatal("uncertain writer restarted"); return nil, nil }); err == nil {
		t.Fatal("interrupted worker reused")
	}
	_, args = x.native(t, "abc4")
	if v := x.client(t, "fourth", "gamma").admitNative(x.main, args); v.Forwarded || v.Decision != "capacity" {
		t.Fatal(v)
	}
	if err := dispatch(first.Config, "claim", "Elm", "first", strings.NewReader(""), &bytes.Buffer{}); err != nil {
		t.Fatal("existing owner could not resume", err)
	}
	if data, e := os.ReadFile(filepath.Join(v.Path, "recovery")); e != nil || string(data) != "keep" {
		t.Fatal("lost pending edit")
	}
	if testGit(t, x.main, "worktree", "list", "--porcelain") != before {
		t.Fatal("lost worktree after interruption")
	}
}

func TestCLICheckoutConfig(t *testing.T) {
	x := setup(t)
	r := x.client(t, "one", "alpha")
	_, args := x.native(t, "a1b2")
	v := r.admitNative(x.main, args)
	if v.Decision != "reserved" {
		t.Fatal(v)
	}
	cfg := filepath.Join(v.GitDir, "config.worktree")
	exact := "[core]\n\tworktree = " + v.Path + "\n"
	testGit(t, x.main, "config", "extensions.worktreeConfig", "true")
	for _, bad := range []string{exact + "[other]\n\tkey = extra\n", strings.Replace(exact, v.Path, x.main, 1)} {
		put(t, cfg, bad)
		if err := dispatch(r.Config, "claim", r.Name, "one", strings.NewReader(""), &bytes.Buffer{}); err == nil {
			t.Fatal("accepted unexpected worktree config")
		}
	}
	put(t, cfg, exact)
	if err := dispatch(r.Config, "claim", r.Name, "one", strings.NewReader(""), &bytes.Buffer{}); err != nil {
		t.Fatal("rejected pinned CLI path", err)
	}
	if err := os.Remove(cfg); err != nil {
		t.Fatal(err)
	}
	if err := dispatch(r.Config, "verify", r.Name, "one", strings.NewReader(""), &bytes.Buffer{}); err == nil {
		t.Fatal("pinned config disappeared")
	}
	if err := os.Symlink(filepath.Join(x.dir, "link"), cfg); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(x.dir, "link"), exact)
	if err := dispatch(r.Config, "verify", r.Name, "one", strings.NewReader(""), &bytes.Buffer{}); err == nil {
		t.Fatal("symlink config accepted")
	}
}
