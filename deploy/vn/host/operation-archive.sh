#!/usr/bin/env bash
set -euo pipefail
umask 077
ulimit -c 0

operation_archive() {
  python3 - "$@" 3<&0 <<'PY'
import base64, datetime, hashlib, io, json, os, re, stat, sys, tarfile
mode, root, *extra = sys.argv[1:]
KEY = r'tk1_[A-Za-z0-9_-]{21}[AQgw]'
HEX = r'[0-9a-f]{64}'
ID = r'[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]'
NUMBER = r'(0|[1-9][0-9]{0,2})'
LIMIT = 8388608
def pairs(items):
    out={}
    for key,value in items:
        if key in out: raise ValueError('duplicate')
        out[key]=value
    return out
def decode(raw,limit):
    if len(raw) > limit: raise ValueError('size')
    return json.loads(raw,object_pairs_hook=pairs)
def exact(x,keys):
    if not isinstance(x,dict) or set(x) != set(keys.split()): raise ValueError('fields')
def match(pattern,x):
    if not isinstance(x,str) or not re.fullmatch(pattern,x): raise ValueError('value')
    return x
def digest(raw): return hashlib.sha256(raw).hexdigest()
def canonical(text):
    if not re.fullmatch(rb'[A-Za-z0-9_-]{43}',text): raise ValueError('key')
    raw=base64.urlsafe_b64decode(text+b'=')
    if base64.urlsafe_b64encode(raw).rstrip(b'=') != text: raise ValueError('key')
    return raw
def derived(text):
    return 'tk1_'+base64.urlsafe_b64encode(hashlib.sha256(b'aboutme.totp.key-id.v1\0'+canonical(text)).digest()[:16]).rstrip(b'=').decode()
def directory(path):
    s=os.lstat(path)
    if not stat.S_ISDIR(s.st_mode) or s.st_uid != 0 or stat.S_IMODE(s.st_mode) != 0o700: raise ValueError('directory')
def load(path,limit=45):
    with os.fdopen(os.open(path,os.O_RDONLY|os.O_NOFOLLOW),'rb') as f:
        s=os.fstat(f.fileno())
        if not stat.S_ISREG(s.st_mode) or s.st_uid != 0 or stat.S_IMODE(s.st_mode) != 0o400: raise ValueError('file')
        return f.read(limit)
def number(tag):
    m=re.fullmatch(r'v'+NUMBER+r'\.'+NUMBER+r'\.'+NUMBER,match(r'v[0-9.]+',tag))
    if not m: raise ValueError('tag')
    return sum(int(n)*v for n,v in zip(m.groups(),(1000000,1000,1)))
def release(x):
    exact(x,'caddy_image maintenance_image maintenance_number maintenance_tag release_number release_tag server_image web_image')
    for prefix in ('release','maintenance'):
        if type(x[prefix+'_number']) != int or x[prefix+'_number'] != number(x[prefix+'_tag']): raise ValueError('release')
    for name,component in (('server','server'),('web','web'),('caddy','caddy'),('maintenance','caddy')):
        match(r'ghcr\.io/(?:dannyota|dntmakers)/aboutme-'+component+r'@sha256:'+HEX,x[name+'_image'])
    if len({x[name+'_image'].split('/')[1] for name in ('server','web','caddy')}) != 1: raise ValueError('owner')
def ring(x):
    exact(x,'active previous')
    entries=[x['active']]+([] if x['previous'] is None else [x['previous']])
    for entry in entries:
        exact(entry,'slot keyId'); match(r'[ab]',entry['slot']); match(KEY,entry['keyId'])
    if len({e['slot'] for e in entries}) != len(entries) or len({e['keyId'] for e in entries}) != len(entries): raise ValueError('ring')
    return entries
def union(m):
    slots={}
    for entry in ring(m['totpBefore'])+ring(m['totpAfter']):
        if slots.setdefault(entry['keyId'],entry['slot']) != entry['slot']: raise ValueError('slot')
    if len(slots) > 2 or len(set(slots.values())) != len(slots): raise ValueError('union')
    return slots
def manifest(m,files):
    exact(m,'schemaVersion requestId kind createdAt purpose release minimumRelease totpBefore totpAfter viewKeys files')
    if type(m['schemaVersion']) != int or m['schemaVersion'] != 1: raise ValueError('version')
    match(ID,m['requestId'])
    if m['kind'] not in ('totp-rotate','view-pass-rotate') or m['purpose'] not in ('switch','retire'): raise ValueError('kind')
    datetime.datetime.strptime(match(r'\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ',m['createdAt']),'%Y-%m-%dT%H:%M:%SZ')
    release(m['release'])
    if type(m['minimumRelease']) != int or m['minimumRelease'] < 0: raise ValueError('floor')
    before,after=m['totpBefore'],m['totpAfter']; slots=union(m)
    if m['kind'] == 'view-pass-rotate':
        if m['purpose'] != 'switch' or before != after: raise ValueError('view ring')
    elif m['purpose'] == 'switch':
        if before['previous'] is not None or after['previous'] != before['active']: raise ValueError('switch ring')
    elif before['previous'] is None or after != {'active':before['active'],'previous':None}: raise ValueError('retire ring')
    if not isinstance(m['files'],list) or not 1 <= len(m['files']) <= 4096 or not isinstance(m['viewKeys'],list): raise ValueError('files')
    names=[]
    for entry in m['files']:
        exact(entry,'path sha256'); match(HEX,entry['sha256'])
        match(r'keys/totp/'+KEY+r'|keys/view/'+HEX,entry['path']); names.append(entry['path'])
    views=[]
    for entry in m['viewKeys']:
        exact(entry,'sha256 restoreState'); views.append(match(HEX,entry['sha256']))
        if entry['restoreState'] != 'retired': raise ValueError('view state')
    if names != sorted(set(names)) or views != sorted(set(views)): raise ValueError('order')
    if {n.split('/')[2] for n in names if n.startswith('keys/view/')} != set(views): raise ValueError('view files')
    if not {'keys/totp/'+k for k in slots} <= set(names): raise ValueError('ring files')
    if files is None: return
    if set(files) != set(names): raise ValueError('file set')
    for entry in m['files']:
        text=files[entry['path']]; name=entry['path'].split('/')[2]
        if digest(text) != entry['sha256'] or name != (derived(text) if '/totp/' in entry['path'] else digest(text)): raise ValueError('content')
        canonical(text)
def pack(raw,files):
    out=io.BytesIO()
    with tarfile.open(fileobj=out,mode='w',format=tarfile.USTAR_FORMAT) as tar:
        for name,text in [('manifest.json',raw)]+sorted(files.items()):
            info=tarfile.TarInfo(name); info.size=len(text); info.mode=0o400
            tar.addfile(info,io.BytesIO(text))
    data=out.getvalue()
    if len(raw) > 1048576 or len(data) > LIMIT: raise ValueError('size')
    return data
def build(request):
    exact(request,'requestId kind purpose release minimumRelease totpBefore totpAfter stagedKeyId')
    directory(root)
    staging=root+'/staging/'+match(ID,request['requestId']); directory(root+'/staging'); directory(staging)
    staged_name='totp-key' if request['kind'] == 'totp-rotate' else 'view-key'
    def key(path):
        text=load(path)
        if text.endswith(b'\n'): text=text[:-1]
        canonical(text); return text
    staged=key(staging+'/'+staged_name); files={}
    if request['stagedKeyId'] != (derived(staged) if staged_name == 'totp-key' else 'vp1_'+request['requestId']): raise ValueError('staged key')
    if staged_name == 'totp-key' and request['totpAfter']['active']['keyId'] != derived(staged): raise ValueError('staged ring')
    totp=[root+'/totp-key-'+slot for slot in 'ab']+([staging+'/totp-key'] if staged_name == 'totp-key' else [])
    if os.path.lexists(root+'/archive'):
        directory(root+'/archive')
        for entry in sorted(os.scandir(root+'/archive'),key=lambda e:e.name):
            if entry.name.startswith('.rotation-'): continue
            if derived(key(entry.path)) != entry.name: raise ValueError('archive')
            totp.append(entry.path)
    for path in totp:
        if os.path.lexists(path):
            text=key(path); files['keys/totp/'+derived(text)]=text
    for entry in ring(request['totpBefore'])+ring(request['totpAfter']):
        path=root+'/totp-key-'+entry['slot']
        current=derived(key(path)) if os.path.lexists(path) else None
        if entry['keyId'] not in (current,derived(staged) if staged_name == 'totp-key' else None): raise ValueError('live ring')
    views=set()
    for path in [root+'/view-pass-key']+([staging+'/view-key'] if staged_name == 'view-key' else []):
        text=key(path); views.add(digest(text)); files['keys/view/'+digest(text)]=text
    m={'schemaVersion':1,**{k:request[k] for k in ('requestId','kind','purpose','release','minimumRelease','totpBefore','totpAfter')},
       'createdAt':datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ'),
       'viewKeys':[{'sha256':v,'restoreState':'retired'} for v in sorted(views)],
       'files':[{'path':n,'sha256':digest(files[n])} for n in sorted(files)]}
    manifest(m,files)
    return pack(json.dumps(m,separators=(',',':')).encode(),files)
def unpack(data):
    if len(data) > LIMIT: raise ValueError('size')
    files={}; raw=None
    with tarfile.open(fileobj=io.BytesIO(data),mode='r:') as tar:
        for info in tar:
            if not info.isreg() or info.name in files or (info.name == 'manifest.json') != (raw is None): raise ValueError('entry')
            if info.size > (1048576 if raw is None else 43): raise ValueError('entry size')
            text=tar.extractfile(info).read()
            if raw is None: raw=text
            else: files[info.name]=text
    if raw is None: raise ValueError('manifest')
    m=decode(raw,1048576); manifest(m,files)
    if pack(raw,files) != data: raise ValueError('noncanonical archive')
    return raw,files
def write(path,text):
    with os.fdopen(os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW,0o400),'wb') as f:
        f.write(text); f.flush(); os.fsync(f.fileno())
