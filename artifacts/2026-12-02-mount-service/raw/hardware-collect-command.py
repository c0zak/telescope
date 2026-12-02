import subprocess,shlex,json,pathlib,tarfile,io
r=pathlib.Path('/home/codex/telescope'); out=r/'artifacts/2026-12-02-mount-service/raw'; meta=json.loads((out/'hardware-transfer.json').read_text()); d=meta['target_directory']; opts=meta['ssh_options']
def remote(script):
 c=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',shlex.join(['sh','-c',script])])]; x=subprocess.run(c,capture_output=True,timeout=15); assert x.returncode==0,(x.returncode,x.stderr); return x.stdout
b=remote('cd '+shlex.quote(d)+'; tar -cf - hardware-api.jsonl hardware-daemon.log config.json')
with tarfile.open(fileobj=io.BytesIO(b)) as t:
 for n in ['hardware-api.jsonl','hardware-daemon.log','config.json']:
  data=t.extractfile(n).read(); (out/('hardware-target-config.json' if n=='config.json' else n)).write_bytes(data)
script='''date -Is
p=/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00
fuser -v "$p" 2>&1 || true
if command -v lsof >/dev/null; then lsof "$p" 2>&1 || true; fi
ps -eo pid,user,comm,args | awk '$3=="mount-service" || $3=="mountctl"'
ls -la %s/runtime
journalctl -k --since '2026-12-02 10:49:50' --until '2026-12-02 10:52:00' --no-pager 2>&1 | tail -60
'''%shlex.quote(d)
cleanup=remote(script).decode(); (out/'hardware-cleanup.log').write_text(cleanup); print(cleanup)
rows=[json.loads(l) for l in (out/'hardware-api.jsonl').read_text().splitlines()]; print(json.dumps([x for x in rows if x['kind']!='api'],indent=2)); print((out/'hardware-daemon.log').read_text()[:2500]); print('rows',len(rows))
