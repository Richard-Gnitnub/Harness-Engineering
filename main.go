// Command wtguard coordinates linked worktrees for explicitly registered repositories.
// The controller runs outside the editing sandbox. Its registry and task records
// must be protected from workers. It grants no privileges to the invoking user.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

const linkedLimit = 3
const defaultConfig = "/etc/codex/worktrees.json"
const defaultRoot = "/home/richard/.codex/worktrees"

var nameRE = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{0,95}$")
var shaRE = regexp.MustCompile("^([a-f0-9]{40}|[a-f0-9]{64})$")

type Registry struct {
	Worktrees string
	Projects  map[string]Project
}
type Project struct {
	Live                 bool
	Native               bool
	Root, Origin, Target string
	Releases             []Release
	Legacy               map[string]Assignment
}
type Checkout struct {
	Path, Branch, Head string
	Locked, Prunable   bool
}
type Assignment struct {
	PinnedConfig                                 bool   `json:",omitempty"`
	Chat, Common                                 string `json:",omitempty"`
	Pending                                      bool   `json:",omitempty"`
	Task, Checkout, GitDir, Branch, Head, Digest string
	Busy                                         bool
}
type Release struct {
	Task, Checkout, GitDir, Branch, Head, Integrated string
	FromHead, FromDigest                             string
	Verified, Released, Exclusive                    bool
}
type Repo struct {
	Project
	launch                            sessionGrant
	Name, Common, Base, State, Config string
	ConfigHash                        [32]byte
}

func decode(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("trailing data")
	}
	return nil
}

func readControl(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0022 != 0 || info.Size() > 8<<20 {
		return nil, fmt.Errorf("unsafe control file %s", path)
	}
	return os.ReadFile(path)
}

func cleanPath(path string) bool {
	return path != "/" && filepath.IsAbs(path) && path == filepath.Clean(path) && !strings.ContainsAny(path, "\n\r\x00")
}

func inside(root, path string) bool { return path == root || strings.HasPrefix(path, root+"/") }
func realDir(path string) bool {
	f, e := os.Lstat(path)
	if e != nil || !f.IsDir() || !cleanPath(path) {
		return false
	}
	v, e := filepath.EvalSymlinks(path)
	return e == nil && v == path
}

func loadRepo(config, name string) (Repo, error) {
	var r Repo
	if !nameRE.MatchString(name) || !cleanPath(config) || !realDir(filepath.Dir(config)) {
		return r, errors.New("expected canonical config path and project name")
	}
	data, err := readControl(config)
	if err != nil {
		return r, err
	}
	var reg Registry
	if err = decode(data, &reg); err != nil {
		return r, err
	}
	p, ok := reg.Projects[name]
	if !ok {
		return r, errors.New("project not registered")
	}
	if p.Live && !p.Native {
		return r, errors.New("live project requires native admission")
	}
	if p.Native && len(p.Legacy) > 0 {
		return r, errors.New("native trial cannot import legacy assignments")
	}
	if reg.Worktrees == "" {
		reg.Worktrees = defaultRoot
	}
	if reg.Worktrees != defaultRoot && reg.Worktrees != filepath.Join(filepath.Dir(config), "worktrees") {
		return r, errors.New("custom trial root must be next to the trial registry")
	}
	if !realDir(p.Root) || !realDir(filepath.Join(p.Root, ".git")) || inside(p.Root, config) || inside(reg.Worktrees, config) || inside(p.Root, reg.Worktrees) || inside(reg.Worktrees, p.Root) {
		return r, errors.New("invalid repository or overlapping policy paths")
	}
	for k, v := range reg.Projects {
		if k != name && v.Root == p.Root {
			return r, errors.New("repository has multiple names")
		}
	}
	r = Repo{Project: p, Name: name, Common: filepath.Join(p.Root, ".git"), Base: filepath.Join(reg.Worktrees, name), State: filepath.Join(filepath.Dir(config), "assignments", name), Config: config, ConfigHash: sha256.Sum256(data)}
	if p.Native {
		// Pin the launcher before waiting for Git. A missing grant allows
		// inventory only. A later replacement cannot authorise this request.
		if grant, err := readSession(config); err == nil {
			r.launch = grant
		}
	}
	if !strings.HasPrefix(p.Target, "refs/heads/") {
		return r, errors.New("expected full local integration branch")
	}
	if _, err = git(p.Root, "check-ref-format", p.Target); err != nil {
		return r, err
	}
	root, e := line(p.Root, "rev-parse", "--show-toplevel")
	if e != nil || root != p.Root {
		return r, errors.New("registered working tree mismatch")
	}
	if p.Origin != "" {
		origin, e := line(p.Root, "config", "--local", "--get", "remote.origin.url")
		if e != nil || origin != p.Origin {
			return r, errors.New("registered origin mismatch")
		}
	}
	return r, nil
}

