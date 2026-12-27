# shellcheck shell=bash
# shellcheck disable=SC2154

status_request() {
  dcurl --path-as-is -D "$work/status.headers" -o "$work/status.body" -w '%{http_code}' "$@"
}

check_status_headers() {
  local header
  for header in 'cache-control: no-store' 'strict-transport-security: max-age=31536000' \
    'x-content-type-options: nosniff'; do
    grep -qixF "$header"$'\r' "$work/status.headers" ||
      { echo "deploy status $1: missing $header" >&2; exit 1; }
  done
  if grep -qiE '^(server|via|access-control-allow-origin):' "$work/status.headers"; then
    echo "deploy status $1: unexpected header" >&2
    exit 1
  fi
}

test_direct_deploy_status() {
  local url="https://aboutme.vn:$dport/.well-known/deploy-status.json" dir=$work/deploy-status
  local code method path
  rm -f "${dir:?}"/*
  if podman exec "$name" touch /srv/deploy-status/write-test >/dev/null 2>&1; then
    echo 'deploy status mount permits writes' >&2
    exit 1
  fi

  code=$(status_request "$url")
  [[ $code == 404 ]] || { echo "deploy status absent: want 404, got $code" >&2; exit 1; }
  check_status_headers absent

  printf '%s\n' '{"marker":"status"}' >"$dir/deploy-status.json"
  printf 'status-secret\n' >"$dir/private.json"
  chmod 0644 "$dir/"*.json
  code=$(status_request "$url")
  [[ $code == 200 && $(cat "$work/status.body") == '{"marker":"status"}' ]] ||
    { echo "deploy status present: got $code" >&2; exit 1; }
  grep -qixF 'content-type: application/json'$'\r' "$work/status.headers" ||
    { echo 'deploy status present: wrong content type' >&2; exit 1; }
  check_status_headers present

  code=$(status_request --head "$url")
  [[ $code == 200 ]] || { echo "deploy status HEAD: want 200, got $code" >&2; exit 1; }
  check_status_headers HEAD

  for method in POST PUT PATCH DELETE OPTIONS; do
    code=$(status_request -X "$method" "$url")
    [[ $code == 405 ]] || { echo "deploy status $method: want 405, got $code" >&2; exit 1; }
    grep -qixF 'allow: GET, HEAD'$'\r' "$work/status.headers" ||
      { echo "deploy status $method: missing Allow" >&2; exit 1; }
    check_status_headers "$method"
  done

  for path in /.well-known/private.json /.well-known/ /private.json /deploy-status.json \
    /.well-known/deploy-status.json/ /.well-known/deploy-status.json/../private.json \
    /.well-known/deploy-status.json/%2e%2e/private.json; do
    status_request "https://aboutme.vn:$dport$path" >/dev/null
    if grep -qE 'status-secret|"marker":"status"' "$work/status.body"; then
      echo "deploy status: $path exposed the status directory" >&2
      exit 1
    fi
  done
  rm -f "${dir:?}"/*
}