def sync(path):
    fd=os.open(path,os.O_DIRECTORY)
    try: os.fsync(fd)
    finally: os.close(fd)
try:
    if extra: raise ValueError('mode')
    with os.fdopen(3,'rb') as f: data=f.read(LIMIT+1)
    if mode == 'build':
        sys.stdout.buffer.write(build(decode(data,16384))); sys.stdout.buffer.flush()
    elif mode == 'unpack':
        directory(root)
        if os.listdir(root): raise ValueError('destination')
        raw,files=unpack(data)
        for path in ('/keys','/keys/totp'): os.mkdir(root+path,0o700)
        for name,text in files.items():
            if name.startswith('keys/totp/'): write(root+'/'+name,text)
        write(root+'/manifest.json',raw)
        for path in ('/keys/totp','/keys',''): sync(root+path)
    elif mode == 'ring':
        directory(root)
        m=decode(load(root+'/manifest.json',1048577),1048576); manifest(m,None); slots=union(m)
        rows=set(data.decode('ascii').split())
        for row in rows: match(KEY,row)
        if len(rows) > 2 or not rows <= set(slots): raise ValueError('inventory')
        for key in slots:
            if derived(load(root+'/keys/totp/'+key)) != key: raise ValueError('content')
        active=m['totpAfter']['active']
        other=[{'slot':slot,'keyId':key} for key,slot in slots.items() if key != active['keyId']]
        print(json.dumps({'active':active,'previous':other[0] if other else None},separators=(',',':')))
    else: raise ValueError('mode')
except (ValueError,TypeError,KeyError,IndexError,AttributeError,OSError,OverflowError,RecursionError,tarfile.TarError):
    print('protocol_failed',file=sys.stderr); sys.exit(1)
PY
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  [[ $EUID == 0 && $# == 2 ]] || {
    echo 'usage: operation-archive.sh build <secrets-dir> | unpack <empty-dir> | ring <unpacked-dir>' >&2
    exit 2
  }
  operation_archive "$@"
fi
