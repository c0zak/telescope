import datetime,hashlib,json,os,subprocess,tempfile
from pathlib import Path
PROJECT=Path('/home/codex/telescope');ROOT=PROJECT/'artifacts/2026-12-02-mega-pinmap';RAW=ROOT/'raw'
frozen=json.loads((RAW/'build-source-frozen-manifest.json').read_text())
def verify_source():
 current={}
 for app in ['wasd','mount-service']:
  root=PROJECT/'apps'/app
  for p in sorted(root.rglob('*')):
   if p.is_file() and ((p.suffix in ('.go','.proto') and not p.name.endswith('_test.go')) or p.name in ['go.mod','go.sum']):
    if any(part in ('bin','.build','build','dist') for part in p.relative_to(root).parts):continue
    current[str(p.relative_to(PROJECT))]=hashlib.sha256(p.read_bytes()).hexdigest()
 assert current==frozen['files'],'production source changed since explicit freeze'
verify_source()
summary={'freeze_id':frozen['freeze_id'],'source_sha256':frozen['source_sha256'],'source_unchanged_before_build':True,'scope':'LOCAL build/ELF/help/version only; no SSH,target,API,Serial,realGUI','binaries':{}}
for name,app,cgo,version,version_text in [('mount-service','mount-service','0','1.2.1','mount-service 1.2.1'),('mountctl','mount-service','0','1.2.1','mountctl 1.2.1'),('wasd','wasd','1','0.2.2','eq3-wasd 0.2.2')]:
 verify_source();work=PROJECT/'apps'/app;(work/'bin').mkdir(exist_ok=True)
 env={**os.environ,'CGO_ENABLED':cgo,'GOOS':'linux','GOARCH':'amd64','GOAMD64':'v1','GOTOOLCHAIN':'local','GOPROXY':'off','GOWORK':'off'}
 cmd=['go','build','-trimpath','-mod=readonly']+(['-tags','x11'] if cgo=='1' else [])+['-ldflags','-X main.version='+version,'-o','bin/'+name,'./cmd/'+name]
 started=datetime.datetime.now(datetime.timezone.utc).isoformat()
 with (RAW/('build-'+name+'.stdout')).open('w') as out,(RAW/('build-'+name+'.stderr')).open('w') as err:r=subprocess.run(cmd,cwd=work,env=env,stdout=out,stderr=err,timeout=240)
 assert r.returncode==0,(name,r.returncode)
 verify_source();binary=work/'bin'/name;sha=hashlib.sha256(binary.read_bytes()).hexdigest();prefix='build-'+name+'-'+sha[:12]
 results={}
 for label,args in {'file':['file',str(binary)],'header':['readelf','-W','-h',str(binary)],'program':['readelf','-W','-l',str(binary)],'dynamic':['readelf','-W','-d',str(binary)],'versions':['readelf','-W','-V',str(binary)],'buildinfo':['go','version','-m',str(binary)]}.items():
  p=subprocess.run(args,text=True,capture_output=True,env=env,timeout=15);assert p.returncode==0,(name,label,p.stderr);results[label]={'argv':args,'exit':p.returncode,'stdout':p.stdout,'stderr':p.stderr};(RAW/(prefix+'-'+label+'.txt')).write_text(p.stdout+p.stderr)
 info=results['buildinfo']['stdout']
 for token in ['CGO_ENABLED='+cgo,'GOOS=linux','GOARCH=amd64','GOAMD64=v1','-trimpath=true','go1.24.4']:assert token in info,(name,token)
 if cgo=='0':
  assert 'statically linked' in results['file']['stdout'];assert 'INTERP' not in results['program']['stdout'];assert '(NEEDED)' not in results['dynamic']['stdout'];assert 'GLIBC_' not in results['versions']['stdout']
 else:
  p=subprocess.run(['python3',str(RAW/'build-wasd-elf-audit.py'),'--binary',str(binary),'--expected-sha256',sha,'--source-freeze-id',frozen['freeze_id']],text=True,capture_output=True,timeout=60)
  (RAW/'build-wasd-abi.stdout').write_text(p.stdout);(RAW/'build-wasd-abi.stderr').write_text(p.stderr);assert p.returncode==0,('WASD ABI',p.returncode,p.stdout,p.stderr)
 cli=[]
 with tempfile.TemporaryDirectory(prefix='mega-'+name+'-safe-cli-') as td:
  cli_env={**os.environ,'HOME':td,'XDG_CONFIG_HOME':td,'XDG_CACHE_HOME':td,'XDG_STATE_HOME':td,'XDG_RUNTIME_DIR':td}
  for key in ['DISPLAY','WAYLAND_DISPLAY','XAUTHORITY']:cli_env.pop(key,None)
  for arg in ['--help','--version']:
   p=subprocess.run([str(binary),arg],cwd=td,env=cli_env,text=True,capture_output=True,timeout=10);item={'argv':[str(binary),arg],'exit':p.returncode,'stdout':p.stdout,'stderr':p.stderr};cli.append(item);(RAW/(prefix+'-'+arg[2:]+'.txt')).write_text('STDOUT:\n'+p.stdout+'\nSTDERR:\n'+p.stderr);assert p.returncode==0,item
   if arg=='--version':assert p.stdout.strip()==version_text,item
  assert not list(Path(td).rglob('*')),'safe CLI created files'
 verify_source();assert hashlib.sha256(binary.read_bytes()).hexdigest()==sha
 item={'path':str(binary),'version':version,'version_stdout':version_text,'sha256':sha,'bytes':binary.stat().st_size,'started_utc':started,'finished_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'build_command':cmd,'environment':{key:env[key] for key in ['CGO_ENABLED','GOOS','GOARCH','GOAMD64','GOTOOLCHAIN','GOPROXY','GOWORK']},'build_exit':r.returncode,'elf_profile':'static CGO0/noGLIBC' if cgo=='0' else 'dynamic CGO1/Fyne/X11; historical ABI preflight only','safe_cli':cli,'safe_cli_created_files':False,'source_unchanged_after_audit':True,'raw_prefix':prefix}
 (RAW/(prefix+'-manifest.json')).write_text(json.dumps({'binary':item,'read_checks':results},indent=2)+'\n');summary['binaries'][name]=item;(RAW/'build-final-binaries.json').write_text(json.dumps(summary,indent=2)+'\n')
 print('READY',name,version,sha,binary.stat().st_size,flush=True)
summary['source_unchanged_after_all_builds']=True;summary['kepler_firmware_reference']=frozen['kepler_firmware_reference'];summary['finished_utc']=datetime.datetime.now(datetime.timezone.utc).isoformat();(RAW/'build-final-binaries.json').write_text(json.dumps(summary,indent=2)+'\n');print(json.dumps(summary,indent=2),flush=True)
