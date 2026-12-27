#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C
umask 022
root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)
fail() {
  echo "pull-fence-test: $*" >&2
  exit 1
}

if [[ $(uname -s) != Linux || $(id -u) != 0 ]]; then
  echo "pull-fence-test: skipped, it needs root on Linux"
  exit 0
fi
if [[ ${1-} != --isolated ]]; then
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  if [[ -n ${1-} ]]; then
    install -m 0755 "$1" "$work/aboutme-deploy"
  else
    (cd "$root" && go build -o "$work/aboutme-deploy" ./deploy/vn/pull/cmd/aboutme-deploy)
  fi
  unshare --mount --propagation private \
    bash "$root/deploy/vn/tests/pull-fence-test.sh" --isolated "$work"
  exit
fi

work=$2
: >"$work/fence.err"
report() {
  local status=$?
  if ((status != 0)); then
    echo 'pull-fence-test: fence.sh wrote:' >&2
    cat "$work/fence.err" >&2
  fi
}
trap report EXIT
state=/var/lib/aboutme
data=/srv/data
program=/opt/aboutme/deploy/current/aboutme-deploy
mount -t tmpfs -o mode=0755 tmpfs /srv
mount -t tmpfs -o mode=0755 tmpfs /var/lib
mount -t tmpfs -o mode=0755 tmpfs /opt
mkdir "$data" "$state" "$work/fence" "$work/volume"
mount -t tmpfs -o mode=0755 tmpfs "$work/volume"
mount --bind "$work/volume" "$data"
install -d -m 0755 "$data/aboutme"
mount --bind "$data/aboutme" "$state"
mount --bind "$state" "$work/fence"
install -d -m 0755 "$state/deploy-status" "${program%/*}"
install -m 0755 "$work/aboutme-deploy" "$program"

install -d -m 0700 "$data/host-operations"
install -m 0600 /dev/null "$data/host-operations/.bundle.lock"
printf 'aboutme_assert_operation_release() { :; }\n' >"$work/safety.sh"
export FENCE_DIR=$work/fence FENCE_SAFETY_LIB=$work/safety.sh
file=$state/fence.json
lock=$state/fence.lock
status=$state/deploy-status/deploy-status.json
tracked=$(sed -n 's/^floor_tag=//p' "$root/deploy/vn/scripts/fence.sh")
enrolled='{"ok":true,"result":{"enrolled":true},"schema":1}'
absent='{"ok":true,"result":{"enrolled":false},"schema":1}'
unsafe='{"error":"unsafe_state","ok":false,"schema":1}'

fence() { bash "$root/deploy/vn/scripts/fence.sh" "$@" 2>>"$work/fence.err"; }
expect_reply() {
  local want=$1 got
  shift
  got=$("$program" "$@" </dev/null) || true
  [[ $got == "$want" ]] || fail "'$*' answered $got, want $want"
}
expect() { jq -e "$1" "$file" >/dev/null || fail "$2: $(jq -c . "$file")"; }
revision() { jq .delivery.expectation.revision "$file"; }
locked_edit() {
  flock -x "$lock" bash -c 'jq "$1" "$2" >"$2.edit" && mv -f "$2.edit" "$2"' _ "$1" "$file"
}
expect_status() {
  local hash
  hash=sha256:$(jq -cjS .delivery.expectation "$file" | sha256sum | cut -d' ' -f1)
  jq -e --arg hash "$hash" --slurpfile fence "$file" \
    '.expected_state == $hash and .expectation == $fence[0].delivery.expectation' "$status" >/dev/null ||
    fail "$1: public status differs from the fence"
}
expect_same_floor() {
  expect ".minimum_tag == \"$1\" and .delivery.expectation.installed.minimum_tag == \"$1\"" "$2"
}
seed() {
  jq --argjson paused "$1" '{
    minimum_release: 4007, minimum_tag: "v0.4.7", updated_at: "2026-12-25T00:00:00Z",
    kept: {z: 1, a: [true, null, "x"]},
    delivery: (.DeliveryState | .owner = null | .completion = null | .config_change = null
      | .expectation.paused = $paused | .expectation.installed.minimum_tag = "v0.4.7")
  }' "$root/deploy/vn/pull/internal/protocol/testdata/examples.json" >"$file"
}

seed false
expect_reply "$enrolled" refresh-status
expect_status 'a fence that the shell wrote'

token=$(fence lock notice_run "$tracked")
start=$(revision)
fence raise "$token" v0.5.0
expect_same_floor v0.5.0 'raise changed one floor copy'
expect ".minimum_release == 5000 and .delivery.expectation.revision == $((start + 1))" 'raise'
expect_status 'after raise'
fence raise "$token" v0.5.0
expect ".delivery.expectation.revision == $((start + 2))" 'a repeated raise'

jq -S 'del(.delivery.expectation.paused)' "$file" >"$work/before"
expect_reply "$enrolled" hold
expect '.delivery.expectation.paused' 'hold did not pause'
jq -S 'del(.delivery.expectation.paused)' "$file" | cmp -s - "$work/before" ||
  fail 'hold changed another field'
expect_status 'after hold'
fence checkpoint "$token" "$tracked"
expect '.delivery.expectation.paused' 'checkpoint lost the pause'

