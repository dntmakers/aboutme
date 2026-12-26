import os, signal, subprocess, sys, time

name, ready, *command = sys.argv[1:]


def defaults():
    os.setsid()
    for item in (signal.SIGHUP, signal.SIGINT, signal.SIGTERM, signal.SIGPIPE):
        signal.signal(item, signal.SIG_DFL)


null = subprocess.DEVNULL
process = subprocess.Popen(command, preexec_fn=defaults, stdin=null, stdout=null, stderr=null)
stop_at = time.monotonic() + 60
while not os.path.exists(ready):
    if process.poll() is not None or time.monotonic() > stop_at:
        sys.exit(f"{command[0]} did not reach {ready}")
    time.sleep(0.05)
status = 0
for _ in range(7):
    # Bash drops a SIGINT that arrives while it waits for a child that then exits normally (bash jobs.c, wait_sigint_received).
    os.killpg(process.pid, getattr(signal, "SIG" + name))
    try:
        status = process.wait(3)
        break
    except subprocess.TimeoutExpired:
        pass
try:
    os.killpg(process.pid, signal.SIGKILL)
except ProcessLookupError:
    pass
sys.exit(0 if status != 0 else 1)
