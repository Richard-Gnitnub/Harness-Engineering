package main

import (
	"bufio"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func idle(gd string) error { return (Assignment{}).idle(gd) }

func (a Assignment) idle(gd string) error {
	for _, marker := range []string{"locked", "index.lock", "HEAD.lock", "MERGE_HEAD", "MERGE_AUTOSTASH", "REBASE_HEAD", "rebase-apply", "rebase-merge", "CHERRY_PICK_HEAD", "REVERT_HEAD", "sequencer", "BISECT_LOG", "refs/worktree", "refs/bisect", "refs/rewritten", "AUTO_MERGE", "config.worktree", "info/sparse-checkout"} {
		if marker == "config.worktree" && a.Chat != "" && a.PinnedConfig {
			if ok, err := nativeConfig(gd, a.Checkout); err != nil || !ok {
				return errors.New("native worktree configuration changed")
			}
			continue
		}
		if _, err := os.Lstat(filepath.Join(gd, marker)); !os.IsNotExist(err) {
			return fmt.Errorf("protected worktree state: %s", marker)
		}
	}
	return nil
}

// Git removes the private administrative directory together with the checkout.
func privateFiles(gd string) error {
	if e := mountsClear(gd); e != nil {
		return e
	}
	return filepath.WalkDir(gd, func(path string, d os.DirEntry, err error) error {
		if err != nil || path == gd {
			return err
		}
		rel, e := filepath.Rel(gd, path)
		if e != nil {
			return e
		}
		switch rel {
		case "logs":
			if d.IsDir() {
				return nil
			}
		case "HEAD", "ORIG_HEAD", "logs/HEAD", "commondir", "gitdir", "index", "COMMIT_EDITMSG":
			if d.Type().IsRegular() {
				return nil
			}
		}
		return fmt.Errorf("unaccounted private Git data: %s", rel)
	})
}

func portable(path string) bool {
	return inside("/media", path) || inside("/mnt", path) || inside("/run/media", path)
}

func mountsClear(root string) error {
	f, e := os.Open("/proc/self/mountinfo")
	if e != nil {
		return e
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	unescape := strings.NewReplacer("\\040", " ", "\\011", "\t", "\\012", "\n", "\\134", "\\")
	for s.Scan() {
		fields := strings.Fields(s.Text())
		if len(fields) < 6 {
			return errors.New("invalid mount data")
		}
		if inside(root, unescape.Replace(fields[4])) {
			return errors.New("checkout contains a filesystem mount")
		}
	}
	return s.Err()
}

// Match actual bytes, even for files hidden by index flags, filters or ignore rules.
// The Git blob header and hash algorithm come from the repository's object format.
func matchBlob(path, oid string, info os.FileInfo) error {
	var h hash.Hash
	switch len(oid) {
	case 40:
		h = sha1.New()
	case 64:
		h = sha256.New()
	default:
		return errors.New("unknown Git object format")
	}
	fmt.Fprintf(h, "blob %d\x00", info.Size())
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	actual, e := f.Stat()
	if e != nil || !os.SameFile(info, actual) {
		return errors.New("file replaced during inspection")
	}
	if _, e = io.Copy(h, f); e != nil {
		return e
	}
	if hex.EncodeToString(h.Sum(nil)) != oid {
		return errors.New("file differs from committed blob")
	}
	return nil
}

func clean(w Checkout) (int64, error) {
	status, e := git(w.Path, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored=traditional", "--ignore-submodules=none")
	if e != nil || status != "" {
		return 0, errors.New("local edits, ignored or untracked files, or status unavailable")
	}
	index, e := git(w.Path, "ls-files", "-v", "--stage", "-z")
	if e != nil {
		return 0, e
	}
	for _, entry := range strings.Split(index, "\x00") {
		if entry != "" && !strings.HasPrefix(entry, "H 100644 ") && !strings.HasPrefix(entry, "H 100755 ") {
			return 0, errors.New("unsupported index flags, link or submodule")
		}
	}
	tree, e := git(w.Path, "ls-tree", "-rz", w.Head)
	if e != nil {
		return 0, e
	}
	blobs := map[string]string{}
	for _, record := range strings.Split(tree, "\x00") {
		if record == "" {
			continue
		}
		header, name, ok := strings.Cut(record, "\t")
		fields := strings.Fields(header)
		if !ok || len(fields) != 3 || fields[1] != "blob" || (fields[0] != "100644" && fields[0] != "100755") {
			return 0, errors.New("unsupported Git tree entry")
		}
		blobs[name] = fields[2]
		for dir := filepath.Dir(name); dir != "."; dir = filepath.Dir(dir) {
			blobs[dir] = ""
		}
	}
	var size int64
	e = filepath.WalkDir(w.Path, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == w.Path || path == filepath.Join(w.Path, ".git") {
			return nil
		}
		rel, err := filepath.Rel(w.Path, path)
		if err != nil {
			return err
		}
		oid, ok := blobs[rel]
		if !ok || d.IsDir() != (oid == "") {
			return errors.New("extra or unexpected filesystem entry")
		}
		delete(blobs, rel)
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
			return errors.New("special or multiply linked file")
		}
		size += info.Sys().(*syscall.Stat_t).Blocks * 512
		return matchBlob(path, oid, info)
	})
	if e == nil && len(blobs) > 0 {
		e = errors.New("missing tracked paths")
	}
	return size, e
}

func (r Repo) eligible(w Checkout) (string, int64, error) {
	hold := func(reason string) (string, int64, error) { return "", 0, errors.New(reason) }
	if r.Native {
		return hold("native trial worktrees are protected")
	}
	var release Release
	count := 0
	for _, v := range r.Releases {
		if v.Checkout == w.Path {
			release = v
			count++
		}
	}
	if count != 1 || !release.Verified || !release.Released || !release.Exclusive || !nameRE.MatchString(release.Task) {
		return hold("missing or ambiguous verified release")
	}
	for _, v := range r.Releases {
		if v.Task == release.Task && v.Checkout != w.Path {
			return hold("conflicting releases")
		}
	}
	a, e := r.read(release.Task)
	if e != nil || a.Busy || a.Checkout != w.Path || a.Branch != w.Branch || a.GitDir != release.GitDir {
		return hold("owner unknown, busy or changed")
	}
	if e = r.soleOwner(a); e != nil {
		return hold(e.Error())
	}
	if w.Branch == r.Target || w.Branch != release.Branch || w.Head != release.Head || !shaRE.MatchString(release.Integrated) {
		return hold("wrong branch or unverified commit")
	}
	gd, e := r.identity(w)
	if e != nil || gd != release.GitDir {
		return hold("missing, locked or conflicting registration")
	}
	if i, ok := r.Legacy[release.Task]; ok && (i.Head != w.Head || i.Digest == "") {
		return hold("insufficient legacy evidence")
	}
	if e = idle(gd); e != nil {
		return hold(e.Error())
	}
	if e = privateFiles(gd); e != nil {
		return hold(e.Error())
	}
	if e = mountsClear(w.Path); e != nil {
		return hold(e.Error())
	}
	var common, work syscall.Stat_t
	if syscall.Stat(r.Common, &common) != nil || syscall.Stat(w.Path, &work) != nil || work.Dev != common.Dev || portable(w.Path) || portable(r.Common) {
		return hold("portable or unverified device")
	}
	if _, e = os.Lstat(filepath.Join(r.Common, "info", "grafts")); !os.IsNotExist(e) {
		return hold("nonstandard Git history")
	}
	if _, e = git(r.Root, "merge-base", "--is-ancestor", w.Head, release.Integrated); e != nil {
		return hold("commit not proven integrated")
	}
	if _, e = git(r.Root, "merge-base", "--is-ancestor", release.Integrated, r.Target); e != nil {
		return hold("integration no longer on target")
	}
	size, e := clean(w)
	if e != nil {
		return hold(e.Error())
	}
	if a.Head == w.Head {
		digest, e := fingerprint(w.Path)
		if e != nil || digest != a.Digest {
			return hold("assignment changed")
		}
	} else {
		// Integration can advance HEAD after the isolated writer releases its lease.
		if !shaRE.MatchString(a.Head) || release.FromHead != a.Head || release.FromDigest != a.Digest || len(a.Digest) != 64 {
			return hold("unverified assignment transition")
		}
		if _, e = git(r.Root, "merge-base", "--is-ancestor", a.Head, w.Head); e != nil {
			return hold("assignment diverged")
		}
	}
	return release.Task, size, nil
}

type item struct {
	Path, Branch, Head, Result, Reason string
	AllocatedBytes                     int64
}
type report struct {
	Project               string
	Before, Remaining     int
	AboveCap, AboveNormal bool
	Items                 []item
	FreeSpaceDelta        int64
}

func free(path string) (int64, error) {
	var s syscall.Statfs_t
	err := syscall.Statfs(path, &s)
	return int64(s.Bavail) * s.Bsize, err
}

func (r Repo) review(sweep bool, out io.Writer) error {
	list, e := r.list()
	if e != nil {
		return e
	}
	summary := report{Project: r.Name, Before: len(list), Remaining: len(list)}
	var fatal error
	for _, w := range list {
		row := item{Path: w.Path, Head: w.Head, Branch: w.Branch, Result: "retained"}
		if fatal != nil {
			row.Reason = "previous removal did not verify"
			summary.Items = append(summary.Items, row)
			continue
		}
		task, sz, err := r.eligible(w)
		switch {
		case err != nil:
			row.Reason = err.Error()
		case !sweep:
			row.Result = "eligible"
			row.AllocatedBytes = sz
		default:
			row.AllocatedBytes = sz
			prev, err := free(filepath.Dir(w.Path))
			if err == nil {
				err = r.remove(w, task)
			}
			if err != nil {
				row.Result = "failed"
				row.Reason = err.Error()
				fatal = err
			} else {
				row.Result = "removed"
				summary.Remaining--
				after, e := free(filepath.Dir(w.Path))
				if e == nil {
					summary.FreeSpaceDelta += after - prev
				} else {
					fatal = e
				}
			}
		}
		summary.Items = append(summary.Items, row)
	}
	summary.AboveCap = summary.Remaining > linkedLimit
	summary.AboveNormal = summary.Remaining > 2
	if e = json.NewEncoder(out).Encode(summary); e != nil {
		return e
	}
	return fatal
}

func (r Repo) remove(w Checkout, task string) error {
	list, e := r.list()
	if e != nil {
		return e
	}
	current, e := find(list, w.Path)
	if e != nil || current != w || !r.unchanged() {
		return errors.New("inventory changed before removal")
	}
	confirmed, _, e := r.eligible(current)
	if e != nil || confirmed != task || !r.unchanged() {
		return errors.New("release no longer safe")
	}
	if _, e = git(r.Root, "worktree", "remove", "--", w.Path); e != nil {
		return e
	}
	if _, e = os.Lstat(w.Path); !os.IsNotExist(e) {
		return errors.New("path removal unconfirmed")
	}
	after, e := r.list()
	if e != nil {
		return e
	}
	if _, e = find(after, w.Path); e == nil || len(after) != len(list)-1 {
		return errors.New("registration removal unconfirmed")
	}
	if w.Branch != "DETACHED" {
		head, e := line(r.Root, "rev-parse", "--verify", w.Branch)
		if e != nil || head != w.Head {
			return errors.New("branch preservation unconfirmed")
		}
	}
	return nil
}
