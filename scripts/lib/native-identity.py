import hashlib
import json
import os
from pathlib import Path
import re
import stat
import subprocess
import sys
import time

PS_SECONDS = 30
root, directory, action, name, *arguments = sys.argv[1:]
base = Path(directory)
pidfile = base / f"{name}.pid"
identity = base / f"{name}.identity"

def read_private(path, bound):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd) as source:
        meta = os.fstat(source.fileno())
        if (not stat.S_ISREG(meta.st_mode) or meta.st_uid != os.getuid()
                or stat.S_IMODE(meta.st_mode) != 0o600 or meta.st_nlink != 1
                or meta.st_size > bound):
            raise ValueError("unsafe process record")
        return source.read(bound + 1)

try:
    if name not in ("caddy", "web", "server", "mail-capture"):
        raise ValueError("unknown service")
    if str(base.resolve()) != str(base):
        raise ValueError("linked state path")
    value = read_private(pidfile, 32).strip()
    if not value.isdecimal() or int(value) <= 1:
        raise ValueError("invalid PID")
    pid = int(value)
    if action == "pid":
        print(pid)
        sys.exit(0)
    if not arguments or pid != int(arguments[0]):
        raise ValueError("PID changed")
    token = arguments[1] if action == "write" else None
    record = None if action == "write" else json.loads(read_private(identity, 4096))
    if record is not None:
        token = record["token"]
    if not isinstance(token, str) or not re.fullmatch(r"[0-9a-f]{32}", token):
        raise ValueError("invalid launch token")
    output = subprocess.check_output(
        ["ps", "-ww", "-p", str(pid), "-o", "pgid=,uid=,lstart=,args="],
        text=True, timeout=PS_SECONDS, env={**os.environ, "LC_ALL": "C"})
    fields = output.strip().split(None, 7)
    if len(fields) != 8 or int(fields[0]) != pid or int(fields[1]) != os.getuid():
        raise ValueError("foreign process group or user")
    if pid == os.getpgrp() or os.getsid(pid) != pid:
        raise ValueError("foreign session")
    started = " ".join(fields[2:7])
    time.strptime(started, "%a %b %d %H:%M:%S %Y")
    # macOS framework builds re-execute Python.app and replace argv[0] (CPython Mac/Tools/pythonw.c).
    interpreter = subprocess.check_output(
        ["ps", "-ww", "-p", str(os.getpid()), "-o", "args="], text=True, timeout=PS_SECONDS).strip()
    suffix = f" -I -B {root}/scripts/lib/native-identity.py " + " ".join(sys.argv[1:])
    if not interpreter.endswith(suffix):
        raise ValueError("cannot inspect identity interpreter")
    prefix = f"{interpreter[:-len(suffix)]} -B {root}/scripts/lib/run-owned.py --owner {token} -- "
    if not fields[7].startswith(prefix):
        raise ValueError("foreign process command")
    current = dict(version=1, root=root, name=name, pid=pid, token=token,
                   started=started, command_sha256=hashlib.sha256(fields[7].encode()).hexdigest())
    if action == "write":
        fd = os.open(identity, os.O_WRONLY | os.O_CREAT | os.O_EXCL | os.O_NOFOLLOW, 0o600)
        with os.fdopen(fd, "w") as target:
            json.dump(current, target)
    elif action != "check" or record != current:
        raise ValueError("process identity changed")
except subprocess.TimeoutExpired as error:
    print(f"dev-native: tooling error, not an identity result: ps did not answer within {error.timeout:g} seconds",
          file=sys.stderr)
    sys.exit(2)
except (OSError, ValueError, KeyError, TypeError, subprocess.SubprocessError):
    sys.exit(1)
