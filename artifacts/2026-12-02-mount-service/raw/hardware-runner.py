import os,sys,pathlib,subprocess,json,time,signal,hashlib,datetime
base=pathlib.Path(__file__).resolve().parent
os.umask(0o077)
events=open(base/'hardware-api.jsonl','w',buffering=1)
def log(kind,**v): events.write(json.dumps({'at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'kind':kind,**v})+'\n')
sock=base/'runtime/mount.sock'; (base/'runtime').mkdir(mode=0o700); (base/'client').mkdir(mode=0o700)
cfg=json.loads((base/'config.json').read_text()); cfg['socket']=str(sock); (base/'config.json').write_text(json.dumps(cfg,indent=2)+'\n')
cmd=[str(base/'mount-service'),'--config',str(base/'config.json'),'--trace-serial']
log('daemon_start',argv=cmd)
f=open(base/'hardware-daemon.log','w',buffering=1); p=subprocess.Popen(cmd,stdout=f,stderr=f)
failed=None; session=None; pos=None

def query(*q):
 c=[str(base/'mountctl'),'--socket',str(sock),'--state-file',str(base/'client/identity.json'),'--timeout','2s',*q]
 t=time.monotonic(); r=subprocess.run(c,capture_output=True,text=True,timeout=3)
 log('api',argv=c,exit=r.returncode,elapsed_s=time.monotonic()-t,stdout=r.stdout,stderr=r.stderr)
 assert r.returncode==0,r.stderr
 return [json.loads(x) for x in r.stdout.splitlines()]
def status():
 return next(x['data'] for x in query('status') if x['kind']=='status')
def healthy(s):
 global session,pos
 assert s['link_state']=='READY' and not s['simulated'] and not s['armed'] and s['linked'] and s['fault']=='NONE' and not s['stale'],s
 assert s['outputs']&36==36 and s['outputs']&9==0,s
 assert not s['tracking']['intent'] and not s['leases'],s
 values={}
 for a in s['axes']:
  assert not a['enabled'] and a['mode']=='IDLE' and not a['stale'] and not a['active_operation_id'],a
  for k in ['base_mhz','correction_mhz','rate_mhz','remaining_steps','pulse_remaining_ms']: assert int(a[k])==0,a
  values[a['axis']]=a['position_steps']
 if session is None: session=s['session']; pos=values
 assert session==s['session'] and pos==values,(session,pos,s)
try:
 deadline=time.monotonic()+4
 while True:
  assert p.poll() is None,'daemon exited during startup'
  if sock.exists():
   s=status()
   if s['last_error']: raise RuntimeError(s['last_error'])
   if s['link_state']=='READY': healthy(s); break
   assert s['link_state']=='CONNECTING',s
  assert time.monotonic()<deadline,'startup budget expired'
  time.sleep(.1)
 for q in [('info',),('caps',),('status','ra'),('status','dec'),('config','get'),('tracking','status')]: query(*q)
 start=time.monotonic()
 while time.monotonic()-start<20:
  healthy(status()); time.sleep(1)
 log('stationary_pass',duration_s=time.monotonic()-start,session=session,positions=pos)
except BaseException as e:
 failed=repr(e); log('failure',error=failed)
finally:
 if p.poll() is None:
  p.send_signal(signal.SIGTERM)
  try: p.wait(timeout=4)
  except subprocess.TimeoutExpired:
   # Only this runner's own daemon. No unrelated process is targeted.
   p.kill(); p.wait(); failed=failed or 'own daemon required kill after shutdown timeout'
 f.close(); log('daemon_stop',exit=p.returncode,socket_exists=sock.exists(),failure=failed)
 events.close()
sys.exit(1 if failed or p.returncode else 0)
