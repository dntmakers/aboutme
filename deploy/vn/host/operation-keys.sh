#!/usr/bin/env bash
set -euo pipefail

declare -g lib id operations_dir state command_rc command_output
rotation_secrets=/etc/aboutme/secrets
rotation_flags_file=/etc/aboutme/flags.env
rotation_config=/etc/aboutme/operations.json
rotation_release_file=/var/lib/aboutme/release.json
rotation_served_file=/var/lib/aboutme/flags.served.sha256

rotation_custody() {
  python3 - "$rotation_secrets" "$@" <<'PY'
import base64, hashlib, os, re, stat, sys, tempfile
root, mode, *args = sys.argv[1:]
LIVE = {'totp-key-a','totp-key-b','view-pass-key'}
STAGED = {'totp-key':('totp-key-a','totp-key-b'),'view-key':('view-pass-key',)}
def directory(path, create=False):
    if create and not os.path.lexists(path):
        os.mkdir(path,0o700); sync(os.path.dirname(path))
    s=os.lstat(path)
    if not stat.S_ISDIR(s.st_mode) or s.st_uid != 0 or stat.S_IMODE(s.st_mode) != 0o700: raise ValueError('directory')
    return path
def sync(path):
    fd=os.open(path,os.O_DIRECTORY)
    try: os.fsync(fd)
    finally: os.close(fd)
def encode(raw): return base64.urlsafe_b64encode(raw).rstrip(b'=')
def load(path):
    with os.fdopen(os.open(path,os.O_RDONLY|os.O_NOFOLLOW),'rb') as f:
        s=os.fstat(f.fileno())
        if not stat.S_ISREG(s.st_mode) or s.st_uid != 0 or stat.S_IMODE(s.st_mode) != 0o400: raise ValueError('file')
        text=f.read(45)
    if text.endswith(b'\n'): text=text[:-1]
    if not re.fullmatch(rb'[A-Za-z0-9_-]{43}',text) or encode(base64.urlsafe_b64decode(text+b'=')) != text: raise ValueError('key')
    return text
def derived(text):
    return 'tk1_'+encode(hashlib.sha256(b'aboutme.totp.key-id.v1\0'+base64.urlsafe_b64decode(text+b'=')).digest()[:16]).decode()
def clean(path):
    for entry in os.scandir(path):
        if entry.name.startswith('.rotation-') and entry.is_file(follow_symlinks=False): os.unlink(entry.path)
def store(path,text):
    parent=os.path.dirname(path)
    fd,tmp=tempfile.mkstemp(prefix='.rotation-',dir=parent)
    with os.fdopen(fd,'wb') as f:
        f.write(text); f.flush(); os.fchmod(f.fileno(),0o400); os.fsync(f.fileno())
    os.replace(tmp,path); sync(parent)
def staging(request,create=False):
    if not re.fullmatch(r'[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]',request): raise ValueError('request')
    return directory(directory(root+'/staging',create)+'/'+request,create)
def identity(request,name,text): return derived(text) if name == 'totp-key' else 'vp1_'+request
def archive(text):
    path=directory(root+'/archive',True)+'/'+derived(text)
    if os.path.lexists(path):
        if load(path) != text: raise ValueError('archive')
    else: store(path,text)
try:
    directory(root)
    if mode == 'id' and len(args) == 1 and args[0] in LIVE-{'view-pass-key'}: print(derived(load(root+'/'+args[0])))
    elif mode == 'archive' and len(args) == 1 and args[0] in LIVE-{'view-pass-key'}:
        clean(directory(root+'/archive',True))
        if os.path.lexists(root+'/'+args[0]): archive(load(root+'/'+args[0]))
    elif mode == 'stage' and len(args) == 2 and args[1] in STAGED:
        path=staging(args[0],True); clean(path)
        if not os.path.lexists(path+'/'+args[1]): store(path+'/'+args[1],encode(os.urandom(32)))
        print(identity(args[0],args[1],load(path+'/'+args[1])))
    elif mode == 'staged' and len(args) == 2 and args[1] in STAGED:
        print(identity(args[0],args[1],load(staging(args[0])+'/'+args[1])))
    elif mode in ('install','same') and len(args) == 3 and args[1] in STAGED and args[2] in STAGED[args[1]]:
        text=load(staging(args[0])+'/'+args[1]); target=root+'/'+args[2]
        current=load(target) if os.path.lexists(target) else None
        if mode == 'same':
            if current != text: raise ValueError('installed key')
        elif current != text:
            clean(root)
            if args[1] == 'totp-key' and current is not None and load(directory(root+'/archive')+'/'+derived(current)) != current: raise ValueError('unarchived')
            store(target,text)
    elif mode == 'discard' and len(args) == 1:
        if os.path.lexists(root+'/staging/'+args[0]):
            path=staging(args[0])
            for entry in os.scandir(path):
                if not (entry.name in STAGED or entry.name in ('export-switch.age','export-retire.age') or entry.name.startswith(('.rotation-','.export-'))): raise ValueError('staging')
                os.unlink(entry.path)
            os.rmdir(path); sync(root+'/staging')
        clean(root)
        if os.path.lexists(root+'/archive'): clean(directory(root+'/archive'))
    else: raise ValueError('mode')
except (ValueError,TypeError,OSError):
    sys.exit(1)
PY
}

