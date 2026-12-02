import subprocess,shlex,json,pathlib,tarfile,io,hashlib
r=pathlib.Path('/home/codex/telescope'); out=r/'artifacts/2026-12-02-mount-service/raw'
opts=['-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
def remote(script,data=None,timeout=60):
 cmd=['ssh',*opts,'gate',shlex.join(['ssh',*opts,'jumper',shlex.join(['sh','-c',script])])]
 x=subprocess.run(cmd,input=data,capture_output=True,timeout=timeout)
 assert x.returncode==0,(x.returncode,x.stdout,x.stderr)
 return x.stdout
folder=remote('set -eu; command -v python3; umask 077; mktemp -d /tmp/eq3-mount-smoke.XXXXXXXX').decode().splitlines()[-1]; print(folder)
c=json.loads((r/'apps/mount-service/docs/config.hardware.example.json').read_text()); c.update(port='/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00',confirmed_firmware=True)
(out/'hardware-config.json').write_text(json.dumps(c,indent=2)+'\n')
files={'mount-service':r/'apps/mount-service/bin/mount-service','mountctl':r/'apps/mount-service/bin/mountctl','config.json':out/'hardware-config.json','hardware-runner.py':out/'hardware-runner.py'}
b=io.BytesIO()
with tarfile.open(fileobj=b,mode='w') as t:
 for n,p in files.items(): t.add(p,arcname=n)
remote('set -eu; tar -xf - -C '+shlex.quote(folder),b.getvalue())
hashes=remote('set -eu; cd '+shlex.quote(folder)+'; sha256sum mount-service mountctl config.json hardware-runner.py').decode()
for line in hashes.splitlines():
 h,n=line.split(); assert h==hashlib.sha256(files[n].read_bytes()).hexdigest()
e={'target_directory':folder,'hashes':hashes,'config':c,'ssh_options':opts}; (out/'hardware-transfer.json').write_text(json.dumps(e,indent=2)); print(hashes)
