#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
host=$root/deploy/vn/host
fail() { printf 'deploy status: %s\n' "$*" >&2; exit 1; }

mount=/var/lib/aboutme/deploy-status:/srv/deploy-status:ro
for unit in aboutme-caddy aboutme-maintenance; do
  [[ $(grep -c -x -F -- "Volume=$mount" "$host/quadlet/$unit.container.in") == 1 ]] ||
    fail "$unit does not mount the public status directory read-only"
done
users=$(cd "$host/quadlet" && grep -l -F -- deploy-status ./* | sort | tr '\n' ' ')
[[ $users == './aboutme-caddy.container.in ./aboutme-maintenance.container.in ' ]] ||
  fail "unexpected units reach the public status directory: $users"
if grep -E '^(Volume|Mount)=(/|/srv|/srv/data|/srv/data/deployments[^:]*|/var/lib|/var/lib/aboutme):' \
  "$host"/quadlet/*.container.in; then
  fail 'a container mounts the deployment journal directory or one of its parents'
fi
grep -q -x -F 'd /var/lib/aboutme/deploy-status 0755 root root -' "$host/etc/tmpfiles.d/aboutme.conf" ||
  fail 'the public status directory is not created root-owned with mode 0755'

installer=$host/install.sh
created=$(grep -n -m1 '^systemd-tmpfiles --create' "$installer" | cut -d: -f1)
templates=$(grep -n -m1 'install -d -m 0755 "\$lib/quadlet"' "$installer" | cut -d: -f1)
[[ -n $created && -n $templates ]] || fail 'installer steps not found'
((created < templates)) || fail 'installer ships the mounting templates before it creates the directory'
echo 'deploy status tests passed'
