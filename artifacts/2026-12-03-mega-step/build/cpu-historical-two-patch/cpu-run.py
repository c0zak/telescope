import pathlib,subprocess,hashlib,shutil,json,time
root=pathlib.Path('/home/codex/telescope');out=root/'artifacts/2026-12-03-mega-step/build';build=root/'firmware/.build/mega-step-cpu-comparison';build.mkdir(parents=True,exist_ok=True)
def sha(p):return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
helper=root/'firmware/tests/avr/mega_pinmap_acceptance.cpp';driver=root/'firmware/tests/avr/step_cpu_comparison.cpp';(out/'cpu-helper-source.cpp').write_bytes(helper.read_bytes())
sources=[helper,driver,root/'firmware/EQ3Controller/Config.h'];cmds=[]
objects=[];models={}
for label,file in [('timer','avr_timer_calibrated.c'),('ioport','avr_ioport_calibrated.c')]:
 src=root/'firmware/tests/avr/model-support'/file;dst=build/(label+'-model.c');shutil.copy2(src,dst);models[label]=sha(dst);sources.append(src);obj=build/(label+'-model.o');argv=['cc','-std=c99','-O2','-I/usr/include/simavr','-c',str(dst),'-o',str(obj)];r=subprocess.run(argv,capture_output=True,text=True);cmds.append({'argv':argv,'rc':r.returncode,'stdout':r.stdout,'stderr':r.stderr});assert r.returncode==0,r.stderr;objects.append(str(obj))
before={str(p.relative_to(root)):sha(p) for p in sources}
exe=build/'step-cpu-comparison';argv=['g++','-std=c++17','-O2','-Wall','-Wextra','-Werror','-I/usr/include/simavr','-DEQ3_TIMER_MODEL_SHA="'+models['timer']+'"','-DEQ3_IOPORT_MODEL_SHA="'+models['ioport']+'"',str(driver),*objects,'-o',str(exe),'-lsimavr','-lelf'];r=subprocess.run(argv,capture_output=True,text=True);cmds.append({'argv':argv,'rc':r.returncode,'stdout':r.stdout,'stderr':r.stderr});(out/'cpu-build-commands.json').write_text(json.dumps(cmds,indent=2)+'\n');assert r.returncode==0,r.stderr;assert before=={str(p.relative_to(root)):sha(p) for p in sources},'source changed during compile'
data={'status':'RUNNING DEFAULT COMPARISON ONLY','driver_and_helper_sources':before,'models':models,'runner_sha256':sha(exe),'cases':[]}
for mode,path,expected in [('baseline','artifacts/2026-12-03-mega-cleanup/candidate/EQ3Controller-1.2.1-MEGA2560-wip.elf','b7001c36782e7294c42d9146e67229086a69636948ee9e41b20a396244dba3c5'),('current','firmware/.build/mega-step-canonical-1.3.0-3e1fa8ee/EQ3Controller.ino.elf','3e1fa8ee92c6fdcbd1d24446f1ba0722a6e319b89ea517a87f276a388dcaa575')]:
 snap=build/(mode+'.elf');shutil.copy2(root/path,snap);assert sha(snap)==expected;prefix=out/('cpu-default-'+mode);argv=[str(exe),str(snap),str(prefix),mode];start=time.monotonic()
 with (out/('cpu-default-'+mode+'.log')).open('w') as log:r=subprocess.run(argv,stdout=log,stderr=subprocess.STDOUT,timeout=120)
 record={'mode':mode,'input':path,'elf_sha256':expected,'argv':argv,'rc':r.returncode,'wall_seconds':round(time.monotonic()-start,3)};data['cases'].append(record);(out/'cpu-run-manifest.json').write_text(json.dumps(data,indent=2)+'\n')
 if r.returncode:
  data['status']='DEFAULT COMPARISON FAILED; see exact log';(out/'cpu-run-manifest.json').write_text(json.dumps(data,indent=2)+'\n');raise SystemExit(r.returncode)
 record['metrics']=json.loads(pathlib.Path(str(prefix)+'-cpu.json').read_text());print(mode,'PASS',record['metrics']['irq_share_percent'],flush=True)
data['status']='DEFAULT SAME-WORKLOAD COMPARISON PASS; no ceiling phase or hardware';(out/'cpu-run-manifest.json').write_text(json.dumps(data,indent=2)+'\n')
