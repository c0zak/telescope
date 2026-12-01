#!/usr/bin/env python3
"""Synthetic production-worker/GUI lifecycle only. Run under Xvfb -nolisten tcp."""
import ctypes as C, ctypes.util, hashlib, json, os, signal, subprocess, tempfile, time
from pathlib import Path
ROOT=Path('/home/codex/telescope'); ART=ROOT/'artifacts/2026-12-01-camera-split-fixes'; BIN=ROOT/'apps/camera-split/bin/camera-split'
raw=ART/'raw'
def record(name,value):
 print(name,json.dumps(value,ensure_ascii=False),flush=True)
 with (raw/'validation-final-native-events.jsonl').open('a') as f:f.write(json.dumps({'event':name,'value':value},ensure_ascii=False)+'\n')
class Button(C.Structure):
 _fields_=[('type',C.c_int),('serial',C.c_ulong),('send_event',C.c_int),('display',C.c_void_p),('window',C.c_ulong),('root',C.c_ulong),('subwindow',C.c_ulong),('time',C.c_ulong),('x',C.c_int),('y',C.c_int),('x_root',C.c_int),('y_root',C.c_int),('state',C.c_uint),('button',C.c_uint),('same_screen',C.c_int)]
class Key(C.Structure):
 _fields_=Button._fields_[:-2]+[('keycode',C.c_uint),('same_screen',C.c_int)]
class Data(C.Union):_fields_=[('b',C.c_char*20),('s',C.c_short*10),('l',C.c_long*5)]
class Client(C.Structure):_fields_=[('type',C.c_int),('serial',C.c_ulong),('send_event',C.c_int),('display',C.c_void_p),('window',C.c_ulong),('message_type',C.c_ulong),('format',C.c_int),('data',Data)]
class Event(C.Union):_fields_=[('button',Button),('key',Key),('client',Client),('pad',C.c_long*24)]
x=C.CDLL(ctypes.util.find_library('X11'))
x.XOpenDisplay.argtypes=[C.c_char_p];x.XOpenDisplay.restype=C.c_void_p
x.XDefaultRootWindow.argtypes=[C.c_void_p];x.XDefaultRootWindow.restype=C.c_ulong
x.XInternAtom.argtypes=[C.c_void_p,C.c_char_p,C.c_int];x.XInternAtom.restype=C.c_ulong
x.XQueryTree.argtypes=[C.c_void_p,C.c_ulong,C.POINTER(C.c_ulong),C.POINTER(C.c_ulong),C.POINTER(C.POINTER(C.c_ulong)),C.POINTER(C.c_uint)]
x.XGetWindowProperty.argtypes=[C.c_void_p,C.c_ulong,C.c_ulong,C.c_long,C.c_long,C.c_int,C.c_ulong,C.POINTER(C.c_ulong),C.POINTER(C.c_int),C.POINTER(C.c_ulong),C.POINTER(C.c_ulong),C.POINTER(C.POINTER(C.c_ubyte))]
x.XFree.argtypes=[C.c_void_p];x.XFlush.argtypes=[C.c_void_p]
x.XSendEvent.argtypes=[C.c_void_p,C.c_ulong,C.c_int,C.c_long,C.POINTER(Event)]
x.XWarpPointer.argtypes=[C.c_void_p,C.c_ulong,C.c_ulong,C.c_int,C.c_int,C.c_uint,C.c_uint,C.c_int,C.c_int]
x.XSetInputFocus.argtypes=[C.c_void_p,C.c_ulong,C.c_int,C.c_ulong]
x.XKeysymToKeycode.argtypes=[C.c_void_p,C.c_ulong];x.XKeysymToKeycode.restype=C.c_ubyte
d=x.XOpenDisplay(None);assert d,'missing X display';root=x.XDefaultRootWindow(d)
def atom(name):return x.XInternAtom(d,name.encode(),0)
def window():
 rr=C.c_ulong();parent=C.c_ulong();children=C.POINTER(C.c_ulong)();n=C.c_uint()
 x.XQueryTree(d,root,C.byref(rr),C.byref(parent),C.byref(children),C.byref(n))
 found=[]
 for i in range(n.value):
  at=C.c_ulong();fm=C.c_int();ni=C.c_ulong();ba=C.c_ulong();prop=C.POINTER(C.c_ubyte)()
  x.XGetWindowProperty(d,children[i],atom('_NET_WM_NAME'),0,4096,0,0,C.byref(at),C.byref(fm),C.byref(ni),C.byref(ba),C.byref(prop))
  if prop:
   title=C.string_at(prop,ni.value).decode(errors='replace');x.XFree(prop)
   if title.startswith('Camera Split'):found.append((children[i],title))
 if children:x.XFree(children)
 return found[0] if found else None

