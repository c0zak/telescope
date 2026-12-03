import pathlib,subprocess,json,hashlib
root=pathlib.Path('/home/codex/telescope');out=root/'artifacts/2026-12-03-mega-step/build';tools=root/'.local-tools/arduino/data/packages/arduino/tools/avr-gcc/7.3.0-atmel3.6.1-arduino7/bin';build=root/'firmware/.build/mega-step-canonical-1.3.0-0843ef2d';elf=build/'EQ3Controller.ino.elf';baseline=root/'artifacts/2026-12-03-mega-cleanup/candidate/EQ3Controller-1.2.1-MEGA2560-wip.elf'
summary={'status':'STATIC INSPECTION PASS; runtime/IRQ/stack watermark pending Halley calibrated runs','elf_sha256':hashlib.sha256(elf.read_bytes()).hexdigest(),'hex_sha256':hashlib.sha256((build/'EQ3Controller.ino.hex').read_bytes()).hexdigest(),'elf_byte_identical_to_kepler_draft':hashlib.sha256(elf.read_bytes()).hexdigest()=='0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980','models':{}}
for label,p in [('current',elf),('baseline',baseline)]:
 for name,args in [('sections',['avr-size','-A',str(p)]),('size',['avr-size','-C','--mcu=atmega2560',str(p)]),('disassembly',['avr-objdump','-h','-t','-d','-S',str(p)]),('symbols',['avr-nm','--size-sort','--print-size','--radix=d',str(p)])]:
  argv=[str(tools/args[0]),*args[1:]];r=subprocess.run(argv,capture_output=True,text=True,check=True);(out/('firmware-'+label+'-'+name+'.txt')).write_text(r.stdout+r.stderr)
  if name=='sections':
   sections={}
   for line in r.stdout.splitlines():
    row=line.split()
    if len(row)>=2 and row[0].startswith('.'):
     try:sections[row[0]]=int(row[1])
     except ValueError:pass
   summary['models'][label]={'sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'sections':sections,'flash_text_plus_data':sections.get('.text',0)+sections.get('.data',0),'static_sram_data_bss_noinit':sum(sections.get(x,0) for x in ['.data','.bss','.noinit'])}
diag=root/'firmware/.build/mega-step-stack-diagnostics-0843ef2d';diag.mkdir(parents=True,exist_ok=True);records=[]
for entry in json.loads((build/'compile_commands.json').read_text()):
 args=entry['arguments'];src=pathlib.Path(entry.get('file',args[-1]))
 if '/sketch/' not in str(src):continue
 args=[x for x in args if x not in ['-flto','-fno-fat-lto-objects']];oi=args.index('-o');args[oi+1]=str(diag/(src.name+'.o'));args+=['-fno-lto','-fstack-usage']
 r=subprocess.run(args,cwd=entry['directory'],capture_output=True,text=True);records.append({'source':str(src),'argv':args,'rc':r.returncode,'stdout':r.stdout,'stderr':r.stderr});assert r.returncode==0,(src,r.stderr)
(out/'firmware-stack-diagnostic-commands.json').write_text(json.dumps(records,indent=2)+'\n');frames=[]
for p in diag.glob('*.su'):
 text=p.read_text();(out/('stack-'+p.name)).write_text(text)
 for line in text.splitlines():
  row=line.rsplit('\t',2)
  if len(row)==3:
   try:frames.append({'function':row[0],'bytes':int(row[1]),'kind':row[2]})
   except ValueError:pass
summary['static_stack_diagnostics']={'status':'non-LTO side-object estimates, not final-image runtime stack/WCET','compiled_units':len(records),'reported_frames':len(frames),'largest_frames':sorted(frames,key=lambda x:x['bytes'],reverse=True)[:12]}
(out/'firmware-resources.json').write_text(json.dumps(summary,indent=2)+'\n');f=out/'firmware-binaries.json';d=json.loads(f.read_text());d['status']='CANONICAL COMPILE AND STATIC RESOURCE INSPECTION PASS; WIP runtime/review gates pending';d['resources']='firmware-resources.json';f.write_text(json.dumps(d,indent=2)+'\n');print(json.dumps(summary,indent=2))
