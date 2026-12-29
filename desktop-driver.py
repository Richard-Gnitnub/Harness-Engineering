"""Supervised input for the disposable Linux fixture. No screen or account reads."""
import os
import subprocess
import time
from pathlib import Path

from Xlib import X, XK, display
from Xlib.ext import xtest

URL = "codex://new?path=%2Ffixture%2Fproject&mode=codex"
PROMPT = "Reply OK only. No tools or edits."
EVENTS = Path("/evidence/events.jsonl")


def require(ok, reason):
    if not ok:
        raise SystemExit("BLOCKED. " + reason)


def wait_for(path, timeout):
    until = time.monotonic() + timeout
    while not path.is_file():
        require(time.monotonic() < until, "Missing " + path.name)
        time.sleep(0.3)


def focused():
    window = screen.get_input_focus().focus
    require(hasattr(window, "get_wm_class"), "No focused window.")
    name = window.get_wm_class()
    pid = window.get_full_property(screen.intern_atom("_NET_WM_PID"), X.AnyPropertyType)
    require(name and name[-1].lower() == "chatgpt" and pid and pid.value[0] == app_pid,
            "Focus is outside the disposable app.")
    size = window.get_geometry()
    require((size.width, size.height) == (1024, 820), "Unexpected window size.")
    return window


def send(window, keys):
    for key in keys:
        require(focused() == window, "Window changed.")
        sym = {" ": "space", "/": "slash", ".": "period"}.get(key, key)
        code = screen.keysym_to_keycode(XK.string_to_keysym(sym))
        require(code, "Unknown key.")
        if key.isupper():
            xtest.fake_input(screen, X.KeyPress, shift)
        xtest.fake_input(screen, X.KeyPress, code)
        xtest.fake_input(screen, X.KeyRelease, code)
        if key.isupper():
            xtest.fake_input(screen, X.KeyRelease, shift)
        screen.sync()
        time.sleep(0.035)
    time.sleep(0.5)


def run(number):
    require(len(EVENTS.read_bytes().splitlines()) == number - 1, "Unexpected event count.")
    # Reopen the fixture by path. New Chat alone can forget the project.
    subprocess.run(["/usr/bin/chatgpt", URL], stdout=subprocess.DEVNULL,
                   stderr=subprocess.DEVNULL, timeout=15, check=True)
    time.sleep(2)
    window = focused()
    # The new profile starts local. The second chat remembers Worktree mode.
    if number == 1:
        send(window, "/worktree")
        send(window, ["Return"])
        time.sleep(1)
    send(window, PROMPT)
    require(len(EVENTS.read_bytes().splitlines()) == number - 1, "Unexpected event before submit.")
    send(window, ["Return"])
    print("Submitted", number, flush=True)


def live_once():
    # Richard has selected the disposable project and focused its empty composer.
    # Never send Return on an unverified menu or type into an arbitrary field.
    import pyatspi as at
    window = focused()

    def state():
        result = set()
        def visit(node):
            role = node.getRole()
            flags = node.getState()
            if role == at.ROLE_PASSWORD_TEXT:
                return
            if flags.contains(at.STATE_EDITABLE) and flags.contains(at.STATE_FOCUSED):
                result.add("editor")
            if role in (at.ROLE_STATIC, at.ROLE_LABEL, at.ROLE_LIST_ITEM, at.ROLE_PUSH_BUTTON, at.ROLE_MENU_ITEM):
                label = (node.name or "").lower()
                for text in ("turn worktree mode on", "turn worktree mode off"):
                    if text in label:
                        result.add(text)
            for child in node:
                if child:
                    visit(child)
        for app in at.Registry.getDesktop(0):
            if app and app.get_process_id() == app_pid:
                visit(app)
        return result

    require("editor" in state(), "Composer focus unconfirmed. No typing.")
    send(window, "/wo")
    choices = state()
    if "turn worktree mode on" in choices and "turn worktree mode off" not in choices:
        send(window, ["Return"])
        time.sleep(1)
        send(window, "/wo")
        choices = state()
    require("turn worktree mode off" in choices and "turn worktree mode on" not in choices,
            "Worktree mode unconfirmed. No submission.")
    send(window, ["Escape"])
    send(window, ["BackSpace"]*3)
    require("editor" in state(), "Composer lost focus.")
    send(window, PROMPT)
    require("editor" in state(), "Composer lost focus.")
    send(window, ["Return"])
    print("Submitted once after Worktree confirmation.",flush=True)


if __name__ == "__main__":
    require(os.getenv("DISPLAY") == ":97" and os.getenv("XAUTHORITY") == "/run/trial-authority"
            and Path.cwd() == Path("/fixture/project") and Path("/control/ready").is_file()
            and EVENTS.is_file(), "Outside supervised fixture.")
    app_pid = int(os.environ["TRIAL_APP_PID"])
    screen = display.Display(":97")
    shift = screen.keysym_to_keycode(XK.string_to_keysym("Shift_L"))
    if os.getenv("TRIAL_LIVE") == "1":
        live_once()
        raise SystemExit(0)
    run(1)
    wait_for(Path("/tmp/third-ready"), 60)
    wait_for(Path("/control/second"), 600)
    run(2)