rotation_parse() {
  python3 - "$@" <<'PY'
import json, os, re, sys
mode, path, code = sys.argv[1:]
KEY = r'tk1_[A-Za-z0-9_-]{21}[AQgw]'
UUID = r'[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}'
def pairs(items):
    out={}
    for key,value in items:
        if key in out: raise ValueError('duplicate')
        out[key]=value
    return out
def exact(value,keys):
    if not isinstance(value,dict) or set(value) != set(keys.split()): raise ValueError('fields')
def count(value):
    if type(value) != int or value < 0: raise ValueError('count')
    return value
def key(value):
    if not isinstance(value,str) or not re.fullmatch(KEY,value): raise ValueError('key id')
    return value
try:
    limit=1024 if mode == 'status' else 2097152
    with open(path,'rb') as f: raw=f.read(limit+1)
    if len(raw) > limit or raw.count(b'\n') != 1 or not raw.endswith(b'\n'): raise ValueError('size or lines')
    x=json.loads(raw,object_pairs_hook=pairs)
    if mode == 'status':
        exact(x,'success activeKeyId previousKeyId credentialsOffActive enrollmentsOffActive')
        if x['success'] is not True or code != '0': raise ValueError('failed')
        key(x['activeKeyId']); count(x['credentialsOffActive']); count(x['enrollmentsOffActive'])
        if x['previousKeyId'] is not None: key(x['previousKeyId'])
        print(json.dumps(x,separators=(',',':')))
    elif mode == 'reencrypt':
        exact(x,'job success result')
        if x['job'] != 'totp-key-reencrypt' or type(x['success']) != bool or (code == '0') != x['success']: raise ValueError('job')
        r=x['result']
        counts='CredentialsReencrypted EnrollmentsReencrypted EnrollmentsExpiredDeleted CredentialsOffActiveKey EnrollmentsOffActiveKey Batches DurationMilliseconds'
        exact(r,counts+' DecryptFailures LimitReached')
        for name in counts.split(): count(r[name])
        rows=[] if r['DecryptFailures'] is None else r['DecryptFailures']
        if type(r['LimitReached']) != bool or not isinstance(rows,list) or (rows and x['success']): raise ValueError('result')
        for row in rows:
            exact(row,'Kind ID')
            if row['Kind'] not in ('credential','enrollment') or not isinstance(row['ID'],str) or not re.fullmatch(UUID,row['ID']): raise ValueError('failure')
        print(json.dumps({'success':x['success'],'failureCount':len(rows),'failures':[{'kind':row['Kind'],'id':row['ID']} for row in rows[:100]]},separators=(',',':')))
    else: raise ValueError('mode')
except (ValueError,TypeError,KeyError,OSError,OverflowError,RecursionError):
    sys.exit(1)
PY
}

