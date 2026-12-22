"""On-host CD for one Compose app. Run from its directory, outside the container."""

import fcntl
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time
from urllib.request import Request, urlopen

REPO = "ahajerry/tj-phyExpReport"
IMAGE = "ghcr.io/" + REPO.lower()
REVISION = "org.opencontainers.image.revision"
MARKER = "/tmp/reportd-drain"
BOOTSTRAP = "3c9bc97305fa1e04bd5e5847b21e2385a43ea98c"
PAUSE = Path("cd.pause")
PENDING = Path("cd.pending")


def docker(*args, timeout=45, env=None):
    return subprocess.check_output(["docker", *args], timeout=timeout, env=env, text=True).strip()


def api(path):
    req = Request(f"https://api.github.com/repos/{REPO}/{path}",
                  headers={"User-Agent": "phyexp-pull", "Cache-Control": "no-cache"})
    with urlopen(req, timeout=12) as response:
        return json.load(response)


def head():
    # The REST response for commits/main can lag behind a recent push.
    line = subprocess.check_output(
        ["git", "ls-remote", "--exit-code", f"https://github.com/{REPO}.git", "refs/heads/main"],
        timeout=20, text=True, env=dict(os.environ, GIT_TERMINAL_PROMPT="0"))
    sha = line.split()[0]
    if not re.fullmatch("[0-9a-f]{40}", sha):
        raise RuntimeError("invalid main revision")
    data = api(f"commits/{sha}")
    if data["sha"] != sha or not data["commit"]["verification"]["verified"]:
        raise RuntimeError("main is not verified")
    return sha


def candidate(sha, run_id=None):
    runs = api(f"actions/workflows/cd.yml/runs?branch=main&event=push&head_sha={sha}&per_page=1")
    if not runs["workflow_runs"]:
        return None
    run = runs["workflow_runs"][0]
    if (run_id is not None and run["id"] != run_id) or (
            run["conclusion"] != "success" or run["head_sha"] != sha or
            run["event"] != "push" or run["head_branch"] != "main"):
        return None
    jobs = api(f"actions/runs/{run['id']}/jobs")
    digests = [j["name"].split()[1] for j in jobs["jobs"] if j["conclusion"] == "success"
               and re.fullmatch(r"deploy sha256:[0-9a-f]{64}", j["name"])]
    if len(digests) != 1:
        raise RuntimeError("expected one deployment digest")
    return IMAGE + "@" + digests[0]


def inspect(obj, fmt):
    return docker("inspect", "-f", fmt, obj)


def revision(obj):
    return inspect(obj, '{{index .Config.Labels "' + REVISION + '"}}')


def current():
    container = docker("compose", "ps", "-q", "app")
    if not re.fullmatch("[a-f0-9]{64}", container):
        raise RuntimeError("expected one running Compose app")
    return container


def base(container):
    address = docker("port", container, "8000/tcp")
    if not re.fullmatch(r"127\.0\.0\.1:[0-9]+", address):
        raise RuntimeError("expected a loopback binding")
    return "http://" + address


def probe(url):
    with urlopen(url + "/api/health", timeout=4) as response:
        if json.load(response)["service"] != "report-generator":
            raise RuntimeError("unexpected service")
        return response.headers.get("X-Report-Drain")


def healthy(container, expected):
    url = base(container)
    for _ in range(30):
        try:
            if probe(url) == expected:
                with urlopen(url + "/about", timeout=4) as page:
                    asset = re.search(rb'src="(/assets/index-[\w-]+\.js)"', page.read())
                if asset:
                    with urlopen(url + asset[1].decode(), timeout=4) as js:
                        if "javascript" in js.headers.get_content_type() and js.read(1):
                            return
        except OSError:
            pass
        time.sleep(1)
    raise RuntimeError("health or frontend check failed")


def preflight(ref, sha):
    docker("pull", ref, timeout=600)
    if revision(ref) != sha:
        raise RuntimeError("unexpected image revision")
    test = docker("run", "-d", "--rm", "--pull=never", "--cap-drop=ALL",
                  "--security-opt=no-new-privileges", "--memory=512m",
                  "--tmpfs", "/data:uid=10001,gid=10001,mode=0700,size=64m",
                  "-p", "127.0.0.1::8000", ref)
    try:
        healthy(test, "open")
    finally:
        docker("stop", "-t", "5", test)


def queue_empty(url):
    # No cookie: the response contains only a new session, plus the global count.
    with urlopen(url + "/api/reports/session", timeout=5) as response:
        return json.load(response)["queueAheadIfSubmitted"] == 0


