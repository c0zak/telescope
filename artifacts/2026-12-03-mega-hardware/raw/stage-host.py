import pathlib,subprocess,shlex,json,hashlib,time
root=pathlib.Path('/home/codex/telescope');out=root/'artifacts/2026-12-03-mega-hardware/raw'
opts=['-T','-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
def remote(script,data=None):
 command='python3 -c '+shlex.quote(script);args=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',command])]
 r=subprocess.run(args,input=data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=60)
 assert r.returncode==0,(r.returncode,r.stdout.decode(errors='replace'),r.stderr.decode(errors='replace'))
 return json.loads(r.stdout)
expected={'mount-service':'625bb8afa5fb34a7849684abf7df3ddef66edd952544d811523f94ca89a410b3','mountctl':'45aea41942492ce780ac5ef1859905421a2cce3d6bc852f3929951d971d473ea'}
local={}
for name,h in expected.items():
 p=root/'apps/mount-service/bin'/name;b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==h;local[name]={'path':str(p.relative_to(root)),'sha256':h,'bytes':len(b)}
# Preserve source binding supplied by the accepted canonical build, without rebuilding.
manifest=json.loads((root/'artifacts/2026-12-03-mega-step/build/source-before.json').read_text());source={k:v for k,v in manifest.items() if k.startswith('apps/mount-service/')}
for n,h in source.items():assert hashlib.sha256((root/n).read_bytes()).hexdigest()==h,n
created=remote("import tempfile,os,json,pathlib; p=tempfile.mkdtemp(prefix='eq3-mega-host-1.3.0-',dir='/tmp'); s=os.stat(p); assert s.st_uid==os.getuid() and s.st_mode&0o777==0o700; print(json.dumps({'stage':p,'uid':s.st_uid,'mode':oct(s.st_mode&0o777)}))")
stage=created['stage'];assert stage.startswith('/tmp/eq3-mega-host-1.3.0-')
result={'status':'STAGING','directory':created,'local_binaries':local,'source_bindings':source,'transferred':[]}
(out/'host-stage.json').write_text(json.dumps(result,indent=2)+'\n')
for name,metadata in local.items():
 path=stage+'/'+name
 script="import pathlib,sys,os,json,hashlib; p=pathlib.Path("+repr(path)+"); b=sys.stdin.buffer.read(); assert len(b)=="+str(metadata['bytes'])+"; assert hashlib.sha256(b).hexdigest()=="+repr(metadata['sha256'])+"; fd=os.open(str(p),os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o700); f=os.fdopen(fd,'wb'); f.write(b); f.close(); print(json.dumps({'path':str(p),'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'mode':oct(p.stat().st_mode&0o777)}))"
 transferred=remote(script,(root/metadata['path']).read_bytes());result['transferred'].append(transferred);(out/'host-stage.json').write_text(json.dumps(result,indent=2)+'\n')
script='''import pathlib,subprocess,json,os,tempfile
stage=pathlib.Path(STAGE)
checks=[]
for name in ['mount-service','mountctl']:
 p=stage/name
 for flag in ['--version','--help']:
  r=subprocess.run([str(p),flag],capture_output=True,text=True,timeout=10)
  checks.append({'argv':[str(p),flag],'rc':r.returncode,'stdout':r.stdout,'stderr':r.stderr})
  assert r.returncode==0,(name,flag,r.stderr)
print(json.dumps(checks))
'''.replace('STAGE',repr(stage))
checks=remote(script);result['cli_checks']=checks;result['status']='TWO STATIC CANONICAL BINARIES STAGED AND SHA/CLI VERIFIED; SERVICE NOT STARTED; SERIAL NOT OPENED';result['proposed_socket']='/run/user/1000/eq3-mega-1.3.0/mount.sock';result['runtime_directory_created']=False
(out/'host-stage.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps({'directory':created,'transferred':result['transferred'],'cli_returncodes':[x['rc'] for x in checks],'status':result['status']},indent=2))
