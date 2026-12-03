import pathlib,subprocess,hashlib,json,os,time,datetime
root=pathlib.Path('/home/codex/telescope');out=root/'artifacts/2026-12-03-mega-step/build'
def source_manifest():
 files={}
 for module in ['mount-service','wasd']:
  for p in (root/'apps'/module).rglob('*'):
   if not p.is_file() or '/bin/' in str(p) or p.name.endswith('_test.go'):continue
   if p.suffix in ['.go','.proto'] or p.name in ['go.mod','go.sum','config.example.json']:
    files[str(p.relative_to(root))]=hashlib.sha256(p.read_bytes()).hexdigest()
 return files
before=source_manifest();(out/'source-before.json').write_text(json.dumps(before,indent=2)+'\n')
specs=[('mount-service','mount-service','1.3.0','0'),('mount-service','mountctl','1.3.0','0'),('wasd','wasd','0.2.3','1')];results=[]
for module,name,version,cgo in specs:
 env=os.environ.copy();env.update({'GOTOOLCHAIN':'local','GOPROXY':'off','GOSUMDB':'off','CGO_ENABLED':cgo,'GOOS':'linux','GOARCH':'amd64','GOAMD64':'v1'})
 dest=root/'apps'/module/'bin'/name;dest.parent.mkdir(exist_ok=True)
 args=['go','build','-mod=readonly','-buildvcs=false','-trimpath']
 if cgo=='1':args+=['-tags','x11']
 args+=['-ldflags','-X main.version='+version,'-o',str(dest),'./cmd/'+name]
 started=time.monotonic()
 with (out/('build-'+name+'.log')).open('w') as log:r=subprocess.run(args,cwd=root/'apps'/module,env=env,stdout=log,stderr=subprocess.STDOUT)
 rec={'name':name,'version':version,'path':str(dest.relative_to(root)),'argv':args,'env':{k:env[k] for k in ['GOTOOLCHAIN','GOPROXY','GOSUMDB','CGO_ENABLED','GOOS','GOARCH','GOAMD64']},'rc':r.returncode,'seconds':round(time.monotonic()-started,3)}
 if r.returncode==0:rec.update({'size_bytes':dest.stat().st_size,'sha256':hashlib.sha256(dest.read_bytes()).hexdigest()})
 results.append(rec);(out/'binaries.json').write_text(json.dumps({'status':'BUILDING' if r.returncode==0 else 'BUILD FAILED','binaries':results},indent=2)+'\n')
 if r.returncode:raise SystemExit(r.returncode)
after=source_manifest();(out/'source-after.json').write_text(json.dumps(after,indent=2)+'\n');assert before==after,'production source changed while building'
(out/'binaries.json').write_text(json.dumps({'status':'LOCAL BUILD PASS; ABI/CLI AUDIT PENDING; NOT A HARDWARE/RELEASE CLAIM','built_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'source_inputs':len(before),'source_unchanged':True,'binaries':results},indent=2)+'\n')
for r in results:print(r['name'],r['sha256'],r['size_bytes'],r['seconds'],flush=True)