def drain(container, bootstrap):
    url = base(container)
    if bootstrap:
        # The first release has no gate. Only switch during a quiet window.
        for _ in range(15):
            if not queue_empty(url):
                raise RuntimeError("legacy queue is busy")
            time.sleep(2)
        if not queue_empty(url):
            raise RuntimeError("legacy queue changed")
        return
    deadline = time.monotonic() + 600
    while time.monotonic() < deadline:
        docker("exec", container, "touch", MARKER)
        if probe(url) == "ready" and queue_empty(url):
            return
        time.sleep(3)
    raise RuntimeError("drain timed out")


def persist(path, value):
    with tempfile.NamedTemporaryFile("w", dir=".", delete=False) as file:
        file.write(value)
    os.replace(file.name, path)


def switch(ref, expected):
    docker("compose", "up", "-d", "--no-build", "--pull", "never", "--no-deps",
           "app", timeout=100, env=dict(os.environ, REPORT_IMAGE=ref))
    live = current()
    if inspect(live, "{{.Image}}") != inspect(ref, "{{.Id}}"):
        raise RuntimeError("Compose did not select the requested image")
    healthy(live, expected)
    env = Path(".env")
    lines = [line for line in env.read_text().splitlines() if not line.startswith("REPORT_IMAGE=")]
    persist(env, "\n".join([*lines, "REPORT_IMAGE=" + ref, ""]))


def recover():
    old = json.loads(PENDING.read_text())
    PAUSE.touch()
    print("Restoring previous image. Automatic deployments paused.", flush=True)
    if old["state"] == "open":
        reopen(old["container"])
    switch(old["ref"], old["state"])
    PENDING.unlink()


def reopen(container):
    subprocess.run(["docker", "exec", container, "rm", "-f", MARKER],
                   stderr=subprocess.DEVNULL, timeout=10, check=False)


def notification(command):
    match = re.fullmatch(r"deploy ([a-f0-9]{40}) ([1-9][0-9]{0,18})", command)
    if not match:
        raise ValueError("expected deploy <commit> <publish-run-id>")
    return match[1], int(match[2])


def deploy(expected=None, run_id=None):
    if PENDING.exists():
        if expected:
            raise RuntimeError("interrupted switch: run pull.py locally to recover")
        recover()
        return
    if PAUSE.exists():
        raise RuntimeError("deployment paused by operator")
    sha = head()
    if expected and expected != sha:
        print("Superseded by a newer main commit; skipped")
        return
    old = current()
    prior = revision(old)
    if prior == sha:
        healthy(old, "open")
        print(f"Already healthy at {sha}")
        return
    ref = candidate(sha, run_id)
    if not ref:
        raise RuntimeError("no matching successful publication on main")
    if api(f"compare/{prior}...{sha}?per_page=1")["status"] != "ahead":
        raise RuntimeError("refusing a non-fast-forward deployment")
    old_ref = inspect(old, "{{.Config.Image}}")
    if inspect(old, "{{.Image}}") != inspect(old_ref, "{{.Id}}"):
        raise RuntimeError("previous image is not pinned locally")
    print(f"Checking {sha} {ref}", flush=True)
    preflight(ref, sha)
    bootstrap = prior == BOOTSTRAP
    if probe(base(old)) != (None if bootstrap else "open"):
        raise RuntimeError("unexpected drain state")
    try:
        drain(old, bootstrap)
        if PAUSE.exists() or current() != old:
            raise RuntimeError("operator paused or replaced the service")
        if head() != sha:
            print("Superseded during drain; skipped")
            return
        if not bootstrap and probe(base(old)) != "ready":
            raise RuntimeError("drain lease expired")
        if not queue_empty(base(old)):
            raise RuntimeError("queue changed during drain")
        persist(PENDING, json.dumps({"ref": old_ref, "container": old,
                                     "state": None if bootstrap else "open"}))
        try:
            switch(ref, "open")
            PENDING.replace("cd.previous")
        except Exception:
            recover()
            raise
        print(f"Deployed {sha}", flush=True)
    finally:
        if not bootstrap:
            reopen(old)


if __name__ == "__main__":
    os.umask(0o077)
    if sys.argv[1:] == ["--notify"]:
        args = notification(os.environ.get("SSH_ORIGINAL_COMMAND", ""))
    elif len(sys.argv) == 1:
        args = ()
    else:
        sys.exit("usage: pull.py [--notify]")
    with open("cd.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        deploy(*args)
