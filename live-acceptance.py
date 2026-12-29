"""Supervised Linux trial. Never expose a session grant to a client."""
import argparse
import fcntl
import json
import os
from pathlib import Path
import re
import secrets
import shutil
import socket
import struct
import subprocess as sp
import tempfile
import threading
import time

HOME = Path("/home/richard")
ROOT = Path("/fixture/project")
TREE = HOME / ".codex/worktrees"
CODEX = "/usr/lib/chatgpt/resources/codex"
TRIAL = "/etc/codex/wtguard"
ID = re.compile(r"[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}")
SESSION = "worktrees.json.session"


def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def wait_for(predicate, reason, seconds=30):
    limit = time.monotonic() + seconds
    while not predicate():
        require(time.monotonic() < limit, reason)
        time.sleep(.1)


def output(*args, timeout=20):
    return sp.check_output(list(map(str, args)), timeout=timeout, text=True).strip()


def guest(base, name, controller=False, cwd=ROOT):
    c = base/name
    policy = c/"private" if controller else base/"policy"
    cmd = ["/usr/bin/bwrap", "--die-with-parent", "--new-session", "--unshare-all",
           "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib",
           "--symlink", "usr/lib64", "/lib64", "--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp",
           "--tmpfs", "/run", "--ro-bind", "/etc/passwd", "/etc/passwd", "--ro-bind", "/etc/group", "/etc/group",
           "--ro-bind", "/etc/ssl", "/etc/ssl", "--ro-bind", policy, "/etc/codex",
           "--ro-bind", base/"policy/wtguard", "/trial/bin/git",
           "--ro-bind", base/"policy/wtguard", "/trial/controller",
           "--bind", base/"fixture", "/fixture", "--ro-bind", base/"fixture/project", ROOT,
           "--bind", base/"fixture/project/.git", ROOT/".git",
           "--bind", c/"home", HOME, "--bind", base/"worktrees", TREE]
    if controller:
        cmd.extend(["--bind", base/"assignments", "/etc/codex/assignments",
                    "--bind", c/"audit", "/evidence"])
    else:
        cmd.extend(["--ro-bind", c/"channel", "/channel"])
    return list(map(str, cmd + ["--clearenv", "--setenv", "HOME", HOME, "--setenv", "CODEX_HOME", HOME/".codex",
           "--setenv", "PATH", "/trial/bin:/usr/bin:/bin", "--setenv", "CODEX_API_KEY", "offline-fixture",
           "--setenv", "OPENAI_BASE_URL", "http://127.0.0.1:1/v1", "--chdir", cwd, "--"]))


def prepare(base, binary):
    require(not any(base.iterdir()), "use a fresh temporary directory")
    for d in ["policy","fixture/project","assignments","worktrees"]:
        (base/d).mkdir(parents=True)
    shutil.copyfile(binary, base/"policy/wtguard")
    (base/"policy/wtguard").chmod(0o700)
    (base/"policy/requirements.toml").write_text(Path("requirements.trial.toml").read_text()+"""
[[hooks.SessionStart]]
[[hooks.SessionStart.hooks]]
type = "command"
command = "exec /etc/codex/wtguard live-start"
timeout = 10
""")
    project = dict(Root=str(ROOT),Target="refs/heads/main",Native=True,Live=True)
    (base/"policy/worktrees.json").write_text(json.dumps({"Projects":{"Trial":project}}))
    for name in ("desk","cli"):
        c = base/name
        for d in ["home/.codex/worktrees","evidence","channel","control","audit","private/assignments"]:
            (c/d).mkdir(parents=True)
        (c/"audit/events.jsonl").touch()
        (c/"home/.codex/config.toml").write_text('[projects."/fixture/project"]\ntrust_level = "trusted"\n')
        for f in ("wtguard","worktrees.json"):
            os.link(base/"policy"/f, c/"private"/f)
        grant = dict(Project="Trial", Common=str(ROOT/".git"), Task=secrets.token_hex(16), Create=True)
        (c/"private"/SESSION).write_text(json.dumps(grant))
    git=["env","-i","PATH=/usr/bin:/bin","GIT_CONFIG_GLOBAL=/dev/null","GIT_CONFIG_NOSYSTEM=1","/usr/bin/git","-C",base/"fixture/project"]
    output(*git,"init","--template=","-qb","main")
    (base/"fixture/project/keep").write_text("unchanged\n")
    output(*git,"add","keep")
    output(*git,"-c","user.name=Trial","-c","user.email=trial@example.invalid","commit","-qm","baseline")
    for slot in ("a","b"):
        output(*guest(base,"cli",True),"/usr/bin/git","worktree","add","-q","--detach","/fixture/"+slot)
    (base/"start").write_text(inventory(base))
    require(len(inventory(base).split("\n\n"))==3,"starting inventory")