rotation_get() { jq -r "$1" <<<"$state"; }
rotation_kind() { rotation_get .kind; }
rotation_tag() { rotation_get .release.release_tag; }

rotation_step() {
  operation_change --arg step "$1" '.rotation.step=$step | .phase=(if $step=="switching" and .rotation.purpose=="retire" then "retiring" else
    {staged:"prepared",quiescing:"maintenance",quiesced:"maintenance",switching:"switching",starting:"starting",switched:"serving",
     reencrypting:"reencrypting",waiting:"waiting",archiving:"retiring",archived:"retiring",retired:"retired"}[$step] end)'
}

rotation_intent() {
  operation_change --arg intent "$1" '.intent=$intent' || return 1
  "$lib/fence.sh" checkpoint "$id" "$(rotation_tag)" >/dev/null 2>&1
}

rotation_host() { "$lib/deploy-host.sh" "$id" "$(rotation_tag)" "$@" >/dev/null 2>&1; }

rotation_secret_id() {
  local metadata
  metadata=$(podman secret inspect --format '{{.ID}}' "$1" 2>/dev/null) || return 1
  [[ $metadata =~ ^[A-Za-z0-9_-]{1,128}$ ]] || return 1
  printf '%s\n' "$metadata"
}

rotation_flag() {
  local lines
  [[ -f $rotation_flags_file && ! -L $rotation_flags_file ]] || return 1
  lines=$(sed -n "s/^$1=//p" "$rotation_flags_file")
  [[ $(grep -c "^$1=" "$rotation_flags_file" || true) -le 1 ]] || return 1
  printf '%s\n' "$lines"
}

rotation_ring() {
  local active previous active_id previous_id
  active=$(rotation_flag TOTP_ACTIVE_KEY_SLOT) && previous=$(rotation_flag TOTP_PREVIOUS_KEY_SLOT) || return 1
  [[ $active == a || $active == b ]] || return 1
  active_id=$(rotation_custody id "totp-key-$active") || return 1
  if [[ -z $previous ]]; then
    jq -cn --arg slot "$active" --arg key "$active_id" '{active:{slot:$slot,keyId:$key},previous:null}'
    return
  fi
  [[ ($previous == a || $previous == b) && $previous != "$active" ]] || return 1
  previous_id=$(rotation_custody id "totp-key-$previous") || return 1
  [[ $previous_id != "$active_id" ]] || return 1
  jq -cn --arg slot "$active" --arg key "$active_id" --arg other "$previous" --arg old "$previous_id" \
    '{active:{slot:$slot,keyId:$key},previous:{slot:$other,keyId:$old}}'
}

rotation_staged() {
  local name=totp-key
  [[ $(rotation_kind) == totp-rotate ]] || name=view-key
  [[ $(rotation_custody staged "$id" "$name") == "$(rotation_get .action.stagedKeyId)" ]]
}

rotation_expected_ring() {
  jq -cS 'if .kind=="totp-rotate" then .action |
      {active:{slot:.activeSlot,keyId:.activeKeyId},previous:(if .previousSlot==null then null else {slot:.previousSlot,keyId:.previousKeyId} end)}
    else .rotation.ringAfter end' <<<"$state"
}

rotation_marker_absent() { [[ ! -e $operations_dir/key-change.json && ! -L $operations_dir/key-change.json ]]; }

rotation_floors() {
  local kind=$1 tag=$2 minimum floor=4007
  [[ $kind == totp-rotate ]] || floor=6026
  operation_rotation_supported "$tag" || return 1
  minimum=$("$lib/fence.sh" read 2>/dev/null | jq -er .minimum_release) || return 1
  ((minimum >= floor))
}

