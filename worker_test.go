package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOrdinaryWorkerAndDuplicateLease(t *testing.T) {
	x := setup(t)
	a := x.claim("one")
	assignment := x.must("verify", "one")
	if !strings.Contains(assignment, a) {
		t.Fatal(assignment)
	}
	job := func(path string, in []byte) ([]byte, error) {
		if path != a {
			t.Fatalf("wrong checkout: %s", path)
		}
		if _, err := x.call("claim", "one"); err == nil {
			t.Fatal("second writer accepted")
		}
		x.proof(a, "one")
		x.call("sweep", "")
		x.verifyPath(a, true)
		put(t, filepath.Join(path, "result.md"), "edited by worker")
		return []byte("{\"status\":\"PASS\",\"summary\":\"saved\",\"checks\":[\"example\"]}"), nil
	}
	var out bytes.Buffer
	if err := delegate(x.config, "Elm", "one", strings.NewReader("test scope and checks"), &out, job); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "saved") {
		t.Fatal(out.String())
	}
	x.must("verify", "one")
	if strings.Count(testGit(t, x.main, "worktree", "list", "--porcelain"), "worktree ") != 2 {
		t.Fatal("added duplicate")
	}
	x.verifyPath(filepath.Join(x.main, "result.md"), false)
}
func TestLostWorker(t *testing.T) {
	x := setup(t)
	x.claim("one")
	for _, op := range []string{"claim", "verify"} {
		if op == "claim" {
			err := delegate(x.config, "Elm", "one", strings.NewReader("test"), &bytes.Buffer{}, func(_ string, _ []byte) ([]byte, error) { return nil, os.ErrClosed })
			if err == nil {
				t.Fatal("lost worker reported success")
			}
		}
		if _, err := x.call(op, "one"); err == nil {
			t.Fatal("lost writer reused")
		}
	}
}
func TestExecutionFence(t *testing.T) {
	x := setup(t)
	a := x.claim("one")
	other := x.claim("two")
	f := filepath.Join(x.main, "canary")
	put(t, f, "safe")
	if err := os.Symlink(x.main, filepath.Join(a, "outside")); err != nil {
		t.Fatal(err)
	}
	script := "set -eu; test -r tracked; echo ok > permitted; for name in \"$@\"; do if (echo forbidden > \"$name\") 2>/dev/null; then exit 8; fi; done"
	c := fenced(a, "/bin/sh", "-c", script, "test", f, filepath.Join(other, "sibling"), "outside/canary", ".git", filepath.Join(x.main, ".git", "HEAD"), x.config)
	if b, e := c.CombinedOutput(); e != nil {
		t.Fatalf("failed write confinement: %v: %s", e, b)
	}
	x.verifyPath(filepath.Join(a, "permitted"), true)
	x.verifyPath(filepath.Join(other, "sibling"), false)
	for _, f := range []string{f, x.config} {
		if d, err := os.ReadFile(f); err != nil || strings.Contains(string(d), "forbidden") {
			t.Fatal("fence crossed", f)
		}
	}
}
func TestMissingPolicyDeniesEdit(t *testing.T) {
	var out bytes.Buffer
	if err := dispatch("/no/such/policy", "hook", "", "", strings.NewReader("{\"tool_name\":\"apply_patch\",\"cwd\":\"/tmp\"}"), &out); err != nil || !strings.Contains(out.String(), "\"deny\"") {
		t.Fatal(err, out.String())
	}
}
func TestOutsideLink(t *testing.T) {
	x := setup(t)
	dest := filepath.Join(x.dir, "different")
	os.Mkdir(dest, 0700)
	if err := os.Symlink(dest, x.root); err != nil {
		t.Fatal(err)
	}
	if _, err := x.call("claim", "one"); err == nil {
		t.Fatal("worktree root crossed a symlink")
	}
	x.verifyPath(filepath.Join(dest, "Elm", "one"), false)
}

func TestRestartAtCapacity(t *testing.T) {
	x := setup(t)
	a := x.claim("one")
	x.claim("two")
	x.claim("three")
	for n := 0; n < 2; n++ {
		job := func(path string, prompt []byte) ([]byte, error) {
			if path != a || !bytes.Contains(prompt, []byte("approved")) {
				t.Fatal("wrong handoff")
			}
			if n > 0 {
				x.verifyPath(filepath.Join(path, "first"), true)
			}
			c := fenced(path, "/bin/sh", "-ec", "echo verified > first; test -s first")
			if b, err := c.CombinedOutput(); err != nil {
				t.Fatalf("worker %v %s", err, b)
			}
			return []byte(`{"status":"PASS","summary":"first","checks":["test -s first"]}`), nil
		}
		var out bytes.Buffer
		if e := delegate(x.config, "Elm", "one", strings.NewReader("approved test and check"), &out, job); e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(out.String(), "first") || !strings.Contains(out.String(), `"Verified":false`) {
			t.Fatal(out.String())
		}
	}
	if _, err := x.call("claim", "extra"); err == nil {
		t.Fatal("fourth slot available")
	}
}
func TestIncompleteReportAndLaunchFailure(t *testing.T) {
	for _, bad := range []string{"", "invalid", "{\"status\":\"PASS\",\"summary\":\"ok\",\"checks\":[]}"} {
		x := setup(t)
		a := x.claim("one")
		job := func(path string, prompt []byte) ([]byte, error) {
			if bad == "" {
				return fenced(path, "/no/such/program").Output()
			}
			return []byte(bad), nil
		}
		if err := delegate(x.config, "Elm", "one", strings.NewReader("approved scope"), &bytes.Buffer{}, job); err == nil {
			t.Fatal("worker accepted")
		}
		if _, err := x.call("claim", "one"); err == nil {
			t.Fatal("reopened without proof")
		}
		if testGit(t, a, "status", "--porcelain") != "" {
			t.Fatal("failed worker changed files")
		}
	}
}

func TestPrivateSessionState(t *testing.T) {
	x := setup(t)
	a := x.claim("one")
	home := filepath.Join(x.dir, "home")
	if err := os.MkdirAll(filepath.Join(home, ".codex"), 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(home, ".codex", "config.toml"), "fixture")
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", filepath.Join(home, ".codex"))
	script := `set -eu
 test -n "$CODEX_HOME"
 test -r /etc/resolv.conf
 test "$(cat "$CODEX_HOME/config.toml")" = fixture
 if (echo unsafe > "$CODEX_HOME/config.toml") 2>/dev/null; then exit 10; fi
 echo ephemeral > "$CODEX_HOME/db"
 echo temporary > "$TMPDIR/check"
 echo private > /tmp/worker-scratch`
	if b, e := fenced(a, "/bin/sh", "-ec", script).CombinedOutput(); e != nil {
		t.Fatalf("private state: %v %s", e, b)
	}
	x.verifyPath(filepath.Join(home, ".codex", "db"), false)
}
