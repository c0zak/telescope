import ast,subprocess,shlex,json,hashlib
from pathlib import Path
ROOT=Path('/home/codex/telescope/artifacts/2026-12-01-firmware');RAW=ROOT/'raw'
phase1=json.loads((RAW/'deployment-phase1-summary.json').read_text());assert phase1['success'] and phase1['local_backups_saved_before_write']
for name,item in phase1['backup_files'].items():assert hashlib.sha256((RAW/('deployment-'+name)).read_bytes()).hexdigest()==item['sha256']
assert hashlib.sha256(Path(phase1['rollback']['path']).read_bytes()).hexdigest()==phase1['rollback']['sha256']
tree=ast.parse((RAW/'deployment-phase1.py').read_text());remote=next(ast.literal_eval(node.value) for node in tree.body if isinstance(node,ast.Assign) and any(isinstance(t,ast.Name) and t.id=='remote' for t in node.targets))
prefix=remote.split('\ntry:\n',1)[0]
body=r'''
out['phase']='write-verify-then-stationary-probe';out['started']=p['original_started'];out['phase2_started']=datetime.datetime.now().astimezone().isoformat();out['workdir']=p['workdir']
try:
 work=p['workdir'];assert work.startswith('/tmp/eq3-firmware-phase1-') and os.path.isdir(work)
 for name,expected in [('EQ3Controller.ino.hex',p['hex_sha']),('firmware-probe',p['probe_sha'])]:assert hashlib.sha256(open(os.path.join(work,name),'rb').read()).hexdigest()==expected
 identity_and_holders();kernelcheck('kernel_before_write')
 cmd=[base+'/bin/avrdude','-N','-C',base+'/etc/avrdude.conf','-p','m328p','-c','arduino','-b','115200','-P',port,'-D','-v','-U','flash:w:'+work+'/EQ3Controller.ino.hex:i']
 r=run(cmd,90)
 for name,key in [('upload.stdout','stdout'),('upload.stderr','stderr')]:
  with open(os.path.join(work,name),'w') as f:f.write(r[key])
 out['upload_returncode']=r['returncode'];text=r['stdout']+r['stderr']
 assert r['returncode']==0,r
 assert re.search(r'device signature\s*=\s*(?:0x)?1e\s*95\s*0f',text,re.I),'expected signature not proven'
 assert not re.search(r'not in sync|getsync.*(error|attempt)|error:|protocol error',text,re.I),'sync/protocol error'
 assert re.search(r'22770\s+bytes\s+of\s+flash\s+verified',text,re.I),'required automatic verification not proven'
 out['write_and_verify_pass']=True;out['verified_at']=datetime.datetime.now().astimezone().isoformat()
 kernelcheck('kernel_after_write');identity_and_holders()
 probe=run([work+'/firmware-probe','--port',port,'--confirmed-flash','--boot-wait=3s','--observe=2s'],25)
 for name,key in [('probe.jsonl','stdout'),('probe.stderr','stderr')]:
  with open(os.path.join(work,name),'w') as f:f.write(probe[key])
 out['probe_returncode']=probe['returncode']
 records=[json.loads(line) for line in probe['stdout'].splitlines() if line.strip()]
 out['probe_records_count']=len(records)
 out['probe_summary']=[record for record in records if record.get('type')=='summary']
 identity_and_holders();kernelcheck('kernel_after_probe')
 assert probe['returncode']==0,probe
 assert out['probe_summary'] and out['probe_summary'][-1].get('detail','').startswith('PASS'),out['probe_summary']
 out['success']=True
except Exception as e:
 out['success']=False;out['failure']=repr(e);out['traceback']=traceback.format_exc()
finally:
 out['finished']=datetime.datetime.now().astimezone().isoformat();print(json.dumps(out))
'''
remote=prefix+'\n'+body
opts=['-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
cmd=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',shlex.join(['python3','-c',remote])])]
payload={'workdir':phase1['workdir'],'original_started':phase1['started'],'hex_sha':'9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506','probe_sha':'2217239a13715b0dfb0c708a1fc0de72a900b880f07122f692d3a70e9c1d5b4c'}
r=subprocess.run(cmd,input=json.dumps(payload),text=True,capture_output=True,timeout=140)
(RAW/'deployment-phase2-transport.stderr').write_text(r.stderr);(RAW/'deployment-phase2-remote-result.json').write_text(r.stdout)
assert r.returncode==0,(r.returncode,r.stderr)
out=json.loads(r.stdout)
for i,item in enumerate(out['actions']):
 (RAW/('deployment-phase2-command-%02d.txt'%i)).write_text(shlex.join(item['argv'])+'\nEXIT='+str(item['returncode'])+'\nSTDOUT:\n'+item['stdout']+'\nSTDERR:\n'+item['stderr'])
 if any('flash:w:' in arg for arg in item['argv']):
  (RAW/'deployment-upload.stdout').write_text(item['stdout']);(RAW/'deployment-upload.stderr').write_text(item['stderr'])
 if item['argv'][0].endswith('/firmware-probe'):
  (RAW/'deployment-probe.jsonl').write_text(item['stdout']);(RAW/'deployment-probe.stderr').write_text(item['stderr'])
summary={key:value for key,value in out.items() if key!='actions'}
(RAW/'deployment-phase2-summary.json').write_text(json.dumps(summary,indent=2)+'\n')
with (ROOT/'deployment.md').open('a') as f:f.write('\n## PHASE2/PHASE3 по явному GO координатора\n\n```json\n'+json.dumps(summary,indent=2)+'\n```\n\nИсходные write/verify и query-only transcript сохранены отдельно. Факт программного состояния не является измерением электрических GPIO или положения монтировки. Движение не разрешалось.\n')
print(json.dumps(summary,indent=2))
raise SystemExit(0 if out['success'] else 1)
