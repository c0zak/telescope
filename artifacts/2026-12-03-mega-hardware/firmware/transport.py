#!/usr/bin/env python3
"""Single-owner bounded Mega deployment helper. No motion/protocol commands."""
import base64, datetime, hashlib, json, pathlib, re, subprocess, sys
ROOT=pathlib.Path('/home/codex/telescope')
OUT=ROOT/'artifacts/2026-12-03-mega-hardware/firmware'
OPTIONS=['-T','-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
SSH=['ssh',*OPTIONS,'gate','ssh',*OPTIONS,'jumper','sh','-s']
STATE=OUT/'transport-state.json'
HEX=ROOT/'artifacts/2026-12-03-mega-no-d42/firmware/candidate/EQ3Controller-1.3.0-MEGA2560.hex'
EXPECTED='f2f940a971402d9df4b49c655b958fe2f5e49db3c9a688a0a1f45607fa555e5c'
AVR='/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude'
CONF='/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/etc/avrdude.conf'
PORT='/dev/serial/by-id/usb-FTDI_USB__-__Serial-if00-port0'
BYPATH='/dev/serial/by-path/pci-0000:00:14.0-usb-0:5.1.1.3:1.0-port0'
def now():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def run(script,name,timeout=110):
    start=now();r=subprocess.run(SSH,input=script.encode(),capture_output=True,timeout=timeout)
    (OUT/'raw'/f'{name}.stdout').write_bytes(r.stdout);(OUT/'raw'/f'{name}.stderr').write_bytes(r.stderr)
    with (OUT/'transport-events.jsonl').open('a') as f:f.write(json.dumps({'phase':name,'start_utc':start,'end_utc':now(),'exit_code':r.returncode,'ssh_argv':SSH})+'\n')
    if r.returncode:raise RuntimeError(f'{name} exit{r.returncode}: '+r.stdout.decode(errors='replace')[-2500:]+r.stderr.decode(errors='replace')[-1000:])
    return r.stdout
phase=sys.argv[1]
if phase=='prepare':
    assert hashlib.sha256(HEX.read_bytes()).hexdigest()==EXPECTED
    script=f'''set -eu
umask 077
tmp=$(mktemp -d /tmp/eq3-mega-no-d42.XXXXXX)
python3 - "$tmp" <<'REMOTE'
import os,sys,json,subprocess,pathlib,hashlib
p={PORT!r}; q={BYPATH!r}; tmp=sys.argv[1]
assert os.path.realpath(p)==os.path.realpath(q)=='/dev/ttyUSB0'
assert os.access(p,os.R_OK|os.W_OK)
r=subprocess.run(['fuser','-v',p],capture_output=True)
assert r.returncode==1,(r.returncode,r.stdout,r.stderr)
assert pathlib.Path({AVR!r}).is_file() and pathlib.Path({CONF!r}).is_file()
print(json.dumps({{'tmp':tmp,'user':subprocess.check_output(['id','-un'],text=True).strip(),'port':p,'real_port':os.path.realpath(p),'by_path':q,'fuser_exit':r.returncode,'avrdude':{AVR!r},'config':{CONF!r}}}))
REMOTE
'''
    data=json.loads(run(script,'prepare').decode());assert re.fullmatch('/tmp/eq3-mega-no-d42\\.[A-Za-z0-9]+',data['tmp'])
    STATE.write_text(json.dumps(data,indent=2)+'\n')
    payload=base64.b64encode(HEX.read_bytes()).decode();tmp=data['tmp']
    script=f'''set -eu
umask 077
python3 - <<'REMOTE'
import base64,hashlib,pathlib
p=pathlib.Path({(tmp+'/application.hex')!r});data=base64.b64decode({payload!r});assert hashlib.sha256(data).hexdigest()=={EXPECTED!r};p.write_bytes(data);print(hashlib.sha256(p.read_bytes()).hexdigest())
REMOTE
'''
    receipt=run(script,'transfer').decode().strip();assert receipt==EXPECTED;print(json.dumps(data));print('TRANSFER_SHA256',receipt)
elif phase in ['backup1','backup2','upload']:
    state=json.loads(STATE.read_text());tmp=state['tmp'];assert re.fullmatch('/tmp/eq3-mega-no-d42\\.[A-Za-z0-9]+',tmp)
    if phase=='upload':
        info=json.loads((OUT/'backup-summary.json').read_text());assert info['signature']=='1e9801' and info['matching_flash_backups']
        ops=f'-D -U flash:w:{tmp}/application.hex:i'
    else:
        ops=f'-n -D -A -U signature:r:{tmp}/{phase}-signature.bin:r -U flash:r:{tmp}/{phase}-flash.bin:r'
    script=f'''set -eu
port='{PORT}'
python3 - <<'CHECK_PORT'
import os
assert os.path.realpath({PORT!r})==os.path.realpath({BYPATH!r})=='/dev/ttyUSB0'
assert os.access({PORT!r},os.R_OK|os.W_OK)
CHECK_PORT
if fuser "$port" >'{tmp}/{phase}-fuser.log' 2>&1; then cat '{tmp}/{phase}-fuser.log'; echo PORT_BUSY; exit 17; else rc=$?; test "$rc" -eq 1; fi
if timeout 90 '{AVR}' -N -C '{CONF}' -p m2560 -c wiring -P "$port" -b 115200 {ops} >'{tmp}/{phase}.log' 2>&1; then cat '{tmp}/{phase}.log'; else rc=$?; cat '{tmp}/{phase}.log'; exit "$rc"; fi
'''
    result=run(script,phase).decode(errors='replace');print(result[-4500:])
    if phase!='upload':
        for kind in ['signature','flash']:
            data=run(f"cat '{tmp}/{phase}-{kind}.bin'\n",f'{phase}-{kind}-copy')
            (OUT/'raw'/f'{phase}-{kind}.bin').write_bytes(data)
        signature=(OUT/'raw'/f'{phase}-signature.bin').read_bytes().hex();flash=(OUT/'raw'/f'{phase}-flash.bin').read_bytes()
        assert signature=='1e9801' and len(flash)==262144,(signature,len(flash))
        print(json.dumps({'signature':signature,'flash_bytes':len(flash),'flash_sha256':hashlib.sha256(flash).hexdigest()}))
        if phase=='backup2':
            first=(OUT/'raw'/'backup1-flash.bin').read_bytes();assert flash==first
            report={'signature':signature,'flash_bytes':len(flash),'flash_sha256':hashlib.sha256(flash).hexdigest(),'matching_flash_backups':True,'application_before_upload':'UNKNOWN','bootloader_contents_not_independently_identified':True}
            (OUT/'backup-summary.json').write_text(json.dumps(report,indent=2)+'\n')
    else:
        assert 'verified' in result.lower(), 'No verified receipt'
        report={'phase':'APPLICATION_WRITE_AND_READBACK_VERIFY','end_utc':now(),'status':'AVRDUDE_EXIT0_VERIFY_RECEIPT','hex_sha256':EXPECTED,'hardware_motion_commands_sent':False,'arm_or_enable_sent':False,'fuses_or_eeprom_operations':False,'avrdude_auto_verify_not_disabled':True}
        (OUT/'upload-receipt.json').write_text(json.dumps(report,indent=2)+'\n');print(json.dumps(report))
else:raise RuntimeError('Unknown phase')
