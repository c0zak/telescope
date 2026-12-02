#!/usr/bin/env python3
"""Transfer and run the approved window-only probe over the existing SSH chain."""
import hashlib,json,os,shlex,subprocess
from pathlib import Path
ROOT=Path('/home/codex/telescope');ART=ROOT/'artifacts/2026-12-02-wasd'
options=['-T','-o','BatchMode=yes','-o','StrictHostKeyChecking=yes','-o','UpdateHostKeys=no','-o','ForwardAgent=no','-o','ControlMaster=no','-o','ControlPath=none','-o','ConnectTimeout=10']
def command(args):return ['ssh',*options,'gate',shlex.join(['ssh',*options,'jumper',shlex.join(args)])]
def remote(args,data=None):return subprocess.run(command(args),input=data,capture_output=True,timeout=105)
create=remote(['python3','-c',"import tempfile;print(tempfile.mkdtemp(prefix='wasd-toolkit-'))"])
assert create.returncode==0,create.stderr
directory=create.stdout.decode().strip();print('private remote probe directory:',directory,flush=True)
metadata={'remote_temp':directory,'display':':0','binary_sha256':hashlib.sha256((ART/'toolkit-probe').read_bytes()).hexdigest(),'source_sha256':hashlib.sha256((ROOT/'apps/wasd/cmd/wasd-toolkit-probe/main.go').read_bytes()).hexdigest(),'procedure_sha256':hashlib.sha256((ART/'toolkit-native-procedure.py').read_bytes()).hexdigest()}
(ART/'toolkit-run-metadata.json').write_text(json.dumps(metadata,indent=2)+'\n')
try:
 for name,path in [('probe',ART/'toolkit-probe'),('procedure.py',ART/'toolkit-native-procedure.py')]:
  code="import os,sys;f=os.open(sys.argv[1],os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o700 if sys.argv[2]=='probe' else 0o600);data=sys.stdin.buffer.read();p=0\nwhile p<len(data):p+=os.write(f,data[p:])\nos.close(f)"
  result=remote(['python3','-c',code,directory+'/'+name,name],path.read_bytes());assert result.returncode==0,result.stderr
 code="import os,runpy,sys;os.chdir(sys.argv[1]);runpy.run_path('procedure.py',run_name='__main__')"
 result=remote(['python3','-c',code,directory])
 (ART/'toolkit-native-actions.jsonl').write_bytes(result.stdout)
 (ART/'toolkit-native-harness.stderr').write_bytes(result.stderr)
 fetched=remote(['python3','-c',"import json,pathlib,sys;p=pathlib.Path(sys.argv[1]);print(json.dumps({n:(p/n).read_text() if (p/n).exists() else '' for n in ['probe.jsonl','probe.stderr']}))",directory])
 assert fetched.returncode==0,fetched.stderr
 logs=json.loads(fetched.stdout)
 (ART/'toolkit-native-events.jsonl').write_text(logs['probe.jsonl'])
 (ART/'toolkit-native-probe.stderr').write_text(logs['probe.stderr'])
 print(result.stdout.decode(),end='');print(result.stderr.decode(),end='')
 print('real Ubuntu native harness exit:',result.returncode)
 raise SystemExit(result.returncode)
finally:
 cleaned=remote(['python3','-c',"import shutil,sys;shutil.rmtree(sys.argv[1])",directory])
 print('private remote temporary files removed:',cleaned.returncode==0)
