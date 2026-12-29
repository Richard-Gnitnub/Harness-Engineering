package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A trusted launcher mounts one read-only record per session, outside the
// checkout. Never construct this grant from a prompt, a Git argument or cwd.
type sessionGrant struct {
	Project, Common, Task, Chat, Checkout string
	Create                                bool
}

func readSession(config string) (sessionGrant, error) {
	var s sessionGrant
	data, err := readControl(config + ".session")
	if err != nil || decode(data, &s) != nil || !nameRE.MatchString(s.Project) ||
		!nameRE.MatchString(s.Task) || (s.Chat != "" && !nameRE.MatchString(s.Chat)) || !cleanPath(s.Common) {
		return s, errors.New("missing or invalid launcher identity")
	}
	return s, nil
}

// Live grants have disjoint powers. The supervisor issues one random task
// for a new launch. It issues a path-bound chat grant only after attestation.
var threadID = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")

func (r Repo) validOwner(a Assignment) bool {
	if !r.Live {
		return nameRE.MatchString(a.Chat)
	}
	return threadID.MatchString(a.Chat) || (a.Chat == "" && a.Pending && !a.Busy && a.Digest == "")
}

func (r Repo) session() (sessionGrant, error) {
	s, err := readSession(r.Config)
	if err != nil || s != r.launch || s.Project != r.Name || s.Common != r.Common || !realDir(r.Common) {
		return s, errors.New("session does not identify this repository")
	}
	if r.Live {
		reserve := s.Create && s.Chat == "" && s.Checkout == ""
		resume := !s.Create && threadID.MatchString(s.Chat) && r.nativeLayout(s.Checkout)
		if !reserve && !resume {
			return s, errors.New("invalid live grant")
		}
	} else if s.Chat == "" || s.Checkout != "" {
		return s, errors.New("invalid fixture grant")
	}
	return s, nil
}

func (r Repo) owns(a Assignment) bool {
	if !r.Native {
		return a.Chat == "" && a.Common == "" && !a.Pending && !a.PinnedConfig
	}
	s, err := r.session()
	return err == nil && (!r.Live || (!s.Create && s.Checkout == a.Checkout)) && a.Common == s.Common && a.Task == s.Task && a.Chat == s.Chat
}

var nativeName = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")

func (r Repo) nativeLayout(p string) bool {
	dir := filepath.Dir(p)
	name := filepath.Base(dir)
	return cleanPath(p) && filepath.Dir(dir) == filepath.Dir(r.Base) &&
		len(name) <= 64 && nativeName.MatchString(name) && filepath.Base(p) == filepath.Base(r.Root)
}

// Called under the shared Git lock. A crash before Git runs leaves a durable
// hold. After Git registers the path, that same hold consumes no extra slot.
func (r Repo) availableFor(a Assignment, list []Checkout) error {
	if _, err := r.read(a.Task); err == nil {
		return errors.New("task already assigned or pending; resume through the controller")
	} else if !os.IsNotExist(err) {
		return err
	}
	for _, release := range r.Releases {
		if release.Task == a.Task && release.Released {
			return errors.New("task released")
		}
	}
	files, err := os.ReadDir(r.State)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil && !realDir(r.State) {
		return errors.New("ambiguous state directory")
	}
	used := len(list)
	for _, f := range files {
		task, ok := strings.CutSuffix(f.Name(), ".json")
		if !ok {
			return errors.New("unresolved assignment record")
		}
		other, e := r.read(task)
		if e != nil {
			return e
		}
		if (other.Chat != "" && other.Chat == a.Chat) || other.Checkout == a.Checkout {
			return errors.New("chat or destination already assigned")
		}
		if _, e = find(list, other.Checkout); e != nil {
			used++
		}
	}
	if used >= linkedLimit {
		return errCapacity
	}
	return nil
}

var errCapacity = errors.New("linked worktree limit reached")

// The CLI pins its detached checkout in config.worktree. Accept only the
// exact observed single setting, never includes, redirects or extra keys.
func nativeConfig(gd, checkout string) (bool, error) {
	data, err := readControl(filepath.Join(gd, "config.worktree"))
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil || string(data) != "[core]\n\tworktree = "+checkout+"\n" {
		return false, errors.New("unexpected native worktree configuration")
	}
	return true, nil
}

// Only the owning launcher can complete a native reservation. The CLI may
// populate its index after worktree add --no-checkout returns.
func (r Repo) resumeNative(a Assignment, list []Checkout, claim bool) (Assignment, error) {
	if r.Live && a.Pending && a.Chat == "" && claim {
		a.Chat = r.launch.Chat
	}
	if !r.owns(a) {
		return a, errors.New("unverified chat or task")
	}
	if !a.Pending {
		return a, r.verify(a, list)
	}
	if !claim || a.GitDir == "" || a.Busy {
		return a, errors.New("incomplete native reservation")
	}
	w, e := find(list, a.Checkout)
	if e != nil {
		return a, e
	}
	gd, e := r.identity(w)
	if e != nil || gd != a.GitDir || w.Head != a.Head || w.Branch != a.Branch {
		return a, errors.New("reservation identity changed")
	}
	a.PinnedConfig, e = nativeConfig(gd, w.Path)
	if e != nil {
		return a, e
	}
	if _, e = clean(w); e != nil {
		return a, e
	}
	a.Digest, e = fingerprint(a.Checkout)
	if e != nil {
		return a, e
	}
	a.Pending = false
	if e = r.verify(a, list); e != nil {
		return a, e
	}
	if !r.unchanged() || !r.owns(a) {
		return a, errors.New("launcher changed")
	}
	return a, r.save(a)
}
