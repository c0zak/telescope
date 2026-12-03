import pathlib,subprocess,re,json,os,tempfile,hashlib
root=pathlib.Path('/home/codex/telescope');out=root/'artifacts/2026-12-03-mega-step/build';data=json.loads((out/'binaries.json').read_text());checks=[]
def run(args,env=None):
 r=subprocess.run(args,capture_output=True,text=True,env=env,timeout=20);return {'argv':args,'rc':r.returncode,'stdout':r.stdout,'stderr':r.stderr}
def versions(text,prefix):return sorted(set(re.findall(r'\b'+prefix+r'_[0-9.]+',text)),key=lambda s:tuple(map(int,s.split('_',1)[1].split('.'))))
def imports(s):
 a=[]
 for l in s.splitlines():
  if '*UND*' in l:a.append(' '.join(l.split()[3:]))
 return sorted(a)
for b in data['binaries']:
 path=str(root/b['path']);name=b['name'];audit={}
 for label,args in [('file',['file',path]),('buildinfo',['go','version','-m',path]),('program-headers',['readelf','-W','-l',path]),('dynamic',['readelf','-W','-d',path]),('symbols',['objdump','-T',path])]:
  r=run(args);(out/(name+'-'+label+'.txt')).write_text(r['stdout']+r['stderr']);audit[label]=r
 needed=re.findall(r'Shared library: \[([^\]]+)\]',audit['dynamic']['stdout']);static='INTERP' not in audit['program-headers']['stdout'] and not needed
 entry={'name':name,'sha256':b['sha256'],'size_bytes':b['size_bytes'],'interpreter_present':'INTERP' in audit['program-headers']['stdout'],'dt_needed':needed,'static_no_loader_or_shared_dependencies':static,'glibc_versions':versions(audit['symbols']['stdout'],'GLIBC'),'glibcxx_versions':versions(audit['symbols']['stdout'],'GLIBCXX'),'cxxabi_versions':versions(audit['symbols']['stdout'],'CXXABI')}
 if name!='wasd':assert static and 'CGO_ENABLED=0' in audit['buildinfo']['stdout']
 else:
  old_symbols=(root/'artifacts/2026-12-02-mega-pinmap/raw/build-1b3bd2932933-symbols.txt').read_text();old_dynamic=(root/'artifacts/2026-12-02-mega-pinmap/raw/build-wasd-1b3bd2932933-dynamic.txt').read_text();entry['imports_count']=len(imports(audit['symbols']['stdout']));entry['imports_unchanged_vs_1b3bd2932933']=imports(old_symbols)==imports(audit['symbols']['stdout']);entry['dt_needed_unchanged_vs_1b3bd2932933']=needed==re.findall(r'Shared library: \[([^\]]+)\]',old_dynamic)
  r=run(['ldd',path]);(out/'wasd-local-ldd.txt').write_text(r['stdout']+r['stderr']);entry['local_ldd_rc']=r['rc'];entry['local_missing_libraries']='not found' in r['stdout'];entry['local_ldd']=r['stdout'];assert r['rc']==0 and not entry['local_missing_libraries']
 with tempfile.TemporaryDirectory(prefix='mega-step-safe-cli-') as tmp:
  env=os.environ.copy();env.pop('DISPLAY',None);env.pop('WAYLAND_DISPLAY',None);env.update({'XDG_CONFIG_HOME':tmp+'/config','XDG_CACHE_HOME':tmp+'/cache','XDG_RUNTIME_DIR':tmp+'/run'})
  pathlib.Path(tmp+'/run').mkdir(mode=0o700)
  entry['safe_cli']=[]
  for flag in ['--help','--version']:
   r=run([path,flag],env=env);(out/(name+'-'+flag[2:]+'.txt')).write_text(r['stdout']+r['stderr']);entry['safe_cli'].append(r);assert r['rc']==0,(name,flag,r)
 checks.append(entry)
current={}
for module in ['mount-service','wasd']:
 for p in (root/'apps'/module).rglob('*'):
  if not p.is_file() or '/bin/' in str(p) or p.name.endswith('_test.go'):continue
  if p.suffix in ['.go','.proto'] or p.name in ['go.mod','go.sum','config.example.json']:current[str(p.relative_to(root))]=hashlib.sha256(p.read_bytes()).hexdigest()
assert current==json.loads((out/'source-before.json').read_text()),'source changed during audit'
summary={'status':'LOCAL HOST BUILD/ELF/SAFE-CLI AUDIT PASS; WIP NOT HARDWARE/RELEASE VALIDATION','source_unchanged':True,'source_inputs':len(current),'audits':checks,'scope_limits':'No firmware compilation, tests, SSH, target copy/run, GUI window, RPC, serial or device access. Historical jumper glibc2.39 is a comparison only; current target runtime was not inspected.'}
(out/'abi.json').write_text(json.dumps(summary,indent=2)+'\n');data['status']=summary['status'];data['audit']='abi.json';(out/'binaries.json').write_text(json.dumps(data,indent=2)+'\n')
for r in checks:print(r['name'],'static',r['static_no_loader_or_shared_dependencies'],'glibc',r['glibc_versions'][-1:] or None,'imports',r.get('imports_count'),'imports_unchanged',r.get('imports_unchanged_vs_1b3bd2932933'))
