import pathlib,subprocess,os,json,hashlib,datetime
out={'timestamp':datetime.datetime.now(datetime.timezone.utc).isoformat(),'processes':[]}
for d in pathlib.Path('/proc').glob('[0-9]*'):
 try:
  if (d/'comm').read_text().strip()!='camera-split':continue
  args=[x.decode(errors='replace') for x in (d/'cmdline').read_bytes().split(b'\0') if x];out['processes'].append({'pid':int(d.name),'uid':d.stat().st_uid,'exe':os.readlink(d/'exe'),'argv':args})
 except OSError:pass
r=subprocess.run(['ss','-xlpn'],capture_output=True,text=True);out['socket_listeners']=[x for x in r.stdout.splitlines() if 'camera-split' in x];out['sockets']={}
for n in ['/run/user/1000/camera-split/worker.sock','/run/user/1000/camera-split/demo-worker.sock','/home/vmotchenko/.cache/camera-split/runtime/worker.sock','/home/vmotchenko/.cache/camera-split/runtime/demo-worker.sock']:
 p=pathlib.Path(n)
 if p.exists():s=p.lstat();out['sockets'][n]={'uid':s.st_uid,'mode':oct(s.st_mode&0o777),'is_socket':p.is_socket()}
 else:out['sockets'][n]={'exists':False}
p=pathlib.Path('/tmp/camera-split-smoke-s_0wehjr/camera-split');out['binary']={'path':str(p),'exists':p.is_file()}
if p.is_file():out['binary'].update({'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'executable':os.access(p,os.X_OK)})
out['launchers']=[]
for base in [pathlib.Path.home()/'Desktop',pathlib.Path.home()/'Рабочий стол',pathlib.Path.home()/'.local/share/applications',pathlib.Path.home()/'.local/bin']:
 if not base.is_dir():continue
 for p in base.iterdir():
  if not p.is_file() or p.stat().st_size>262144 or not(p.suffix in ['.desktop','.sh'] or 'camera-split' in p.name):continue
  try:s=p.read_text()
  except (OSError,UnicodeError):continue
  if 'camera-split' in s:out['launchers'].append({'path':str(p),'selected_lines':[x for x in s.splitlines() if x.startswith(('Name=','Exec=','TryExec=','Path=','Terminal=')) or (p.suffix!='.desktop' and 'camera-split' in x)]})
out['real_worker_running']=any('--worker' in x['argv'] and '--demo' not in x['argv'] for x in out['processes'])
print(json.dumps(out,indent=2,ensure_ascii=False))
