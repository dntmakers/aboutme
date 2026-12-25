#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
# shellcheck source=../host/crowdsec-db.sh
source "$root/deploy/vn/host/crowdsec-db.sh"

crowdsec_db_admin() {
  local count
  [[ $1 == postgres ]] || return 1
  cat >>"$work/queries"
  printf 'poll\n' >>"$work/polls"
  [[ -s $work/counts ]] || return 1
  count=$(head -n1 "$work/counts")
  if (($(wc -l <"$work/counts") > 1)); then sed -i.bak 1d "$work/counts"; fi
  [[ $count != fail ]] || return 1
  printf '%s\n' "$count"
}
answers() {
  : >"$work/queries"
  : >"$work/polls"
  printf '%s\n' "$@" >"$work/counts"
}
polls() { grep -c poll "$work/polls"; }

answers 0
crowdsec_db_unused
(($(polls) == 1))
grep -qF "FROM pg_stat_activity WHERE datname = 'crowdsec' AND backend_type IS DISTINCT FROM 'autovacuum worker';" \
  "$work/queries"
! grep -qiE 'pg_(terminate|cancel)_backend' "$work/queries"
printf 'PASS unused-database-admitted\n'

answers 2 1 0
crowdsec_db_unused
(($(polls) == 3))
printf 'PASS departing-backend-admitted\n'

answers 1
started=$SECONDS
if crowdsec_db_unused; then exit 1; fi
((SECONDS - started >= 4 && SECONDS - started <= 10))
(($(polls) > 1))
printf 'PASS held-connection-refused-at-bound\n'

answers fail
if crowdsec_db_unused; then exit 1; fi
(($(polls) == 1))
printf 'PASS failed-query-refused\n'

for answer in '' 'ERROR: unavailable' -1; do
  answers "$answer"
  if crowdsec_db_unused; then exit 1; fi
  (($(polls) == 1))
done
printf 'PASS non-number-answer-refused-at-once\n'

mapfile -t named < <(grep -oE 'provision_check=[a-z-]+' "$root/deploy/vn/host/crowdsec-provision.sh" |
  cut -d= -f2 | LC_ALL=C sort -u)
for script in deploy/vn/host/crowdsec-migrate.sh deploy/vn/tests/crowdsec-integration-test.sh; do
  list=$(sed -nE "s/^(migrate_)?provision_checks='([a-z|-]+)'$/\2/p" "$root/$script")
  [[ $(tr '|' '\n' <<<"$list" | LC_ALL=C sort) == "$(printf '%s\n' "${named[@]}")" ]]
done
printf 'PASS refusal-check-lists-match-provisioner\n'
