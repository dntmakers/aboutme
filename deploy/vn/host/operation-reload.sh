#!/usr/bin/env bash

declare -g lib fence templates units op tag flags secrets_block operations_dir

reload_state() {
  # shellcheck source=deploy/vn/host/operation-state.sh
  (source "$lib/operation-state.sh" && operation_state "$1" "$op") 2>/dev/null
}

reload_secrets_match() {
  local saved=$1 name expected
  while read -r name expected; do
    [[ $(podman secret inspect --format '{{.ID}}' "$name" 2>/dev/null) == "$expected" ]] || return 1
  done < <(jq -r '["db-app-password",.dbSecretId],
    (if .kind=="totp-rotate" then ["totp-key-"+.action.activeSlot,.rotation.secretIds[.action.activeSlot]],
      (if .action.previousSlot==null then empty else ["totp-key-"+.action.previousSlot,.rotation.secretIds[.action.previousSlot]] end)
    else ["view-pass-key",.action.newSecretId] end) | @tsv' <<<"$saved")
}

reload_units_match() {
  local release=$1 unit=$units/aboutme-server.container component
  for component in server web caddy; do
    grep -qxF "Image=$(jq -r --arg c "$component" '.[$c+"_image"]' <<<"$release")" "$units/aboutme-$component.container" || return 1
  done
  [[ $(grep '^Secret=totp-key-' "$unit") == "$(grep '^Secret=totp-key-' <<<"$secrets_block")" ]] || return 1
  grep -qxF 'Secret=view-pass-key,type=env,target=VIEW_PASS_KEY' "$unit"
}

step_reload_live() {
  local saved release marker number template name minimum slots
  checkpoint
  saved=$(reload_state load) || die "invalid_state"
  release=$(jq -cS .release <<<"$saved")
  marker=$(reload_state marker-read) || die "invalid_state"
  jq -e --arg tag "$tag" '.kind!="account-delete" and .phase!="closed" and .rotation.step=="starting" and .fenceHeld==true and
    .closureQuiescent==true and .release.release_tag==$tag' <<<"$saved" >/dev/null || die "invalid_state"
  [[ $(jq -cS .release <<<"$marker") == "$release" ]] || die "invalid_state"
  number=$(jq -r .release_number <<<"$release")
  minimum=$("$fence" read | jq -er .minimum_release) || die "could not read the release fence"
  ((number >= minimum)) || die "$tag is below the release fence"
  [[ $(sha256sum /etc/aboutme/flags.env | cut -d' ' -f1) == "$(jq -r .flagsHash <<<"$saved")" ]] || die "flags.env changed"
  reload_secrets_match "$saved" || die "secret metadata changed"
  ! active aboutme-caddy && ! active aboutme-server || die "the app is still serving"
  cimd_rollback_check "$number"
  flags=$(flags_json)
  flags_check "$number"
  write_web_env
  secrets_block=$(server_secrets)
  if [[ $(jq -r .kind <<<"$saved") == totp-rotate ]]; then
    slots=$(jq -r '[.TOTP_ACTIVE_KEY_SLOT,(.TOTP_PREVIOUS_KEY_SLOT // "")]|join(":")' <<<"$flags")
    [[ $slots == "$(jq -r '[.action.activeSlot,(.action.previousSlot // "")]|join(":")' <<<"$saved")" ]] || die "the key slots changed"
  fi
  install -d -m 0755 "$units"
  install -m 0644 "$templates/aboutme.network" "$units/aboutme.network"
  for template in "$templates"/*.container.in; do
    [[ ${template##*/} != aboutme-observer.container.in ]] || continue
    name=$(basename "$template" .in)
    # shellcheck disable=SC2046
    render_unit "$template" "$units/$name" $(jq -r '.release_tag, .release_number, .server_image, .web_image, .caddy_image,
      .maintenance_image, .maintenance_tag, .maintenance_number' <<<"$release")
    sync "$units/$name"
  done
  sync "$units/aboutme.network" "$units"
  # shellcheck disable=SC2046
  write_release_json $(jq -r '.release_tag, .release_number, .server_image, .web_image, .caddy_image,
    .maintenance_image, .maintenance_tag, .maintenance_number' <<<"$release")
  aboutme_edge_transition timeout --kill-after=1s 10 systemctl daemon-reload || die "could not reload the units"
  reload_units_match "$release" || die "the rendered units do not match the saved state"
  reload_state marker-write 3<<<"$(jq -c '.stage="starting"' <<<"$marker")" >/dev/null || die "invalid_state"
  reload_state marker-clear >/dev/null || die "invalid_state"
  "$fence" check "$number" aboutme-server >/dev/null || die "invalid_state"
  step_app_up
  say "reloaded $tag"
}
