import datetime,hashlib,json,os,subprocess,tempfile
from pathlib import Path
PROJECT=Path('/home/codex/telescope');ROOT=PROJECT/'artifacts/2026-12-02-wasd/focus-fix';RAW=ROOT/'raw';APP=PROJECT/'apps/wasd'
frozen=json.loads((RAW/'build-source-frozen-manifest.json').read_text())
def verify_source():
 current={}
 for app in ['wasd','mount-service']:
  root=PROJECT/'apps'/app
  for p in sorted(root.rglob('*')):
   if p.is_file() and ((p.suffix=='.go' and not p.name.endswith('_test.go')) or p.name in ['go.mod','go.sum']):
    if any(part in ('bin','.build','build','dist') for part in p.relative_to(root).parts):continue
    current[str(p.relative_to(PROJECT))]=hashlib.sha256(p.read_bytes()).hexdigest()
 assert current==frozen['files'],'production source changed since explicit freeze'
verify_source();(APP/'bin').mkdir(exist_ok=True)
env={**os.environ,**frozen['environment']};start=datetime.datetime.now(datetime.timezone.utc).isoformat()
with (RAW/'build-final.stdout').open('w') as out,(RAW/'build-final.stderr').open('w') as err:
 r=subprocess.run(frozen['command'],cwd=APP,env=env,stdout=out,stderr=err,timeout=240)
assert r.returncode==0,('build failed',r.returncode)
verify_source();binary=APP/'bin/wasd';sha=hashlib.sha256(binary.read_bytes()).hexdigest()
identity={'freeze_id':frozen['freeze_id'],'source_sha256':frozen['source_sha256'],'source_unchanged_after_build':True,'started_utc':start,'finished_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'build_command':frozen['command'],'environment':frozen['environment'],'binary':str(binary),'bytes':binary.stat().st_size,'sha256':sha,'build_exit':r.returncode}
(RAW/'build-final-identity.json').write_text(json.dumps(identity,indent=2)+'\n')
r=subprocess.run(['python3',str(RAW/'wasd-elf-audit.py'),'--binary',str(binary),'--expected-sha256',sha,'--source-freeze-id',frozen['freeze_id']],text=True,capture_output=True,timeout=60)
(RAW/'build-audit.stdout').write_text(r.stdout);(RAW/'build-audit.stderr').write_text(r.stderr)
identity['abi_audit_exit']=r.returncode
if r.returncode:print('ABI_AUDIT_RESULT',r.returncode,r.stdout,r.stderr,flush=True)
help_results=[]
with tempfile.TemporaryDirectory(prefix='eq3-wasd-safe-cli-') as td:
 cli_env={**os.environ,'HOME':td,'XDG_CONFIG_HOME':td,'XDG_CACHE_HOME':td,'XDG_STATE_HOME':td,'XDG_RUNTIME_DIR':td}
 for key in ['DISPLAY','WAYLAND_DISPLAY','XAUTHORITY']:cli_env.pop(key,None)
 for arg in ['--help','--version']:
  res=subprocess.run([str(binary),arg],cwd=td,env=cli_env,text=True,capture_output=True,timeout=10)
  record={'argv':[str(binary),arg],'exit':res.returncode,'stdout':res.stdout,'stderr':res.stderr,'display_variables_removed':True};help_results.append(record)
  (RAW/('build-'+sha[:12]+'-'+arg[2:]+'.txt')).write_text('STDOUT:\n'+res.stdout+'\nSTDERR:\n'+res.stderr)
  assert res.returncode==0,record
  if arg=='--version':assert res.stdout.strip()=='eq3-wasd 0.1.1-dev',record
 created=[str(p.relative_to(td)) for p in Path(td).rglob('*')];assert not created,created
identity['safe_cli']=help_results;identity['safe_cli_created_files']=[]
assert hashlib.sha256(binary.read_bytes()).hexdigest()==sha
verify_source();identity['source_unchanged_after_audit']=True
(RAW/'build-final-identity.json').write_text(json.dumps(identity,indent=2)+'\n')
print(json.dumps(identity,indent=2),flush=True)
raise SystemExit(r.returncode)
