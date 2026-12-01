
import subprocess,json,os,time,datetime,re,signal,socket,struct,pathlib
D='/dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0';DIR='/tmp/camera-split-smoke-s_0wehjr';start=datetime.datetime.now().astimezone().isoformat()
def run(a,timeout=10):
 p=subprocess.run(a,capture_output=True,text=True,timeout=timeout);r=dict(command=a,rc=p.returncode,stdout=p.stdout,stderr=p.stderr);print(json.dumps(r),flush=True);return r
before=run(['v4l2-ctl','-d',D,'--all']);assert before['rc']==0
fmt=re.search(r"Pixel Format\s*:\s*'([^']+)'",before['stdout']).group(1);w,h=re.search(r'Width/Height\s*:\s*(\d+)/(\d+)',before['stdout']).groups();fps=re.search(r'Frames per second\s*:\s*([0-9.]+)',before['stdout']).group(1)
controls=lambda s:'\n'.join(l.strip() for l in s.splitlines() if ' value=' in l)
nodes=[D,'/dev/video7']+[f'/dev/video{i}' for i in range(40,50)]
r=run(['fuser','-v']+nodes);assert r['rc']==1 and not r['stdout'].strip(),'user acquired devices; do not interrupt'
for name in ['runtime-service','state-service']:os.mkdir(DIR+'/'+name,0o700)
env=os.environ.copy();env.update(CAMERA_SPLIT_HARDWARE_SERVICE_TEST='1',CAMERA_SPLIT_SOURCE=D,CAMERA_SPLIT_EXECUTABLE=DIR+'/camera-split',XDG_RUNTIME_DIR=DIR+'/runtime-service',XDG_STATE_HOME=DIR+'/state-service')
sockpath=env['XDG_RUNTIME_DIR']+'/camera-split/worker.sock'
def status():
 s=socket.socket(socket.AF_UNIX);s.settimeout(.5)
 try:
  s.connect(sockpath);data=json.dumps({'Method':'status'}).encode();s.sendall(struct.pack('>I',len(data))+data)
  def readn(n):
   b=b''
   while len(b)<n:
    x=s.recv(n-len(b))
    if not x:raise RuntimeError('EOF')
    b+=x
   return b
  n=struct.unpack('>I',readn(4))[0];assert n<=32<<20;return json.loads(readn(n))['Status']
 finally:s.close()
cmd=[DIR+'/camera-split-service-integration.test','-test.run=^TestJumperServiceTenPersistentOutputs$','-test.v','-test.timeout=42s']
print(json.dumps({'test_start':start,'test_command':cmd,'test_env':{k:v for k,v in env.items() if k.startswith('CAMERA_SPLIT_') or k in ['XDG_RUNTIME_DIR','XDG_STATE_HOME']}}),flush=True)
p=None;workerpid=None;aborted=None;observed=False
try:
 p=subprocess.Popen(cmd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,start_new_session=True);deadline=time.monotonic()+45
 while True:
  try:out,err=p.communicate(timeout=.5);break
  except subprocess.TimeoutExpired:
   try:
    s=status();workerpid=s['WorkerPID']
    if s.get('InputFrames',0)>=10 and not observed:
     children=[]
     for path in pathlib.Path('/proc').iterdir():
      if not path.name.isdigit():continue
      try:
       stat=(path/'stat').read_text().rsplit(')',1)[1].split();args=[x.decode(errors='replace') for x in (path/'cmdline').read_bytes().split(b'\0') if x]
       if int(stat[1])==workerpid:children.append({'pid':int(path.name),'cmdline':args})
      except (OSError,ValueError):pass
     print(json.dumps({'observed_worker_status':s,'observed_worker_children':children}),flush=True);observed=True
   except (OSError,KeyError,ValueError,RuntimeError):pass
   k=subprocess.run(['journalctl','-k','--since',start,'--no-pager','-o','short-iso'],capture_output=True,text=True,timeout=5)
   alerts=[l for l in k.stdout.splitlines() if (re.search(r'usb|uvc|xhci',l,re.I) and re.search(r'error|disconnect|over-current|failed',l,re.I)) or (re.search(r'usb 3-5(?:[. :])',l,re.I) and re.search(r'reset',l,re.I))]
   if alerts:aborted='fresh USB/kernel alert: '+repr(alerts)
   if time.monotonic()>deadline:aborted='outer deadline'
   if aborted:
    os.killpg(p.pid,signal.SIGTERM)
    try:out,err=p.communicate(timeout=3)
    except subprocess.TimeoutExpired:os.killpg(p.pid,signal.SIGKILL);out,err=p.communicate(timeout=3)
    break
 print(json.dumps({'test_rc':p.returncode,'test_stdout':out,'test_stderr':err,'aborted':aborted,'worker_pid':workerpid}),flush=True)
finally:
 # Shutdown only the isolated test runtime. No production worker/socket is used.
 try:r=subprocess.run([DIR+'/camera-split','--stop-worker'],env=env,capture_output=True,text=True,timeout=6);print(json.dumps({'isolated_shutdown_rc':r.returncode,'stdout':r.stdout,'stderr':r.stderr}),flush=True)
 except Exception as e:print(json.dumps({'isolated_shutdown_error':str(e)}),flush=True)
 if workerpid:
  for _ in range(20):
   path=pathlib.Path('/proc')/str(workerpid)
   if not path.exists():break
   try:
    state=(path/'stat').read_text().rsplit(')',1)[1].split()[0]
    if state=='Z':break
   except OSError:break
   time.sleep(.1)
  else:
   args=(path/'cmdline').read_bytes().split(b'\0');environment=(path/'environ').read_bytes().split(b'\0')
   if b'--worker' in args and ('XDG_RUNTIME_DIR='+env['XDG_RUNTIME_DIR']).encode() in environment:
    os.killpg(workerpid,signal.SIGTERM);time.sleep(.2)
    try:os.killpg(workerpid,signal.SIGKILL)
    except ProcessLookupError:pass
    print(json.dumps({'forced_own_isolated_worker_cleanup':workerpid}),flush=True)
 if p is not None:
  try:os.killpg(p.pid,signal.SIGKILL)
  except ProcessLookupError:pass
  if p.poll() is None:p.wait(timeout=3)
 restore=run(['v4l2-ctl','-d',D,'--set-fmt-video=width='+w+',height='+h+',pixelformat='+fmt,'--set-parm='+fps]);after=run(['v4l2-ctl','-d',D,'--all'])
 print(json.dumps({'controls_equal_before_after':controls(before['stdout'])==controls(after['stdout']),'full_snapshot_equal':before['stdout']==after['stdout']}),flush=True)
 run(['fuser','-v']+nodes)
 for i in range(40,50):
  path='/dev/video'+str(i);print(json.dumps({'persistent_node':path,'label':pathlib.Path('/sys/class/video4linux/video'+str(i)+'/name').read_text().strip(),'rw':os.access(path,os.R_OK|os.W_OK)}),flush=True)
 log=pathlib.Path(env['XDG_STATE_HOME'])/'camera-split/worker.log';print(json.dumps({'worker_log':log.read_text() if log.exists() else None,'socket_exists_after_shutdown':os.path.exists(sockpath),'worker_proc_exists_after_shutdown':os.path.exists('/proc/'+str(workerpid)) if workerpid else None}),flush=True)
 run(['journalctl','-k','--since',start,'--no-pager','-o','short-iso'])
 print(json.dumps({'test_end':datetime.datetime.now().astimezone().isoformat()}),flush=True)
