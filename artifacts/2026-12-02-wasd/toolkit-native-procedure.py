#!/usr/bin/env python3
"""Bounded real :0 Ubuntu/X11 test; only the two probe windows receive keys.
No mount RPC, Serial, camera, packages, persistent keyboard settings, or hooks.
Run inside the private temporary directory containing ./probe.
"""
import ctypes as C, ctypes.util, json, os, signal, subprocess, time
from pathlib import Path

os.environ['DISPLAY']=':0'
x=C.CDLL(ctypes.util.find_library('X11'));xt=C.CDLL(ctypes.util.find_library('Xtst'))
P=C.c_void_p;U=C.c_ulong;I=C.c_int
signatures={
 'XOpenDisplay':([C.c_char_p],P),'XDefaultRootWindow':([P],U),'XDefaultScreen':([P],I),
 'XInternAtom':([P,C.c_char_p,I],U),'XFlush':([P],I),'XSync':([P,I],I),
 'XGetWindowProperty':([P,U,U,C.c_long,C.c_long,I,U,C.POINTER(U),C.POINTER(I),C.POINTER(U),C.POINTER(U),C.POINTER(P)],I),
 'XFree':([P],I),'XQueryKeymap':([P,C.c_char_p],I),
 'XKeysymToKeycode':([P,U],C.c_ubyte),'XIconifyWindow':([P,U,I],I),'XMapRaised':([P,U],I),
 'XQueryPointer':([P,U,C.POINTER(U),C.POINTER(U),C.POINTER(I),C.POINTER(I),C.POINTER(I),C.POINTER(I),C.POINTER(C.c_uint)],I),
 'XWarpPointer':([P,U,U,I,I,C.c_uint,C.c_uint,I,I],I),'XkbLockGroup':([P,C.c_uint,C.c_uint],I),
}
for name,(args,result) in signatures.items():fn=getattr(x,name);fn.argtypes=args;fn.restype=result
xt.XTestFakeKeyEvent.argtypes=[P,C.c_uint,I,U];xt.XTestFakeKeyEvent.restype=I
xt.XTestFakeButtonEvent.argtypes=[P,C.c_uint,I,U];xt.XTestFakeButtonEvent.restype=I
d=x.XOpenDisplay(b':0');assert d,'real DISPLAY :0 inaccessible';root=x.XDefaultRootWindow(d)
def atom(name):return x.XInternAtom(d,name.encode(),0)
def prop(window,name):
 typ=U();fmt=I();count=U();rest=U();data=P()
 x.XGetWindowProperty(d,window,atom(name),0,100,0,0,C.byref(typ),C.byref(fmt),C.byref(count),C.byref(rest),C.byref(data))
 values=[]
 if data:
  if fmt.value==32:values=list(C.cast(data,C.POINTER(U))[:count.value])
  x.XFree(data)
 return values
def active():return (prop(root,'_NET_ACTIVE_WINDOW') or [0])[0]
class State(C.Structure):
 _fields_=[('group',C.c_ubyte),('locked_group',C.c_ubyte),('base_group',C.c_ushort),('latched_group',C.c_ushort)]+[(s,C.c_ubyte) for s in ['mods','base_mods','latched_mods','locked_mods','compat_state','grab_mods','compat_grab_mods','lookup_mods','compat_lookup_mods']]+[('ptr_buttons',C.c_ushort)]
x.XkbGetState.argtypes=[P,C.c_uint,C.POINTER(State)];x.XkbGetState.restype=I
saved_state=State();assert x.XkbGetState(d,0x100,C.byref(saved_state))==0
saved_active=active();rr=U();child=U();rx=I();ry=I();wx=I();wy=I();mask=C.c_uint()
x.XQueryPointer(d,root,C.byref(rr),C.byref(child),C.byref(rx),C.byref(ry),C.byref(wx),C.byref(wy),C.byref(mask));saved_pointer=(rx.value,ry.value)
keymap=C.create_string_buffer(32);x.XQueryKeymap(d,keymap)
assert not any(keymap.raw),'operator is holding keys: abort before injection'
held=set();windows={};checks=[]
def record(kind,**fields):print(json.dumps(dict(kind=kind,time=time.time(),**fields),ensure_ascii=False),flush=True)
def events():
 if not Path('probe.jsonl').exists():return []
 return [json.loads(s) for s in Path('probe.jsonl').read_text().splitlines() if s.startswith('{')]
def wait(predicate,label,seconds=4):
 end=time.monotonic()+seconds
 while time.monotonic()<end:
  result=predicate()
  if result:return result
  time.sleep(.025)
 raise AssertionError('timeout '+label)
def guard():assert active() in windows.values(),f'foreign active window {active():x}: abort injection'
def settle(seconds=.12):
 end=time.monotonic()+seconds
 while time.monotonic()<end:
  guard();time.sleep(.015)