def click(w,px,py):
 x.XSetInputFocus(d,w,1,0);x.XWarpPointer(d,0,w,0,0,0,0,px,py);x.XFlush(d);time.sleep(.12)
 for typ,mask,state in [(4,4,0),(5,8,256)]:
  e=Event();e.button=Button(type=typ,send_event=1,display=d,window=w,root=root,x=px,y=py,x_root=px,y_root=py,state=state,button=1,same_screen=1)
  assert x.XSendEvent(d,w,0,mask,C.byref(e));x.XFlush(d);time.sleep(.1)
def key(w,sym):
 for typ,mask in [(2,1),(3,2)]:
  e=Event();e.key=Key(type=typ,send_event=1,display=d,window=w,root=root,keycode=x.XKeysymToKeycode(d,sym),same_screen=1)
  assert x.XSendEvent(d,w,0,mask,C.byref(e));x.XFlush(d);time.sleep(.1)
def close(w,p):
 e=Event();e.client=Client(type=33,send_event=1,display=d,window=w,message_type=atom('WM_PROTOCOLS'),format=32)
 e.client.data.l[0]=atom('WM_DELETE_WINDOW');e.client.data.l[1]=0
 assert x.XSendEvent(d,w,0,0,C.byref(e));x.XFlush(d)
 assert p.wait(timeout=8)==0,'GUI close failed'
def screenshot(name):
 subprocess.run(['ffmpeg','-hide_banner','-v','error','-f','x11grab','-video_size','1200x800','-i',os.environ['DISPLAY'],'-frames:v','1','-threads','1','-y',str(ART/name)],check=True,timeout=12)
def wait(predicate,label,seconds=10):
 end=time.monotonic()+seconds
 while time.monotonic()<end:
  value=predicate()
  if value:return value
  time.sleep(.15)
 raise AssertionError('timeout '+label)
