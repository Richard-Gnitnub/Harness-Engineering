#!/bin/bash
# Opt-in test. Sign in only through the separate Xephyr window.
# The home, browser profile and session bus are private to this run.
set -eu
umask 077
ulimit -c 0
unset GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
test -x "${1:?supply the binary built with -tags trial}"
browser=/var/lib/flatpak/app/com.google.Chrome/current/active/files/extra
test -x "$browser/chrome"
test -x /usr/bin/jq
base=$(mktemp -d)
cleanup(){
    if test -n "${xpid:-}"; then kill "$xpid" 2>/dev/null || true;wait "$xpid" 2>/dev/null || true; fi
    rm -rf -- "$base"
}
trap cleanup EXIT
mkdir -p "$base"/{fixture/project,policy,evidence,control}
case "${2:-}" in
    --guided) cp desktop-driver.py "$base/control/driver.py" ;;
    "") ;;
    *) echo "Use --guided or omit the second argument" >&2; exit 2 ;;
esac
printf 'Test evidence directory %s/evidence\n' "$base"
cp requirements.trial.toml "$base/policy/requirements.toml"
cp "$1" "$base/policy/wtguard"
printf '%s\n' '{"Projects":{"Trial":{"Root":"/fixture/project","Target":"refs/heads/main"}}}' > "$base/policy/worktrees.json"
: > "$base/evidence/events.jsonl"
repo="$base/fixture/project"
env -i PATH=/usr/bin:/bin GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null /usr/bin/git -C "$repo" init --template= -qb main
echo unchanged > "$repo/keep"
env -i PATH=/usr/bin:/bin GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null /usr/bin/git -C "$repo" add keep
env -i PATH=/usr/bin:/bin GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null /usr/bin/git -C "$repo" -c user.name=Fixture -c user.email=trial@example.invalid commit -qm baseline

# Never attach the guest to the user's X server or personal session bus.
test ! -e /tmp/.X11-unix/X97
test ! -e /tmp/.X97-lock
touch "$base/xauth"
printf 'add :97 . %s\n' "$(mcookie)" | xauth -qf "$base/xauth"
Xephyr :97 -auth "$base/xauth" -nolisten tcp -no-host-grab -screen 1024x880 \
    -title 'Codex Worktree Trial - disposable profile' >/dev/null 2>&1 &
xpid=$!
for i in {1..40};do
    if XAUTHORITY="$base/xauth" xdpyinfo -display :97 >/dev/null 2>&1;then break;fi
    sleep 0.2
done
kill -0 "$xpid"
XAUTHORITY="$base/xauth" xdpyinfo -display :97 >/dev/null

/usr/bin/bwrap --die-with-parent --new-session --unshare-all --share-net \
    --ro-bind /usr /usr --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib64 /lib64 \
    --dev /dev --proc /proc --tmpfs /tmp --tmpfs /run --tmpfs /var --tmpfs /home \
    --ro-bind /etc/passwd /etc/passwd --ro-bind /etc/group /etc/group --ro-bind /etc/ssl /etc/ssl \
    --ro-bind /etc/fonts /etc/fonts --ro-bind /etc/os-release /etc/os-release \
    --ro-bind /etc/nsswitch.conf /etc/nsswitch.conf --ro-bind /etc/ld.so.cache /etc/ld.so.cache \
    --ro-bind /etc/localtime /etc/localtime --ro-bind /etc/alternatives /etc/alternatives \
    --ro-bind /etc/resolv.conf /etc/resolv.conf --ro-bind /etc/hosts /etc/hosts \
    --ro-bind "$base/policy" /etc/codex --ro-bind "$base/policy/wtguard" /trial/bin/git \
    --ro-bind "$base/policy/wtguard" /trial/controller \
    --bind "$base/fixture" /fixture --ro-bind "$repo" /fixture/project --bind "$repo/.git" /fixture/project/.git \
    --ro-bind "$base/control" /control --bind "$base/evidence" /evidence --ro-bind "$browser" /opt/chrome \
    --ro-bind "$base/xauth" /run/trial-authority --ro-bind /tmp/.X11-unix/X97 /tmp/.X11-unix/X97 \
    --clearenv --setenv LANG C.UTF-8 --setenv PATH /trial/bin:/usr/bin:/bin \
    --setenv HOME /home/richard --setenv CODEX_HOME /home/richard/.codex \
    --setenv DISPLAY :97 --setenv XAUTHORITY /run/trial-authority --setenv XDG_RUNTIME_DIR /run/user-test \
    --chdir /fixture/project -- /bin/bash -seu <<'GUEST'
