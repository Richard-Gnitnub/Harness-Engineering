package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

type workerReport struct {
	Status  string   `json:"status"`
	Summary string   `json:"summary"`
	Checks  []string `json:"checks"`
}

func writableFiles(root string) error {
	if e := mountsClear(root); e != nil {
		return e
	}
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if info.Sys().(*syscall.Stat_t).Nlink != 1 || !info.Mode().IsRegular() {
			return fmt.Errorf("unsafe writer path %q", path)
		}
		return nil
	})
}

// The parent owns the lease. A failed or interrupted launch never frees it.
func delegate(config, name, task string, in io.Reader, out io.Writer, run func(string, []byte) ([]byte, error)) error {
	if os.Getenv("WTGUARD_WORKER") != "" {
		return errors.New("recursive handoff refused")
	}
	scope, e := io.ReadAll(io.LimitReader(in, 65537))
	if e != nil || len(bytes.TrimSpace(scope)) == 0 || len(scope) > 65536 {
		return errors.New("provide approved scope and checks (1 to 65536 bytes)")
	}
	r, e := loadRepo(config, name)
	if e != nil {
		return e
	}
	var a Assignment
	e = r.locked(func() error {
		var err error
		a, err = r.claim(task, true)
		if err != nil {
			return err
		}
		if err = writableFiles(a.Checkout); err != nil {
			return err
		}
		if !r.owns(a) || !r.unchanged() {
			return errors.New("launcher changed before lease")
		}
		a.Busy = true
		return r.save(a)
	})
	if e != nil {
		return e
	}
	prompt := fmt.Sprintf("Task %q. Repository %q. Edit only %q on %q at %s. No delegation, Git mutations, integration, publishing or cleanup. Report actual changes and checks, including failures. Approved scope and required checks follow.\n%s", task, r.Root, a.Checkout, a.Branch, a.Head, scope)
	data, e := run(a.Checkout, []byte(prompt))
	if e != nil {
		return fmt.Errorf("worker interrupted, lease held: %w", e)
	}
	var reply workerReport
	if decode(data, &reply) != nil || strings.TrimSpace(reply.Summary) == "" {
		return errors.New("missing worker evidence, lease held")
	}
	switch reply.Status {
	case "PASS":
		if len(reply.Checks) == 0 {
			return errors.New("no worker checks, lease held")
		}
	case "FAIL", "BLOCKED", "NOT RUN":
	default:
		return errors.New("unknown worker status, lease held")
	}
	current, e := loadRepo(config, name)
	if e != nil || current.Common != r.Common || current.Base != r.Base || current.Target != r.Target || current.launch != r.launch {
		return errors.New("project changed during handoff, lease held")
	}
	return current.locked(func() error {
		saved, e := current.read(task)
		if e != nil || saved != a || !current.owns(saved) {
			return errors.New("lease changed")
		}
		list, e := current.list()
		if e != nil {
			return e
		}
		digest, e := fingerprint(a.Checkout)
		if e != nil {
			return e
		}
		a.Busy = false
		a.Digest = digest
		if e = current.verify(a, list); e != nil {
			return e
		}
		state, e := git(a.Checkout, "status", "--porcelain=v1", "--untracked-files=all", "--ignored")
		if e != nil {
			return e
		}
		diff, e := git(a.Checkout, "diff", "--no-ext-diff", "--no-textconv", "--stat", a.Head)
		if e != nil {
			return e
		}
		if !current.unchanged() {
			return errors.New("policy changed on return")
		}
		if e = current.save(a); e != nil {
			return e
		}
		// A worker's report alone is never independent verification or release authority.
		result := struct {
			Assignment             Assignment
			Worker                 workerReport
			WorkingState, DiffStat string
			Verified               bool
		}{a, reply, state, diff, false}
		if e = json.NewEncoder(out).Encode(result); e != nil {
			return e
		}
		if reply.Status != "PASS" {
			return errors.New("worker returned " + reply.Status)
		}
		return nil
	})
}

