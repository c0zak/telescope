import pathlib,subprocess,shlex,json,hashlib,datetime
root=pathlib.Path('/home/codex/telescope');out=root/'artifacts/2026-12-03-mega-hardware/raw';src=root/'apps/wasd/bin/wasd';expected='10020ca97e0264f93a9c7d9b27c3d0aa9eb709866d30874ebe925aa2d8764fe0';data=src.read_bytes();assert hashlib.sha256(data).hexdigest()==expected
opts=['-T','-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
script='''import pathlib,sys,os,json,hashlib,uuid,subprocess
base=pathlib.Path('/tmp/eq3-mega-host-1.3.0-cb6rggws');assert base.is_dir() and not base.is_symlink();assert base.stat().st_uid==os.getuid() and base.stat().st_mode&0o777==0o700
b=sys.stdin.buffer.read();assert hashlib.sha256(b).hexdigest()==EXPECTED
p=base/'wasd'
if p.exists():
 if not p.is_file() or p.is_symlink() or hashlib.sha256(p.read_bytes()).hexdigest()!=EXPECTED:p=base/('wasd-0.2.3-10020ca9-'+uuid.uuid4().hex[:8])
if not p.exists():
 fd=os.open(str(p),os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o700)
 with os.fdopen(fd,'wb') as f:f.write(b)
assert hashlib.sha256(p.read_bytes()).hexdigest()==EXPECTED
checks=[]
for flag in ['--version','--help']:
 r=subprocess.run([str(p),flag],capture_output=True,text=True,timeout=10);checks.append({'argv':[str(p),flag],'rc':r.returncode,'stdout':r.stdout,'stderr':r.stderr});assert r.returncode==0,(flag,r.stderr)
print(json.dumps({'path':str(p),'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'mode':oct(p.stat().st_mode&0o777),'checks':checks,'gui_launched':False,'service_modified':False,'tty_or_rpc_opened':False}))
'''.replace('EXPECTED',repr(expected))
cmd='python3 -c '+shlex.quote(script);args=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',cmd])];r=subprocess.run(args,input=data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=90);assert r.returncode==0,(r.returncode,r.stdout.decode(errors='replace'),r.stderr.decode(errors='replace'));result=json.loads(r.stdout);result['completed_at_utc']=datetime.datetime.now(datetime.timezone.utc).isoformat();(out/'wasd-launch-stage.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps({k:v for k,v in result.items() if k!='checks'},indent=2));print('CLI return codes',[x['rc'] for x in result['checks']])