rotation_configured() {
  local slot ring
  [[ $(sha256sum "$rotation_flags_file" | cut -d' ' -f1) == "$(rotation_get .flagsHash)" ]] || return 1
  ring=$(rotation_ring) || return 1
  [[ $(jq -cS . <<<"$ring") == "$(rotation_expected_ring)" ]] || return 1
  while IFS= read -r slot; do
    [[ $(rotation_secret_id "totp-key-$slot") == "$(rotation_get ".rotation.secretIds.$slot")" ]] || return 1
  done < <(jq -r '.active.slot, (.previous.slot // empty)' <<<"$ring")
  [[ $(rotation_kind) == view-pass-rotate ]] || return 0
  [[ $(rotation_secret_id view-pass-key) == "$(rotation_get '.action.newSecretId // .action.oldSecretId')" ]] || return 1
  if [[ $(rotation_get .action.newSecretId) != null && $(rotation_get .phase) != closed ]]; then
    rotation_custody same "$id" view-key view-pass-key
  fi
}

rotation_live() {
  rotation_marker_absent && account_live && rotation_floors "$(rotation_kind)" "$(rotation_tag)" && rotation_configured
}

rotation_serving() {
  local saved=$state rc=0
  state=''
  account_live || rc=1
  state=$saved
  return "$rc"
}

rotation_flags_rewritable() {
  local ring want rendered
  for ring in a: b: a:b b:a; do
    rendered=$(rotation_flags_render "${ring%:*}" "${ring#*:}") || return 1
    want=$(sed -E '/^TOTP_(ACTIVE|PREVIOUS)_KEY_SLOT=/d' "$rotation_flags_file") || return 1
    [[ $(sed -E '/^TOTP_(ACTIVE|PREVIOUS)_KEY_SLOT=/d' <<<"$rendered") == "$want" &&
      $(grep -E '^TOTP_(ACTIVE|PREVIOUS)_KEY_SLOT=' <<<"$rendered" | LC_ALL=C sort) == "TOTP_ACTIVE_KEY_SLOT=${ring%:*}"$'\n'"TOTP_PREVIOUS_KEY_SLOT=${ring#*:}" ]] || return 1
  done
}

rotation_preflight() {
  [[ -f $rotation_served_file && ! -L $rotation_served_file &&
    $(<"$rotation_served_file") == "$(sha256sum "$rotation_flags_file" | cut -d' ' -f1)" ]] || return 1
  rotation_flags_rewritable || return 1
  "$lib/deploy-host.sh" - "$1" secrets-check >/dev/null 2>&1
}

rotation_saved() {
  local installed current
  rotation_floors "$(rotation_kind)" "$(rotation_tag)" || return 1
  installed=$(jq -cS . "$rotation_release_file") || return 1
  [[ $installed == "$(jq -cS .release <<<"$state")" || $installed == "$(jq -cS '.rotation.repair.oldRelease' <<<"$state")" ]] || return 1
  current=$(sha256sum "$rotation_flags_file" | cut -d' ' -f1) || return 1
  [[ $current == "$(rotation_get .flagsHash)" || $current == "$(rotation_get .rotation.flagsTarget)" ]] || return 1
  [[ $(account_secret_id) == "$(rotation_get .dbSecretId)" ]]
}

rotation_container() {
  local intent=$1 slot rc=0
  shift
  operation_secrets=(--secret "totp-key-$(rotation_get .action.activeSlot),type=env,target=TOTP_ACTIVE_KEY")
  slot=$(rotation_get '.action.previousSlot // empty')
  [[ -z $slot ]] || operation_secrets+=(--secret "totp-key-$slot,type=env,target=TOTP_PREVIOUS_KEY")
  account_container "$intent" "$@" || rc=1
  # shellcheck disable=SC2034
  operation_secrets=()
  return "$rc"
}