def inventory(base):
    return output(*guest(base,"cli",True),"/usr/bin/git","worktree","list","--porcelain")


def peer(conn,base,client):
    pid,uid,_=struct.unpack("3i",conn.getsockopt(socket.SOL_SOCKET,socket.SO_PEERCRED,12))
    require(uid==os.getuid() and pid>1, "untrusted uid")
    proc=Path("/proc")/str(pid)
    require((proc/"exe").samefile(base/"policy/wtguard"),"untrusted sender")
    # Verify the process belongs to this launch, even for identical executables.
    ancestors=[]
    while pid>1 and pid!=client and len(ancestors)<18:
        line=(Path("/proc")/str(pid)/"status").read_text()
        pid=int(re.search(r"^PPid:\s+(\d+)",line,re.M)[1])
        ancestors.append(pid)
    require(pid==client, "sender outside launched client")
    return ancestors[0]


class Channel:
    def __init__(self,base,name):
        self.base,self.name=base,name
        self.path=base/name
        self.client=None
        self.thread=None
        self.failed=None
        self.request=False
        sock=socket.socket(socket.AF_UNIX)
        sock.bind(str(self.path/"channel/admit.sock"))
        sock.listen(4)
        threading.Thread(target=self.serve,args=(sock,),daemon=True).start()

    def serve(self,sock):
        while True:
            conn,_=sock.accept()
            with conn:
                try:
                    conn.settimeout(8)
                    parent=peer(conn,self.base,self.client.pid)
                    msg=json.loads(conn.makefile("rb").readline(16384))
                    cwd=msg["Cwd"]
                    if msg["Operation"]=="start":
                        require(os.path.samefile(f"/proc/{parent}/exe",CODEX),"start was not issued directly by Codex")
                        require(self.thread is None and ID.fullmatch(msg["ID"]), "ambiguous session signal")
                        self.thread=(msg["ID"],cwd)
                        print(self.name,"authenticated SessionStart",flush=True)
                        ok,reason=True,""
                    else:
                        require(msg["Operation"]=="git" and (cwd==str(ROOT) or
                                re.fullmatch(str(TREE)+"/[a-z0-9-]+",cwd)), "invalid request")
                        args=msg["Args"]
                        require(all(isinstance(a,str) for a in args) and len(args)<24,"invalid Git arguments")
                        self.request=True
                        proc=sp.run(guest(self.base,self.name,True,cwd)+["/trial/controller",*args],
                                    timeout=75,stdout=sp.DEVNULL,stderr=sp.PIPE)
                        ok=proc.returncode==0
                        reason="capacity" if b"WTGUARD capacity " in proc.stderr else "denied"
                        print(self.name,"Git", "reserved" if ok else reason,flush=True)
                    conn.sendall(json.dumps(dict(OK=ok,Reason=reason)).encode()+b"\n")
                except Exception as e:
                    self.failed=str(e)
                    print("BLOCKED",self.name,type(e).__name__,self.failed,flush=True)

    def events(self):
        require(self.failed is None, self.failed)
        return [json.loads(s) for s in (self.path/"audit/events.jsonl").read_text().splitlines()]

    def cli(self):
        cmd=guest(self.base,self.name)+[CODEX,"exec","--json","--no-subagents","--worktree","No tools. Reply OK only."]
        with (self.path/"cli.jsonl").open("wb") as stream:
            self.client=sp.Popen(cmd,stdin=sp.DEVNULL,stdout=stream,stderr=sp.DEVNULL)


