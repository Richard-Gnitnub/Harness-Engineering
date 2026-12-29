//go:build trial

package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestLiveGrant(t *testing.T) {
	x := setup(t)
	x.project["Live"] = true
	r := x.client(t, "desk", "")
	grant := map[string]any{"Task": "desk", "Project": "Elm", "Common": r.Common, "Create": true}
	save := func() { data, _ := json.Marshal(grant); put(t, r.Config+".session", string(data)) }
	save()
	r, err := loadRepo(r.Config, "Elm")
	if err != nil {
		t.Fatal(err)
	}
	_, args := x.native(t, "6424")
	v := r.admitNative(x.main, args)
	if v.Decision != "reserved" {
		t.Fatal(v)
	}
	claim := func(op string) error {
		return dispatch(r.Config, op, r.Name, "desk", strings.NewReader(""), &bytes.Buffer{})
	}
	if claim("claim") == nil {
		t.Fatal("launch authority allowed edits without a chat")
	}
	grant["Create"] = false
	grant["Checkout"] = v.Path
	grant["Chat"] = "synthetic"
	save()
	if claim("claim") == nil {
		t.Fatal("synthetic chat")
	}
	grant["Chat"] = "0191abcc-1234-7456-8abc-000000000012"
	grant["Checkout"] = filepath.Join(x.root, "ffff", filepath.Base(x.main))
	save()
	if claim("claim") == nil {
		t.Fatal("wrong checkout")
	}
	grant["Checkout"] = v.Path
	save()
	if e := claim("claim"); e != nil {
		t.Fatal(e)
	}
	if e := claim("verify"); e != nil {
		t.Fatal(e)
	}
	record, e := r.read("desk")
	if e != nil || record.Chat != grant["Chat"] || record.Pending || record.Checkout != v.Path {
		t.Fatal("wrong binding", record, e)
	}
	grant["Chat"] = "0191abcc-1234-7456-8abc-000000000013"
	save()
	if claim("claim") == nil || claim("verify") == nil {
		t.Fatal("another live claimant accepted")
	}
}

func TestLivePendingAtCapacity(t *testing.T) {
	x := setup(t)
	x.project["Live"] = true
	for _, slot := range []string{"a", "b"} {
		testGit(t, x.main, "worktree", "add", "--detach", "-q", filepath.Join(x.dir, slot))
	}
	for i, task := range []string{"desk", "cli"} {
		r := x.client(t, task, "")
		data, _ := json.Marshal(map[string]any{"Project": "Elm", "Common": r.Common, "Task": task, "Create": true})
		put(t, r.Config+".session", string(data))
		r, err := loadRepo(r.Config, "Elm")
		if err != nil {
			t.Fatal(err)
		}
		_, args := x.native(t, task)
		v := r.admitNative(x.main, args)
		if v.Decision != []string{"reserved", "capacity"}[i] || v.Forwarded != (i == 0) {
			t.Fatal(v)
		}
	}
}
