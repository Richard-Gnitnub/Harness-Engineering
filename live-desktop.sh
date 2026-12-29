#!/bin/bash
# Only the disposable Desktop client. The host controls the race and sign-in.
set -eu
umask 077
ulimit -c 0
base=${1:?supply the prepared disposable trial directory}
[[ $base =~ ^/tmp/wt-live\.[[:alnum:]_]+(/[^/]+)*$ && $(realpath -e "$base") == "$base" ]]
repo="$base/fixture/project"
desk="$base/desk"
driver=$(realpath -e "$(dirname "$0")/desktop-driver.py")
browser=/var/lib/flatpak/app/com.google.Chrome/current/active/files/extra
test -x "$browser/chrome"
test -x "$base/policy/wtguard"
test ! -e "$desk/control/ready"
test ! -e "$desk/control/close"
cleanup(){
    if test -n "${xpid:-}"; then
        kill "$xpid" 2>/dev/null || true
        wait "$xpid" 2>/dev/null || true
    fi
}
trap cleanup EXIT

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
    --ro-bind "$desk/channel" /channel --bind "$desk/evidence" /evidence --ro-bind "$desk/control" /control \
    --bind "$desk/home" /home/richard --bind "$base/worktrees" /home/richard/.codex/worktrees \
    --ro-bind "$driver" /trial/driver.py --ro-bind "$browser" /opt/chrome \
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
printf '%s\n' '[Desktop Entry]' 'Type=Application' 'Name=Trial browser' 'Exec=/opt/chrome/chrome --no-first-run --no-default-browser-check %U' 'MimeType=x-scheme-handler/https;x-scheme-handler/http;text/html;' > "$HOME/.local/share/applications/trial-browser.desktop"
printf '%s\n' '[Default Applications]' 'x-scheme-handler/http=trial-browser.desktop' 'x-scheme-handler/https=trial-browser.desktop' 'text/html=trial-browser.desktop' 'x-scheme-handler/codex=chatgpt.desktop' > "$HOME/.config/mimeapps.list"
update-desktop-database "$HOME/.local/share/applications"
xdpyinfo >/dev/null
export BROWSER=/opt/chrome/chrome LIBGL_ALWAYS_SOFTWARE=1 __EGL_VENDOR_LIBRARY_FILENAMES=/usr/share/glvnd/egl_vendor.d/50_mesa.json
# Keep every original guard and stop immediately after the first submission.
export TRIAL_LIVE=1 ACCESSIBILITY_ENABLED=1
touch /evidence/events.jsonl
dbus-run-session -- /bin/bash -seu <<'APP'
metacity --sm-disable --no-composite >/dev/null 2>&1 &
/usr/bin/chatgpt --force-renderer-accessibility --disable-gpu "codex://new?path=%2Ffixture%2Fproject" >/dev/null 2>&1 </dev/null &
export TRIAL_APP_PID=$!
(
    until test -f /control/go; do sleep 0.3; done
    test ! -f /control/close
    exec python3 -IB /trial/driver.py
) > /evidence/driver.log 2>&1 &
visible=false
while kill -0 "$TRIAL_APP_PID" 2>/dev/null; do
    window=$(wmctrl -lxp 2>/dev/null | awk -v pid="$TRIAL_APP_PID" \
        '$3==pid && tolower($4) ~ /(^|[.])chatgpt$/ {print $1}')
    if [[ $window =~ ^0x[[:xdigit:]]+$ ]]; then
        if [[ $visible == false ]]; then
            echo "Test window is open."
            visible=true
        fi
        if test -f /control/close; then
            wmctrl -i -c "$window"
            break
        fi
    fi
    sleep 0.3
done
wait "$TRIAL_APP_PID"
APP
GUEST