func (r Repo) unchanged() bool {
	data, e := readControl(r.Config)
	return e == nil && sha256.Sum256(data) == r.ConfigHash
}

// Use the common Git directory itself as the lock identity, across all chats.
// Never hold this lock for the life of a worker. Busy is a persistent lease.
func (r Repo) locked(fn func() error) error {
	f, e := os.Open(r.Common)
	if e != nil {
		return e
	}
	defer f.Close()
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); e != nil {
		return e
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	if !r.unchanged() {
		return errors.New("registry changed while waiting")
	}
	return fn()
}

func git(root string, args ...string) (string, error) {
	flags := []string{"--no-optional-locks", "--no-replace-objects", "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false", "-c", "gc.auto=0", "-c", "maintenance.auto=false"}
	c := exec.Command("/usr/bin/git", append(flags, args...)...)
	c.Dir = root
	c.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_NO_LAZY_FETCH=1", "GIT_TERMINAL_PROMPT=0"}
	var diag bytes.Buffer
	c.Stderr = &diag
	b, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w %s", args[0], err, strings.TrimSpace(diag.String()))
	}
	return string(b), nil
}

func line(root string, args ...string) (string, error) {
	s, e := git(root, args...)
	return strings.TrimSuffix(s, "\n"), e
}

func (r Repo) list() ([]Checkout, error) {
	raw, err := git(r.Root, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, err
	}
	var list []Checkout
	seen := map[string]bool{}
	for _, entry := range strings.Split(strings.TrimRight(raw, "\x00"), "\x00\x00") {
		var w Checkout
		for _, record := range strings.Split(entry, "\x00") {
			k, v, _ := strings.Cut(record, " ")
			switch k {
			case "worktree":
				w.Path = v
			case "HEAD":
				w.Head = v
			case "branch":
				w.Branch = v
			case "detached":
				w.Branch = "DETACHED"
			case "locked":
				w.Locked = true
			case "prunable":
				w.Prunable = true
			}
		}
		if !cleanPath(w.Path) || seen[w.Path] {
			return nil, errors.New("invalid or duplicate registered path")
		}
		seen[w.Path] = true
		list = append(list, w)
	}
	if len(list) == 0 || list[0].Path != r.Root {
		return nil, errors.New("cannot identify primary checkout")
	}
	// Count all registrations. Git may omit damaged administration records.
	admins, e := os.ReadDir(filepath.Join(r.Common, "worktrees"))
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	if len(admins) != len(list)-1 {
		return nil, errors.New("ambiguous worktree registry; reconcile without pruning")
	}
	return list[1:], nil
}

func find(list []Checkout, path string) (Checkout, error) {
	for _, c := range list {
		if c.Path == path {
			return c, nil
		}
	}
	return Checkout{}, errors.New("linked worktree not registered")
}

func linkTo(file, prefix string) (string, error) {
	s, e := os.Lstat(file)
	if e != nil || !s.Mode().IsRegular() || s.Size() > 8192 {
		return "", errors.New("missing or unsafe git link")
	}
	b, e := os.ReadFile(file)
	if e != nil {
		return "", e
	}
	value, ok := strings.CutPrefix(strings.TrimSuffix(string(b), "\n"), prefix)
	if !ok || value == "" {
		return "", errors.New("invalid git link")
	}
	if !filepath.IsAbs(value) {
		value = filepath.Join(filepath.Dir(file), value)
	}
	return value, nil
}

func (r Repo) identity(w Checkout) (string, error) {
	if w.Locked || w.Prunable || w.Path == r.Root || !realDir(w.Path) || !shaRE.MatchString(w.Head) || w.Branch == "" {
		return "", errors.New("locked, missing, offline or unresolved checkout")
	}
	dot := filepath.Join(w.Path, ".git")
	gd, e := linkTo(dot, "gitdir: ")
	if e != nil || !realDir(gd) || filepath.Dir(gd) != filepath.Join(r.Common, "worktrees") {
		return "", errors.New("unverified gitdir")
	}
	back, e := linkTo(filepath.Join(gd, "gitdir"), "")
	if e != nil || back != dot {
		return "", errors.New("gitdir backlink mismatch")
	}
	common, e := linkTo(filepath.Join(gd, "commondir"), "")
	if e != nil || common != r.Common {
		return "", errors.New("repository identity mismatch")
	}
	if r.Native {
		if _, err := nativeConfig(gd, w.Path); err != nil {
			return "", err
		}
	}
	head, e := line(w.Path, "rev-parse", "--verify", "HEAD")
	if e != nil || head != w.Head {
		return "", errors.New("HEAD changed")
	}
	ref, e := line(w.Path, "symbolic-ref", "-q", "HEAD")
	var exit *exec.ExitError
	if (w.Branch == "DETACHED" && (!errors.As(e, &exit) || exit.ExitCode() != 1)) || (w.Branch != "DETACHED" && (e != nil || ref != w.Branch)) {
		return "", errors.New("branch changed")
	}
	return gd, nil
}

