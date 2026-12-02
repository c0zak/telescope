#!/usr/bin/env python3
"""One bounded LOCAL Xvfb/XSendEvent run of recording-only Fyne UI; no hardware/RPC.
Private isolated DISPLAY; never connects to the operator's display.
"""
import ctypes as C, ctypes.util, json, os, select, shutil, subprocess, tempfile, time
from pathlib import Path
base=Path(__file__).resolve().parent
raw=base/'raw';raw.mkdir(exist_ok=True)
binary=base/'toolkit-probe'
held=set();xvfb=None;process=None;d=None
x=C.CDLL(ctypes.util.find_library('X11'))
P=C.c_void_p;U=C.c_ulong;I=C.c_int
for name,args,ret in [
 ('XOpenDisplay',[C.c_char_p],P),('XDefaultRootWindow',[P],U),('XQueryTree',[P,U,C.POINTER(U),C.POINTER(U),C.POINTER(C.POINTER(U)),C.POINTER(C.c_uint)],I),
 ('XFetchName',[P,U,C.POINTER(P)],I),('XFree',[P],I),('XSetInputFocus',[P,U,I,U],I),('XGetInputFocus',[P,C.POINTER(U),C.POINTER(I)],I),
 ('XWarpPointer',[P,U,U,I,I,C.c_uint,C.c_uint,I,I],I),('XFlush',[P],I),('XCloseDisplay',[P],I),('XKeysymToKeycode',[P,U],C.c_ubyte)]:
 f=getattr(x,name);f.argtypes=args;f.restype=ret
class InputEvent(C.Structure):
 _fields_=[('type',I),('serial',U),('send_event',I),('display',P),('window',U),('root',U),('subwindow',U),('time',U),('x',I),('y',I),('x_root',I),('y_root',I),('state',C.c_uint),('detail',C.c_uint),('same_screen',I)]
class Event(C.Union):_fields_=[('input',InputEvent),('pad',C.c_long*24)]
x.XSendEvent.argtypes=[P,U,I,C.c_long,C.POINTER(Event)];x.XSendEvent.restype=I
pointer=(0,0)
def send(typ,detail):
 event=Event();event.input=InputEvent(type=typ,send_event=1,display=d,window=window,root=x.XDefaultRootWindow(d),x=pointer[0],y=pointer[1],x_root=pointer[0],y_root=pointer[1],detail=detail,same_screen=1)
 assert x.XSendEvent(d,window,0,{2:1,3:2,4:4,5:8}[typ],C.byref(event));x.XFlush(d)
checks=[]
def events():
 p=raw/'toolkit-native-events.jsonl'
 return [json.loads(s) for s in p.read_text().splitlines() if s.startswith('{')]
def wait(fn,label,seconds=7):
 until=time.monotonic()+seconds
 while time.monotonic()<until:
  v=fn()
  if v:return v
  time.sleep(.025)
 raise AssertionError('timeout '+label)
def find(window):
 root=U();parent=U();children=C.POINTER(U)();count=C.c_uint()
 assert x.XQueryTree(d,window,C.byref(root),C.byref(parent),C.byref(children),C.byref(count))
 ids=list(children[:count.value]) if children else []
 if children:x.XFree(children)
 for w in ids:
  name=P();x.XFetchName(d,w,C.byref(name));title=C.string_at(name).decode(errors='replace') if name else ''
  if name:x.XFree(name)
  if title=='WASD FOCUS synthetic probe':return w
 return None
def guard():
 focus=U();rev=I();x.XGetInputFocus(d,C.byref(focus),C.byref(rev));assert focus.value==window,'unexpected focus in isolated Xvfb'
def key(code,down):
 guard();send(2 if down else 3,code)
 if down:held.add(code)
 else:held.discard(code)
 time.sleep(.06)
def click(name):
 global pointer
 guard();p=points[name];pointer=(int(p['X']),int(p['Y']))
 x.XWarpPointer(d,0,window,0,0,0,0,int(p['X']),int(p['Y']));x.XFlush(d)
 time.sleep(.04)
 send(4,1);time.sleep(.03)
 send(5,1);time.sleep(.15)
