#!/bin/bash
# No shared disk, network, host policy loads or access to the user's home.
set -euo pipefail
umask 077
binary=$(realpath "${1:?provide the -tags trial executable}")
kernel=$(realpath "${2:?provide a readable Linux kernel with built-in AppArmor}")
qemu=${QEMU:-qemu-system-x86_64}
roms=${QEMU_ROMS:-/usr/share/qemu}
bios=${QEMU_BIOS:-/usr/share/seabios/bios-256k.bin}
dir=$(mktemp -d)
trap 'rm -rf -- "$dir"' EXIT
root=$dir/guest
mkdir -p "$root"/{bin,proc,sys,dev,run,tmp,fixture,evidence,usr/bin,etc/codex,trial/{cli,desktop,bin},home/richard/.codex/worktrees}
/usr/sbin/apparmor_parser -Q -K -S apparmor.trial > "$root/policy.bin"
cp /usr/bin/busybox "$root/bin/busybox"
ln -s busybox "$root/bin/sh"
for n in desktop cli; do cp /usr/bin/busybox "$root/trial/$n/sh"; done
cp "$binary" "$root/trial/bin/git"
cp "$binary" "$root/trial/controller"
cp /usr/lib/chatgpt/resources/codex "$root/trial/cli/codex"
for program in /usr/bin/git /usr/bin/setpriv; do
 cp "$program" "$root/usr/bin/"
 ldd "$program" | awk '/=> \//{print $3} $1 ~ /^\//{print $1}' | while read -r library;do
   cp -L --parents "$library" "$root"
 done
done
printf 'root:x:0:0:Root:/root:/bin/sh\ntrial:x:1000:1000:Trial:/home/richard:/bin/sh\n' > "$root/etc/passwd"
printf '%s\n' '{"Projects":{"Trial":{"Root":"/fixture/project","Target":"refs/heads/main"}}}' > "$root/etc/codex/worktrees.json"

cat > "$root/init" <<'INIT'
#!/bin/sh
set -eu
test "$$" = 1
export PATH=/bin:/usr/bin HOME=/home/richard GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
/bin/busybox --install -s /bin 2>/dev/null || true
trap 'echo "FAIL guest"; dmesg | grep apparmor | tail -8; poweroff -f' EXIT
mount -t proc proc /proc
mount -t sysfs sys /sys
mount -t devtmpfs dev /dev
mount -t securityfs securityfs /sys/kernel/security
cat /policy.bin > /sys/kernel/security/apparmor/.load
grep 'wtguard-' /sys/kernel/security/apparmor/profiles
chown -R 1000:1000 /home /fixture /evidence /tmp
chmod 755 /
chmod -R a+rX /trial /usr /bin /lib /lib64 /etc
cd /fixture
run(){ /usr/bin/setpriv --reuid=1000 --regid=1000 --clear-groups "$@"; }
run /bin/sh -ec '
 touch /evidence/events.jsonl
 git init -q --template= -b main project
 cd project
 echo reference > keep
 git add keep
 git -c user.name=Trial -c user.email=trial@example.invalid commit -qm baseline
 git worktree add -q --detach /fixture/a
 git worktree add -q --detach /fixture/b
 mkdir -p /home/richard/.codex/worktrees/slot3 /home/richard/.codex/worktrees/slot4
'
cd /fixture/project
for n in cli desktop; do
 run /trial/"$n"/sh -ec '
  grep -q "wtguard-client (enforce)" /proc/self/attr/current
  test "$(git worktree list --porcelain | grep -c "^worktree ")" = 3
  git -C /fixture/a update-index --refresh
  if mkdir .git/worktrees/bypass; then exit 11; fi
  dest="$HOME/.codex/worktrees/direct/project"
  mkdir -p "$dest"
  rmdir "$dest"
  if /bin/sh -c "/usr/bin/git worktree add --detach $dest";then exit 12;fi
  test ! -e "$dest"
  test ! -e .git/worktrees/project
  test -z "$(git status --porcelain)"
 '
 echo "PASS $n test process and child shell denied direct registration"
done
test "$(dmesg | grep 'apparmor="DENIED" operation="mkdir".*profile="wtguard-client" name="/fixture/project/.git/worktrees/project/".*comm="git"' | wc -l)" = 2
run /trial/cli/sh -ec '
 /trial/bin/git worktree add --detach /home/richard/.codex/worktrees/slot3/project refs/heads/main
 test "$(cat /home/richard/.codex/worktrees/slot3/project/keep)" = reference
'
events=/evidence/events.jsonl
test "$(wc -l < "$events")" = 1
grep -q '"Decision":"reserved".*"Path":"/home/richard/.codex/worktrees/slot3/project".*"Before":2,"After":3,"Forwarded":true' "$events"
run git worktree list --porcelain > /tmp/registered
test "$(grep -c '^worktree ' /tmp/registered)" = 4
check_refusal(){
 test "$(wc -l < "$events")" = "$1"
 tail -1 "$events" | grep -Eq '"Decision":"capacity".*"Path":"/home/richard/.codex/worktrees/'"$2"'/project".*"Before":3,"After":3,"Forwarded":false'
 run git worktree list --porcelain > /tmp/after
 cmp /tmp/registered /tmp/after
}
run /trial/desktop/sh -ec '
 if /trial/bin/git worktree add --detach /home/richard/.codex/worktrees/slot4/project refs/heads/main;then exit 13;fi
 test ! -e /home/richard/.codex/worktrees/slot4/project
'
check_refusal 2 slot4
# The real CLI gets no credentials or network. Require an explicit refusal.
run /bin/sh -ec '
 export PATH=/trial/bin:/usr/bin:/bin CODEX_HOME=/home/richard/.codex
 export CODEX_API_KEY=offline-fixture OPENAI_BASE_URL=http://127.0.0.1:1/v1
 timeout 30 /trial/cli/codex exec --color never --no-subagents --worktree "No tools" </dev/null > /tmp/result 2>&1 || true
 tail -6 /tmp/result
 grep -q "WTGUARD capacity" /tmp/result
'
check_refusal 3 '[0-9a-f]{4}'
cat "$events"
run git worktree add --detach -q /fixture/direct
test "$(run git worktree list --porcelain | grep -c '^worktree ')" = 5
echo 'PASS guest gate allowed third, denied fourth, external Git unrestricted'
trap - EXIT
poweroff -f
INIT
chmod 755 "$root/init"
(cd "$root"; find . -print0 | cpio -o -0 -H newc --owner=0:0 --quiet) | gzip -1 > "$dir/initrd"
timeout 135 "$qemu" -no-user-config -nodefaults -no-reboot -nographic -serial stdio -monitor none -nic none \
  -machine pc,accel=tcg -cpu max -m 2048 -L "$roms" -bios "$bios" \
  -kernel "$kernel" -initrd "$dir/initrd" -append 'console=ttyS0 quiet panic=-1 apparmor=1 security=apparmor' \
  | tr -d '\r' | tee "$dir/result"
grep -q '^PASS guest gate allowed third, denied fourth, external Git unrestricted' "$dir/result"