def activate(name):
 subprocess.run(['wmctrl','-ia',hex(windows[name])],check=True)
 wait(lambda:active()==windows[name],'focus '+name)
 time.sleep(.1)
def key(code,down):
 guard();assert xt.XTestFakeKeyEvent(d,code,int(down),0);x.XFlush(d)
 if down:held.add(code)
 else:held.discard(code)
def tap(code):key(code,True);time.sleep(.035);key(code,False);settle(.08)
def phase(name,fn,verify):
 record('phase_begin',name=name);start=len(events());fn();settle(.12)
 batch=events()[start:];ok=bool(verify(batch));checks.append((name,ok));record('phase_result',name=name,passed=ok,events=len(batch));assert ok,name+' event assertion failed'
def main_events(batch,kind=None):return [e for e in batch if e.get('window')=='MAIN' and (not kind or e.get('kind')==kind)]
def has_focus_loss(batch):return bool(main_events(batch,'focus_lost'))
runtime=Path('runtime');runtime.mkdir(mode=0o700,exist_ok=True)
for name in ['config','cache','state']:Path(name).mkdir(mode=0o700,exist_ok=True)
env=os.environ.copy();env.update(XDG_RUNTIME_DIR=str(runtime.resolve()),XDG_CONFIG_HOME=str(Path('config').resolve()),XDG_CACHE_HOME=str(Path('cache').resolve()),XDG_STATE_HOME=str(Path('state').resolve()),FYNE_SCALE='1')
log=open('probe.jsonl','w');process=None
try:
 process=subprocess.Popen(['./probe','--duration','75s'],env=env,stdout=log,stderr=open('probe.stderr','w'))
 wait(lambda:any(e.get('kind')=='ready' for e in events()),'probe ready',12)
 for event in events():
  if event.get('kind')=='window':windows[event['window']]=event['xid'];bindings=event['bindings']
 assert set(windows)=={'MAIN','HELPER'},windows
 record('environment',display=':0',windows=windows,bindings=bindings,saved_active=hex(saved_active),saved_group=saved_state.group)
 activate('HELPER');activate('MAIN')
 codes={name:int(x.XKeysymToKeycode(d,sym)) for name,sym in {'F2':0xffbf,'F3':0xffc0,'F4':0xffc1,'LShift':0xffe1,'RShift':0xffe2,'Alt':0xffe9,'Tab':0xff09,'Space':0x20}.items()}
 w=bindings['W'];dd=bindings['D']
 # Focus changes intentionally inhibit keys until a fresh focused release.
 for code in bindings.values():tap(code)
 tap(codes['F2'])
 def independent():key(w,True);key(dd,True);settle(.12);key(w,False);settle(.12);key(dd,False)
 phase('independent_axes',independent,lambda b:any(e.get('desired_ra')==1 and e.get('desired_dec')==0 for e in main_events(b,'key_up')))
 def repeat():key(w,True);settle(1.3);key(w,False)
 phase('native_autorepeat',repeat,lambda b:len([e for e in main_events(b,'key_down') if e.get('scancode')==w])==1 and len([e for e in main_events(b,'typed_key') if e.get('scancode')==w])>2)
 def shifts():key(w,True);key(codes['LShift'],True);key(codes['RShift'],True);key(codes['LShift'],False);settle(.15);key(codes['RShift'],False);key(w,False)
 phase('both_shift',shifts,lambda b:any(e.get('name')=='LeftShift' and not e['shift_left'] and e['shift_right'] and e['precision'] for e in main_events(b,'key_up')))
 def layouts():
  for group in [0,1]:assert x.XkbLockGroup(d,0x100,group);x.XSync(d,0);settle(.12);tap(w)
 phase('us_ru_physical_key',layouts,lambda b:len({e['name'] for e in main_events(b,'key_down') if e.get('scancode')==w})==2)
 x.XkbLockGroup(d,0x100,saved_state.group);x.XSync(d,0)
 def stop_held():key(w,True);tap(codes['Space']);settle(.7);key(w,False);tap(w)
 def verify_stop(batch):
  es=main_events(batch);stop=next(i for i,e in enumerate(es) if e['kind']=='stop');up=next(i for i in range(stop+1,len(es)) if es[i]['kind']=='key_up' and es[i].get('scancode')==w)
  return all(e['desired_dec']==0 for e in es[stop:up+1]) and any(e['desired_dec']==1 for e in es[up+1:])
 phase('stop_held_release_new_press',stop_held,verify_stop)
 def alt_tab():
  key(w,True);key(codes['Alt'],True)
  # A single bounded WM shortcut; MRU is our HELPER then MAIN, no typed text.
  assert xt.XTestFakeKeyEvent(d,codes['Tab'],1,0);assert xt.XTestFakeKeyEvent(d,codes['Tab'],0,0);assert xt.XTestFakeKeyEvent(d,codes['Alt'],0,0);held.discard(codes['Alt']);x.XFlush(d)
  wait(lambda:active()!=windows['MAIN'],'AltTab focus change')
  guard();assert active()==windows['HELPER'],'AltTab did not select own helper'
  activate('MAIN');settle(.7);key(w,False)
 phase('alt_tab_held_no_resume',alt_tab,lambda b:has_focus_loss(b) and all(not e['manual_allow'] and e['desired_dec']==0 for e in main_events(b)[next(i for i,e in enumerate(main_events(b)) if e['kind']=='focus_lost'):]))
 tap(codes['F2']);tap(w)
 def minimize():
  key(w,True);assert x.XIconifyWindow(d,windows['MAIN'],x.XDefaultScreen(d));x.XFlush(d)
  wait(lambda:(prop(windows['MAIN'],'WM_STATE')or[0])[0]==3,'actual WM IconicState')
  record('actual_minimize',wm_state=prop(windows['MAIN'],'WM_STATE'))
  # KWin briefly reports no active window while processing iconification.
  # Focus our helper explicitly; never send keyboard input during that gap.
  if active()==0:activate('HELPER')
  else:guard()
  x.XMapRaised(d,windows['MAIN']);x.XFlush(d);activate('MAIN');settle(.7);key(w,False)
 phase('minimize_restore_held_no_resume',minimize,lambda b:has_focus_loss(b) and any(e['kind']=='focus_gained' for e in main_events(b)) and all(e['desired_dec']==0 for e in main_events(b)[next(i for i,e in enumerate(main_events(b)) if e['kind']=='focus_lost'):]))
 def text_entry():tap(codes['F2']);tap(codes['F4']);tap(w);tap(codes['Tab']);tap(codes['Space'])
 phase('text_input_suspends',text_entry,lambda b:has_focus_loss(b) and any(e['kind']=='text_entry' for e in main_events(b)))
 # F3 is handled only when the pad owns focus; do not inject into other windows.
 def modal():
  tap(codes['F3'])
  new=wait(lambda:[e for e in events() if e.get('kind')=='dialog_controls'],'modal dialog controls')[-1]
  record('dialog_seen',controls=new);guard()
  x.XWarpPointer(d,0,windows['MAIN'],0,0,0,0,int(new['close_x']),int(new['close_y']));x.XFlush(d)
  assert xt.XTestFakeButtonEvent(d,1,1,0);assert xt.XTestFakeButtonEvent(d,1,0,0);x.XFlush(d);settle(.2)
 phase('modal_dialog_suspends_no_resume',modal,lambda b:has_focus_loss(b) and any(e['kind']=='focus_gained' and not e['manual_allow'] for e in main_events(b)))
 # Addressed WM_DELETE to our main XID, never a global Alt-F4 shortcut.
 class Data(C.Union):_fields_=[('b',C.c_char*20),('s',C.c_short*10),('l',C.c_long*5)]
 class Message(C.Structure):_fields_=[('type',I),('serial',U),('send_event',I),('display',P),('window',U),('message_type',U),('format',I),('data',Data)]
 class Event(C.Union):_fields_=[('client',Message),('pad',C.c_long*24)]
 x.XSendEvent.argtypes=[P,U,I,C.c_long,C.POINTER(Event)];x.XSendEvent.restype=I
 close=Event();close.client=Message(type=33,send_event=1,display=d,window=windows['MAIN'],message_type=atom('WM_PROTOCOLS'),format=32);close.client.data.l[0]=atom('WM_DELETE_WINDOW')
 guard();assert x.XSendEvent(d,windows['MAIN'],0,0,C.byref(close));x.XFlush(d)
 assert process.wait(timeout=5)==0
 assert any(e.get('kind')=='close_requested' for e in events()) and any(e.get('kind')=='closed' and e.get('window')=='MAIN' for e in events())
 checks.append(('native_window_close',True))
 record('result',status='PASS',checks=checks)
finally:
 for code in list(held):xt.XTestFakeKeyEvent(d,code,0,0)
 x.XkbLockGroup(d,0x100,saved_state.locked_group);x.XFlush(d)
 if process is not None and process.poll() is None:
  process.send_signal(signal.SIGTERM)
  try:process.wait(timeout=5)
  except subprocess.TimeoutExpired:process.kill();process.wait()
 log.close()
 if active() in windows.values() or active()==0:
  if saved_active:
   subprocess.run(['wmctrl','-ia',hex(saved_active)],check=False)
   end=time.monotonic()+1
   while active()!=saved_active and time.monotonic()<end:time.sleep(.02)
 x.XWarpPointer(d,0,root,0,0,0,0,*saved_pointer);x.XFlush(d)
 state=State();x.XkbGetState(d,0x100,C.byref(state))
 record('restored',active=hex(active()),layout_group=state.group,original_layout=saved_state.group,pointer=saved_pointer,probe_exit=process.returncode if process else None)
