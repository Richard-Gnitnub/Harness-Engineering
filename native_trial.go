//go:build trial

// This adapter is for the disposable fixture only. It is never privileged.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
)

// "reserved" records a registration, never task ownership or permission to edit.
type nativeEvent struct {
	Decision, Reason, Path, Head, GitDir string
	Before, After                        int
	Forwarded                            bool
	Operation, Source                    string
	Force                                bool
}

func (r Repo) nativePath(p string) bool {
	return r.nativeLayout(p) && realDir(filepath.Dir(p))
}

// Accept only the detached forms produced by the native clients. Rebuild the
// command with the pinned target and no caller-controlled Git configuration.
func (r Repo) nativeAdd(cwd string, argv []string, v *nativeEvent) ([]string, error) {
	for len(argv) >= 2 && argv[0] == "-c" {
		switch argv[1] {
		case "core.hooksPath=/dev/null", "safe.bareRepository=explicit", "core.fsmonitor=", "attr.tree=", "core.attributesFile=":
		default:
			return nil, errors.New("unknown Git configuration override")
		}
		argv = argv[2:]
	}
	// Record only the recognised operation and fixture paths. Never log argv.
	if len(argv) >= 2 && argv[0] == "worktree" && argv[1] == "remove" {
		v.Operation = "remove"
		if len(argv) == 4 && argv[2] == "--force" && r.nativePath(argv[3]) {
			v.Force, v.Path = true, argv[3]
			if cwd == filepath.Dir(v.Path) {
				v.Source = cwd
			}
		}
		return nil, errors.New("worktree removal disabled")
	}
	if cwd != r.Root {
		return nil, errors.New("unexpected source")
	}
	if len(argv) < 5 || !slices.Equal(argv[:3], []string{"worktree", "add", "--detach"}) {
		return nil, errors.New("unsupported worktree operation")
	}
	v.Operation, v.Source = "add", cwd
	args := []string{"-c", "core.hooksPath=/dev/null", "worktree", "add", "--detach"}
	argv = argv[3:]
	if argv[0] == "--no-checkout" {
		args = append(args, "--no-checkout")
		argv = argv[1:]
	}
	if len(argv) != 2 {
		return nil, errors.New("expected destination and revision")
	}
	if !r.nativePath(argv[0]) {
		return nil, errors.New("outside native layout or wrong repository")
	}
	v.Path = argv[0]
	dir := filepath.Dir(v.Path)
	if _, e := os.Lstat(v.Path); !os.IsNotExist(e) {
		return nil, errors.New("destination already occupied or unavailable")
	}
	if e := mountsClear(dir); e != nil {
		return nil, e
	}
	head, e := line(r.Root, "rev-parse", "--verify", r.Target+"^{commit}")
	if e != nil || !shaRE.MatchString(head) || (argv[1] != r.Target && argv[1] != head) {
		return nil, errors.New("unapproved starting revision")
	}
	v.Head = head
	return append(args, "--", v.Path, head), nil
}

