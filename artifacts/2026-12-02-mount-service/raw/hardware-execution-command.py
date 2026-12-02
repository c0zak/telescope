import subprocess,shlex,json,pathlib,datetime
r=pathlib.Path('/home/codex/telescope'); out=r/'artifacts/2026-12-02-mount-service/raw'; meta=json.loads((out/'hardware-transfer.json').read_text()); d=meta['target_directory']; opts=meta['ssh_options']
script='''set -eu
cd %s
p=/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00
if fuser "$p" >/dev/null 2>&1; then echo 'OWNER APPEARED: ABORT'; exit 2; fi
python3 hardware-runner.py
'''%shlex.quote(d)
cmd=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',shlex.join(['sh','-c',script])])]
t=datetime.datetime.now(datetime.timezone.utc).isoformat(); x=subprocess.run(cmd,capture_output=True,text=True,timeout=45)
e={'start':t,'end':datetime.datetime.now(datetime.timezone.utc).isoformat(),'argv':cmd,'exit':x.returncode,'stdout':x.stdout,'stderr':x.stderr}; (out/'hardware-execution.json').write_text(json.dumps(e,indent=2)); print(json.dumps(e,indent=2))
