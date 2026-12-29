package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func put(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func testGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	c := exec.Command("/usr/bin/git", append([]string{"-c", "core.hooksPath=/dev/null", "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
	c.Dir = root
	c.Env = []string{"HOME=" + root, "PATH=/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1"}
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %q: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

type fixture struct {
	t                       *testing.T
	dir, main, config, root string
	project                 map[string]any
}

func setup(t *testing.T) *fixture {
	d := t.TempDir()
	x := &fixture{t, d, filepath.Join(d, "original project"), filepath.Join(d, "policy.json"), filepath.Join(d, "worktrees"), nil}
	testGit(t, d, "init", "-q", "-b", "main", x.main)
	put(t, filepath.Join(x.main, "tracked"), "base\n")
	put(t, filepath.Join(x.main, ".gitignore"), "*.step\n")
	testGit(t, x.main, "add", ".")
	testGit(t, x.main, "commit", "-qm", "baseline")
	x.project = map[string]any{"root": x.main, "target": "refs/heads/main"}
	x.save()
	return x
}
func (x *fixture) save() {
	b, _ := json.Marshal(map[string]any{"worktrees": x.root, "projects": map[string]any{"Elm": x.project}})
	put(x.t, x.config, string(b))
}
func (x *fixture) dirFor(task string) string { return filepath.Join(x.root, "Elm", task) }
func (x *fixture) call(op, task string) (string, error) {
	var out bytes.Buffer
	err := dispatch(x.config, op, "Elm", task, strings.NewReader(""), &out)
	return out.String(), err
}
func (x *fixture) must(op, task string) string {
	x.t.Helper()
	out, err := x.call(op, task)
	if err != nil {
		x.t.Fatalf("%s: %s %v", op, out, err)
	}
	return out
}
func (x *fixture) claim(task string) string {
	x.t.Helper()
	x.must("claim", task)
	return x.dirFor(task)
}
func (x *fixture) verifyPath(path string, exists bool) {
	x.t.Helper()
	_, err := os.Lstat(path)
	if (exists && err != nil) || (!exists && !os.IsNotExist(err)) {
		x.t.Fatalf("path %s, should exist: %v, stat: %v", path, exists, err)
	}
}
func (x *fixture) proof(path, task string) map[string]any {
	b, err := os.ReadFile(filepath.Join(x.dir, "assignments", "Elm", task+".json"))
	if err != nil {
		x.t.Fatal(err)
	}
	var saved Assignment
	if err = json.Unmarshal(b, &saved); err != nil {
		x.t.Fatal(err)
	}
	p := map[string]any{"fromHead": saved.Head, "fromDigest": saved.Digest,
		"task": task, "checkout": path, "branch": testGit(x.t, path, "symbolic-ref", "HEAD"),
		"gitdir": testGit(x.t, path, "rev-parse", "--absolute-git-dir"),
		"head":   testGit(x.t, path, "rev-parse", "HEAD"), "integrated": testGit(x.t, x.main, "rev-parse", "HEAD"),
		"verified": true, "released": true, "exclusive": true,
	}
	x.project["releases"] = []any{p}
	x.save()
	return p
}

func TestAdmission(t *testing.T) {
	x := setup(t)
	for _, bad := range []string{"", ".", "../a", "a/b", "a b", "-flag"} {
		if _, err := x.call("claim", bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	a := x.claim("one")
	x.claim("two")
	if testGit(t, a, "branch", "--show-current") != "codex/one" {
		t.Fatal("wrong branch")
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, task := range []string{"three", "four"} {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := x.call("claim", task); results <- err }()
	}
	wg.Wait()
	close(results)
	ok := 0
	for err := range results {
		if err == nil {
			ok++
		} else if !strings.Contains(err.Error(), "capacity") {
			t.Fatal(err)
		}
	}
	if ok != 1 {
		t.Fatal("race admitted", ok)
	}
	x.claim("one")
	if _, e := x.call("claim", "five"); e == nil {
		t.Fatal("passed hard cap")
	}
	if strings.Count(testGit(t, x.main, "worktree", "list", "--porcelain"), "worktree ") != 4 {
		t.Fatal("slot count")
	}
	if _, err := x.call("verify", "other"); err == nil {
		t.Fatal("unknown assignment")
	}
	put(t, filepath.Join(a, "tracked"), "unrecorded edit")
	if _, err := x.call("verify", "one"); err == nil {
		t.Fatal("resumed changed state")
	}
}

func TestRetainHazards(t *testing.T) {
	for _, risk := range []string{"dirty", "untracked", "ignored", "assume", "skip", "lock", "autostash", "operation", "missing", "other owner", "new commit", "unmerged", "wrong ref", "stale receipt", "no release", "no verification", "no exclusive access", "gitdir", "untracked directory", "symlink", "index lock", "detached", "admin data", "checkpoint drift", "duplicate assignment", "bad branch history", "private ref"} {
		t.Run(risk, func(t *testing.T) {
			x := setup(t)
			a := x.claim("one")
			m := x.proof(a, "one")
			gd := m["gitdir"].(string)
			f := filepath.Join(a, "tracked")
			switch risk {
			case "dirty":
				put(t, f, "unsaved")
			case "untracked":
				put(t, filepath.Join(a, "note"), "only copy")
			case "ignored":
				put(t, filepath.Join(a, "model.step"), "only copy")
			case "assume", "skip":
				flag := "--assume-unchanged"
				if risk == "skip" {
					flag = "--skip-worktree"
				}
				testGit(t, a, "update-index", flag, "tracked")
				put(t, f, "unique")
			case "lock":
				testGit(t, x.main, "worktree", "lock", a)
			case "autostash":
				put(t, filepath.Join(gd, "MERGE_AUTOSTASH"), m["head"].(string))
			case "operation":
				os.Mkdir(filepath.Join(gd, "rebase-merge"), 0700)
			case "missing":
				if err := os.Rename(a, a+"-hidden"); err != nil {
					t.Fatal(err)
				}
			case "other owner":
				m["task"] = "different"
			case "new commit", "unmerged":
				testGit(t, a, "commit", "--allow-empty", "-qm", "not integrated")
				if risk == "unmerged" {
					m = x.proof(a, "one")
				}
			case "wrong ref":
				m["branch"] = "refs/heads/elsewhere"
			case "stale receipt":
				m["head"] = strings.Repeat("0", 40)
			case "no release":
				m["released"] = false
			case "no verification":
				m["verified"] = false
			case "no exclusive access":
				m["exclusive"] = false
			case "gitdir":
				m["gitdir"] = filepath.Join(x.main, ".git")
			case "untracked directory":
				os.Mkdir(filepath.Join(a, "empty"), 0700)
			case "symlink":
				os.Symlink(x.main, filepath.Join(a, "outside.step"))
			case "index lock":
				put(t, filepath.Join(gd, "index.lock"), "")
			case "admin data":
				put(t, filepath.Join(gd, "operator-notes"), "only copy")
			case "private ref":
				testGit(t, a, "update-ref", "refs/worktree/hold", m["head"].(string))
			case "checkpoint drift", "bad branch history", "duplicate assignment":
				state := filepath.Join(x.dir, "assignments", "Elm")
				b, err := os.ReadFile(filepath.Join(state, "one.json"))
				if err != nil {
					t.Fatal(err)
				}
				current := map[string]any{}
				if err = json.Unmarshal(b, &current); err != nil {
					t.Fatal(err)
				}
				dest := "one"
				if risk == "duplicate assignment" {
					current["Task"] = "second"
					current["Busy"] = true
					dest = "second"
				}
				if risk == "checkpoint drift" {
					current["Digest"] = strings.Repeat("a", 64)
				}
				if risk == "bad branch history" {
					current["Head"] = strings.Repeat("a", 40)
				}
				b, _ = json.Marshal(current)
				put(t, filepath.Join(state, dest+".json"), string(b))
			case "detached":
				testGit(t, a, "checkout", "--detach", "-q")
			}
			x.save()
			x.call("sweep", "")
			x.verifyPath(gd, true)
			if risk != "missing" {
				x.verifyPath(a, true)
			}
			if !strings.Contains(testGit(t, x.main, "worktree", "list", "--porcelain"), a) {
				t.Fatal("registration discarded")
			}
		})
	}
}

func TestAutomaticCleanup(t *testing.T) {
	x := setup(t)
	a := x.claim("one")
	b := x.claim("two")
	put(t, filepath.Join(a, "tracked"), "accepted\n")
	testGit(t, a, "commit", "-qam", "feature")
	testGit(t, x.main, "merge", "--ff-only", "codex/one")
	put(t, filepath.Join(x.main, "tracked"), "preserved stash")
	testGit(t, x.main, "stash", "push", "-qm", "keep")
	stash := testGit(t, x.main, "rev-parse", "refs/stash")
	x.must("sweep", "")
	x.verifyPath(a, true)
	receipt := x.proof(a, "one")
	head := receipt["head"].(string)
	x.must("audit", "")
	x.verifyPath(a, true)
	out := x.must("sweep", "")
	if !strings.Contains(out, "removed") {
		t.Fatal(out)
	}
	x.verifyPath(a, false)
	x.verifyPath(b, true)
	if testGit(t, x.main, "rev-parse", "refs/stash") != stash || testGit(t, x.main, "rev-parse", "codex/one") != head {
		t.Fatal("lost stash or branch")
	}
	if strings.Contains(testGit(t, x.main, "worktree", "list", "--porcelain"), a) {
		t.Fatal("registration left behind")
	}
	x.must("sweep", "")
}

func TestLegacyAndMissingCount(t *testing.T) {
	x := setup(t)
	for i := 0; i < 4; i++ {
		p := filepath.Join(x.dir, fmt.Sprintf("legacy%d", i))
		testGit(t, x.main, "worktree", "add", "-q", "--detach", p)
		if i == 0 {
			os.Rename(p, p+".offline")
		}
	}
	if _, e := x.call("claim", "new"); e == nil {
		t.Fatal("oversubscribed")
	}
	x.must("sweep", "")
	if strings.Count(testGit(t, x.main, "worktree", "list", "--porcelain"), "worktree ") != 5 {
		t.Fatal("lost legacy registration")
	}
}

func TestUnmergedDetachedLegacy(t *testing.T) {
	x := setup(t)
	path := filepath.Join(x.dir, ".hidden")
	testGit(t, x.main, "worktree", "add", "--detach", "-q", path)
	testGit(t, path, "commit", "--allow-empty", "-qm", "unintegrated local work")
	head := testGit(t, path, "rev-parse", "HEAD")
	gd := testGit(t, path, "rev-parse", "--absolute-git-dir")
	digest, err := fingerprint(path)
	if err != nil {
		t.Fatal(err)
	}
	a := Assignment{Task: "legacy", Checkout: path, GitDir: gd, Branch: "DETACHED", Head: head, Digest: digest}
	x.project["legacy"] = map[string]Assignment{"legacy": a}
	x.project["releases"] = []Release{{Task: "legacy", Checkout: path, GitDir: gd, Branch: "DETACHED", Head: head, Integrated: testGit(t, x.main, "rev-parse", "HEAD"), Exclusive: true, Verified: true, Released: true}}
	x.save()
	x.must("verify", "legacy")
	report := x.must("sweep", "")
	if !strings.Contains(report, "commit not proven integrated") {
		t.Fatal(report)
	}
	x.verifyPath(path, true)
}

func TestApprovalInvalidation(t *testing.T) {
	x := setup(t)
	a := x.claim("one")
	x.proof(a, "one")
	r, e := loadRepo(x.config, "Elm")
	if e != nil {
		t.Fatal(e)
	}
	list, e := r.list()
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e := r.eligible(list[0]); e != nil {
		t.Fatal(e)
	}
	put(t, filepath.Join(a, "last-minute.step"), "only copy")
	if e = r.remove(list[0], "one"); e == nil {
		t.Fatal("changed since approval")
	}
	x.verifyPath(filepath.Join(a, "last-minute.step"), true)
}