func (r Repo) record(task string) string { return filepath.Join(r.State, task+".json") }
func (r Repo) read(task string) (Assignment, error) {
	if !nameRE.MatchString(task) {
		return Assignment{}, errors.New("invalid task")
	}
	a, legacy := r.Legacy[task]
	data, e := readControl(r.record(task))
	if legacy {
		if a.Task != task || !cleanPath(a.Checkout) || inside(a.Checkout, r.Config) || inside(a.Checkout, r.Root) || inside(r.Common, a.Checkout) || inside(a.Checkout, r.State) {
			return Assignment{}, errors.New("ambiguous legacy task")
		}
		if os.IsNotExist(e) {
			return a, nil
		}
		if e != nil {
			return Assignment{}, e
		}
		var saved Assignment
		if decode(data, &saved) != nil || saved.Task != task || saved.Checkout != a.Checkout || saved.GitDir != a.GitDir || saved.Branch != a.Branch || saved.Head != a.Head {
			return Assignment{}, errors.New("conflicting legacy record")
		}
		return saved, nil
	}
	if e != nil {
		return Assignment{}, e
	}
	if err := decode(data, &a); err != nil {
		return Assignment{}, err
	}
	if r.Native {
		if a.Task != task || a.Common != r.Common || !r.validOwner(a) || !r.nativeLayout(a.Checkout) || a.Branch != "DETACHED" || !shaRE.MatchString(a.Head) {
			return Assignment{}, errors.New("native assignment mismatch")
		}
		return a, nil
	}
	if !r.owns(a) || a.Task != task || a.Checkout != filepath.Join(r.Base, task) {
		return Assignment{}, errors.New("assignment mismatch")
	}
	return a, nil
}

func makeDir(path string) error {
	if !cleanPath(path) {
		return errors.New("invalid directory")
	}
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		if filepath.Dir(path) != "/" && !realDir(filepath.Dir(path)) {
			if err := makeDir(filepath.Dir(path)); err != nil {
				return err
			}
		}
		if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
			return err
		}
	}
	if !realDir(path) {
		return fmt.Errorf("not canonical: %s", path)
	}
	return nil
}

func (r Repo) save(a Assignment) error {
	if err := makeDir(r.State); err != nil {
		return err
	}
	f, e := os.CreateTemp(r.State, ".assignment-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	err := json.NewEncoder(f).Encode(a)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), r.record(a.Task)); err != nil {
		return err
	}
	d, e := os.Open(r.State)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}

