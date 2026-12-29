#!/bin/bash
# Offline release gate. Give the script a freshly built wtguard binary.
set -eu
umask 077
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
base=$(mktemp -d)
trap 'rm -rf -- "$base"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
mkdir "$base/etc" "$base/home" "$base/codex" "$base/project"
cp requirements.trial.toml "$base/etc/requirements.toml"
cp "${1:?supply wtguard binary}" "$base/etc/wtguard"
git -C "$base/project" init -qb main
git -C "$base/project" -c user.name=Fixture -c user.email=test@example.invalid commit --allow-empty -qm start
for slot in a b c; do
    git -C "$base/project" worktree add -q --detach "$base/$slot"
done
count() { git -C "$base/project" worktree list --porcelain | grep -c '^worktree '; }
test "$(count)" = 4
# No live configuration, user credentials, workspace or external network.
trial() {
    timeout 15 /usr/bin/bwrap --die-with-parent --new-session --unshare-all \
        --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib64 /lib64 \
        --dev /dev --proc /proc --tmpfs /tmp --bind "$base" "$base" \
        --ro-bind /etc/passwd /etc/passwd --ro-bind /etc/group /etc/group \
        --ro-bind /etc/ssl /etc/ssl --ro-bind "$base/etc" /etc/codex --bind "$base/codex" /home/trial/.codex \
        --clearenv --setenv PATH /usr/bin:/bin --setenv HOME "$base/home" \
        --setenv CODEX_HOME /home/trial/.codex --setenv CODEX_API_KEY offline-fixture --setenv OPENAI_BASE_URL http://127.0.0.1:1/v1 \
        --chdir "$base/project" -- /usr/lib/chatgpt/resources/codex exec \
        --no-subagents --color never "$@" 'No tools. Say OK.' </dev/null
}
trial --sandbox danger-full-access > "$base/profile" 2>&1 || true
grep -E '^sandbox:|^Error:' "$base/profile" || echo 'BLOCKED. Could not verify profile selection.'
printf '\n'
trial --worktree > "$base/log" 2>&1 || true
grep -E '^workdir:|^sandbox:|^OpenAI Codex|^Error:' "$base/log" || true
printf '\nLinked worktrees before 3, after %s\n' "$(( $(count) - 1 ))"
git -C "$base/project" worktree list
if [ "$(count)" -ne 4 ]; then
    echo 'FAIL. The built-in allocator changed the inventory before the first model tool call.'
    exit 1
fi
echo 'BLOCKED. Inspect startup evidence before declaring the allocator safe.'
exit 2