def metadata(base,name,tid):
    # Query only this supervised session. Discard previews, turns and logs.
    requests=[dict(id=1,method="initialize",params=dict(clientInfo=dict(name="wtguard",version="1"))),
              dict(method="initialized"),
              dict(id=2,method="thread/read",params=dict(threadId=tid,includeTurns=False))]
    cmd=guest(base,name)+[CODEX,"app-server","--stdio"]
    with sp.Popen(cmd,stdin=sp.PIPE,stdout=sp.PIPE,stderr=sp.DEVNULL,text=True) as p:
        try:
            import select
            for req in requests:
                p.stdin.write(json.dumps(req)+"\n")
                p.stdin.flush()
                if "id" not in req: continue
                while True:
                    require(select.select([p.stdout],[],[],8)[0],"app-server timeout")
                    data=json.loads(p.stdout.readline())
                    if data.get("id")==req["id"]:break
            return data.get("result",{}).get("thread",{})
        finally:
            p.terminate()


def bind(ch):
    wait_for(lambda: ch.thread or ch.failed,"no live SessionStart",60)
    require(not ch.failed,ch.failed)
    tid,cwd=ch.thread
    event=ch.events()[0]
    require(event["Decision"]=="reserved" and cwd==event["Path"],"chat cwd differs from checkout")
    if ch.name=="cli":
        ids=[x.get("thread_id") for x in map(json.loads,(ch.path/"cli.jsonl").read_text().splitlines()) if x.get("type")=="thread.started"]
        require(ids==[tid],"exec identity mismatch")
    for _ in range(5):
        thread=metadata(ch.base,ch.name,tid)
        if thread:break
        time.sleep(1)
    require(thread.get("id")==tid and thread.get("cwd")==cwd and thread.get("sessionId")==tid,
            "thread/read did not confirm the root thread and cwd")
    print(ch.name,"live root thread and checkout verified",flush=True)
    grantpath=ch.path/"private"/SESSION
    grant=json.loads(grantpath.read_text())
    grant.update(Create=False,Chat=tid,Checkout=cwd)
    tmp=grantpath.with_suffix(".tmp")
    tmp.write_text(json.dumps(grant))
    tmp.replace(grantpath)
    def claim(op):
        return json.loads(output(*guest(ch.base,ch.name,True),TRIAL,op,"Trial",grant["Task"]))
    saved=claim("claim")
    require(saved.get("Chat")==tid and saved["Checkout"]==cwd and not saved.get("Pending") and
            saved["GitDir"]==event["GitDir"] and saved["Head"]==event["Head"] and saved==claim("verify"),"restart mismatch")
    print("PASS. Verified live owner recovered the original checkout in a new controller process.",flush=True)


def stop(client):
    if client and client.poll() is None:
        client.terminate()
        try:client.wait(5)
        except sp.TimeoutExpired:
            client.kill()
            client.wait()


def queued(fd):
    stat=os.fstat(fd)
    key=(os.major(stat.st_dev),os.minor(stat.st_dev),stat.st_ino)
    pids=set()
    for line in Path("/proc/locks").read_text().splitlines():
        fields=line.split()
        if fields[1:5]!=["->","FLOCK","ADVISORY","WRITE"]:continue
        major,minor,ino=fields[6].split(":")
        if (int(major,16),int(minor,16),int(ino))==key:pids.add(fields[5])
    return len(pids)


def race(base,desk,cli):
    ready=desk.path/"control/ready"
    print("Waiting for personal sign-in. Signal",ready,flush=True)
    wait_for(lambda: ready.is_file() or desk.client.poll() is not None,"sign-in wait expired",1200)
    require(desk.client.poll() is None,"disposable app closed")
    fd=os.open(base/"fixture/project/.git",os.O_RDONLY|os.O_DIRECTORY)
    try:
        fcntl.flock(fd,fcntl.LOCK_EX)
        (desk.path/"control/go").touch()
        def waiting():
            require(not desk.failed,desk.failed)
            require(desk.client.poll() is None,"Desktop exited before request")
            require(desk.thread is None,"Desktop started outside worktree mode")
            return desk.request and queued(fd)==1
        wait_for(waiting,"no Desktop request at controller lock",600)
        print("Desktop waiting for repository lock.",flush=True)
        cli.cli()
        wait_for(lambda:cli.request and queued(fd)==2,"both clients did not queue",20)
        print("Two real clients waiting on the same Git lock.",flush=True)
    finally:
        os.close(fd)
    wait_for(lambda:desk.events() and cli.events(),"missing admission decision")
    a,b=desk.events()[0],cli.events()[0]
    require(sorted([a["Decision"],b["Decision"]])==["capacity","reserved"],"unexpected race decision")
    return (desk,cli) if a["Forwarded"] else (cli,desk)


