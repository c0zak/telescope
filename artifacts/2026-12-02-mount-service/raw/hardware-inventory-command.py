import subprocess,shlex,json,hashlib,pathlib,datetime
root=pathlib.Path('/home/codex/telescope'); out=root/'artifacts/2026-12-02-mount-service/raw'; out.mkdir(parents=True,exist_ok=True)
m=json.loads((out/'toolchain-binary-runtime-manifest.json').read_text())
for name,v in m['binaries'].items():
 p=pathlib.Path(v['path']); assert hashlib.sha256(p.read_bytes()).hexdigest()==v['sha256'],name
opts=['-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
script='''set -eu
 date -Is
 hostname
 id
 for p in /AGENTS.md /home/AGENTS.md /home/vmotchenko/AGENTS.md; do if test -f "$p"; then cat "$p"; fi; done
 ls -l /dev/serial/by-id /dev/serial/by-path
 p=/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00
 readlink -f "$p"
 stat -Lc '%a %U:%G %n' "$p"
 udevadm info --query=property --name="$p"
 fuser -v "$p" 2>&1 || true
 if command -v lsof >/dev/null; then lsof "$p" 2>&1 || true; fi
 ps -eo pid,user,comm,args | awk '$3=="mount-service" || $3=="mountctl" || $3=="serial-monitor"'
 ls -ld /run/user/$(id -u)
'''
cmd=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',shlex.join(['sh','-c',script])])]
r=subprocess.run(cmd,capture_output=True,text=True,timeout=45)
e={'at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'argv':cmd,'exit':r.returncode,'stdout':r.stdout,'stderr':r.stderr,'local_hashes_verified':True}
(out/'hardware-inventory.json').write_text(json.dumps(e,indent=2)); print(json.dumps(e,indent=2)); assert r.returncode==0