rotation_status() {
  local snapshot
  rotation_live || return 1
  operation_change '.action.credentialsOffActive=null | .action.enrollmentsOffActive=null' || return 1
  rotation_container status totp-key-status || return 1
  snapshot=$(rotation_parse status "$command_output" "$command_rc") || return 1
  [[ $(jq -r '[.activeKeyId,.previousKeyId]|tojson' <<<"$snapshot") == "$(rotation_get '[.action.activeKeyId,.action.previousKeyId]|tojson')" ]] || return 1
  operation_change --argjson s "$snapshot" \
    '.action.credentialsOffActive=$s.credentialsOffActive | .action.enrollmentsOffActive=$s.enrollmentsOffActive | .intent="none"'
}
rotation_zero() { [[ $(rotation_get '[.action.credentialsOffActive,.action.enrollmentsOffActive]|tojson') == '[0,0]' ]]; }

rotation_recipient() {
  [[ -f $rotation_config && ! -L $rotation_config && $(stat -c '%u:%a' "$rotation_config") == 0:600 ]] || return 1
  jq -er 'select(type=="object" and keys==["ageRecipient"]) | .ageRecipient | select(type=="string" and test("^age1[0-9a-z]{58}$"))' "$rotation_config" 2>/dev/null
}

rotation_export() {
  local purpose directory file tmp minimum recipient digest
  purpose=$(rotation_get .rotation.purpose) directory=$rotation_secrets/staging/$id
  file=$directory/export-$purpose.age
  rotation_intent export || return 1
  recipient=$(rotation_recipient) || return 1
  if [[ ! -e $file && ! -L $file ]]; then
    rm -f "$directory"/.export-*
    minimum=$("$lib/fence.sh" read 2>/dev/null | jq -er .minimum_release) || return 1
    tmp=$(mktemp "$directory/.export-XXXXXX") || return 1
    jq -c --argjson minimum "$minimum" '{requestId,kind,purpose:.rotation.purpose,release,minimumRelease:$minimum,
      totpBefore:.rotation.ringBefore,totpAfter:.rotation.ringAfter,stagedKeyId:.action.stagedKeyId}' <<<"$state" |
      "$lib/operation-archive.sh" build "$rotation_secrets" 2>/dev/null | age -r "$recipient" >"$tmp" 2>/dev/null || return 1
    chmod 0400 "$tmp" && sync "$tmp" && mv -fT "$tmp" "$file" && sync "$directory" || return 1
  fi
  digest=$(rotation_export_digest) || return 1
  operation_change --arg digest "$digest" '.recoveryCopy={stagedKeyId:.action.stagedKeyId,sha256:$digest,
    received:(.recoveryCopy.sha256==$digest and .recoveryCopy.received==true)} | .intent="none"'
}

rotation_export_digest() {
  local file
  file=$rotation_secrets/staging/$id/export-$(rotation_get .rotation.purpose).age
  [[ -f $file && ! -L $file && $(stat -c '%u:%a' "$file") == 0:400 && $(stat -c %s "$file") -gt 0 ]] || return 1
  sha256sum "$file" | cut -d' ' -f1
}

rotation_plan() {
  if [[ $(rotation_kind) == totp-rotate ]]; then
    rotation_status && rotation_zero || return 1
  else
    rotation_live || return 1
  fi
  [[ $(date -u +%s) -lt $(date -u -d "$(rotation_get .planningDeadline)" +%s) ]] || return 1
  operation_change '.phase="planned" | .confirmation=(if .kind=="totp-rotate"
      then "rotate-totp:"+.requestId+":"+.release.release_tag+":"+.action.activeSlot+":"+.action.nextSlot
      else "end-all-view-passes:"+.requestId+":"+.release.release_tag end) | .rotation.confirmed=.confirmation'
}

