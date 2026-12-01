#!/usr/bin/env python3
"""Local synthetic native-window smoke. Run only under Xvfb -nolisten tcp."""
import ctypes, ctypes.util, json, os, signal, subprocess, sys, time
from pathlib import Path
root=Path('/home/codex/telescope')
art=root/'artifacts/2026-12-01-camera-split-build'
binary=root/'apps/camera-split/bin/camera-split'
env=os.environ.copy(); env.update(LIBGL_ALWAYS_SOFTWARE='1',FYNE_SCALE='1',LANG='C.UTF-8')
print('binary',binary,'display',env.get('DISPLAY'),flush=True)
with (art/'raw/validation-native-app.log').open('w') as log:
 p=subprocess.Popen([str(binary),'--demo'],env=env,stdout=log,stderr=subprocess.STDOUT)
 try:
  time.sleep(8)
  if p.poll() is not None: raise RuntimeError('demo exited before screenshot: '+str(p.returncode))
  x=ctypes.CDLL(ctypes.util.find_library('X11'))
  x.XOpenDisplay.argtypes=[ctypes.c_char_p];x.XOpenDisplay.restype=ctypes.c_void_p
  x.XDefaultRootWindow.argtypes=[ctypes.c_void_p];x.XDefaultRootWindow.restype=ctypes.c_ulong
  x.XQueryTree.argtypes=[ctypes.c_void_p,ctypes.c_ulong,ctypes.POINTER(ctypes.c_ulong),ctypes.POINTER(ctypes.c_ulong),ctypes.POINTER(ctypes.POINTER(ctypes.c_ulong)),ctypes.POINTER(ctypes.c_uint)]
  x.XFetchName.argtypes=[ctypes.c_void_p,ctypes.c_ulong,ctypes.POINTER(ctypes.c_char_p)]
  x.XFree.argtypes=[ctypes.c_void_p]
  x.XInternAtom.argtypes=[ctypes.c_void_p,ctypes.c_char_p,ctypes.c_int];x.XInternAtom.restype=ctypes.c_ulong
  x.XGetWindowProperty.argtypes=[ctypes.c_void_p,ctypes.c_ulong,ctypes.c_ulong,ctypes.c_long,ctypes.c_long,ctypes.c_int,ctypes.c_ulong,ctypes.POINTER(ctypes.c_ulong),ctypes.POINTER(ctypes.c_int),ctypes.POINTER(ctypes.c_ulong),ctypes.POINTER(ctypes.c_ulong),ctypes.POINTER(ctypes.POINTER(ctypes.c_ubyte))]
  d=x.XOpenDisplay(None); r=x.XDefaultRootWindow(d)
  rr=ctypes.c_ulong();parent=ctypes.c_ulong();children=ctypes.POINTER(ctypes.c_ulong)();n=ctypes.c_uint()
  x.XQueryTree(d,r,ctypes.byref(rr),ctypes.byref(parent),ctypes.byref(children),ctypes.byref(n))
  print('root_children',n.value,flush=True)
  windows=[]
  for i in range(n.value):
   name=ctypes.c_char_p()
   if x.XFetchName(d,children[i],ctypes.byref(name)) and name.value:
    windows.append({'id':children[i],'title':name.value.decode(errors='replace')});x.XFree(name)
   else:
    at=ctypes.c_ulong();fm=ctypes.c_int();ni=ctypes.c_ulong();ba=ctypes.c_ulong();prop=ctypes.POINTER(ctypes.c_ubyte)()
    atom=x.XInternAtom(d,b'_NET_WM_NAME',0)
    x.XGetWindowProperty(d,children[i],atom,0,4096,0,0,ctypes.byref(at),ctypes.byref(fm),ctypes.byref(ni),ctypes.byref(ba),ctypes.byref(prop))
    if prop:
     windows.append({'id':children[i],'title':ctypes.string_at(prop,ni.value).decode(errors='replace')});x.XFree(prop)
  if children:x.XFree(children)
  print('windows',json.dumps(windows,ensure_ascii=False),flush=True)
  cmd=['ffmpeg','-hide_banner','-v','error','-f','x11grab','-video_size','1200x800','-i',env['DISPLAY'],'-frames:v','1','-threads','1','-y',str(art/'validation-native-window.png')]
  print('capture',cmd,flush=True);subprocess.run(cmd,check=True,timeout=12)
  if not any(w['title'].startswith('Camera Split') for w in windows):raise RuntimeError('native Camera Split window not found')
  if env.get('CAMERA_SPLIT_NATIVE_CLICK')=='1':
   class Button(ctypes.Structure):
    _fields_=[('type',ctypes.c_int),('serial',ctypes.c_ulong),('send_event',ctypes.c_int),('display',ctypes.c_void_p),('window',ctypes.c_ulong),('root',ctypes.c_ulong),('subwindow',ctypes.c_ulong),('time',ctypes.c_ulong),('x',ctypes.c_int),('y',ctypes.c_int),('x_root',ctypes.c_int),('y_root',ctypes.c_int),('state',ctypes.c_uint),('button',ctypes.c_uint),('same_screen',ctypes.c_int)]
   class Event(ctypes.Union):
    _fields_=[('button',Button),('pad',ctypes.c_long*24)]
   x.XWarpPointer.argtypes=[ctypes.c_void_p,ctypes.c_ulong,ctypes.c_ulong,ctypes.c_int,ctypes.c_int,ctypes.c_uint,ctypes.c_uint,ctypes.c_int,ctypes.c_int]
   x.XSendEvent.argtypes=[ctypes.c_void_p,ctypes.c_ulong,ctypes.c_int,ctypes.c_long,ctypes.POINTER(Event)]
   x.XFlush.argtypes=[ctypes.c_void_p]
   window=next(w['id'] for w in windows if w['title'].startswith('Camera Split'))
   x.XWarpPointer(d,0,window,0,0,0,0,850,375);x.XFlush(d);time.sleep(.2)
   for eventtype,mask,state in [(4,1<<2,0),(5,1<<3,1<<8)]:
    event=Event();event.button=Button(type=eventtype,serial=0,send_event=1,display=d,window=window,root=r,subwindow=0,time=0,x=850,y=375,x_root=850,y_root=375,state=state,button=1,same_screen=1)
    print('XSendEvent',eventtype,x.XSendEvent(d,window,0,mask,ctypes.byref(event)),flush=True);x.XFlush(d);time.sleep(.15)
   time.sleep(3)
   activecmd=cmd[:-1]+[str(art/'validation-native-active.png')]
   subprocess.run(activecmd,check=True,timeout=12)
   print('ACTIVE_SCREENSHOT_CREATED',flush=True)
  p.send_signal(signal.SIGTERM)
  rc=p.wait(timeout=8)
  print('SIGTERM_EXIT',rc,flush=True)
  if rc!=0:raise RuntimeError('ungraceful native exit: '+str(rc))
 finally:
  if p.poll() is None:p.kill();p.wait()