def assert_event(kind,predicate):
 e=wait(lambda:[e for e in events()[start:] if e['kind']==kind],kind)[-1]
 assert predicate(e),e
 checks.append(kind)
try:
 readfd,writefd=os.pipe()
 xvfb=subprocess.Popen(['Xvfb','-displayfd',str(writefd),'-screen','0','1280x1200x24','-nolisten','tcp','-ac'],pass_fds=(writefd,),stdout=subprocess.DEVNULL,stderr=open(raw/'toolkit-xvfb.log','w'))
 os.close(writefd);assert select.select([readfd],[],[],5)[0],'Xvfb startup timeout'
 display=':'+os.read(readfd,32).decode().strip();os.close(readfd)
 d=x.XOpenDisplay(display.encode());assert d
 tmp=tempfile.mkdtemp(prefix='wasd-focus-virtual-')
 if True:
  env=os.environ.copy();env['DISPLAY']=display;env.pop('WAYLAND_DISPLAY',None);env['FYNE_SCALE']='1';env['LANG']='ru_RU.UTF-8';env['LIBGL_ALWAYS_SOFTWARE']='1'
  for var,name in [('XDG_CONFIG_HOME','config'),('XDG_CACHE_HOME','cache'),('XDG_STATE_HOME','state'),('XDG_RUNTIME_DIR','runtime')]:
   p=Path(tmp)/name;p.mkdir(mode=0o700);env[var]=str(p)
  with open(raw/'toolkit-native-events.jsonl','w') as log,open(raw/'toolkit-native-stderr.log','w') as err:
   process=subprocess.Popen([str(binary)],env=env,stdout=log,stderr=err)
   ready=wait(lambda:[e for e in events() if e['kind']=='ready'],'ready',12)[-1];points=ready['points']
   window=wait(lambda:find(x.XDefaultRootWindow(d)),'own window')
   x.XSetInputFocus(d,window,2,0);x.XFlush(d);time.sleep(.15)
   codes={v:int(k) for k,v in ready['bindings'].items()}
   # Initial window enter may have conservatively inhibited the fake controller.
   click('allow');click('allowfocus')
   D,Q,E=codes['D'],codes['Q'],codes['E']
   key(D,True);key(Q,True);start=len(events());click('mount')
   assert_event('stopmount',lambda e:e['focused'] and e['pressed'].get('Q') and not e['pressed'].get('D'))
   key(D,False);key(Q,False)
   click('allow');click('allowfocus');key(D,True);start=len(events());click('finite')
   assert_event('finite',lambda e:e['focused'] and e['manual'] and e['pressed'].get('D'))
   key(Q,True);start=len(events());click('focus')
   assert_event('stopfocus',lambda e:e['focused'] and e['pressed'].get('D') and not e['pressed'].get('Q'))
   key(D,False);key(Q,False)
   key(Q,True);space=int(x.XKeysymToKeycode(d,0x20));start=len(events());key(space,True);key(space,False)
   assert_event('down:SPACE',lambda e:e['focused'] and e['pressed'].get('Q'))
   left=int(x.XKeysymToKeycode(d,0xffe1));right=int(x.XKeysymToKeycode(d,0xffe2))
   key(left,True);key(right,True);start=len(events());key(left,False)
   assert_event('up:SHIFT_LEFT',lambda e:not e['pressed'].get('SHIFT_LEFT') and e['pressed'].get('SHIFT_RIGHT'))
   key(right,False);key(Q,False);key(E,True);start=len(events());click('entry')
   assert_event('text',lambda e:not e['manual'] and not e['pressed'])
   key(E,False)
   print(json.dumps({'status':'PASS','checks':checks,'environment':'LOCAL isolated Xvfb/XSendEvent, recording controller; no Mount RPC/hardware/Ubuntu proof','display':display},ensure_ascii=False))
finally:
 if d:
  for code in held:send(3,code)
  x.XFlush(d)
 if process and process.poll() is None:process.terminate();process.wait(timeout=5)
 if d:x.XCloseDisplay(d)
 if xvfb:xvfb.terminate();xvfb.wait(timeout=5)
 if 'tmp' in globals():shutil.rmtree(tmp,ignore_errors=True)
