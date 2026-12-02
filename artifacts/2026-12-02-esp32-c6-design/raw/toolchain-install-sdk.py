import hashlib,json,pathlib,zipfile,os
base=pathlib.Path('/home/codex/telescope/.local-tools/esp32-c6')
f=base/'downloads/esp-idf-v6.1.1.zip'
h=hashlib.sha256(f.read_bytes()).hexdigest()
assert h=='07572e75dd4ea96aea493af1614f3314ea90c5e205259b485d2c809e8d45986d',h
with zipfile.ZipFile(f) as z:
 members=z.infolist(); total=sum(i.file_size for i in members)
 print(json.dumps({'sha256':h,'compressed_bytes':f.stat().st_size,'expanded_bytes':total,'root_names':sorted(set(i.filename.split('/')[0] for i in members))}),flush=True)
 assert total<3_000_000_000,'SDK expands beyond planned budget'
 for i in members:
  path=pathlib.PurePosixPath(i.filename)
  assert not path.is_absolute() and '..' not in path.parts
 links=[i for i in members if ((i.external_attr>>16)&0o170000)==0o120000]
 for i in members:
  if i not in links:z.extract(i,base/'sdk')
 for i in links:
  dest=base/'sdk'/i.filename; target=z.read(i).decode()
  resolved=(dest.parent/target).resolve()
  assert resolved.is_relative_to((base/'sdk').resolve()),'symlink outside SDK'
  dest.parent.mkdir(parents=True,exist_ok=True);dest.symlink_to(target)
 print('restored_symlinks='+str(len(links)),flush=True)
 # zipfile extraction does not restore executable permission bits.
 for i in members:
  mode=(i.external_attr>>16)&0o777
  if mode and not i.is_dir() and not (base/'sdk'/i.filename).is_symlink():os.chmod(base/'sdk'/i.filename,mode)
