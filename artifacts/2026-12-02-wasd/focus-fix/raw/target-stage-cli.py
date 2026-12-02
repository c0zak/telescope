import base64,datetime,hashlib,json,shlex,subprocess
from pathlib import Path
PROJECT=Path('/home/codex/telescope');ROOT=PROJECT/'artifacts/2026-12-02-wasd/focus-fix';RAW=ROOT/'raw'
identity=json.loads((RAW/'build-final-identity.json').read_text());audit=json.loads((RAW/'build-current-manifest.json').read_text())
assert audit['status']=='PASS_HISTORICAL_ABI_PREFLIGHT',audit['status']
assert identity['source_unchanged_after_audit'] and identity['abi_audit_exit']==0
binary=Path(identity['binary']);assert hashlib.sha256(binary.read_bytes()).hexdigest()==identity['sha256']
files={}
for name,path in [('wasd',binary),('README.md',PROJECT/'apps/wasd/README.md'),('docs/jumper-runtime.md',PROJECT/'apps/wasd/docs/jumper-runtime.md'),('docs/controls.md',PROJECT/'apps/wasd/docs/controls.md'),('docs/client.md',PROJECT/'apps/wasd/docs/client.md')]:
 blob=path.read_bytes();files[name]={'base64':base64.b64encode(blob).decode(),'sha256':hashlib.sha256(blob).hexdigest()}
config=json.loads((PROJECT/'apps/wasd/docs/config.example.json').read_text())
remote=r'''
import os,subprocess,json,base64,hashlib,tempfile,datetime,traceback
p=json.load(__import__('sys').stdin);out={'started':datetime.datetime.now().astimezone().isoformat(),'scope':'private temp staging, ldd/library read, help/version only','actions':[],'files':{}}
def run(cmd,env=None):
 r=subprocess.run(cmd,text=True,capture_output=True,timeout=20,env=env);item={'argv':cmd,'exit':r.returncode,'stdout':r.stdout,'stderr':r.stderr};out['actions'].append(item);return item
try:
 work=tempfile.mkdtemp(prefix='eq3-wasd-focus-fix-');out['target_path']=work;out['mode']=oct(os.stat(work).st_mode&0o777)
 for name,item in p['files'].items():
  path=os.path.join(work,name);assert os.path.commonpath([work,os.path.abspath(path)])==work
  os.makedirs(os.path.dirname(path),mode=0o700,exist_ok=True)
  blob=base64.b64decode(item['base64']);assert hashlib.sha256(blob).hexdigest()==item['sha256']
  with open(path,'wb') as f:f.write(blob)
  os.chmod(path,0o700 if name=='wasd' else 0o600)
  out['files'][name]={'sha256':hashlib.sha256(open(path,'rb').read()).hexdigest(),'bytes':len(blob)}
 cfg=p['config'];cfg['socket']=work+'/synthetic-only-NO-SERVER.sock';cfg['identity_file']=work+'/private-client/identity.json'
 assert not os.path.exists(cfg['socket'])
 text=json.dumps(cfg,indent=2)+'\n'
 with open(work+'/docs/config.safe-unreachable.json','w') as f:f.write(text)
 os.chmod(work+'/docs/config.safe-unreachable.json',0o600)
 out['safe_config']=cfg;out['safe_config_text']=text;out['safe_config_sha256']=hashlib.sha256(text.encode()).hexdigest()
 binary=work+'/wasd'
 assert out['files']['wasd']['sha256']==p['expected_sha256']
 cache=subprocess.check_output(['ldconfig','-p'],text=True);libs={}
 for name in p['sonames']:
  for line in cache.splitlines():
   if line.strip().startswith(name+' ') and 'x86-64' in line:libs[name]=line.split('=>',1)[1].strip();break
 out['resolved_sonames']=libs;out['missing_sonames']=[name for name in p['sonames'] if name not in libs]
 assert not out['missing_sonames'],out['missing_sonames']
 ldd=run(['ldd',binary]);assert ldd['exit']==0 and 'not found' not in ldd['stdout']+ldd['stderr'],ldd
 home=work+'/help-only-home';os.mkdir(home,0o700)
 env={**os.environ,'HOME':home,'XDG_CONFIG_HOME':home+'/config','XDG_CACHE_HOME':home+'/cache','XDG_STATE_HOME':home+'/state','XDG_RUNTIME_DIR':home+'/runtime'}
 for name in ['DISPLAY','WAYLAND_DISPLAY','XAUTHORITY']:env.pop(name,None)
 out['display_variables_removed']=True
 for arg in ['--help','--version']:
  result=run([binary,arg],env);assert result['exit']==0,result
  if arg=='--version':assert result['stdout'].strip()=='eq3-wasd 0.1.1-dev',result
 out['cli_home_files']=[os.path.join(base,name) for base,dirs,names in os.walk(home) for name in dirs+names]
 assert not out['cli_home_files'],out['cli_home_files']
 assert not os.path.exists(cfg['socket'])
 assert hashlib.sha256(open(binary,'rb').read()).hexdigest()==p['expected_sha256']
 out['success']=True
except Exception as e:
 out['success']=False;out['failure']=repr(e);out['traceback']=traceback.format_exc()
finally:
 out['finished']=datetime.datetime.now().astimezone().isoformat();print(json.dumps(out))
'''
opts=['-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
cmd=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',shlex.join(['python3','-c',remote])])]
sonames=['libGL.so.1','libm.so.6','libc.so.6','libGLdispatch.so.0','libGLX.so.0','libX11.so.6','libxcb.so.1','libXau.so.6','libXdmcp.so.6','libXcursor.so.1','libXrandr.so.2','libXinerama.so.1','libXi.so.6','libXxf86vm.so.1','libX11-xcb.so.1']
sonames=sorted(set(sonames+audit['needed']))
payload={'files':files,'config':config,'expected_sha256':identity['sha256'],'sonames':sonames}
r=subprocess.run(cmd,input=json.dumps(payload),text=True,capture_output=True,timeout=180)
(RAW/'target-stage-transport.stderr').write_text(r.stderr);(RAW/'target-stage-result.json').write_text(r.stdout)
assert r.returncode==0,(r.returncode,r.stderr)
out=json.loads(r.stdout)
for i,item in enumerate(out.get('actions',[])):
 (RAW/('target-stage-command-%02d.txt'%i)).write_text(shlex.join(item['argv'])+'\nEXIT='+str(item['exit'])+'\nSTDOUT:\n'+item['stdout']+'\nSTDERR:\n'+item['stderr'])
if 'safe_config_text' in out:(RAW/'target-stage-config.safe-unreachable.json').write_text(out['safe_config_text'])
print(json.dumps({k:v for k,v in out.items() if k not in ['actions','safe_config_text']},indent=2))
assert out['success'],out.get('failure')
