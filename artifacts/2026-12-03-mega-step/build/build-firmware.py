import pathlib,subprocess,hashlib,json,time,datetime
root=pathlib.Path('/home/codex/telescope');out=root/'artifacts/2026-12-03-mega-step/build';dest=root/'firmware/.build/mega-step-canonical-1.3.0-0843ef2d'
def manifest():return {str(p.relative_to(root)):hashlib.sha256(p.read_bytes()).hexdigest() for p in sorted((root/'firmware/EQ3Controller').rglob('*')) if p.is_file() and p.suffix in ['.h','.cpp','.ino','.c','.S']}
before=manifest();(out/'firmware-source-before.json').write_text(json.dumps(before,indent=2)+'\n')
args=[str(root/'.local-tools/arduino/bin/arduino-cli'),'--config-file',str(root/'.local-tools/arduino/arduino-cli.yaml'),'compile','--fqbn','arduino:avr:mega:cpu=atmega2560','--build-path',str(dest),'--jobs','2','--warnings','all',str(root/'firmware/EQ3Controller')]
start=time.monotonic()
with (out/'firmware-compile.log').open('w') as f:r=subprocess.run(args,cwd=root,stdout=f,stderr=subprocess.STDOUT)
data={'status':'COMPILE PASS; static analysis pending' if r.returncode==0 else 'COMPILE FAILED','argv':args,'rc':r.returncode,'seconds':round(time.monotonic()-start,3),'source_inputs':len(before),'source_unchanged':before==manifest(),'firmware':'1.3.0 WIP','build_path':str(dest.relative_to(root))}
(out/'firmware-source-after.json').write_text(json.dumps(manifest(),indent=2)+'\n')
if r.returncode==0:
 for ext in ['elf','hex']:
  p=dest/('EQ3Controller.ino.'+ext);data[ext]={'path':str(p.relative_to(root)),'size_bytes':p.stat().st_size,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()}
(out/'firmware-binaries.json').write_text(json.dumps(data,indent=2)+'\n');print(json.dumps(data,indent=2));assert r.returncode==0 and data['source_unchanged']
