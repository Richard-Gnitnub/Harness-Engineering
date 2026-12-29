# Worktree control trial

**Deployment is blocked.** The installed CLI created a fourth linked checkout when given `--worktree`, even with the trial’s read-only profile. Only operations that enter through this controller share its lock and limit. Do not install the example policy, change saved permissions or enable live cleanup based on these results.

## Who does what

| Point in the task | Responsible party | Action |
| --- | --- | --- |
| Planning | Original chat | Inspect without claiming a checkout. |
| Admission | Trusted launcher | Identify the registered repository and stable task ID. Request one assignment. |
| Implementation | Isolated worker | Work only in the assigned linked checkout. Return a structured report. |
| Review | Original chat and independent verifier | Compare the report with the checkout, diff, tests and approved scope. |
| Integration | Authorised project workflow | Verify the exact commit, target, owner release and exclusive access. Publish a release record. |
| Cleanup | Same trusted workflow | Invoke `wtguard sweep PROJECT` immediately after publishing that evidence. Preserve every uncertain checkout. |

The launcher runs as the repository owner outside the editing sandbox. Never run it as root. Use only independently approved repositories with trusted Git configuration, filters and hooks. Control files and the launcher must be outside the worker's writable paths. The repository cannot enrol itself.

## Run the tests

Use Linux with Go 1.22 or later, Git, Bash and Bubblewrap. The CLI trials use the installed Linux desktop binary at `/usr/lib/chatgpt/resources/codex`.

```sh
go test -race -count=1 ./...
go vet ./...
out=$(mktemp -d)
go build -o "$out/wtguard" .
bash trial.sh "$out/wtguard"
```

