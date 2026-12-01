import subprocess,shlex,json,hashlib,base64,datetime
from pathlib import Path
ROOT=Path('/home/codex/telescope/artifacts/2026-12-01-firmware');RAW=ROOT/'raw'
HEX=RAW/'deployment-candidate-app.hex';PROBE=ROOT/'firmware-probe'
HEX_SHA='9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506'
PROBE_SHA='2217239a13715b0dfb0c708a1fc0de72a900b880f07122f692d3a70e9c1d5b4c'
assert hashlib.sha256(HEX.read_bytes()).hexdigest()==HEX_SHA
assert hashlib.sha256(PROBE.read_bytes()).hexdigest()==PROBE_SHA
remote=r'''
import subprocess,os,json,base64,hashlib,tempfile,datetime,re,traceback
p=json.load(__import__('sys').stdin);out={'phase':'backup-only','started':datetime.datetime.now().astimezone().isoformat(),'actions':[]}
port='/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00'
base='/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1'
def run(args,timeout=20):
 r=subprocess.run(args,text=True,capture_output=True,timeout=timeout);item={'argv':args,'returncode':r.returncode,'stdout':r.stdout,'stderr':r.stderr};out['actions'].append(item);return item
def identity_and_holders():
 u=run(['udevadm','info','--query=property','--name='+port]);assert u['returncode']==0
 props=dict(line.split('=',1) for line in u['stdout'].splitlines() if '=' in line)
 assert props['ID_VENDOR_ID']=='2341' and props['ID_MODEL_ID']=='0043' and props['ID_SERIAL_SHORT']=='557353232353515050C1'
 out['device_properties']=props;out['real_port']=os.path.realpath(port)
 f=run(['fuser','-v',port]);assert f['returncode']==1 and not f['stdout'].strip(),f
 l=run(['lsof','-t','--',port]);assert l['returncode']==1 and not l['stdout'].strip(),l
 assert os.access(port,os.R_OK|os.W_OK)
def kernelcheck(label):
 k=run(['journalctl','-k','--since='+out['started'],'--no-pager','-o','short-iso']);assert k['returncode']==0
 out[label]=k['stdout']
 bad=[line for line in k['stdout'].splitlines() if ('3-5' in line or 'usb3-port5' in line or 'over-current' in line.lower()) and re.search(r'error|disconnect|over-current|reset|failed',line,re.I)]
 assert not bad,{'new_usb_errors':bad}
try:
 identity_and_holders();kernelcheck('kernel_before')
 work=tempfile.mkdtemp(prefix='eq3-firmware-phase1-');out['workdir']=work
 for name,data,digest in [('EQ3Controller.ino.hex',p['hex'],p['hex_sha']),('firmware-probe',p['probe'],p['probe_sha'])]:
  path=os.path.join(work,name);blob=base64.b64decode(data);assert hashlib.sha256(blob).hexdigest()==digest
  with open(path,'wb') as f:f.write(blob)
  if name=='firmware-probe':os.chmod(path,0o755)
  out[name+'_sha256']=hashlib.sha256(open(path,'rb').read()).hexdigest()
 identity_and_holders();kernelcheck('kernel_before_backup')
 cmd=[base+'/bin/avrdude','-N','-C',base+'/etc/avrdude.conf','-p','m328p','-c','arduino','-b','115200','-P',port,'-n','-D','-A','-v','-U','flash:r:'+work+'/flash-before-a.bin:r','-U','flash:r:'+work+'/flash-before-b.bin:r']
 r=run(cmd,90)
 for name,key in [('backup.stdout','stdout'),('backup.stderr','stderr')]:
  with open(os.path.join(work,name),'w') as f:f.write(r[key])
 out['backups']={}
 for name in ['flash-before-a.bin','flash-before-b.bin']:
  path=os.path.join(work,name)
  if os.path.exists(path):
   blob=open(path,'rb').read();out['backups'][name]={'size':len(blob),'sha256':hashlib.sha256(blob).hexdigest(),'base64':base64.b64encode(blob).decode()}
 assert r['returncode']==0,r
 assert re.search(r'device signature\s*=\s*(?:0x)?1e\s*95\s*0f',r['stdout']+r['stderr'],re.I),'expected signature not proven'
 assert len(out['backups'])==2
 a,b=out['backups'].values();assert a['size']==b['size']==32768 and a['sha256']==b['sha256']
 identity_and_holders();kernelcheck('kernel_after_backup')
 out['success']=True
except Exception as e:
 out['success']=False;out['failure']=repr(e);out['traceback']=traceback.format_exc()
finally:
 out['finished']=datetime.datetime.now().astimezone().isoformat();print(json.dumps(out))
'''
opts=['-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
cmd=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',shlex.join(['python3','-c',remote])])]
payload={'hex':base64.b64encode(HEX.read_bytes()).decode(),'hex_sha':HEX_SHA,'probe':base64.b64encode(PROBE.read_bytes()).decode(),'probe_sha':PROBE_SHA}
r=subprocess.run(cmd,input=json.dumps(payload),text=True,capture_output=True,timeout=150)
(RAW/'deployment-phase1-transport.stderr').write_text(r.stderr)
(RAW/'deployment-phase1-remote-result.json').write_text(r.stdout)
assert r.returncode==0,(r.returncode,r.stderr)
out=json.loads(r.stdout)
for i,item in enumerate(out['actions']):
 (RAW/('deployment-phase1-command-%02d.txt'%i)).write_text(shlex.join(item['argv'])+'\nEXIT='+str(item['returncode'])+'\nSTDOUT:\n'+item['stdout']+'\nSTDERR:\n'+item['stderr'])
for name,item in out.get('backups',{}).items():
 blob=base64.b64decode(item['base64']);assert hashlib.sha256(blob).hexdigest()==item['sha256'];(RAW/('deployment-'+name)).write_bytes(blob)
assert out['success'],out.get('failure')
a=(RAW/'deployment-flash-before-a.bin').read_bytes();b=(RAW/'deployment-flash-before-b.bin').read_bytes();assert a==b and len(a)==32768
app=a[:0x7e00];assert len(set(app))>2 and app[:4]!=b'\xff'*4
word=int.from_bytes(app[:2],'little');assert (word&0xfe0e)==0x940c or (word&0xf000)==0xc000,('resetvector',app[:8].hex())
def ihex(data):
 lines=[]
 for addr in range(0,len(data),16):
  payload=data[addr:addr+16];record=bytes([len(payload),addr>>8,addr&255,0])+payload;lines.append(':'+record.hex().upper()+('%02X'%((-sum(record))&255)))
 return '\n'.join(lines+[':00000001FF'])+'\n'
rollback=RAW/'deployment-rollback-application-only.hex';rollback.write_text(ihex(app))
ref={}
for line in (RAW/'deployment-reference-optiboot-atmega328.hex').read_text().splitlines():
 rec=bytes.fromhex(line[1:]);assert sum(rec)%256==0
 if rec[3]==0:
  addr=int.from_bytes(rec[1:3],'big');ref.update({addr+i:v for i,v in enumerate(rec[4:-1])})
bootmatch=all(a[addr]==value for addr,value in ref.items())
summary={key:value for key,value in out.items() if key not in ['actions','backups']}
summary['backup_files']={name:{k:v for k,v in item.items() if k!='base64'} for name,item in out['backups'].items()}
summary['local_backups_saved_before_write']=True
summary['rollback']={'path':str(rollback),'sha256':hashlib.sha256(rollback.read_bytes()).hexdigest(),'data_bytes':len(app),'max_address':0x7dff}
summary['reset_vector_hex']=app[:8].hex();summary['official_bootloader_known_bytes_match']=bootmatch;summary['official_bootloader_reference_bytes_compared']=len(ref)
summary['eeprom_read']=False;summary['application_written']=False;summary['probe_executed']=False
(RAW/'deployment-phase1-summary.json').write_text(json.dumps(summary,indent=2)+'\n')
with (ROOT/'deployment.md').open('a') as f:f.write('\n## PHASE1 выполнена по явному GO координатора\n\n```json\n'+json.dumps(summary,indent=2)+'\n```\n\nПодпись ATmega328P проверена AVRDUDE; два чтения Flash выполнены в одном соединении,32768байт каждое, копии совпали и сохранены локально до любой записи. Application-only rollback HEX содержит только0..0x7dff, полный Flash backup для записи не используется. Boot region comparison — информационный provenance, не чтение fuse. EEPROM не читалась. App не записывался, probe и любые команды протокола не отправлялись. Ожидается отдельный WRITE GO.\n')
print(json.dumps(summary,indent=2))
