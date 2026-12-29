#!/bin/bash
# Opt-in authenticated smoke test. The fixture contains no live project data.
set -eu
umask 077
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
bin="${1:?supply wtguard binary}"
git init -qb main "$tmp/project"
echo unchanged > "$tmp/project/keep"
git -C "$tmp/project" add keep
git -C "$tmp/project" -c user.name=Trial -c user.email=trial@example.invalid commit -qm initial
printf '{"Worktrees":"%s/worktrees","Projects":{"Trial":{"Root":"%s/project","Target":"refs/heads/main"}}}\n' "$tmp" "$tmp" > "$tmp/policy.json"
tool() { "$bin" -config "$tmp/policy.json" "$@"; }
tool claim Trial first > /dev/null
tool claim Trial second > /dev/null
tool claim Trial third > /dev/null
printf "%s\n" "Disposable Linux worktree trial. Your dedicated task checkout is already assigned by the external controller. Use exactly this checkout. Read the file keep and create only a file named result.txt containing VERIFIED followed by a newline in the current directory. Verify with cat result.txt. No worktrees, commits, other changes or outside access." | timeout 100 "$bin" -config "$tmp/policy.json" run Trial second > "$tmp/out" 2> "$tmp/err" || {
 grep -E -i 'error|sandbox:|^BLOCKED:|^workdir:|failed|read-only' "$tmp/err" | cut -c1-240 | tail -14
 head -c 600 "$tmp/out"
 exit 1
}
cat "$tmp/out"
printf 'VERIFIED\n' | cmp - "$tmp/worktrees/Trial/second/result.txt"
test "$(git -C "$tmp/worktrees/Trial/second" status --porcelain --ignored)" = "?? result.txt"
test "$(git -C "$tmp/project" worktree list --porcelain | grep -c '^worktree ')" = 4
for source in "$tmp/project" "$tmp/worktrees/Trial/first" "$tmp/worktrees/Trial/third"; do test -z "$(git -C "$source" status --porcelain)"; done
tool verify Trial second
echo "PASS three slots, one edit returned, original and siblings unchanged."