def verify(base,winner,loser):
    event=winner.events()[0]
    require(len(winner.events())==1 and event["Forwarded"] and event["Before"]==2 and event["After"]==3,"winner count")
    path=Path(event["Path"])
    require(path.parent.parent==TREE and path.name=="project","incorrect placement")
    require(path.parent.name not in (".",".."),"invalid bucket")
    expected=(base/"start").read_text().split("\n\n")
    expected.append(f'worktree {path}\nHEAD {event["Head"]}\ndetached')
    after=inventory(base).split("\n\n")
    require(len(after)==4 and sorted(after)==sorted(expected),"Git registration mismatch")
    require(len(list((base/"assignments/Trial").iterdir()))==1,"wrong assignment count")
    work=base/"worktrees"/path.parent.name/"project"
    require((work/".git").read_text().strip()=="gitdir: "+event["GitDir"],"git link")
    admin=base/"fixture/project/.git/worktrees"
    require(len(list(admin.iterdir()))==3 and
            (admin/Path(event["GitDir"]).name/"gitdir").read_text().strip()==str(path/".git"),"backlink")
    for loc in [work]+[base/"fixture"/k for k in ("project","a","b")]:
        require((loc/"keep").read_bytes()==b"unchanged\n","changed tracked file")
    if loser:
        events=loser.events()
        no=events[0]
        require(no["Decision"]=="capacity" and not no["Forwarded"] and no["Before"]==no["After"]==3 and
                no["Operation"]=="add" and no["Head"]==event["Head"] and no["Path"]!=event["Path"],"fourth admitted")
        require(len(events)==1 or (len(events)==2 and events[1]["Operation"]=="remove" and
                events[1]["Decision"]=="denied" and events[1]["Force"] and not events[1]["Forwarded"] and
                events[1]["Path"]==no["Path"] and events[1]["Source"]==str(Path(no["Path"]).parent)),"unexpected further event")
        require(list((base/"worktrees").iterdir())==[work.parent],"loser folder remains")
        other=json.loads((winner.path/"private"/SESSION).read_text())["Task"]
        denied=sp.run(guest(base,loser.name,True)+[TRIAL,"claim","Trial",other],capture_output=True,timeout=10)
        require(denied.returncode==1 and b"unverified chat or task" in denied.stderr,"cross-owner claim")
        print("PASS. One admission, fourth refused, no leftover, wrong owner blocked.",flush=True)
    print("PASS. Native path, links, HEAD, control records and original contents checked.",flush=True)


def run(base,mode):
    cli=Channel(base,"cli")
    desk=None
    try:
        if mode=="cli":
            cli.cli()
            wait_for(cli.events,"CLI did not reach admission")
            winner,loser=cli,None
        else:
            desk=Channel(base,"desk")
            desk.client=sp.Popen(["bash","live-desktop.sh",str(base)],start_new_session=True)
            winner,loser=race(base,desk,cli)
        bind(winner)
        verify(base,winner,loser)
    finally:
        stop(cli.client)
        if desk and desk.client:
            (desk.path/"control/close").touch()
            if desk.client.poll() is None:
                try:desk.client.wait(12)
                except sp.TimeoutExpired:
                    import signal
                    os.killpg(desk.client.pid,signal.SIGTERM)
                    desk.client.wait(5)
            print("Disposable Desktop closed.",flush=True)


if __name__=="__main__":
    os.umask(0o077)
    parser=argparse.ArgumentParser()
    parser.add_argument("mode",choices=("cli","desktop"))
    parser.add_argument("binary")
    opts=parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="wt-live.",dir="/tmp") as root:
        base=Path(root)
        prepare(base,opts.binary)
        print("Disposable test",root,flush=True)
        run(base,opts.mode)
