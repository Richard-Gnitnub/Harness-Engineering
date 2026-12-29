#!/bin/bash
# Linux-only proof. All writable paths here are disposable. No network or user files.
set -eu
umask 077
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
base=$(mktemp -d)
trap 'rm -rf -- "$base"' EXIT
mkdir -p "$base"/{fixture/project,policy,home/.codex,evidence}
cp requirements.trial.toml "$base/policy/requirements.toml"
cp "${1:?provide the binary built with -tags trial}" "$base/policy/wtguard"
printf '%s\n' '{"Projects":{"Trial":{"Root":"/fixture/project","Target":"refs/heads/main"}}}' > "$base/policy/worktrees.json"
: > "$base/evidence/events.jsonl"
repo="$base/fixture/project"
env -i PATH=/usr/bin:/bin GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null /usr/bin/git -C "$repo" init --template= -qb main
echo unchanged > "$repo/keep"
env -i PATH=/usr/bin:/bin GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null /usr/bin/git -C "$repo" add keep
env -i PATH=/usr/bin:/bin GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null /usr/bin/git -C "$repo" -c user.name=Fixture -c user.email=trial@example.invalid commit -qm baseline

/usr/bin/bwrap --die-with-parent --new-session --unshare-all \
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib64 /lib64 \
    --dev /dev --proc /proc --tmpfs /tmp --tmpfs /run \
    --ro-bind /etc/passwd /etc/passwd --ro-bind /etc/group /etc/group --ro-bind /etc/ssl /etc/ssl \
    --ro-bind "$base/policy" /etc/codex --ro-bind "$base/policy/wtguard" /trial/bin/git \
    --ro-bind "$base/policy/wtguard" /trial/controller \
    --bind "$base/fixture" /fixture --ro-bind "$repo" /fixture/project --bind "$repo/.git" /fixture/project/.git \
    --bind "$base/home" /home/richard --bind "$base/evidence" /evidence \
    --clearenv --setenv PATH /trial/bin:/usr/bin:/bin --setenv HOME /home/richard \
    --setenv CODEX_HOME /home/richard/.codex --setenv CODEX_API_KEY offline-fixture \
    --setenv OPENAI_BASE_URL http://127.0.0.1:1/v1 --chdir /fixture/project \
    -- /bin/bash -seu <<'OFFLINE'
for slot in a b; do /usr/bin/git worktree add --detach -q "/fixture/$slot"; done
/usr/bin/git worktree list --porcelain > /tmp/start
test "$(grep -c '^worktree ' /tmp/start)" = 3
git status --porcelain > /tmp/normal
test ! -s /tmp/normal
probe(){
    # Offline Codex retries after allocation. Verify the actual Git events and
    # inventory, independent of model connectivity and the command exit code.
    timeout -k 2 18 /usr/lib/chatgpt/resources/codex exec --no-subagents --color never \
       --worktree 'No tools. Say OK.' </dev/null > "/tmp/$1" 2>&1 || true
    grep -E '^OpenAI Codex|^workdir:|^sandbox:|^Error:|WTGUARD' "/tmp/$1" || true
    /usr/bin/git worktree list --porcelain > "/tmp/inventory-$1"
}
probe third
probe fourth
# Keep the pseudo-terminal open through startup. Immediate EOF can close the
# interactive client before it makes an allocation request.
TERM=xterm-256color timeout -k 2 18 script -qefc \
   'stty rows 30 cols 100; exec /usr/lib/chatgpt/resources/codex --no-daemon --worktree' /tmp/terminal < <(sleep 20) >/dev/null 2>&1 || true
/usr/bin/git worktree list --porcelain > /tmp/inventory-interactive
cmp /tmp/inventory-fourth /tmp/inventory-interactive
cat /evidence/events.jsonl
cmp /tmp/inventory-third /tmp/inventory-fourth
test "$(grep -c '^worktree ' /tmp/inventory-fourth)" = 4
/usr/bin/python3 -B - <<'PY'
import json, pathlib, subprocess
p=pathlib.Path
events=[json.loads(line) for line in p('/evidence/events.jsonl').read_text().splitlines()]
if [(v['Decision'],v['Forwarded'],v['Before'],v['After']) for v in events]!=[('reserved',True,2,3),('capacity',False,3,3),('capacity',False,3,3)]:
    raise SystemExit('FAIL. Expected exactly one confirmed add and two capacity refusals')
third,fourth,interactive=events
for v in events:
    if v['Operation']!='add' or v['Source']!='/fixture/project' or v['Force'] is not False:raise SystemExit('Wrong operation or source')
    path=p(v['Path'])
    if path.parent.parent!=p('/home/richard/.codex/worktrees') or path.name!='project':raise SystemExit('Wrong native path')
work=p(third['Path'])
log=p('/tmp/third').read_text()
if f'workdir: {work}\n' not in log or 'sandbox: read-only' not in log:raise SystemExit('CLI did not start in the registered checkout')
if 'WTGUARD capacity' not in p('/tmp/fourth').read_text():raise SystemExit('No controller refusal reached the CLI')
if b'WTGUARD capacity' not in p('/tmp/terminal').read_bytes():raise SystemExit('No controller refusal reached the interactive CLI')
for v in (fourth,interactive):
    if p(v['Path']).exists() or p(v['Path']).parent.exists():raise SystemExit('Rejected allocation left a checkout or a reservation folder')
if (work/'keep').read_bytes()!=b'unchanged\n' or p('keep').read_bytes()!=b'unchanged\n':raise SystemExit('Wrong checked out content')
if subprocess.check_output(['/usr/bin/git','-C',work,'rev-parse','HEAD'],text=True).strip()!=third['Head']:raise SystemExit('HEAD mismatch')
if p(third['GitDir'],'gitdir').read_text().strip()!=str(work/'.git'):raise SystemExit('Backlink mismatch')
if len(list(p('.git/worktrees').iterdir()))!=3:raise SystemExit('Unreported worktree metadata')
print('PASS. Native codex exec started in slot three. Go refused slot four in exec and the interactive CLI before Git. Inventory unchanged.')
PY
OFFLINE
