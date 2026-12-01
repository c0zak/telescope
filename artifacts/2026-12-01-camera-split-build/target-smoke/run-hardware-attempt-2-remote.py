
import subprocess,json,os,time,datetime,re,signal
D='/dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0'
DIR='/tmp/camera-split-smoke-s_0wehjr'
start=datetime.datetime.now().astimezone().isoformat()
def run(a,timeout=10):
 p=subprocess.run(a,capture_output=True,text=True,timeout=timeout);r=dict(command=a,rc=p.returncode,stdout=p.stdout,stderr=p.stderr);print(json.dumps(r),flush=True);return r
before=run(['v4l2-ctl','-d',D,'--all']);assert before['rc']==0
fmt=re.search(r"Pixel Format\s*:\s*'([^']+)'",before['stdout']).group(1)
w,h=re.search(r'Width/Height\s*:\s*(\d+)/(\d+)',before['stdout']).groups()
fps=re.search(r'Frames per second\s*:\s*([0-9.]+)',before['stdout']).group(1)
controls=lambda s:'\n'.join(l.strip() for l in s.splitlines() if ' value=' in l)
r=run(['fuser','-v',D,'/dev/video7','/dev/video40','/dev/video41']);assert r['rc']==1 and not r['stdout'].strip(),'devices acquired by another process'
print(json.dumps({'test_start':start,'initial_mode':dict(format=fmt,width=w,height=h,fps=fps)}),flush=True)
env=os.environ.copy();env.update(CAMERA_SPLIT_HARDWARE_TEST='1',CAMERA_SPLIT_SOURCE=D,CAMERA_SPLIT_OUTPUTS='/dev/video40,/dev/video41')
cmd=[DIR+'/camera-split-integration-v2.test','-test.run=^TestJumperHardwareTwoOutputs$','-test.v','-test.timeout=35s']
print(json.dumps({'test_command':cmd,'test_env':{k:v for k,v in env.items() if k.startswith('CAMERA_SPLIT_')}}),flush=True)
p=None;aborted=None;test_result=None
try:
 p=subprocess.Popen(cmd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True,start_new_session=True)
 deadline=time.monotonic()+40
 while True:
  try:
   out,err=p.communicate(timeout=.5);break
  except subprocess.TimeoutExpired:
   k=subprocess.run(['journalctl','-k','--since',start,'--no-pager','-o','short-iso'],capture_output=True,text=True,timeout=5)
   alerts=[l for l in k.stdout.splitlines() if (re.search(r'usb|uvc|xhci',l,re.I) and re.search(r'error|disconnect|over-current|failed',l,re.I)) or (re.search(r'usb 3-5(?:[. :])',l,re.I) and re.search(r'reset',l,re.I))]
   if alerts:aborted='fresh USB/kernel alert: '+repr(alerts)
   if time.monotonic()>deadline:aborted='outer hardware test deadline'
   if aborted:
    os.killpg(p.pid,signal.SIGTERM)
    try:out,err=p.communicate(timeout=3)
    except subprocess.TimeoutExpired:os.killpg(p.pid,signal.SIGKILL);out,err=p.communicate(timeout=3)
    break
 test_result=dict(test_rc=p.returncode,test_stdout=out,test_stderr=err,aborted=aborted)
 print(json.dumps(test_result),flush=True)
finally:
 if p is not None:
  # Remove only this test's own process group, including any unexpected child.
  try:os.killpg(p.pid,signal.SIGKILL)
  except ProcessLookupError:pass
  if p.poll() is None:p.wait(timeout=3)
 restore=run(['v4l2-ctl','-d',D,'--set-fmt-video=width='+w+',height='+h+',pixelformat='+fmt,'--set-parm='+fps])
 after=run(['v4l2-ctl','-d',D,'--all'])
 matched=controls(before['stdout'])==controls(after['stdout'])
 print(json.dumps({'controls_equal_before_after':matched,'format_snapshot_equal':before['stdout']==after['stdout']}),flush=True)
 run(['fuser','-v',D,'/dev/video7','/dev/video40','/dev/video41'])
 for path in ['/dev/video40','/dev/video41']:run(['v4l2-ctl','-d',path,'--all'])
 run(['journalctl','-k','--since',start,'--no-pager','-o','short-iso'])
 print(json.dumps({'test_end':datetime.datetime.now().astimezone().isoformat()}),flush=True)