locked_edit '.delivery.expectation.paused = false'
start=$(revision)
cp "$file" "$work/before"
exec 9>>"$lock"
flock -x 9
"$program" hold </dev/null >"$work/hold.out" 9>&- &
holding=$!
fence raise "$token" v0.5.1 9>&- &
raising=$!
sleep 2
kill -0 "$holding" 2>/dev/null || fail 'the program ignored the lock of the shell'
kill -0 "$raising" 2>/dev/null || fail 'fence.sh ignored the lock'
cmp -s "$file" "$work/before" || fail 'a waiting writer changed the fence'
exec 9>&-
wait "$holding" || fail 'hold failed after the lock was free'
wait "$raising" || fail 'raise failed after the lock was free'
[[ $(<"$work/hold.out") == "$enrolled" ]] || fail "hold answered $(<"$work/hold.out")"
expect ".delivery.expectation.paused and .delivery.expectation.revision == $((start + 1))" 'two waiting writers'
expect_same_floor v0.5.1 'two waiting writers'

rounds=25
start=$(revision)
raises() {
  for ((i = 0; i < rounds; i++)); do fence raise "$token" v0.5.1; done
}
holds() {
  for ((i = 0; i < rounds; i++)); do
    locked_edit '.delivery.expectation.paused = false'
    expect_reply "$enrolled" hold
    expect '.delivery.expectation.paused' 'a concurrent writer lost the pause'
  done
}
checkpoints() {
  for ((i = 0; i < rounds; i++)); do fence checkpoint "$token" "$tracked"; done
}
raises &
writers=("$!")
holds &
writers+=("$!")
checkpoints &
writers+=("$!")
reads=0
while kill -0 "${writers[@]}" 2>/dev/null; do
  expect '.minimum_tag == .delivery.expectation.installed.minimum_tag' 'a reader saw two floors'
  reads=$((reads + 1))
done
for writer in "${writers[@]}"; do wait "$writer" || fail 'a concurrent writer failed'; done
((reads > 0)) || fail 'no read ran beside the writers'
expect ".delivery.expectation.revision == $((start + rounds))" 'a concurrent write was lost'
expect '.kept == {z: 1, a: [true, null, "x"]}' 'an unknown field changed'
expect_reply "$enrolled" refresh-status
expect_status 'after concurrent writers'
fence release "$token"
expect 'has("operation_id") | not' 'release'

for kind in notice_run cutover account_delete; do
  token=$(fence lock "$kind" "$tracked")
  locked_edit '.delivery.expectation.paused = false'
  expect_reply "$enrolled" hold
  expect ".operation_id == \"$token\" and .operation_kind == \"$kind\" and .delivery.expectation.paused" \
    "hold beside $kind"
  fence release "$token"
  expect 'has("operation_id") | not' "release of $kind"
done
cp "$file" "$work/before"
if refusal=$(bash "$root/deploy/vn/scripts/fence.sh" lock deploy "$tracked" 2>&1); then
  fail 'an enrolled host accepted a laptop deployment'
fi
[[ $refusal == "fence: this host is enrolled for pull deployment; 'deploy' belongs to the deployment program" ]] ||
  fail "the laptop deployment was refused for another reason: $refusal"
cmp -s "$file" "$work/before" || fail 'a refused laptop deployment changed the fence'

token=$(fence lock notice_run "$tracked")
locked_edit '.delivery = []'
fence raise "$token" "$tracked"
expect ".minimum_tag == \"$tracked\" and .delivery == []" 'raise beside an unreadable delivery'
cp "$file" "$work/before"
expect_reply "$unsafe" hold
cmp -s "$file" "$work/before" || fail 'the program changed an unreadable delivery'
locked_edit 'del(.delivery)'
fence raise "$token" "$tracked"
expect 'has("delivery") | not' 'raise without an enrollment'
cp "$file" "$work/before"
expect_reply "$absent" hold
cmp -s "$file" "$work/before" || fail 'the program wrote without an enrollment'
fence release "$token"

refuses() {
  cp "$file" "$work/before"
  expect_reply "$unsafe" hold
  cmp -s "$file" "$work/before" || fail "the program wrote through $1"
}
seed false
chown 1 "$file"
refuses 'a file of another owner'
chown 0 "$file"
for mode in 0600 0664 0666; do
  chmod "$mode" "$file"
  refuses "mode $mode"
done
chmod 0644 "$file"
ln "$file" "$state/second"
refuses 'a second link'
rm "$state/second"
mv "$file" "$state/target"
ln -s target "$file"
refuses 'a symbolic link'
rm "$file"
mv "$state/target" "$file"
mv "$lock" "$state/target"
ln -s target "$lock"
refuses 'a linked lock'
rm "$lock" "$state/target"
umount "$data"
refuses 'an absent data mount'
mount --bind "$work/volume" "$data"
mount -t tmpfs -o mode=0755 tmpfs "$state"
install -d -m 0755 "$state/deploy-status"
install -m 0644 "$work/volume/aboutme/fence.json" "$file"
refuses 'a fence directory off the data volume'
umount "$state"
install -d -m 0755 "$data/aboutme.bak/deploy-status"
install -m 0644 "$file" "$data/aboutme.bak/fence.json"
mount --bind "$data/aboutme.bak" "$state"
refuses 'another directory of the data volume as the fence directory'
umount "$state"
expect_reply "$enrolled" hold
expect '.delivery.expectation.paused' 'hold after the refusals'

echo 'pull-fence-test: ok'