with tempfile.TemporaryDirectory(prefix='cs-rufix-') as tmp:
 env=os.environ.copy();env.update(XDG_RUNTIME_DIR=tmp,XDG_STATE_HOME=tmp+'/state',XDG_CONFIG_HOME=tmp+'/config',XDG_CACHE_HOME=tmp+'/cache',LANG='ru_RU.UTF-8',LC_ALL='ru_RU.UTF-8',LANGUAGE='ru_RU:ru',FYNE_SCALE='1',LIBGL_ALWAYS_SOFTWARE='1')
 for name in ['state','config','cache']:(Path(tmp)/name).mkdir(mode=0o700)
 record('environment',{'runtime':tmp,'LANG':env['LANG'],'binary_sha256':hashlib.sha256(BIN.read_bytes()).hexdigest(),'demo':'synthetic camera + 10 simulated discard sinks; no kernel devices'})
 procs=[];logs=[]
 def launch(index):
  f=(raw/f'validation-final-gui-{index}.log').open('w');logs.append(f)
  p=subprocess.Popen([str(BIN),'--demo'],env=env,stdout=f,stderr=subprocess.STDOUT);procs.append(p)
  w=wait(window,'native GUI window');time.sleep(4 if index==2 else 2);record('gui',{'index':index,'pid':p.pid,'window':w});return p,w[0]
 def status(label=None):
  p=subprocess.run([str(BIN),'--demo','--worker-status'],env=env,text=True,capture_output=True,timeout=8)
  assert p.returncode==0,p.stderr
  s=json.loads(p.stdout)
  if label:record(label,s)
  return s
 try:
  p,w=launch(1)
  screenshot('validation-final-native-initial.png')
  click(w,930,255);key(w,0xff1b);key(w,0xff51)
  screenshot('validation-final-native-selected10.png')
  click(w,850,297)
  wait(lambda:status()['State']=='running','native Start running')
  time.sleep(2)
  active=status('active_before_close');assert len(active['Outputs'])==10,active
  assert active['PreviewFrames']>0 and active['PreviewEncodes']>0,active
  screenshot('validation-final-native-running10.png')
  pid=active['WorkerPID'];assert active['CaptureStarts']==1
  close(w,p);record('gui1_WM_DELETE_exit',p.returncode)
  # The only probes below are CLI status, which never acquire a preview lease.
  time.sleep(3.4)
  a=status('headless_after_3_4s');time.sleep(.7);b=status('headless_after_4_1s')
  assert a['WorkerPID']==pid==b['WorkerPID'] and b['State']=='running'
  assert b['InputFrames']>a['InputFrames']>active['InputFrames']
  assert all(y['Frames']>z['Frames'] for y,z in zip(b['Outputs'],a['Outputs']))
  assert not a['PreviewEnabled'] and not b['PreviewEnabled']
  assert a['PreviewFrames']==b['PreviewFrames'] and a['PreviewEncodes']==b['PreviewEncodes']
  p,w=launch(2)
  wait(lambda:status()['PreviewEncodes']>b['PreviewEncodes'],'reopened preview')
  s=status('reattached');assert s['WorkerPID']==pid and s['CaptureStarts']==1 and len(s['Outputs'])==10
  screenshot('validation-final-native-reattached10.png')
  source=ART/'validation-final-native-reattached10.png'
  crop=['ffmpeg','-hide_banner','-v','error','-i',str(source),'-vf','crop=310:300:780:15','-frames:v','1','-pix_fmt','rgb24','-threads','1']
  rawpixels=subprocess.run(crop+['-f','rawvideo','pipe:1'],capture_output=True,check=True,timeout=10).stdout
  fraction=sum(max(rawpixels[i:i+3])>64 for i in range(0,len(rawpixels),3))/(len(rawpixels)//3)
  mean=sum(rawpixels)/len(rawpixels)
  record('settings_panel_ROI',{'roi':[780,15,310,300],'fraction_above64':fraction,'mean_rgb':mean,'thresholds':{'fraction':.005,'mean':10}})
  assert fraction>.005 and mean>10,'settings panel is visually empty/black in actual PNG pixels'
  subprocess.run(crop+['-y',str(ART/'validation-final-settings-crop.png')],capture_output=True,check=True,timeout=10)

  close(w,p);record('gui2_WM_DELETE_exit',p.returncode)
  for f in logs:f.flush()
  for i in [1,2]:
   text=(raw/f'validation-final-gui-{i}.log').read_text()
   assert '(Select one)' not in text and 'No translation' not in text and 'translation not found' not in text,text
  record('RU_translation_logs','no missing Select one/translation messages in actual native GUI logs')
 finally:
  for p in procs:
   if p.poll() is None:p.terminate();p.wait(timeout=8)
  stopped=subprocess.run([str(BIN),'--demo','--stop-worker'],env=env,text=True,capture_output=True,timeout=12)
  record('explicit_stop_worker',{'exit':stopped.returncode,'stdout':stopped.stdout,'stderr':stopped.stderr})
  for f in logs:f.close()
  workerlog=Path(tmp)/'state/camera-split/demo-worker.log'
  if workerlog.exists():(raw/'validation-final-worker.log').write_text(workerlog.read_text())
  assert stopped.returncode==0,'worker shutdown failed'
  wait(lambda:not (Path(tmp)/'camera-split/demo-worker.sock').exists(),'worker socket removed')
 record('result','PASS')