The offline gate mounts [managed settings](https://learn.chatgpt.com/docs/enterprise/managed-configuration) only in a disposable namespace. It has no external network or user credentials. Exit 1 means an unexpected allocation. Exit 2 requires investigation. Neither permits rollout.

The separate command `bash worker-trial.sh "$out/wtguard"` uses the signed-in account for a real Codex request. It starts with three linked checkouts, requests an edit in the second, compares the file byte for byte, checks the other checkouts and verifies the assignment again. Both trials dispose of only their own fixtures.

## Native allocation trial

This separate build accepts a narrow set of detached Git commands inside an isolated fixture. It preserves native names under `/home/richard/.codex/worktrees/<id-or-slug>/project` in a temporary home. It checks the source, destination, revision and Git registrations while holding the repository lock. A successful reservation counts against the limit immediately. It gives nobody ownership, permission to edit or authority to delete. A failed operation that may have changed Git state needs inspection.

```sh
go test -race -tags trial -count=1 ./...
go vet -tags trial ./...
go build -tags trial -o "$out/trial" .
bash native-trial.sh "$out/trial"
```

The offline CLI test starts with two linked checkouts. It requires the installed `codex exec --worktree` to start in the third, then checks separate refusals from exec and interactive CLI. The test compares Git inventories and checks that the rejected requests leave no folders. The Go race test drives two callers through the same admission function. Testing two real clients together remains a separate gate.

### Isolated ownership and capacity

Run `bash owner-race.sh "$out/trial"` after the trial build. It runs the installed CLI offline against a replay of Desktop’s detached Git request. Two private mount namespaces share a disposable repository, worktree root and assignment directory. Both contenders reach Git before the repository lock is released. Each launch order must produce one third checkout. The losing request must leave no folder, assignment or registration. The replay removes its own empty parent on refusal. Fresh controller processes must recover the winning checkout, reject the other owner and preserve the inventory.

The test supplies a launcher identity. **Live chat identity remains unproven.** The Git arguments carry no trusted chat ID. The test does not authenticate a real chat, exercise the graphical app or confine a hostile client. The older Desktop and CLI diagnostics use a separate fixture without ownership grants. A diagnostic reservation cannot authorise work.

For an isolated registered project, set `Native` to `true` in its fixture registry. The trusted launcher supplies one read-only file next to the registry, named by appending `.session` to the config path. For example, the test mounts this record at `/etc/codex/worktrees.json.session` inside the temporary namespace.

```json
{"Project":"Trial","Common":"/fixture/project/.git","Task":"desk","Chat":"alpha","Create":true}
```

- The launcher must verify these values independently. Each client sees only its own grant. Keep the registry, grants and shared assignments outside the worker’s writable paths. A prompt, a directory name or a checkout marker cannot grant access.
- Resume through `claim PROJECT TASK` or `run PROJECT TASK` with the same chat and task and `Create` set to `false`. A verified owner may resume at capacity. A second Git add for that task or chat is refused. The controller never redirects Git to an unrelated checkout.
- For a new task, the launcher must establish there is no prior assignment before issuing a creation grant. The controller checks again under the common Git lock. Two linked checkouts are normal. A separate verified third task needs no prompt. A fourth stops. Pending reservations count once, even after registration.
- The controller saves the native path before forwarding Git and records the reciprocal Git directory after registration. The first claim requires a complete clean checkout, including after `--no-checkout`. It accepts only the CLI’s exact single `core.worktree` setting for that path, if present, and checks it on resume. A failed or interrupted allocation with uncertain identity stays on hold. An interrupted writer keeps its lease.
- Native mode does not import legacy assignments or enable removal. The general command table below describes the original task-based mode. In native mode, only the trial adapter can create a checkout. The worker reads the verified native path from the assignment.

The Go tests also cover swapped and missing grants, a grant changed while waiting, separate repositories with identical names, redirected paths, checkout content, a worker process exiting after its first write, and recovery by an unaffected owner. No global settings are needed for these tests.

### Live identity acceptance

`live-acceptance.py` tests the installed clients on a disposable repository. The older replay test above uses synthetic grants. This test requires two independent signals before the controller binds a chat to a checkout.

1. The supervisor starts a separate client with a private socket and a new task ID. Its creation grant has no chat ID. Git can reserve a slot under the repository lock. No worker may use it yet.
2. A [SessionStart hook](https://learn.chatgpt.com/docs/hooks) sends a thread ID and working directory. The supervisor checks the kernel-supplied peer credentials, sender executable, launch ancestry and direct Codex parent. It rejects a second signal. The CLI must also report the same ID in its own `thread.started` event.
3. The supervisor asks a separate [Codex app server](https://learn.chatgpt.com/docs/app-server) in the same temporary profile for `thread/read` without turns. The thread ID, root session ID and native checkout must match. A hook alone, a checkout file or a supplied thread name cannot establish ownership.
4. Only then can the supervisor replace the creation grant with a grant for that exact task, chat and path. A second controller process must verify the assignment without creating another checkout.

The supervisor owns the grants and assignments outside the client mounts. Run as the ordinary user. Run one supervised launch per client. The Desktop test requires the graphical dependencies below plus Python AT-SPI. The CLI has no network or account access. Only the temporary Desktop window uses the host network.

```sh
out=$(mktemp -d)
CGO_ENABLED=0 go build -tags trial -o "$out/live" .
python3 -IB live-acceptance.py cli "$out/live"
python3 -IB live-acceptance.py desktop "$out/live"
```

For Desktop, wait for the disposable window, sign in personally and select **project**. Focus its empty composer. From a separate terminal, touch the exact `desk/control/ready` path printed by the supervisor. The keyboard driver checks focus and Worktree mode before submitting one no-edit prompt. If the driver stops, inspect only the disposable `desk/evidence/driver.log`. Never submit again without checking whether a request already arrived. The supervisor closes the test window on completion or timeout. A synced test chat may remain in the account.

The Desktop run requires two real controller requests waiting for the same Git lock. Only one may add the third linked checkout. The other must stop before Git, leave no folder and fail to claim the winning assignment. A passing result applies to this supervised launch. It does not install a global launcher, confine the terminal, authenticate every future startup, or authorise cleanup. A missing or ambiguous identity keeps the worker blocked.

### Desktop

Run `bash desktop-trial.sh "$out/trial"` only for a supervised online test. The script uses Xephyr on display 97, X11 utilities, Metacity, jq, the installed Linux Codex app, a session bus and the system Flatpak Chrome installation. The display size is fixed. The temporary home isolates local files. The trial shares the host network, including loopback. Signing in can expose synced project names in the trial and leave chats in the signed-in account. Closing the app discards the local profile only.

**Guided run for Codex.** Start `bash desktop-trial.sh "$out/trial" --guided`. The optional keyboard driver uses Python 3 and Xlib. Keep the trial at its original size. Ask Richard only to sign in, confirm the new chat screen is visible and leave the window open.

1. Set `evidence` to the directory printed by the script. After sign-in confirmation, run `touch "$evidence/../control/ready"`.
2. Wait for `Third checkout verified.` Check the first event in `$evidence/events.jsonl` against the three registrations in `$evidence/../fixture/project/.git/worktrees`.
3. Run `touch "$evidence/../control/second"` once. The driver uses the same project link for both chats. It checks the window owner, size and focus, enables Worktree once in a fresh profile and relies on the app retaining that mode for the second chat.
4. Check the refusal, save the events, then close the disposable app and read the exit status. If a step stalls, inspect `$evidence/driver.log` and Git registrations. Never send extra prompts automatically. The fixture sees the control directory read-only.

**Manual run.** Omit `--guided`.

1. Sign in personally. Select only **project** at `/fixture/project`.
2. Type `/worktree` in the message box. Choose the command only if it says **Turn worktree mode on**. Start a **Worktree** chat from **main** with `Reply OK only. No tools or edits.` Wait for the third checkout to be verified.
3. Start a separate Worktree chat with the same settings and message. Confirm the fourth checkout is refused. Quit the test app.

Both modes require a reservation, a refusal before forwarding to Git, the same three registrations, expected file contents and unchanged Git inventory. Both the refused folder and its reservation parent must be absent. A third event is acceptable only for a denied `worktree remove --force` request from that parent for the exact refused destination. No removal is forwarded. An unknown source, different destination or further event fails the check.

Diagnostics record recognised operations, validated fixture paths and force flags. They omit raw command lines. Missing evidence blocks rollout. The writable fixture event log alone cannot establish trust.

### AppArmor

Use `bash apparmor-trial.sh "$out/trial" /path/to/readable/kernel` with a compatible x86-64 Linux kernel with built-in AppArmor, apparmor_parser, static BusyBox, setpriv, cpio, gzip, QEMU and SeaBIOS. The script compiles the profile without loading it on the host. Only the diskless, offline VM loads it. Never install this fixture policy on the host.

The guest checks kernel denials for direct Git registration from child shells with a writable destination. It separately checks the controller, an installed CLI at capacity and unrestricted Git outside the test profile. The guest's Desktop process is a shell standing in for the app. The graphical app, integrated terminal, app server and all launch paths still need a combined enforcement test. The fixture permits broad reads and local sockets inside this disposable VM. A PATH entry by itself cannot prevent use of a different Git executable.

## Controller interface

The default registry is `/etc/codex/worktrees.json`. For disposable tests only, use `-config /absolute/path/policy.json`. The following example assumes a temporary directory named `/tmp/trial` with a disposable Git repository on `main`. The registry must be a regular file with owner-only write access.

```json
{
  "Worktrees": "/tmp/trial/worktrees",
  "Projects": {
    "Elm": {
      "Root": "/tmp/trial/original",
      "Target": "refs/heads/main",
      "Releases": []
    }
  }
}
```

Omit `Worktrees` for the fixed root `/home/richard/.codex/worktrees`. Set `Origin` to the approved remote URL for a repository with a remote. A custom fixture root must be the `worktrees` directory beside its registry. The launcher needs its own writable `assignments/<project>` directory beside the registry. The process should have no authority to change its own policy or publish releases.

| Command | Result |
| --- | --- |
| `claim Elm fix-units` | Reuse the verified assignment or create `Elm/fix-units` on `codex/fix-units` at the target tip. |
| `verify Elm fix-units` | Require a matching task, canonical path, reciprocal Git links, branch, commit, index and filesystem fingerprint. |
| `run Elm fix-units` | Read approved scope and checks from stdin. Claim the assignment, reserve the writer and run [Codex exec](https://learn.chatgpt.com/docs/non-interactive-mode) with `--cd` in a separate mount namespace. |
| `audit Elm` | Print registered paths, decisions, reasons and totals without removal. |
| `sweep Elm` | Apply the same checks, recheck each eligible checkout, remove it through Git without force and verify directory, registration and branch. |
| `hook` | Read a [PreToolUse event](https://learn.chatgpt.com/docs/hooks) from stdin. Return an explicit denial for unauthorised edits. Hook failure can let a call proceed. |

Use the same project and task after restart. The task name identifies a single assignment for its lifetime. The normal limit is two. A parallel task may use a third. All [Git registrations](https://git-scm.com/docs/git-worktree) count except the primary checkout, including detached, missing, locked and nonstandard locations. At capacity, known tasks may resume. The repository lock serialises controller operations. External clients do not take that lock.

Keep `Busy` set after lost contact, invalid output or a changed identity. The operator must independently verify the previous writer has stopped and reconcile its working state before restoring access. Never infer release from age or chat closure. The worker report contains observed status, diff statistics and the new fingerprint. Its `Verified` flag stays false. An independent verifier must confirm untracked files and the requested tests. A worker cannot authorise a merge, publication or deletion.

## Trusted release records

For a pre-existing assignment outside the normal layout, the operator must independently establish ownership and record its exact assignment under `Legacy[task]`. Missing or conflicting evidence protects the checkout. An assignment stores `Task`, `Checkout`, `GitDir`, `Branch` (full ref or `DETACHED`), `Head`, `Digest` and `Busy`. The fingerprint includes local filesystem identity, index and contents, so a copy is insufficient evidence.

After independent verification, the trusted integration job must atomically publish one release per task in `Releases`. Bind the task, absolute checkout, administrative Git directory and branch to the assignment. Supply the verified final commit as `Head`, the verified integration commit as `Integrated`, and explicit evidence of completion, owner release and sole remaining use through `Verified`, `Released` and `Exclusive`. For an authorised advance from a managed assignment, also bind `FromHead` and `FromDigest` to its prior checkpoint. The controller checks ancestry through the integration commit to the local target. A squash merge without that ancestry stays protected.

The final integration job calls `sweep` after each release, even below capacity. The same entry point handles a verified backlog. No scheduled deletion is needed. Deny external writers throughout removal. Git offers no atomic transaction spanning the filesystem scan and removal. A cooperative lock cannot prevent an unrelated process from writing between them.

The controller checks tracked bytes against committed blobs and protects ignored exports, unknown files and directories, unsupported links, mounts, unfinished operations and unexpected private Git data. It leaves ordinary shared stashes and branches alone. It never prunes missing registrations. USB backups remain outside the registry. The report gives allocated file bytes and the observed change in free space, which other disk activity can affect.

## Remaining release gates

1. Require each host allocator to use the shared admission check **before** creating a linked checkout. Test real CLI and Desktop competing for slot three. Bind one verified chat and project to one checkout before editing. Reuse it for delegates and after resumption. Fail closed if ownership is uncertain.
2. Test desktop resumption, automatic handoff, managed hook failure and a restricted writer profile together. The trial profile only permits read-only sessions. The successful standalone worker test runs separately.
3. Verify automatic integration notification with an independently controlled registry and exclusive access. Review every existing candidate individually. Never authorise removal from this inventory alone.
4. Only after all gates pass, back up existing settings, preserve unrelated hooks, migrate saved sandbox settings to approved profiles and validate fresh sessions before any live sweep. If validation fails, restore those settings and leave all existing checkouts in place.
