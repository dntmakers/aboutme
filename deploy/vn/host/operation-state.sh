#!/usr/bin/env bash
set -euo pipefail

declare -g id
OPERATION_ROTATION_FLOOR=10009

operation_id_valid() { [[ $1 =~ ^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$ ]]; }
operation_release_supported() {
  [[ $1 =~ ^v(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})$ ]] &&
    ((10#${BASH_REMATCH[1]} * 1000000 + 10#${BASH_REMATCH[2]} * 1000 + 10#${BASH_REMATCH[3]} >= 7009))
}
operation_rotation_supported() {
  operation_release_supported "$1" &&
    ((10#${BASH_REMATCH[1]} * 1000000 + 10#${BASH_REMATCH[2]} * 1000 + 10#${BASH_REMATCH[3]} >= OPERATION_ROTATION_FLOOR))
}
operation_initialize() {
  operations_dir=/srv/data/host-operations
  mountpoint -q /srv/data || return 1
  for parent in /srv /srv/data; do
    [[ -d $parent && ! -L $parent && $(stat -c '%u' "$parent") == 0 ]] || return 1
    [[ $(stat -c '%a' "$parent") =~ ^[0-7][0145][0145]$ ]] || return 1
  done
  if [[ ! -e $operations_dir && ! -L $operations_dir ]]; then
    install -d -o root -g root -m 0700 "$operations_dir"
    sync /srv/data
  fi
  [[ -d $operations_dir && ! -L $operations_dir && $(stat -c '%u:%a' "$operations_dir") == 0:700 ]] || return 1
  [[ ! -L $operations_dir/.bundle.lock ]] || return 1
  exec {operation_bundle_fd}>>"$operations_dir/.bundle.lock"
  [[ $(stat -c '%u:%a' "$operations_dir/.bundle.lock") == 0:600 ]] || return 1
  flock -s -w 30 "$operation_bundle_fd"
}

operation_state() {
  python3 - "$1" "${2:-}" "${operations_dir:-/srv/data/host-operations}" <<'PY'
import datetime, fcntl, json, os, re, secrets, stat, sys, tempfile
mode, request_id, root = sys.argv[1:]
ID = r'[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]'
UUID = r'[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}'
SLUG = r'[a-z0-9]+(?:-[a-z0-9]+)*'
TAG = r'v(?:0|[1-9][0-9]{0,2})(?:\.(?:0|[1-9][0-9]{0,2})){2}'
KEY = r'tk1_[A-Za-z0-9_-]{21}[AQgw]'
SECRET = r'[A-Za-z0-9_-]{1,128}'
ROTATIONS = ('totp-rotate','view-pass-rotate')
PROOFS = {'account-delete':('serving',),'totp-rotate':('prepared','maintenance','serving','retired'),'view-pass-rotate':('prepared','maintenance','serving')}
reserved_slugs = {'.well-known','admin','api','app','authorize','font-licenses','forgot-password','guide','healthz','_nuxt','internal-render','landing','licenses','llms.txt','login','mcp','oauth','people','print','privacy','readyz','register','reset-password','robots.txt','showcase','sitemap.xml','templates','terms','u','verify','verify-email'}
def slug(x):
    return isinstance(x, str) and 4 <= len(x) <= 30 and re.fullmatch(SLUG, x) and x not in reserved_slugs
def review_id(x):
    return isinstance(x, str) and re.fullmatch(UUID, x) and x != '00000000-0000-0000-0000-000000000000'
def identifier(x):
    return isinstance(x, str) and re.fullmatch(ID, x)
def pairs(items):
    out = {}
    for k, v in items:
        if k in out: raise ValueError('duplicate')
        out[k] = v
    return out
def decode(raw, limit):
    if len(raw) > limit: raise ValueError('size')
    if mode in ('envelope','wire') and (raw.count(b'\n')>1 or b'\n' in raw.rstrip(b'\n')): raise ValueError('lines')
    return json.loads(raw, object_pairs_hook=pairs)
def payload(limit=2097152):
    with os.fdopen(os.dup(3), 'rb') as f: return decode(f.read(limit+1), limit)
def exact(x, keys):
    if not isinstance(x, dict) or set(x) != set(keys.split()): raise ValueError('fields')
def utc(): return datetime.datetime.now(datetime.timezone.utc)
def stamp(t): return t.strftime('%Y-%m-%dT%H:%M:%SZ')
def parse(t):
    if not isinstance(t,str) or not re.fullmatch(r'\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ',t): raise ValueError('time')
    return datetime.datetime.strptime(t,'%Y-%m-%dT%H:%M:%SZ').replace(tzinfo=datetime.timezone.utc)
def release(x):
    exact(x, 'caddy_image maintenance_image maintenance_number maintenance_tag release_number release_tag server_image web_image')
    for prefix in ('release','maintenance'):
        tag=x[prefix+'_tag']
        m=re.fullmatch(r'v(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})', tag)
        if not m or x[prefix+'_number'] != sum(int(n)*v for n,v in zip(m.groups(),(1000000,1000,1))): raise ValueError('release')
    owners=set()
    for name in ('server','web','caddy','maintenance'):
        repo = 'caddy' if name == 'maintenance' else name
        m=re.fullmatch(r'ghcr\.io/(dannyota|dntmakers)/aboutme-'+repo+r'@sha256:[0-9a-f]{64}',x[name+'_image'])
        if not m: raise ValueError('image')
        if name != 'maintenance': owners.add(m[1])
    if len(owners) != 1: raise ValueError('owner')
def matches(pattern,x):
    return isinstance(x,str) and re.fullmatch(pattern,x) is not None
def confirmed(text,request):
    if not isinstance(text,str): raise ValueError('confirmation')
    match=re.fullmatch(r'delete-account:('+ID+'):('+UUID+r'):('+SLUG+')',text)
    if match: return match[1] == request and bool(slug(match[3]))
    match=re.fullmatch(r'delete-account:('+ID+'):'+UUID+':review:'+UUID,text)
    if match: return match[1] == request
    match=re.fullmatch(r'rotate-totp:('+ID+'):'+TAG+':(a:b|b:a)',text) or re.fullmatch(r'end-all-view-passes:('+ID+'):'+TAG,text)
    return bool(match) and match[1] == request
def envelope(x):
    if not isinstance(x,dict): raise ValueError('object')
    verb=x.get('verb')
    keys={'plan':'verb kind','retire':'verb requestId','rebind':'verb requestId confirmation','recovery-copy':'verb requestId sha256','show':'verb kind slug','show-review':'verb kind reviewId','apply':'verb requestId confirmation','shown':'verb requestId','status':'verb requestId','resume':'verb requestId','verify':'verb requestId','abort':'verb requestId','proof':'verb requestId phase nonce result'}
    if not isinstance(verb,str) or verb not in keys: raise ValueError('verb')
    exact(x,keys[verb])
    if verb == 'plan':
        if x['kind'] not in ROTATIONS: raise ValueError('kind')
    elif verb == 'show':
        if x['kind'] != 'account-delete' or not slug(x['slug']): raise ValueError('target')
    elif verb == 'show-review':
        if x['kind'] != 'account-delete' or not review_id(x['reviewId']): raise ValueError('target')
    else:
        if not identifier(x['requestId']): raise ValueError('id')
    if verb == 'apply':
        if not confirmed(x['confirmation'],x['requestId']): raise ValueError('confirmation')
    if verb == 'rebind':
        match=re.fullmatch(r'resume-totp:('+ID+'):'+TAG+':('+KEY+'):('+KEY+')',x['confirmation'])
        if not match or match[1] != x['requestId'] or match[2] == match[3]: raise ValueError('confirmation')
    if verb == 'recovery-copy' and not matches(r'[0-9a-f]{64}',x['sha256']): raise ValueError('digest')
    if verb == 'proof':
        if x['phase'] not in PROOFS['totp-rotate'] or not identifier(x['nonce']) or x['result'] not in ('pass','fail'): raise ValueError('proof')
    return x
public_keys='schemaVersion requestId kind phase outcome release expiresAt confirmation action challenge recoveryCopy'
state_keys=public_keys+' createdAt planningDeadline flagsHash dbSecretId attemptCount attempts intent pendingVerb fenceHeld reserved closureQuiescent evidenceAt proofReceipt'
STEPS={'staged':'prepared','quiescing':'maintenance','quiesced':'maintenance','switching':'switching','starting':'starting','switched':'serving',
    'reencrypting':'reencrypting','waiting':'waiting','archiving':'retiring','archived':'retiring','retired':'retired'}
def account_action(x):
    a=x['action']
    target='reviewId' if isinstance(a,dict) and 'reviewId' in a else 'reportedSlug'
    exact(a,'userId '+target+' shownSlugs returnedSlugs writeOutcome publicVerification physicalCleanup')
    if a['userId'] is not None and not re.fullmatch(UUID,a['userId']): raise ValueError('uuid')
    if a[target] is not None and not (review_id(a[target]) if target == 'reviewId' else slug(a[target])): raise ValueError('target')
    for key in ('shownSlugs','returnedSlugs'):
        values=a[key]
        if values is None and key == 'returnedSlugs': continue
        if not isinstance(values,list) or len(values)>3 or values != sorted(set(values)) or not all(slug(s) for s in values): raise ValueError('slugs')
    if a['writeOutcome'] not in ('not_started','committed','not_found','mismatch','unknown','present','absent_after_unknown','evidence_expired'): raise ValueError('write')
    if a['publicVerification'] not in ('pending','passed','failed','limited','expired') or a['physicalCleanup'] not in ('pending','complete'): raise ValueError('verification')
    if x['confirmation'] is not None:
        named='review:'+str(a[target]) if target == 'reviewId' else str(a[target])
        if x['confirmation'] != 'delete-account:'+x['requestId']+':'+str(a['userId'])+':'+named: raise ValueError('binding')
        if target == 'reportedSlug' and a[target] not in a['shownSlugs']: raise ValueError('binding')
    if x['recoveryCopy'] is not None: raise ValueError('rotation')
def rotation_action(x):
    a=x['action']
    prefix=x['requestId']+':'+x['release']['release_tag']
    if x['kind'] == 'totp-rotate':
        exact(a,'activeSlot previousSlot nextSlot activeKeyId previousKeyId stagedKeyId credentialsOffActive enrollmentsOffActive')
        if a['activeSlot'] not in ('a','b') or a['nextSlot'] not in ('a','b') or a['previousSlot'] not in ('a','b',None): raise ValueError('slot')
        if a['previousSlot'] == a['activeSlot'] or (a['previousSlot'] is None) != (a['previousKeyId'] is None): raise ValueError('previous slot')
        if not matches(KEY,a['activeKeyId']) or a['previousKeyId'] == a['activeKeyId']: raise ValueError('key id')
        for key in ('previousKeyId','stagedKeyId'):
            if a[key] is not None and not matches(KEY,a[key]): raise ValueError('key id')
        counts=(a['credentialsOffActive'],a['enrollmentsOffActive'])
        if counts != (None,None) and not all(type(n) == int and n >= 0 for n in counts): raise ValueError('counts')
        staged=a['stagedKeyId']; text='rotate-totp:'+prefix+':'+a['activeSlot']+':'+a['nextSlot']
    else:
        exact(a,'oldSecretId newSecretId stagedKeyId witnessVerified')
        for key in ('oldSecretId','newSecretId'):
            if a[key] is not None and not matches(SECRET,a[key]): raise ValueError('secret id')
        if a['oldSecretId'] is not None and a['oldSecretId'] == a['newSecretId']: raise ValueError('secret reuse')
        if a['stagedKeyId'] not in (None,'vp1_'+x['requestId']) or type(a['witnessVerified']) != bool: raise ValueError('witness')
        staged=a['stagedKeyId']; text='end-all-view-passes:'+prefix
    if x['confirmation'] is not None and (x['confirmation'] != text or not confirmed(text,x['requestId'])): raise ValueError('binding')
    copy=x['recoveryCopy']
    if copy is not None:
        exact(copy,'stagedKeyId sha256 received')
        if staged is None or copy['stagedKeyId'] != staged or not matches(r'[0-9a-f]{64}',copy['sha256']) or type(copy['received']) != bool: raise ValueError('recovery copy')
def public(x):
    if type(x['schemaVersion']) != int or x['schemaVersion'] != 1 or not identifier(x['requestId']) or x['kind'] not in PROOFS: raise ValueError('version')
    if x['kind'] == 'account-delete':
        phases=('planning','planned','accepted','serving','closed'); outcomes=('pending','complete','refused','unknown','absent_after_unknown','aborted','unverified')
    else:
        phases=('planning','planned','accepted','prepared','maintenance','switching','starting','serving','closed')
        outcomes=('pending','complete','refused','aborted','unverified')
        if x['kind'] == 'totp-rotate':
            phases+=('reencrypting','waiting','retiring','retired'); outcomes=('pending','complete','refused','aborted','suspended')
        if (x['phase'] == 'closed') == (x['outcome'] == 'pending'): raise ValueError('closure')
    if x['phase'] not in phases or x['outcome'] not in outcomes: raise ValueError('transition')
    if x['expiresAt'] is not None: parse(x['expiresAt'])
    release(x['release'])
    if x['confirmation'] is not None and x['phase'] != 'planned': raise ValueError('binding')
    if x['kind'] == 'account-delete': account_action(x)
    else: rotation_action(x)
    challenge=x['challenge']
    if challenge is not None:
        exact(challenge,'requestId digest phase nonce expiresAt')
        if challenge['requestId'] != x['requestId'] or challenge['digest'] != x['release']['server_image'].split('@')[1] or challenge['phase'] not in PROOFS[x['kind']] or not identifier(challenge['nonce']): raise ValueError('challenge')
        parse(challenge['expiresAt'])
def ring(x):
    exact(x,'active previous')
    for entry in ([x['active']] if x['previous'] is None else [x['active'],x['previous']]):
        exact(entry,'slot keyId')
        if entry['slot'] not in ('a','b') or not matches(KEY,entry['keyId']): raise ValueError('ring')
    if x['previous'] is not None and (x['previous']['slot'] == x['active']['slot'] or x['previous']['keyId'] == x['active']['keyId']): raise ValueError('ring')
def rotation(x):
    r=x['rotation']
    exact(r,'step purpose activeWrites confirmed ringBefore ringAfter flagsTarget secretIds proofs switchBootId switchMonotonic zeroFirst zeroSecond failures failureCount failuresAt repair')
    totp=x['kind'] == 'totp-rotate'
    if r['step'] != 'plan' and r['step'] not in STEPS or r['purpose'] not in ('switch','retire'): raise ValueError('step')
    if not totp and (r['purpose'] != 'switch' or r['step'] in ('reencrypting','waiting','archiving','archived','retired')): raise ValueError('step')
    expected=('planning','planned','accepted') if r['step'] == 'plan' else (('retiring',) if r['step'] == 'switching' and r['purpose'] == 'retire' else (STEPS[r['step']],))
    if x['phase'] != 'closed' and x['phase'] not in expected: raise ValueError('step phase')
    if r['confirmed'] is not None and not confirmed(r['confirmed'],x['requestId']): raise ValueError('confirmed')
    ring(r['ringBefore']); ring(r['ringAfter'])
    if r['flagsTarget'] is not None and not matches(r'[0-9a-f]{64}',r['flagsTarget']): raise ValueError('flags')
    exact(r['secretIds'],'a b')
    if not all(v is None or matches(SECRET,v) for v in r['secretIds'].values()): raise ValueError('secret id')
    exact(r['proofs'],'prepared maintenance serving retired')
    if not all(type(v) == bool for v in (*r['proofs'].values(),r['activeWrites'],r['zeroFirst'],r['zeroSecond'])): raise ValueError('boolean')
    if (r['switchBootId'] is None) != (r['switchMonotonic'] is None): raise ValueError('clock')
    if r['switchBootId'] is not None and (not matches(UUID,r['switchBootId']) or type(r['switchMonotonic']) != int or r['switchMonotonic'] < 0): raise ValueError('clock')
    if not isinstance(r['failures'],list) or len(r['failures']) > 100 or type(r['failureCount']) != int or r['failureCount'] < len(r['failures']): raise ValueError('failures')
    for row in r['failures']:
        exact(row,'kind id')
        if row['kind'] not in ('credential','enrollment') or not matches(UUID,row['id']): raise ValueError('failure')
    if (r['failuresAt'] is None) != (r['failureCount'] == 0): raise ValueError('failures')
    if r['failuresAt'] is not None: parse(r['failuresAt'])
    repair=r['repair']
    if repair is not None:
        exact(repair,'oldRelease newRelease bundle reason at stage')
        release(repair['oldRelease']); release(repair['newRelease']); parse(repair['at'])
        if repair['stage'] not in ('installing','bound','verified') or not matches(r'[A-Za-z0-9 ._-]{1,200}',repair['reason']): raise ValueError('repair')
        if not isinstance(repair['bundle'],list) or not 1 <= len(repair['bundle']) <= 64: raise ValueError('repair')
        for file in repair['bundle']:
            exact(file,'name sha256')
            if not matches(r'[A-Za-z0-9@._-]{1,80}',file['name']) or not matches(r'[0-9a-f]{64}',file['sha256']): raise ValueError('repair')
def state(x):
    if not isinstance(x,dict): raise ValueError('object')
    account=x.get('kind') == 'account-delete'
    exact(x,state_keys if account else state_keys+' rotation')
    public(x)
    if not account: rotation(x)
    for key in ('createdAt','planningDeadline','evidenceAt'): parse(x[key])
    if not matches(r'[0-9a-f]{64}',x['flagsHash']) or not matches(SECRET,x['dbSecretId']): raise ValueError('metadata')
    for key in ('fenceHeld','reserved','closureQuiescent'):
        if type(x[key]) != bool: raise ValueError('boolean')
    intents=('none','show','delete','status','queue','show-verify','sweep'); verbs=('show','apply','resume','verify','abort','none')
    if not account:
        intents=('none','status','reencrypt','archive','stage','export','quiesce','marker','install','secret','flags','remove-secret','reload','maintenance-down','timers','restore')
        verbs=('plan','apply','resume','abort','retire','none')
    if x['intent'] not in intents or x['pendingVerb'] not in verbs: raise ValueError('intent')
    if type(x['attemptCount'])!=int or not 0<=x['attemptCount']<=999999: raise ValueError('attempt count')
    if not isinstance(x['attempts'],list) or len(x['attempts'])>999999: raise ValueError('attempts')
    for index,attempt in enumerate(x['attempts']):
        exact(attempt,'number container applicationName startedAt stopped')
        n=attempt['number']
        if n != x['attemptCount']-len(x['attempts'])+index+1: raise ValueError('sequence')
        if type(n) != int or not 1<=n<=999999 or attempt['container'] != 'aboutme-operation-'+x['requestId']+'-'+str(n) or attempt['applicationName'] != 'hostop:'+x['requestId']+':'+str(n) or type(attempt['stopped']) != bool: raise ValueError('attempt')
        parse(attempt['startedAt'])
    receipt=x['proofReceipt']
    if receipt is not None:
        exact(receipt,'nonce result')
        if not identifier(receipt['nonce']) or receipt['result'] not in ('pass','fail'): raise ValueError('receipt')
    return x

def safe(path, directory=False):
    s=os.lstat(path)
    if s.st_uid != 0 or stat.S_IMODE(s.st_mode) != (0o700 if directory else 0o600) or not (stat.S_ISDIR(s.st_mode) if directory else stat.S_ISREG(s.st_mode)): raise ValueError('unsafe')
def read(path):
    safe(path)
    with open(path,'rb') as f: return decode(f.read(2097153),2097152)
def sync_directory(path):
    fd=os.open(path,os.O_DIRECTORY)
    try: os.fsync(fd)
    finally: os.close(fd)
def atomic(path,x,scratch=None):
    data=(json.dumps(x,separators=(',',':'),sort_keys=True)+'\n').encode()
    if len(data)>2097152: raise ValueError('size')
    fd,tmp=tempfile.mkstemp(prefix='.write-',dir=scratch or os.path.dirname(path))
    try:
        with os.fdopen(fd,'wb') as f:
            f.write(data); f.flush(); os.fsync(f.fileno())
        os.replace(tmp,path)
        sync_directory(os.path.dirname(path))
    finally:
        if os.path.exists(tmp): os.unlink(tmp)
def usage(states):
    total=0
    for directory in os.scandir(root):
        if directory.name in ('.admission.lock','.bundle.lock','key-change.json'): continue
        if not identifier(directory.name): raise ValueError('unexpected file')
        safe(directory.path,True)
        s=state(read(directory.path+'/state.json'))
        if s['requestId'] != directory.name: raise ValueError('identity')
        size=0
        for entry in os.scandir(directory.path):
            safe(entry.path)
            size+=entry.stat(follow_symlinks=False).st_size
        if size > 2097152 and s['reserved']: raise ValueError('reservation overflow')
        total+=max(2097152,size) if s['reserved'] or not s['closureQuiescent'] else size
        states.append((directory.path,s))
    return total

def marker(x):
    exact(x,'requestId release stage')
    release(x['release'])
    if x['requestId'] != request_id or x['stage'] not in ('switching','starting','retiring'): raise ValueError('marker')
    return x
def marker_mode():
    path=root+'/key-change.json'; owner=state(read(root+'/'+request_id+'/state.json'))
    if owner['requestId'] != request_id or owner['kind'] not in ROTATIONS: raise ValueError('marker owner')
    if mode == 'marker-write':
        x=marker(payload(16384))
        if os.path.lexists(path): marker(read(path))
        atomic(path,x,root+'/'+request_id)
        sync_directory(root+'/'+request_id)
    x=marker(read(path))
    if mode != 'marker-clear': return x
    if owner['release'] != x['release']: raise ValueError('marker release')
    os.unlink(path); sync_directory(root)
    return x

def days(x): return 180 if x['kind'] == 'account-delete' else 30
def expired(x): return x['kind'] == 'account-delete' and utc() >= parse(x['evidenceAt'])+datetime.timedelta(days=180)
def erase(x):
    target='reviewId' if 'reviewId' in x['action'] else 'reportedSlug'
    x['action'].update({target:None},userId=None,shownSlugs=[],returnedSlugs=[],writeOutcome='evidence_expired',publicVerification='expired')
    x['confirmation']=None; x['challenge']=None; x['proofReceipt']=None
    return x

def output(x):
    if expired(x): x=erase(x)
    data=json.dumps({k:x[k] for k in public_keys.split()},separators=(',',':'))
    if len(data)>16384: raise ValueError('output size')
    print(data)

try:
    if mode == 'envelope':
        print(json.dumps(envelope(payload(4096)),separators=(',',':'))); sys.exit(0)
    if mode == 'wire':
        x=payload(16384)
        exact(x,public_keys); public(x)
        print(json.dumps(x,separators=(',',':'))); sys.exit(0)
    safe(root,True)
    if mode not in ('new','save','check','prune','read','load','marker-write','marker-read','marker-clear'): raise ValueError('mode')
    if mode not in ('new','prune') and not identifier(request_id): raise ValueError('id')
    if mode.startswith('marker-'):
        safe(root+'/'+request_id,True)
        print(json.dumps(marker_mode(),separators=(',',':'))); sys.exit(0)
    if mode in ('read','load'):
        path=root+'/'+request_id
        try: safe(path,True)
        except FileNotFoundError:
            print('not_found',file=sys.stderr); sys.exit(1)
        x=state(read(path+'/state.json'))
        if x['requestId'] != request_id: raise ValueError('identity')
        if mode == 'read': output(x)
        else:
            if expired(x): x=erase(x)
            print(json.dumps(x,separators=(',',':')))
        sys.exit(0)
    lockpath=root+'/.admission.lock'
    fd=os.open(lockpath,os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
    safe(lockpath); fcntl.flock(fd,fcntl.LOCK_EX)
    records=[]; total=usage(records)
    if mode == 'prune':
        for path,x in records:
            request_lock=os.open(path+'/.request.lock',os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
            safe(path+'/.request.lock')
            try: fcntl.flock(request_lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
            except BlockingIOError:
                os.close(request_lock); continue
            x=state(read(path+'/state.json'))
            if expired(x):
                x=erase(x)
                atomic(path+'/state.json',x)
            for entry in os.scandir(path):
                if entry.name == 'output' or entry.name.startswith('.write-'): os.unlink(entry.path)
                if not entry.name.startswith('audit-'): continue
                event=read(entry.path)
                if utc()>=parse(event['at'])+datetime.timedelta(days=days(x)): os.unlink(entry.path)
            if x['closureQuiescent'] and not x['reserved'] and x['attempts'] and all(a['stopped'] and utc()>=parse(a['startedAt'])+datetime.timedelta(days=30) for a in x['attempts']):
                x['attempts']=[]; atomic(path+'/state.json',x)
            if x['kind'] in ROTATIONS and x['rotation']['failuresAt'] is not None and utc()>=parse(x['rotation']['failuresAt'])+datetime.timedelta(days=30):
                x['rotation'].update(failures=[],failureCount=0,failuresAt=None); atomic(path+'/state.json',x)
            sync_directory(path)
            os.close(request_lock)
        sys.exit(0)
    x=state(payload())
    if mode == 'new':
        if total+2097152>67108864: raise ValueError('capacity')
        request_id=x['requestId']; path=root+'/'+request_id
        os.mkdir(path,0o700); atomic(path+'/state.json',x)
        sync_directory(root)
    else:
        path=root+'/'+request_id; safe(path,True)
        old=state(read(path+'/state.json'))
        if expired(old): x=erase(x)
        if x['requestId'] != request_id: raise ValueError('identity')
        actual=sum(e.stat(follow_symlinks=False).st_size for e in os.scandir(path))
        charge=max(2097152,actual) if old['reserved'] or not old['closureQuiescent'] else actual
        if x['reserved'] and total-charge+2097152>67108864: raise ValueError('capacity')
        if not x['reserved'] and not x['closureQuiescent']: raise ValueError('uncertain closure')
        event={'at':stamp(utc()),'requestId':request_id,'kind':x['kind'],'phase':x['phase'],'outcome':x['outcome'],'action':x['action']}
        growth=len(json.dumps(event).encode())+2*len(json.dumps(x).encode())+4096
        if actual+growth>2097152 or total-charge+max(actual+growth,2097152 if x['reserved'] else 0)>67108864: raise ValueError('capacity')
        if mode == 'save':
            atomic(path+'/audit-'+secrets.token_hex(16)+'.json',event)
            atomic(path+'/state.json',x)
    print(json.dumps(x,separators=(',',':')))
except (ValueError,TypeError,KeyError,OSError,OverflowError,RecursionError):
    print('protocol_failed',file=sys.stderr); sys.exit(1)
PY
}

operation_review_text_valid() {
  local LC_ALL=C text=$1 line count=0 pattern
  ((${#text} <= 65536)) && [[ $text == *$'\n' && $text != *[!$'\n'' '-'~']* ]] || return 1
  pattern="^review id=$2 saved=[0-9]{4}(-[0-9]{2}){2}T([0-9]{2}:){2}[0-9]{2}Z name=\"([^\"\\]|\\\\.)*\"\$"
  while [[ -n $text ]]; do
    line=${text%%$'\n'*} text=${text#*$'\n'}
    ((++count <= 22)) && [[ $line =~ $pattern ]] || return 1
    pattern='^comment "([^"\\]|\\.)*"$'
  done
}
operation_review_lines_valid() {
  local file=$1 text
  [[ -f $file && $(wc -c <"$file") -le 65536 ]] || return 1
  [[ $(LC_ALL=C tr -d '\n -~' <"$file" | wc -c) -eq 0 ]] || return 1
  text=$(cat "$file" && echo x) || return 1
  operation_review_text_valid "${text%x}" "$2"
}
operation_envelope() { operation_state envelope '' 3<<<"$1"; }
operation_load() {
  local next
  next=$(operation_state load "$1") && state=$next
}
operation_save() {
  local next
  next=$(operation_state save "$id" 3<<<"$state") && state=$next
}
operation_set() {
  local next
  next=$(jq -e "$@" <<<"$state") && state=$next
}
operation_change() { operation_set "$@" && operation_save; }
operation_output() { operation_state read "$1"; }