rotation_prepare() {
  local staged name=view-key
  if [[ $(rotation_kind) == totp-rotate ]]; then
    name=totp-key
    rotation_status && rotation_zero || return 1
    rotation_intent archive || return 1
    rotation_custody archive "totp-key-$(rotation_get .action.nextSlot)" || return 1
  else
    rotation_live || return 1
  fi
  rotation_intent stage || return 1
  staged=$(rotation_custody stage "$id" "$name") || return 1
  operation_change --arg staged "$staged" '.action.stagedKeyId=$staged | if .kind=="totp-rotate" then
    .rotation.ringAfter={active:{slot:.action.nextSlot,keyId:$staged},previous:.rotation.ringBefore.active} else . end' || return 1
  rotation_export && rotation_step staged
}

rotation_reencrypt() {
  local result rc=0
  rotation_live || return 1
  # shellcheck disable=SC2034
  operation_timeout=1860 operation_limit=2097153 operation_result=/run/aboutme/operation-$id
  rotation_container reencrypt totp-key-reencrypt || rc=1
  # shellcheck disable=SC2034
  operation_timeout=150 operation_limit=4096 operation_result=''
  ((rc == 0)) && result=$(rotation_parse reencrypt "$command_output" "$command_rc") || rc=1
  rm -f "/run/aboutme/operation-$id"
  ((rc == 0)) || return 1
  operation_change --argjson r "$result" --arg at "$(date -u +%Y-%m-%dT%H:%M:%SZ)" '.rotation.failures=$r.failures |
    .rotation.failureCount=$r.failureCount | .rotation.failuresAt=(if $r.failureCount>0 then $at else null end) | .intent="none"' || return 1
  [[ $(jq -r .success <<<"$result") == true ]] || return 1
  rotation_status || return 1
  if rotation_zero; then
    operation_set '.rotation.zeroFirst=true | .rotation.zeroSecond=false' && rotation_step waiting
  fi
}

rotation_clock() {
  local boot monotonic
  boot=$(</proc/sys/kernel/random/boot_id) || return 1
  monotonic=$(python3 -c 'import time; print(int(time.monotonic()))') || return 1
  [[ $boot =~ ^[0-9a-f-]{36}$ && $monotonic =~ ^[0-9]+$ ]] || return 1
  printf '%s %s\n' "$boot" "$monotonic"
}

rotation_regressed() {
  operation_set '.rotation.zeroFirst=false | .rotation.zeroSecond=false | .rotation.proofs.serving=false | .rotation.proofs.maintenance=false |
    .rotation.purpose="switch" | .recoveryCopy=null | .challenge=null | .proofReceipt=null' &&
    rotation_step reencrypting
}

rotation_snapshot() {
  local clock waited=false
  clock=$(rotation_clock) || return 1
  if [[ ${clock% *} != "$(rotation_get .rotation.switchBootId)" ]]; then
    operation_change --arg boot "${clock% *}" --argjson at "${clock#* }" \
      '.rotation.switchBootId=$boot | .rotation.switchMonotonic=$at | .rotation.zeroSecond=false' || return 1
  elif ((${clock#* } - $(rotation_get .rotation.switchMonotonic) >= 600)); then
    waited=true
  fi
  rotation_status || return 1
  if ! rotation_zero; then
    rotation_regressed
    return
  fi
  operation_change --argjson waited "$waited" '.rotation.zeroSecond=(.rotation.zeroFirst and $waited) | .rotation.zeroFirst=true'
}

rotation_archive() {
  rotation_status || return 1
  if ! rotation_zero; then
    rotation_regressed
    return
  fi
  rotation_intent archive || return 1
  rotation_custody archive "totp-key-$(rotation_get .action.previousSlot)" || return 1
  if [[ $(rotation_get .rotation.purpose) == switch ]]; then
    rm -f "$rotation_secrets/staging/$id/export-retire.age" || return 1
    operation_change --argjson ring "$(rotation_expected_ring)" '.recoveryCopy=null | .rotation.activeWrites=false |
      .rotation.purpose="retire" | .rotation.ringBefore=$ring | .rotation.ringAfter={active:$ring.active,previous:null} |
      .rotation.proofs.maintenance=false | .rotation.proofs.retired=false' || return 1
  fi
  rotation_export && rotation_step archived
}