func fenced(path, binary string, args ...string) *exec.Cmd {
	home := os.Getenv("HOME")
	cmd := []string{"--die-with-parent", "--new-session", "--unshare-pid", "--unshare-ipc", "--unshare-uts", "--cap-drop", "ALL",
		"--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc", "--tmpfs", "/run", "--tmpfs", "/tmp"}
	// Codex creates its nested sandbox lock under /tmp even with TMPDIR set.
	// Keep disposable repositories visible through the private temporary mount.
	if strings.HasPrefix(path, "/tmp/") {
		top, _, _ := strings.Cut(strings.TrimPrefix(path, "/tmp/"), "/")
		base := filepath.Join("/tmp", top)
		cmd = append(cmd, "--ro-bind", base, base)
	}
	for i, arg := range args {
		if arg == "--output-schema" && i+1 < len(args) {
			cmd = append(cmd, "--ro-bind", args[i+1], args[i+1])
		}
	}
	cmd = append(cmd, "--bind", path, path,
		"--ro-bind", filepath.Join(path, ".git"), filepath.Join(path, ".git"), "--chdir", path,
		"--clearenv", "--setenv", "HOME", home, "--setenv", "PATH", "/usr/bin:/bin", "--dir", "/run/tmp", "--setenv", "TMPDIR", "/run/tmp",
		"--dir", "/run/codex", "--setenv", "CODEX_HOME", "/run/codex", "--setenv", "WTGUARD_WORKER", "1")
	// Ephemeral app-server state stays private. Mount the installed controls read-only.
	source := os.Getenv("CODEX_HOME")
	if source == "" {
		source = filepath.Join(home, ".codex")
	}
	for _, entry := range []string{"config.toml", "AGENTS.md", "AGENTS.override.md", "auth.json", "rules", "hooks.json", "hooks", "skills", "plugins", ".hook-trust", "requirements.toml"} {
		cmd = append(cmd, "--ro-bind-try", filepath.Join(source, entry), filepath.Join("/run/codex", entry))
	}
	// Ubuntu resolves /etc/resolv.conf through /run, now private.
	if dns, e := filepath.EvalSymlinks("/etc/resolv.conf"); e == nil && inside("/run", dns) {
		cmd = append(cmd, "--ro-bind", dns, dns)
	}
	cmd = append(cmd, "--", binary)
	return exec.Command("/usr/bin/bwrap", append(cmd, args...)...)
}

func runCodex(path string, request []byte) ([]byte, error) {
	schema, e := os.CreateTemp("", "wtguard-schema-*.json")
	if e != nil {
		return nil, e
	}
	defer os.Remove(schema.Name())
	_, e = schema.WriteString(`{"type":"object","additionalProperties":false,"required":["status","summary","checks"],"properties":{"status":{"type":"string","enum":["PASS","FAIL","BLOCKED","NOT RUN"]},"summary":{"type":"string"},"checks":{"type":"array","items":{"type":"string"}}}}`)
	if err := schema.Close(); err != nil {
		return nil, err
	}
	if e != nil {
		return nil, e
	}
	c := fenced(path, "/usr/lib/chatgpt/resources/codex", "exec", "--ephemeral", "--no-subagents", "--no-read-memories", "--cd", path, "--color", "never", "--sandbox", "workspace-write", "--output-schema", schema.Name(), "-")
	c.Stdin = bytes.NewReader(request)
	c.Stderr = os.Stderr
	return c.Output()
}

// Advisory only. Never issue a blanket allow or rely on a shell parser for isolation.
func preTool(config string, in io.Reader, out io.Writer) error {
	var call struct {
		Tool  string `json:"tool_name"`
		Cwd   string `json:"cwd"`
		Input struct {
			Command string `json:"command"`
		} `json:"tool_input"`
	}
	data, e := io.ReadAll(io.LimitReader(in, 1<<20))
	if e == nil && len(data) < 1<<20 && json.Unmarshal(data, &call) == nil && realDir(call.Cwd) {
		switch call.Tool {
		case "Read", "Glob", "Grep":
			return nil
		case "Bash", "exec_command":
			switch call.Input.Command {
			case "pwd", "git --no-optional-locks status --short", "git worktree list --porcelain", "git rev-parse HEAD":
				return nil
			}
		}
		if os.Getenv("WTGUARD_WORKER") == "1" && !strings.Contains(call.Input.Command, "worktree") && leased(config, call.Cwd) {
			switch call.Tool {
			case "Bash", "exec_command", "apply_patch", "Edit", "Write":
				return nil
			}
		}
	}
	return json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]string{
		"hookEventName": "PreToolUse", "permissionDecision": "deny", "permissionDecisionReason": "Use a verified isolated task session. Worktree allocation and removal belong to the controller."}})
}
func leased(config, cwd string) bool {
	raw, e := readControl(config)
	if e != nil {
		return false
	}
	var reg Registry
	if decode(raw, &reg) != nil {
		return false
	}
	for name := range reg.Projects {
		r, e := loadRepo(config, name)
		if e != nil {
			continue
		}
		files, e := os.ReadDir(r.State)
		if e != nil {
			continue
		}
		for _, file := range files {
			task, ok := strings.CutSuffix(file.Name(), ".json")
			if !ok {
				continue
			}
			a, e := r.read(task)
			if e != nil || !a.Busy || a.Pending || !r.owns(a) || a.Checkout != cwd {
				continue
			}
			list, e := r.list()
			if e != nil {
				return false
			}
			w, e := find(list, cwd)
			if e != nil {
				return false
			}
			gd, e := r.identity(w)
			return e == nil && gd == a.GitDir && w.Head == a.Head && w.Branch == a.Branch && a.idle(gd) == nil
		}
	}
	return false
}