func (r Repo) admitNative(cwd string, argv []string) nativeEvent {
	v := nativeEvent{Decision: "denied", Before: -1, After: -1}
	err := r.locked(func() error {
		common, e := line(r.Root, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if e != nil || common != r.Common {
			return errors.New("common directory mismatch")
		}
		args, e := r.nativeAdd(cwd, argv, &v)
		if e != nil {
			return e
		}
		old, e := r.list()
		if e != nil {
			return e
		}
		v.Before = len(old)
		v.After = len(old)
		for _, w := range old {
			if inside(filepath.Dir(v.Path), w.Path) || inside(w.Path, v.Path) {
				return errors.New("overlapping worktree registration")
			}
		}
		var pending Assignment
		if r.Native {
			s, err := r.session()
			if err != nil || !s.Create {
				return errors.New("new allocation requires verified launch identity")
			}
			pending = Assignment{Task: s.Task, Chat: s.Chat, Common: r.Common, Checkout: v.Path, Branch: "DETACHED", Head: v.Head, Pending: true}
			if err = r.availableFor(pending, old); err != nil {
				if errors.Is(err, errCapacity) {
					v.Decision = "capacity"
				}
				return err
			}
			if err = r.save(pending); err != nil {
				return err
			}
			if current, e := r.session(); e != nil || current != s || !r.nativePath(v.Path) {
				return errors.New("launch or placement changed; reservation held")
			}
		} else if len(old) >= linkedLimit {
			v.Decision = "capacity"
			return errCapacity
		}
		if !r.unchanged() {
			return errors.New("registry changed")
		}
		v.Forwarded = true
		_, addErr := git(cwd, args...)
		now, e := r.list()
		if e != nil {
			v.After = -1
			return e
		}
		v.After = len(now)
		if addErr != nil {
			return addErr
		}
		if v.After != v.Before+1 || v.After > linkedLimit {
			return errors.New("concurrent inventory change")
		}
		for _, prior := range old {
			found, e := find(now, prior.Path)
			if e != nil || found != prior {
				return errors.New("previous registration changed")
			}
		}
		w, e := find(now, v.Path)
		if e != nil || w.Head != v.Head || w.Branch != "DETACHED" {
			return errors.New("new registration mismatch")
		}
		v.GitDir, e = r.identity(w)
		if e != nil {
			return e
		}
		if !r.unchanged() {
			return errors.New("registry changed during creation")
		}
		if r.Native {
			pending.GitDir = v.GitDir
			if current, err := r.session(); err != nil || !current.Create || current.Task != pending.Task || current.Chat != pending.Chat {
				return errors.New("owner changed during creation")
			}
			if e = r.save(pending); e != nil {
				return e
			}
		}
		v.Decision = "reserved"
		return nil
	})
	if err != nil {
		v.Reason = err.Error()
		if v.Forwarded {
			v.Decision = "hold"
		}
	}
	return v
}

// The Git entry point stays in the client profile. Only the second, fixed
// executable can enter the test controller profile. Never run arbitrary
// pass-through Git commands under that profile.
func init() {
	exe, e := os.Executable()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	args := os.Args[1:]
	if exe == "/etc/codex/wtguard" && len(args) == 1 && args[0] == "live-start" {
		liveNotice()
		return
	}
	switch exe {
	case "/trial/bin/git":
		pos := slices.Index(args, "worktree")
		if pos < 0 || pos+1 == len(args) || args[pos+1] == "list" {
			e = syscall.Exec("/usr/bin/git", os.Args, os.Environ())
		} else {
			e = syscall.Exec("/trial/controller", append([]string{"/trial/controller"}, args...), []string{"PATH=/usr/bin:/bin", "LC_ALL=C"})
		}
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	case "/trial/controller":
		if _, err := os.Lstat("/channel/admit.sock"); err == nil {
			cwd, err := os.Getwd()
			if err != nil {
				os.Exit(1)
			}
			liveSend(liveMessage{Operation: "git", Cwd: cwd, Args: args})
		}
		// Select the controller by its executable, independently of argv[0].
	default:
		return
	}
	project := "Trial"
	grant, grantErr := readSession(defaultConfig)
	if grantErr == nil {
		project = grant.Project
	}
	r, e := loadRepo(defaultConfig, project)
	_, sessionErr := os.Lstat(defaultConfig + ".session")
	diagnostic := !r.Native && project == "Trial" && r.Root == "/fixture/project" && os.IsNotExist(sessionErr)
	if e != nil || (!diagnostic && (!r.Native || grantErr != nil || r.launch != grant)) || filepath.Dir(r.Base) != defaultRoot {
		fmt.Fprintln(os.Stderr, "WTGUARD invalid fixture registry")
		os.Exit(1)
	}
	cwd, e := os.Getwd()
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	f, e := os.OpenFile("/evidence/events.jsonl", os.O_WRONLY|os.O_APPEND|syscall.O_NOFOLLOW, 0)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	v := r.admitNative(cwd, args)
	e = json.NewEncoder(f).Encode(v)
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	if v.Decision != "reserved" {
		fmt.Fprintln(os.Stderr, "WTGUARD", v.Decision, v.Reason)
		os.Exit(1)
	}
	os.Exit(0)
}