func fingerprint(path string) (string, error) {
	// Include ignored and untracked data. A clean status alone cannot prove identity.
	h := sha256.New()
	var st syscall.Stat_t
	for _, p := range []string{path, filepath.Join(path, ".git")} {
		if err := syscall.Lstat(p, &st); err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%d/%d ", st.Dev, st.Ino)
	}
	status, err := git(path, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored=traditional", "--ignore-submodules=none")
	if err != nil {
		return "", err
	}
	fmt.Fprintf(h, "%q", status)
	tree, e := git(path, "ls-files", "-v", "--stage", "-z")
	if e != nil {
		return "", e
	}
	fmt.Fprintf(h, "%q", tree)
	err = filepath.WalkDir(path, func(f string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if f == path || f == filepath.Join(path, ".git") {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		fmt.Fprintf(h, "%q %d ", f, info.Mode())
		switch {
		case d.IsDir():
			return nil
		case info.Mode()&os.ModeSymlink != 0:
			target, e := os.Readlink(f)
			fmt.Fprintf(h, "%q", target)
			return e
		case info.Mode().IsRegular():
			fd, e := os.Open(f)
			if e != nil {
				return e
			}
			defer fd.Close()
			fmt.Fprintf(h, "%d ", info.Size())
			_, e = io.Copy(h, fd)
			return e
		default:
			return errors.New("unsupported file type")
		}
	})
	return hex.EncodeToString(h.Sum(nil)), err
}

func (r Repo) soleOwner(a Assignment) error {
	files, err := os.ReadDir(r.State)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && !realDir(r.State) {
		return errors.New("ambiguous state directory")
	}
	for _, file := range files {
		name, ok := strings.CutSuffix(file.Name(), ".json")
		if !ok {
			return errors.New("unresolved assignment record")
		}
		if name == a.Task {
			continue
		}
		other, e := r.read(name)
		if e != nil || other.Checkout == a.Checkout || other.GitDir == a.GitDir || (a.Chat != "" && a.Chat == other.Chat) {
			return errors.New("conflicting assignment record")
		}
	}
	for task, other := range r.Legacy {
		if task != a.Task && (other.Checkout == a.Checkout || other.GitDir == a.GitDir) {
			return errors.New("multiple owners")
		}
	}
	return nil
}

func (r Repo) verify(a Assignment, list []Checkout) error {
	if a.Pending || !r.owns(a) {
		return errors.New("unverified session or pending assignment")
	}
	if e := r.soleOwner(a); e != nil {
		return e
	}
	if a.Busy {
		return errors.New("writer active or interrupted; verify release first")
	}
	w, e := find(list, a.Checkout)
	if e != nil {
		return e
	}
	gd, e := r.identity(w)
	if e != nil {
		return e
	}
	if gd != a.GitDir || w.Branch != a.Branch || w.Head != a.Head {
		return errors.New("checkout identity changed")
	}
	if e = a.idle(gd); e != nil {
		return e
	}
	digest, e := fingerprint(w.Path)
	if e != nil {
		return e
	}
	if digest != a.Digest {
		return errors.New("working state changed; revalidate with task owner")
	}
	return nil
}

func (r Repo) claim(task string, create bool) (Assignment, error) {
	var a Assignment
	if !nameRE.MatchString(task) {
		return a, errors.New("invalid task name")
	}
	list, err := r.list()
	if err != nil {
		return a, err
	}
	if create {
		for _, receipt := range r.Releases {
			if receipt.Task == task && receipt.Released {
				return a, errors.New("task released")
			}
		}
	}
	a, err = r.read(task)
	if r.Native {
		if err != nil {
			return a, err
		}
		return r.resumeNative(a, list, create)
	}
	if err == nil {
		return a, r.verify(a, list)
	}
	if !create || !os.IsNotExist(err) {
		return a, err
	}
	if len(list) >= linkedLimit {
		return a, errors.New("capacity reached: retain all protected worktrees")
	}
	for _, other := range r.Legacy {
		if other.Checkout == filepath.Join(r.Base, task) {
			return a, errors.New("reserved by legacy task")
		}
	}
	if err = r.soleOwner(Assignment{Task: task, Checkout: filepath.Join(r.Base, task)}); err != nil {
		return a, err
	}
	if err = makeDir(r.Base); err != nil {
		return a, err
	}
	path := filepath.Join(r.Base, task)
	if _, e := os.Lstat(path); !os.IsNotExist(e) {
		return a, errors.New("existing path has no verified assignment")
	}
	if _, e := find(list, path); e == nil {
		return a, errors.New("path already registered")
	}
	branch := "codex/" + task
	target, e := line(r.Root, "rev-parse", "--verify", r.Target+"^{commit}")
	if e != nil {
		return a, e
	}
	if _, err = git(r.Root, "worktree", "add", "-q", "-b", branch, path, target); err != nil {
		return a, err
	}
	list, err = r.list()
	if err != nil {
		return a, err
	}
	w, err := find(list, path)
	if err != nil {
		return a, err
	}
	if len(list) > linkedLimit || w.Branch != "refs/heads/"+branch || w.Head != target {
		return a, errors.New("unexpected allocation; hold for inspection")
	}
	gd, err := r.identity(w)
	if err != nil {
		return a, err
	}
	if err = idle(gd); err != nil {
		return a, err
	}
	digest, err := fingerprint(path)
	if err != nil {
		return a, err
	}
	a = Assignment{Task: task, Checkout: path, GitDir: gd, Branch: w.Branch, Head: w.Head, Digest: digest}
	if err = r.soleOwner(a); err != nil {
		return a, err
	}
	return a, r.save(a)
}

func dispatch(config, op, name, task string, in io.Reader, out io.Writer) error {
	if op == "hook" {
		return preTool(config, in, out)
	}
	if op == "run" {
		return delegate(config, name, task, in, out, runCodex)
	}
	r, e := loadRepo(config, name)
	if e != nil {
		return e
	}
	return r.locked(func() error {
		switch op {
		case "claim", "verify":
			a, e := r.claim(task, op == "claim")
			if e != nil {
				return e
			}
			return json.NewEncoder(out).Encode(a)
		case "audit", "sweep":
			if task != "" {
				return errors.New("audit/sweep take only a project")
			}
			return r.review(op == "sweep", out)
		default:
			return errors.New("usage: wtguard [-config ABSOLUTE_PATH] claim|verify|run PROJECT TASK | audit|sweep PROJECT | hook")
		}
	})
}

func main() {
	config := flag.String("config", defaultConfig, "trusted operator registry")
	flag.Parse()
	if flag.NArg() > 3 {
		fmt.Fprintln(os.Stderr, "unexpected arguments")
		os.Exit(2)
	}
	if err := dispatch(*config, flag.Arg(0), flag.Arg(1), flag.Arg(2), os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "BLOCKED:", err)
		os.Exit(1)
	}
}
