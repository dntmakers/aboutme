#!/usr/bin/env bash
set -Eeuo pipefail

# dev_https_browser_archive pack <source-dir> <archive|-> <name>...
# dev_https_browser_archive unpack <archive> <dest-dir> <sha256> <name>...
#
# pack writes a tar with sorted entries and fixed metadata and prints its
# SHA-256. unpack checks the digest and every entry before writing any file.
dev_https_browser_archive() {
  python3 -I - "$@" <<'PY'
import hashlib, io, os, stat, sys, tarfile

def fail(message):
    print("dev-https-browser-stage: " + message, file=sys.stderr)
    sys.exit(1)

def pack(source, archive, names):
    buffer = io.BytesIO()
    with tarfile.open(fileobj=buffer, mode="w", format=tarfile.USTAR_FORMAT) as tar:
        for name in sorted(set(names)):
            descriptor = os.open(os.path.join(source, name), os.O_RDONLY | os.O_NOFOLLOW)
            with os.fdopen(descriptor, "rb") as handle:
                if not stat.S_ISREG(os.fstat(handle.fileno()).st_mode):
                    fail("archive source is not a regular file")
                data = handle.read()
            entry = tarfile.TarInfo(name)
            entry.size, entry.mode, entry.mtime = len(data), 0o600, 0
            tar.addfile(entry, io.BytesIO(data))
    data = buffer.getvalue()
    if archive != "-":
        with open(archive, "wb") as handle:
            handle.write(data)
    print(hashlib.sha256(data).hexdigest())

def unpack(archive, destination, digest, names):
    with open(archive, "rb") as handle:
        data = handle.read()
    if hashlib.sha256(data).hexdigest() != digest:
        fail("archive digest differs")
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:") as tar:
        entries = tar.getmembers()
        if [entry.name for entry in entries] != sorted(set(names)):
            fail("archive entries differ from the source list")
        for entry in entries:
            if entry.type != tarfile.REGTYPE or (entry.mode, entry.mtime, entry.uid, entry.gid) != (0o600, 0, 0, 0):
                fail("archive entry is not a plain fixed file")
        for entry in entries:
            descriptor = os.open(os.path.join(destination, entry.name),
                                 os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
            with os.fdopen(descriptor, "wb") as handle:
                handle.write(tar.extractfile(entry).read())

command, first, second, *rest = sys.argv[1:]
try:
    if command == "pack":
        pack(first, second, rest)
    else:
        unpack(first, second, rest[0], rest[1:])
except (OSError, tarfile.TarError):
    fail("cannot " + command + " the source archive")
PY
}

dev_https_browser_archive_sha256() {
  local source=$1
  shift
  dev_https_browser_archive pack "$source" - "$@"
}

_stage_dev_https_browser_archive() {
  local context=$1 dest=$2 scratch=$3 path digest
  shift 3
  digest=$(dev_https_browser_archive pack "$context" "$scratch/sources.tar" "$@") || return 1
  mkdir "$scratch/sources" || return 1
  dev_https_browser_archive unpack "$scratch/sources.tar" "$scratch/sources" "$digest" "$@" || return 1
  chmod 0700 "$dest" || return 1
  for path in "$@"; do
    cp -- "$scratch/sources/$path" "$dest/$path" || return 1
    chmod 0600 "$dest/$path" || return 1
  done
}

# stage_dev_https_browser_specs <context-dir> <staging-dir>
#
# <staging-dir> must already exist (mktemp -d); this sets it to mode 0700
# and fills it with every spec-sources.txt entry at mode 0600, taken from one
# verified archive. The caller owns removing <staging-dir> on every exit.
stage_dev_https_browser_specs() {
  local context=$1 dest=$2 path scratch status=0
  local -a sources=()
  mapfile -t sources <"$context/spec-sources.txt" || return 1
  for path in "${sources[@]}"; do
    if [[ ! $path =~ ^[a-z0-9][a-z0-9.-]*\.(ts|mjs)$ ]]; then
      printf 'dev-https-browser-stage: spec source %s is not a plain .ts or .mjs basename\n' \
        "$path" >&2
      return 1
    fi
  done
  for path in "${sources[@]}"; do
    if [ ! -f "$context/$path" ] || [ -L "$context/$path" ]; then
      printf 'dev-https-browser-stage: spec source %s is missing or not a regular file\n' \
        "$path" >&2
      return 1
    fi
  done
  scratch=$(mktemp -d) || return 1
  _stage_dev_https_browser_archive "$context" "$dest" "$scratch" "${sources[@]}" || status=1
  rm -rf -- "$scratch"
  return "$status"
}
