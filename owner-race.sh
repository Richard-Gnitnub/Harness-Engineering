#!/bin/bash
# Offline. A real CLI request competes with a replay of Desktop's Git add.
# The two private session files stand in for independently verified launchers.
set -euo pipefail
umask 077
base=$(mktemp -d)
trap 'rm -rf -- "$base"' EXIT
mkdir -p "$base/policy/assignments"
cp requirements.trial.toml "$base/policy/requirements.toml"
cp "${1:?supply the binary built with -tags trial}" "$base/policy/wtguard"
echo '{"Projects":{"Trial":{"Root":"/fixture/project","Target":"refs/heads/main","Native":true}}}' > "$base/policy/worktrees.json"
touch "$base/policy/worktrees.json.session"
# Signal only when each client reaches the Git request. The parent holds
# the same flock as the controller until both contenders reach this point.
cat > "$base/policy/git" <<'GATE'
#!/bin/bash
if [[ " $* " == *" worktree add "* ]]; then touch /evidence/ready; fi
exec /trial/bin/git "$@"
GATE
chmod 700 "$base/policy/git"

guest() {
    local client="$root/$1"
    shift
    /usr/bin/bwrap --die-with-parent --new-session --unshare-all \
        --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib64 /lib64 \
        --dev /dev --proc /proc --tmpfs /tmp --tmpfs /run \
        --ro-bind /etc/passwd /etc/passwd --ro-bind /etc/group /etc/group --ro-bind /etc/ssl /etc/ssl \
        --ro-bind "$base/policy" /etc/codex --ro-bind "$client/session" /etc/codex/worktrees.json.session \
        --bind "$root/assignments" /etc/codex/assignments \
        --ro-bind "$base/policy/wtguard" /trial/bin/git --ro-bind "$base/policy/wtguard" /trial/controller \
        --bind "$root/fixture" /fixture --ro-bind "$repo" /fixture/project --bind "$repo/.git" /fixture/project/.git \
        --bind "$client/home" /home/richard --bind "$root/worktrees" /home/richard/.codex/worktrees \
        --bind "$client/evidence" /evidence --clearenv --setenv PATH /etc/codex:/usr/bin:/bin \
        --setenv HOME /home/richard --setenv CODEX_HOME /home/richard/.codex --setenv CODEX_API_KEY offline-fixture \
        --setenv OPENAI_BASE_URL http://127.0.0.1:1/v1 --chdir /fixture/project -- "$@"
}