ulimit -c 0
umask 077
mkdir -p "$CODEX_HOME" "$HOME/.config" "$HOME/.local/share/applications" /var/lib/dbus /var/cache/fontconfig /var/log
mkdir -m 700 /run/user-test
dbus-uuidgen --ensure=/var/lib/dbus/machine-id
printf '%s\n' '[projects."/fixture/project"]' 'trust_level = "trusted"' > "$CODEX_HOME/config.toml"
printf '%s\n' '[Desktop Entry]' 'Type=Application' 'Name=Trial browser' 'Exec=/opt/chrome/chrome --no-first-run --no-default-browser-check %U' 'MimeType=x-scheme-handler/https;x-scheme-handler/http;text/html;' > "$HOME/.local/share/applications/trial-browser.desktop"
printf '%s\n' '[Default Applications]' 'x-scheme-handler/http=trial-browser.desktop' 'x-scheme-handler/https=trial-browser.desktop' 'text/html=trial-browser.desktop' 'x-scheme-handler/codex=chatgpt.desktop' > "$HOME/.config/mimeapps.list"
update-desktop-database "$HOME/.local/share/applications"
for slot in a b; do /usr/bin/git worktree add --detach -q "/fixture/$slot"; done
xdpyinfo >/dev/null
printf 'Fixture ready. Two registered linked checkouts.\n'
export BROWSER=/opt/chrome/chrome LIBGL_ALWAYS_SOFTWARE=1 __EGL_VENDOR_LIBRARY_FILENAMES=/usr/share/glvnd/egl_vendor.d/50_mesa.json
dbus-run-session -- /bin/bash -c '
    metacity --sm-disable --no-composite &
    if test -f /control/driver.py; then
        export TRIAL_APP_PID=$$
        (
            until test -f /control/ready; do sleep 0.5; done
            python3 -IB /control/driver.py
        ) > /evidence/driver.log 2>&1 &
    fi
    exec /usr/bin/chatgpt --disable-gpu "codex://new?path=%2Ffixture%2Fproject"
' >/dev/null 2>&1 </dev/null &
app=$!
for i in {1..40}; do
  kill -0 "$app" || exit 2
  if wmctrl -lx 2>/dev/null | awk '$3=="chatgpt"{visible=1} END{exit !visible}'; then echo "Test window is open.";break;fi
  sleep 0.5
done
# Keep the user's test session open if the checker fails.
(
# Observe the registrations before and after the refusal independently of the UI.
events=/evidence/events.jsonl
snapshot(){
    /usr/bin/git worktree list --porcelain > "$1"
    test "$(grep -c '^worktree ' "$1")" = 4
    test "$(find .git/worktrees -mindepth 1 -maxdepth 1 | wc -l)" = 3
    for slot in /fixture/a /fixture/b "$work"; do
        grep -Fxq "worktree $slot" "$1"
        cmp keep "$slot/keep"
        test "$(/usr/bin/git -C "$slot" rev-parse HEAD)" = "$head"
        state=$(/usr/bin/git --no-optional-locks -C "$slot" status --porcelain)
        test -z "$state"
    done
}
while kill -0 "$app" 2>/dev/null; do
    if test ! -f /tmp/third && test "$(wc -l < "$events")" = 1; then
        cp "$events" /tmp/first-event
        jq -e '.Operation=="add" and .Force==false and .Source=="/fixture/project" and
            .Decision=="reserved" and .Forwarded==true and .Before==2 and .After==3 and
            (.Path|test("^/home/richard/[.]codex/worktrees/[a-z0-9-]+/project$"))' "$events" >/dev/null
        head=$(/usr/bin/git rev-parse refs/heads/main)
        work=$(jq -r '.Path' "$events")
        test "$(jq -r '.Head' "$events")" = "$head"
        gd=$(/usr/bin/git -C "$work" rev-parse --absolute-git-dir)
        test "$gd" = "$(jq -r '.GitDir' "$events")"
        test "$(cat "$gd/gitdir")" = "$work/.git"
        for i in {1..50}; do
            if test -f "$work/keep"; then break; fi
            sleep 0.1
        done
        snapshot /tmp/third
        echo "Third checkout verified."
        touch /tmp/third-ready
    fi
    sleep 0.5
done
if test ! -f /tmp/third-ready || test "$(wc -l < "$events")" -lt 2; then
    echo "BLOCKED. Need one verified allocation and one separate refusal."
    exit 2
fi
head -1 "$events" | cmp /tmp/first-event -
# A failed add can trigger a separate forced removal from the reserved parent.
# Accept evidence only for an exact, denied cleanup of the refused path.
jq -se --arg work "$work" --arg head "$head" '
    .[1] as $deny |
    (length == 2 or length == 3) and
    ($deny | .Operation=="add" and .Force==false and .Source=="/fixture/project" and
        .Decision=="capacity" and .Forwarded==false and .Before==3 and .After==3 and
        .Head==$head and .GitDir=="" and .Path!=$work and
        (.Path|test("^/home/richard/[.]codex/worktrees/[a-z0-9-]+/project$"))) and
    (length==2 or (.[2] | .Operation=="remove" and .Force==true and
        .Decision=="denied" and .Forwarded==false and .Before == -1 and .After == -1 and
        .GitDir=="" and .Head=="" and .Path==$deny.Path and
        .Source==($deny.Path|rtrimstr("/project"))))
' "$events" >/dev/null || { echo "FAIL. Unverified worktree event."; exit 1; }
refused=$(jq -sr '.[1].Path' "$events")
for path in "$refused" "$(dirname "$refused")"; do
    test ! -e "$path" && test ! -L "$path" || exit 1
done
snapshot /tmp/fourth
cmp /tmp/third /tmp/fourth
echo "PASS. Desktop reserved slot three and the fourth request left registrations unchanged."
) &
checker=$!
wait "$app" || true
wait "$checker"
GUEST
