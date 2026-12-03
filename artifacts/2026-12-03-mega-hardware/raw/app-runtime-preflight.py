import os,pathlib,subprocess,json,hashlib
out={'uid':os.getuid(),'arch':subprocess.check_output(['uname','-m'],text=True).strip(),'glibc':subprocess.check_output(['getconf','GNU_LIBC_VERSION'],text=True).strip()}
libs=['libGL.so.1','libGLX.so.0','libGLdispatch.so.0','libm.so.6','libc.so.6','libX11.so.6','libXcursor.so.1','libXrandr.so.2','libXinerama.so.1','libXi.so.6','libXxf86vm.so.1','libXext.so.6'];r=subprocess.run(['/sbin/ldconfig','-p'],capture_output=True,text=True);out['libraries']={name:[x.strip() for x in r.stdout.splitlines() if x.strip().startswith(name+' ')] for name in libs}
out['runtime_paths']={}
for n in ['/tmp','/run/user/1000','/run/user/1000/bus','/run/user/1000/mount-service','/run/user/1000/eq3-mega-1.3.0']:
 p=pathlib.Path(n)
 if p.exists():s=p.stat();out['runtime_paths'][n]={'uid':s.st_uid,'mode':oct(s.st_mode&0o7777),'is_dir':p.is_dir(),'writable':os.access(p,os.W_OK)}
 else:out['runtime_paths'][n]={'exists':False}
paths=['/tmp/eq3-mount-smoke.0ylrpKpj/mount-service','/tmp/eq3-mount-smoke.0ylrpKpj/mountctl','/tmp/eq3-wasd-cli-stage-0ay1ut4i/wasd','/tmp/eq3-wasd-focus-fix-6m_kos4i/wasd','/tmp/camera-split-smoke-s_0wehjr/camera-split'];out['existing_binaries']={}
for n in paths:
 p=pathlib.Path(n)
 if p.is_file():out['existing_binaries'][n]={'bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()}
p=pathlib.Path('/tmp/eq3-mount-smoke.0ylrpKpj/config.json')
if p.is_file():
 c=json.loads(p.read_text());out['existing_mount_config']={'path':str(p),'selected_fields':{k:v for k,v in c.items() if k in ['socket','port','simulate','confirmed_firmware','heartbeat_interval_ms','request_timeout_ms','poll_interval_ms']}}
out['desktop_env']=[]
for p in pathlib.Path('/proc').glob('[0-9]*'):
 try:
  if p.stat().st_uid!=os.getuid() or (p/'comm').read_text().strip()!='plasmashell':continue
  e={}
  for item in (p/'environ').read_bytes().split(b'\0'):
   k,sep,v=item.partition(b'=')
   if sep and k in [b'DISPLAY',b'XAUTHORITY',b'XDG_RUNTIME_DIR',b'XDG_SESSION_TYPE']:e[k.decode()]=v.decode(errors='replace')
  out['desktop_env'].append({'pid':int(p.name),'selected_env':e})
 except (OSError,ValueError):pass
print(json.dumps(out,indent=2))
