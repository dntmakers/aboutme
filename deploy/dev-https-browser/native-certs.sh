#!/usr/bin/env bash
set -Eeuo pipefail
umask 077

# Writes the admission probe certificates into an empty directory and keeps no
# CA private key: probe-root.crt (imported), wrong-host and expired leaves it
# signed, and a wrong-root leaf from a root nobody imports.
[ "$#" -eq 1 ] && [ -d "$1" ] || {
  printf 'usage: native-certs.sh <empty-directory>\n' >&2
  exit 1
}
cd "$1"

cat >ca.cnf <<'CONFIG'
[req]
distinguished_name = name
prompt = no
[name]
CN = aboutme native probe
[root]
basicConstraints = critical,CA:TRUE
keyUsage = critical,keyCertSign
[ca]
default_ca = probe
[probe]
database = index.txt
new_certs_dir = .
serial = serial
default_md = sha256
policy = any
unique_subject = no
[any]
commonName = supplied
[localhost]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature
extendedKeyUsage = serverAuth
subjectAltName = DNS:localhost
[elsewhere]
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature
extendedKeyUsage = serverAuth
subjectAltName = DNS:wrong.invalid
CONFIG

new_key() {
  openssl ecparam -name prime256v1 -genkey -noout -out "$1" 2>/dev/null
}

new_root() {
  new_key "$1.key"
  openssl req -new -x509 -config ca.cnf -extensions root -key "$1.key" \
    -days 2 -subj "/CN=aboutme native $1" -out "$1.crt" 2>/dev/null
}

# new_leaf <name> <root> <extensions> <not-before> <not-after>
new_leaf() {
  new_key "$1.key"
  openssl req -new -config ca.cnf -key "$1.key" -subj "/CN=$1" -out "$1.csr" 2>/dev/null
  : >index.txt
  printf '%s\n' "$(openssl rand -hex 8)" >serial
  openssl ca -batch -config ca.cnf -cert "$2.crt" -keyfile "$2.key" \
    -startdate "$4" -enddate "$5" -extensions "$3" -notext \
    -in "$1.csr" -out "$1.crt" 2>/dev/null
}

now=$(python3 -I -c 'import datetime as d
t = d.datetime.now(d.timezone.utc)
for x in (t - d.timedelta(hours=1), t + d.timedelta(days=1)):
    print(x.strftime("%y%m%d%H%M%SZ"))')
mapfile -t window <<<"$now"

new_root probe-root
new_root other-root
new_leaf wrong-host probe-root elsewhere "${window[0]}" "${window[1]}"
new_leaf expired probe-root localhost 200101000000Z 200102000000Z
new_leaf wrong-root other-root localhost "${window[0]}" "${window[1]}"
rm -f -- probe-root.key other-root.key other-root.crt ca.cnf index.txt* serial* ./*.csr ./*.pem