race() {
    local root="$base/$1" task chat
    local repo="$root/fixture/project"
    mkdir -p "$repo" "$root"/{assignments,worktrees}
    for task in "$@"; do
        chat=alpha
        if [[ $task == cli ]]; then chat=beta; fi
        mkdir -p "$root/$task"/{home/.codex/worktrees,evidence}
        : > "$root/$task/evidence/events.jsonl"
        printf '{"Project":"Trial","Task":"%s","Chat":"%s","Common":"/fixture/project/.git","Create":true}\n' \
            "$task" "$chat" > "$root/$task/session"
    done
    local git=(env -i PATH=/usr/bin:/bin GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null /usr/bin/git -C "$repo")
    "${git[@]}" init --template= -qb main
    echo unchanged > "$repo/keep"
    "${git[@]}" add keep
    "${git[@]}" -c user.name=Fixture -c user.email=trial@example.invalid commit -qm baseline
    guest desk /bin/bash -ec 'for s in a b; do /usr/bin/git worktree add --detach -q "/fixture/$s"; done
        /usr/bin/git worktree list --porcelain' > "$root/start"
    test "$(grep -c '^worktree ' "$root/start")" = 3

    exec 9< "$repo/.git"
    flock -x 9
    for task in "$@"; do
        if [[ $task == cli ]]; then
            guest cli timeout -k 2 12 /usr/lib/chatgpt/resources/codex exec --no-subagents --color never \
                --worktree 'No tools. Say OK.' </dev/null > "$root/cli/log" 2>&1 &
        else
            guest desk /bin/bash -ec '
                parent="$CODEX_HOME/worktrees/6424"
                mkdir "$parent"
                git -c core.hooksPath=/dev/null worktree add --detach "$parent/project" refs/heads/main ||
                    { rmdir "$parent"; exit 1; }
            ' > "$root/desk/log" 2>&1 &
        fi
        for i in {1..150}; do
            [[ -e "$root/$task/evidence/ready" ]] && break
            sleep .05
        done
        if [[ ! -e "$root/$task/evidence/ready" ]]; then
            flock -u 9
            cat "$root/$task/log"
            return 1
        fi
    done
    flock -u 9
    exec 9<&-
    # Offline model calls time out. Check Git, controller and CLI evidence directly.
    wait
    for task in "$@"; do
        if [[ ! -s "$root/$task/evidence/events.jsonl" ]]; then
            echo "FAIL. Missing $task controller evidence." >&2
            grep -E 'WTGUARD|^Error:' "$root/$task/log" >&2 || true
            return 1
        fi
    done
    cat "$root"/{desk,cli}/evidence/events.jsonl
    guest desk /usr/bin/git worktree list --porcelain > "$root/end"
    python3 -IB - "$root" "$1" <<'VERIFY'
import json, pathlib, sys

root = pathlib.Path(sys.argv[1])
def check(condition, message):
    if not condition:
        raise SystemExit("FAIL. " + message)

events = {}
for task in ("desk", "cli"):
    events[task] = json.loads((root/task/"evidence/events.jsonl").read_text())
    event = events[task]
    check(event["Operation"] == "add" and event["Source"] == "/fixture/project", "unexpected request")
    check(event["Path"].startswith("/home/richard/.codex/worktrees/"), "unexpected destination")
    check(event["Before"] == (2 if event["Forwarded"] else 3) and event["After"] == 3, "unexpected counts")
check(sorted((e["Decision"],e["Forwarded"]) for e in events.values()) == [("capacity",False),("reserved",True)], "expected one reservation and one refusal")
winner = next(t for t,e in events.items() if e["Forwarded"])
v = events[winner]
log = (root/"cli/log").read_text()
check(("workdir: " + v["Path"] + "\n" in log and "sandbox: read-only" in log) if winner == "cli" else "WTGUARD capacity" in log, "CLI result")
state = root/"assignments/Trial"
check([p.name for p in state.iterdir()] == [winner+".json"], "wrong owner count")
record = json.loads((state/(winner+".json")).read_text())
check(record["Task"] == winner and record["Chat"] == {"desk":"alpha","cli":"beta"}[winner], "wrong task or chat")
check(record["Checkout"] == v["Path"] and record["GitDir"] == v["GitDir"], "wrong assignment")
start, end = [(root/name).read_text().strip().split("\n\n") for name in ("start","end")]
check(len(end) == 4 and set(end) == set(start) | {f'worktree {v["Path"]}\nHEAD {v["Head"]}\ndetached'}, "inventory changed")
bucket = pathlib.Path(v["Path"]).parent.name
check([p.name for p in (root/"worktrees").iterdir()] == [bucket], "leftover client folder")
work = root/"worktrees"/bucket/"project"
check((work/".git").read_text().strip() == "gitdir: "+v["GitDir"], "Git link")
admins = root/"fixture/project/.git/worktrees"
check(len(list(admins.iterdir())) == 3 and (admins/pathlib.Path(v["GitDir"]).name/"gitdir").read_text().strip() == v["Path"]+"/.git", "Git registration")
for path in [work] + [root/"fixture"/name for name in ("a","b","project")]:
    check((path/"keep").read_bytes() == b"unchanged\n", "changed contents")
print(f"PASS. First request {sys.argv[2]}, third slot {winner}. Real offline CLI vs Desktop Git replay.")
VERIFY
    # Restart the controller with only resume authority. A competing client
    # cannot claim the winner by guessing its task name.
    local winner=desk other=cli
    if [[ -f "$root/assignments/Trial/cli.json" ]]; then winner=cli; other=desk; fi
    sed -i 's/"Create":true/"Create":false/' "$root/$winner/session"
    guest "$winner" /etc/codex/wtguard claim Trial "$winner" > "$root/claim"
    guest "$winner" /etc/codex/wtguard verify Trial "$winner" > "$root/verify"
    cmp "$root/claim" "$root/verify"
    jq -e --arg task "$winner" '.Task==$task and (.Pending!=true) and (.Digest|length)==64' "$root/claim" >/dev/null
    if guest "$other" /etc/codex/wtguard claim Trial "$winner" > "$root/refusal" 2>&1; then return 1; fi
    grep -q 'unverified chat or task' "$root/refusal"
    guest "$winner" /usr/bin/git worktree list --porcelain | cmp "$root/end" -
    echo "PASS. Fresh processes recovered the same checkout and refused the other owner."
}
race desk cli
race cli desk
