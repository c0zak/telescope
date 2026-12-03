import pathlib,subprocess,json,hashlib,os
out={};pid=pathlib.Path('/proc/70647');out['previous_mount_pid']={'exists':pid.exists()}
if pid.exists():
 try:out['previous_mount_pid'].update({'exe':os.readlink(pid/'exe'),'argv':(pid/'cmdline').read_bytes().split(b'\0')[:-1]})
 except OSError as e:out['previous_mount_pid']['error']=str(e)
 if 'argv' in out['previous_mount_pid']:out['previous_mount_pid']['argv']=[x.decode(errors='replace') for x in out['previous_mount_pid']['argv']]
socket=pathlib.Path('/run/user/1000/eq3-mega-1.3.0/mount.sock');out['socket_exists']=socket.exists();r=subprocess.run(['ss','-xlpn'],capture_output=True,text=True);out['socket_status']=[x for x in r.stdout.splitlines() if str(socket) in x]
paths=set()
for pattern in ['eq3-wasd-*','wasd-*','eq3-mega-*']:
 for d in pathlib.Path('/tmp').glob(pattern):
  if d.is_dir() and d.stat().st_uid==os.getuid():
   for p in d.glob('**/wasd'):
    if len(p.relative_to(d).parts)<=2 and p.is_file():paths.add(p)
out['wasd_binaries']=[]
for p in sorted(paths):
 rec={'path':str(p),'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()}
 # Known prior WASD releases return version before config, client or window creation.
 r=subprocess.run([str(p),'--version'],capture_output=True,text=True,timeout=10);rec.update({'version_rc':r.returncode,'version_stdout':r.stdout,'version_stderr':r.stderr});out['wasd_binaries'].append(rec)
out['launchers']=[]
for directory in [pathlib.Path.home()/'Desktop',pathlib.Path.home()/'Рабочий стол',pathlib.Path.home()/'.local/share/applications',pathlib.Path.home()/'.local/bin']:
 if not directory.is_dir():continue
 for p in directory.iterdir():
  if p.is_file() and p.stat().st_size<262144 and (p.suffix in ['.desktop','.sh'] or 'wasd' in p.name.lower()):
   try:s=p.read_text()
   except (UnicodeError,OSError):continue
   if 'wasd' in s.lower():out['launchers'].append({'path':str(p),'selected_lines':[x for x in s.splitlines() if x.startswith(('Name=','Exec=','Path=','Terminal=','TryExec=')) or (p.suffix!='.desktop' and 'wasd' in x.lower())]})
print(json.dumps(out,indent=2,ensure_ascii=False))
