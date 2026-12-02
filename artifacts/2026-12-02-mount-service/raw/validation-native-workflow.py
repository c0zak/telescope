#!/usr/bin/env python3
"""Standalone production daemon/CLI workflow. SYNTHETIC ONLY; never real serial."""
import hashlib,json,os,signal,subprocess,tempfile,threading,time
from pathlib import Path
ROOT=Path('/home/codex/telescope');APP=ROOT/'apps/mount-service';ART=ROOT/'artifacts/2026-12-02-mount-service';RAW=ART/'raw'
DAEMON=APP/'bin/mount-service';CLI=APP/'bin/mountctl'
EXPECTED={str(DAEMON):'6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68',str(CLI):'f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662'}
EVENTS=RAW/'validation-native-events.jsonl';EVENTS.write_text('')
def record(event,value):
 with EVENTS.open('a') as f:f.write(json.dumps({'event':event,'value':value},ensure_ascii=False)+'\n')
 print(event,json.dumps(value,ensure_ascii=False)[:700],flush=True)
def data(rows,kind):
 matches=[r['data'] for r in rows if r.get('kind')==kind]
 assert matches,('missing output kind',kind,rows)
 return matches[-1]
def axis(s,name):return next(a for a in s['axes'] if a['axis']==name)
for path,expected in EXPECTED.items():assert hashlib.sha256(Path(path).read_bytes()).hexdigest()==expected,(path,'binary SHA changed')
record('binaries',EXPECTED)
sim_example=APP/'docs/config.simulated.json';hw_example=APP/'docs/config.hardware.example.json'
sim_cfg=json.loads(sim_example.read_text());hw_cfg=json.loads(hw_example.read_text())
assert sim_cfg['simulate'] is True and hw_cfg['simulate'] is False
assert hw_cfg['port']=='' and hw_cfg['confirmed_firmware'] is False,'refuse unsafe hardware example before executing anything'
with tempfile.TemporaryDirectory(prefix='ms-native-') as tmp:
 base=Path(tmp);runtime=base/'runtime';state=base/'state';clientdir=base/'client'
 for p in [runtime,state,clientdir]:p.mkdir(mode=0o700)
 sock=runtime/'mount.sock';clientfile=clientdir/'identity.json'
 env=os.environ.copy();env.update(XDG_RUNTIME_DIR=str(runtime),XDG_STATE_HOME=str(state))
 auto_ids=[];client_ids=set();mutations=0;daemon=None;daemonlog=None
 def ctl(name,args,extra=(),rc=0,auto=True):
  cmd=[str(CLI),'--socket',str(sock),'--state-file',str(clientfile),'--timeout','2s',*extra,*args]
  start=time.monotonic();p=subprocess.run(cmd,env=env,text=True,capture_output=True,timeout=4)
  record('cli',{'step':name,'argv':cmd,'exit':p.returncode,'wall_s':round(time.monotonic()-start,6),'stdout':p.stdout,'stderr':p.stderr})
  assert p.returncode==rc,(name,p.returncode,p.stdout,p.stderr)
  rows=[json.loads(line) for line in p.stdout.splitlines() if line.strip()]
  receipts=[r for r in rows if r.get('kind')=='request']
  for r in receipts:
   assert r['simulated'] is True,'mutation receipt is not explicitly synthetic'
   if auto:auto_ids.append(int(r['client_request_id']));client_ids.add(r['client_instance_id'])
  return rows
 def status(name):return data(ctl(name,['status']),'status')
 def wait_status(name,predicate,seconds=5):
  end=time.monotonic()+seconds
  while time.monotonic()<end:
   s=status(name)
   if predicate(s):return s
   time.sleep(.08)
  raise AssertionError('timeout status '+name)
 def start_daemon(index):
  nonlocal_dummy=None
  log=(RAW/f'validation-native-daemon-{index}.log').open('w')
  cmd=[str(DAEMON),'--simulate','--config',str(sim_example),'--socket',str(sock)]
  p=subprocess.Popen(cmd,env=env,stdout=log,stderr=subprocess.STDOUT)
  end=time.monotonic()+4
  while not sock.exists() and time.monotonic()<end:
   assert p.poll() is None,'daemon exited during startup';time.sleep(.02)
  assert sock.exists(),'private Unix socket missing'
  assert sock.stat().st_mode&0o777==0o600
  info=data(ctl(f'info-{index}',['info']),'info')
  assert info['simulated'] is True and info['protocol']==1,'require SIMULATED Info before all mutations'
  record('daemon_started',{'index':index,'pid':p.pid,'argv':cmd,'instance':info['service_instance_id'],'simulated':info['simulated']})
  return p,log,info
 def stop_daemon(p,log,index):
  start=time.monotonic();p.send_signal(signal.SIGTERM);rc=p.wait(timeout=3);log.close()
  record('daemon_stopped',{'index':index,'exit':rc,'wall_s':round(time.monotonic()-start,6),'socket_removed':not sock.exists()})
  assert rc==0 and not sock.exists(),'daemon did not cleanly stop/remove socket'
 try:
  # The hardware example is asserted unconfirmed/empty above. Actual config
  # parsing must succeed and then the explicit no-hardware guard must reject.
  guard=subprocess.run([str(DAEMON),'--config',str(hw_example),'--socket',str(runtime/'guard.sock')],env=env,text=True,capture_output=True,timeout=3)
  record('hardware_example_guard',{'exit':guard.returncode,'stdout':guard.stdout,'stderr':guard.stderr,'config_sha256':hashlib.sha256(hw_example.read_bytes()).hexdigest()})
  assert guard.returncode!=0 and 'hardware is disabled' in guard.stderr and not (runtime/'guard.sock').exists()
  daemon,daemonlog,info=start_daemon(1);epoch=info['service_instance_id']
  initial=status('initial-status');assert not initial['armed'] and not initial['tracking']['intent']
  rejected=ctl('tracking-without-arm',['tracking','start'],rc=1);assert data(rejected,'operation')['state']=='FAILED'
  assert not status('still-disarmed')['armed']
  ctl('explicit-arm',['arm']);ctl('start-tracking',['tracking','start'])
  accepted=status('tracking-accepted');assert accepted['tracking']['intent'] and accepted['tracking']['target_rate_accepted']
  reached=wait_status('tracking-readback',lambda s:s['tracking']['target_rate_reached'])
  record('tracking_semantics',{'initial_accepted':accepted['tracking'],'later_readback':reached['tracking'],'limit':'wire simulator has no motor acceleration physics; this checks accepted vs authoritative rate readback, not physical ramp'})
  lease_rows=ctl('manual-acquire',['lease','acquire','ra','--ttl-ms','1500']);lease=data(lease_rows,'operation')['lease']
  lease_flags=['--lease-token',lease['token'],'--lease-generation',lease['generation']]
  manual=ctl('manual-rate',['rate','ra','--mhz','200000'],extra=lease_flags);manual_op=data(manual,'operation')
  paused=status('manual-paused');assert paused['tracking']['intent'] and paused['tracking']['paused_by_manual']
  ctl('manual-release',['lease','release','ra'],extra=lease_flags)
  restored=status('manual-restored');assert restored['tracking']['intent'] and restored['tracking']['target_rate_accepted'] and not restored['tracking']['paused_by_manual']
  cancelled=data(ctl('manual-operation',['operations','get',manual_op['id']]),'operation');assert cancelled['state']=='CANCELLED'
  pulse=ctl('pulse-ra',['pulse','ra','--mhz','10000','--ms','80'],extra=['--wait'])
  receipt=next(r for r in pulse if r['kind']=='request');pulse_op=data(pulse,'operation');assert pulse_op['state']=='COMPLETED'
  retry_flags=['--client-id',receipt['client_instance_id'],'--request-id',receipt['client_request_id'],'--service-instance',epoch,'--wait']
  retry=ctl('same-pulse-key',['pulse','ra','--mhz','10000','--ms','80'],extra=retry_flags,auto=False)
  retried=data(retry,'operation');assert retried['id']==pulse_op['id'] and retried['wire_request']==pulse_op['wire_request'] and retried['state']=='COMPLETED'
  conflict=ctl('pulse-body-conflict',['pulse','ra','--mhz','10000','--ms','81'],extra=retry_flags,rc=1,auto=False)
  ctl('prepare-dec',['enable','dec']);time.sleep(.005)
  dec=ctl('dec-pulse',['pulse','dec','--mhz','-10000','--ms','500']);dec_op=data(dec,'operation');assert dec_op['state']=='RUNNING'
  ctl('stop-only-tracking',['tracking','stop']);assert not status('tracking-stopped')['tracking']['intent']
  done=data(ctl('dec-completes-after-ra-stop',['operations','wait',dec_op['id']],extra=['--service-instance',epoch]),'operation');assert done['state']=='COMPLETED'
  moved=data(ctl('finite-ra',['move','ra','--steps','5','--mhz','100000'],extra=['--wait']),'operation');assert moved['state']=='COMPLETED'
  # Real watch process, draining stdout while a timed signal closes only client.
  ctl('tracking-for-watch',['tracking','start'])
  cmd=[str(CLI),'--socket',str(sock),'--state-file',str(clientfile),'watch','events']
  watch=subprocess.Popen(cmd,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
  timer=threading.Timer(.25,lambda:watch.send_signal(signal.SIGTERM) if watch.poll() is None else None);timer.start()
  out,err=watch.communicate(timeout=3);timer.cancel();watchrows=[json.loads(s) for s in out.splitlines() if s.strip()]
  record('watch',{'exit':watch.returncode,'stdout':out,'stderr':err})
  assert watch.returncode==0 and any(r.get('kind')=='event' for r in watchrows)
  assert status('tracking-survives-watch-close')['tracking']['intent']
  ctl('final-tracking-stop',['tracking','stop'])
  stop_daemon(daemon,daemonlog,1);daemon=None;daemonlog=None
  logs=[json.loads(s) for s in (RAW/'validation-native-daemon-1.log').read_text().splitlines() if s.strip()]
  fresh=[r for r in logs if r.get('msg')=='mutation_requested' and r.get('request',{}).get('client_instance_id')==receipt['client_instance_id'] and str(r.get('request',{}).get('client_request_id'))==receipt['client_request_id']]
  assert len(fresh)==1,('same PULSE key created multiple admissions in production audit',fresh)
  record('pulse_dedup_audit',{'operation_id':pulse_op['id'],'wire_session':pulse_op['wire_session'],'wire_request':pulse_op['wire_request'],'fresh_mutation_audit_records':len(fresh),'limit':'raw serial byte retries are independently checked in production-Adapter acceptance tests; standalone audit proves one logical request/Serial ID'})
  daemon,daemonlog,info2=start_daemon(2);assert info2['service_instance_id']!=epoch
  reboot=status('after-service-restart');assert not reboot['armed'] and not reboot['tracking']['intent']
  old=ctl('old-epoch-retry',['pulse','ra','--mhz','10000','--ms','80'],extra=retry_flags,rc=1,auto=False)
  assert not any(r.get('kind')=='request' for r in old),'old epoch was prepared as a new mutation'
  ctl('new-epoch-safe-disarm',['disarm'])
  stop_daemon(daemon,daemonlog,2);daemon=None;daemonlog=None
  assert len(client_ids)==1 and all(b>a for a,b in zip(auto_ids,auto_ids[1:])),('CLI identity/counter did not persist',auto_ids,client_ids)
  assert clientfile.stat().st_mode&0o777==0o600
  record('result',{'status':'PASS','stable_client_id':next(iter(client_ids)),'monotonic_auto_request_ids':auto_ids,'original_epoch':epoch,'new_epoch':info2['service_instance_id'],'all_devices':'SIMULATED ONLY','sim_example_sha256':hashlib.sha256(sim_example.read_bytes()).hexdigest()})
 finally:
  if daemon is not None:
   if daemon.poll() is None:daemon.send_signal(signal.SIGTERM)
   try:daemon.wait(timeout=3)
   except subprocess.TimeoutExpired:daemon.kill();daemon.wait()
  if daemonlog is not None:daemonlog.close()
