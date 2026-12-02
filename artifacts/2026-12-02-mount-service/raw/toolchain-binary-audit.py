import subprocess,hashlib,json,tempfile,os,datetime
from pathlib import Path
ROOT=Path('/home/codex/telescope/artifacts/2026-12-02-mount-service');RAW=ROOT/'raw'
paths={'mount-service':('/home/codex/telescope/apps/mount-service/bin/mount-service','6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68'),'mountctl':('/home/codex/telescope/apps/mount-service/bin/mountctl','f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662')}
summary={'checked_at_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'scope':'local ELF/buildinfo/identity and help/version only; no SSH, target, serial or normal daemon run','binaries':{}}
for name,(path,expected) in paths.items():
 p=Path(path);digest=hashlib.sha256(p.read_bytes()).hexdigest();assert digest==expected,(name,digest)
 results={}
 for key,cmd in {'file':['file',path],'elf-header':['readelf','-W','-h',path],'program-headers':['readelf','-W','-l',path],'dynamic':['readelf','-W','-d',path],'symbol-versions':['readelf','-W','-V',path],'buildinfo':['go','version','-m',path]}.items():
  r=subprocess.run(cmd,text=True,capture_output=True,check=True,env={**os.environ,'GOTOOLCHAIN':'local'})
  results[key]={'argv':cmd,'exit':r.returncode,'stdout':r.stdout,'stderr':r.stderr}
  (RAW/('toolchain-binary-'+name+'-'+key+'.txt')).write_text(r.stdout+r.stderr)
 assert 'statically linked' in results['file']['stdout']
 assert 'INTERP' not in results['program-headers']['stdout'] and '(NEEDED)' not in results['dynamic']['stdout']
 assert 'There is no dynamic section' in results['dynamic']['stdout']
 info=results['buildinfo']['stdout']
 for value in ['CGO_ENABLED=0','GOOS=linux','GOARCH=amd64','GOAMD64=v1','-trimpath=true']:assert value in info,(name,value)
 assert 'go1.24.4' in info
 with tempfile.TemporaryDirectory(prefix='eq3-mount-help-audit-') as td:
  env={**os.environ,'HOME':td,'XDG_RUNTIME_DIR':td,'XDG_STATE_HOME':td,'GOTOOLCHAIN':'local'}
  commands=[[path,'--help']]+([[path,'--version']] if name=='mount-service' else [])
  for cmd in commands:
   r=subprocess.run(cmd,text=True,capture_output=True,timeout=5,cwd=td,env=env)
   assert r.returncode==0,(cmd,r.returncode,r.stdout,r.stderr)
   key='version' if cmd[-1]=='--version' else 'help'
   if key=='version':assert r.stdout.strip()=='mount-service 0.1.0-dev'
   results[key]={'argv':cmd,'exit':r.returncode,'stdout':r.stdout,'stderr':r.stderr}
   (RAW/('toolchain-binary-'+name+'-'+key+'.txt')).write_text('STDOUT:\n'+r.stdout+'\nSTDERR:\n'+r.stderr)
  assert not list(Path(td).iterdir()),'help/version created unexpected state'
 assert hashlib.sha256(p.read_bytes()).hexdigest()==expected,'binary changed during audit'
 (RAW/('toolchain-binary-'+name+'-audit.json')).write_text(json.dumps(results,indent=2)+'\n')
 summary['binaries'][name]={'path':path,'size_bytes':p.stat().st_size,'size_mib':round(p.stat().st_size/1024/1024,3),'sha256':expected,'static_elf_x86_64':True,'cgo_enabled':False,'go_version':'1.24.4','goos':'linux','goarch':'amd64','goamd64':'v1','trimpath':True,'pt_interp':False,'dt_needed':False,'glibc_symbol_versions_required':False,'help_exit':0,'version_exit':0 if name=='mount-service' else None,'version':results.get('version',{}).get('stdout','not implemented by mountctl').strip(),'temporary_state_files_created':False}
(RAW/'toolchain-binary-runtime-manifest.json').write_text(json.dumps(summary,indent=2)+'\n')
text='''# Mount Service: локальный audit готовых бинарников

Проверено 02.12.2026 после frozen handoff Кассини. Только локальные чтение ELF/buildinfo, SHA256 и help/version. Никаких SSH, Serial, target deploy, запуска daemon в обычном режиме или обращения mountctl к default API socket не выполнялось. Действует ночное ограничение оператора; утренних автоматических тестов нет.

## Идентичность

| Бинарник | Размер, bytes | SHA256 |
|---|---:|---|
'''
for name,item in summary['binaries'].items():text+='| '+name+' | '+str(item['size_bytes'])+' | `'+item['sha256']+'` |\n'
text+='''
Бинарники находятся в `/home/codex/telescope/apps/mount-service/bin/`. Оба: ELF64 x86-64, Go1.24.4, CGO_ENABLED=0, GOOS=linux, GOARCH=amd64, GOAMD64=v1, trimpath. gRPC1.76.0/protobuf1.36.10 включены в Go binary, а не являются отдельно устанавливаемыми runtime-пакетами. Фактические module versions и доступные build settings сохранены в raw buildinfo. Linker -X со значением версии сообщил сборщик; этот флаг не записан в buildinfo данной trimpath-сборки, зато версия подтверждена прямым --version ниже.

## Результат portable preflight

file сообщает statically linked. readelf не содержит PT_INTERP и DT_NEEDED; dynamic section отсутствует, symbol version section отсутствует. У этих двух конкретных бинарников нет GLIBC/GLIBCXX требований или зависимости от локальной Debian glibc2.41. На jumper не требуется устанавливать Go/protoc/компиляторы или CGO shared libraries для этих binary.

Это проверка статической переносимости Linux/amd64, а не фактического запуска на Ubuntu24.04. Нужны существующий Linux kernel с поддерживаемыми Go syscalls, корректные права Serial/runtime Unix socket и дальнейший согласованный stationary test с оператором. Target аппаратный этап Mount Service не выполнялся. Прошлая firmware deployment не является доказательством работы Mount Service.

## Безопасные локальные entry points

Перед выполнением прочитаны entry points и DefaultSocket: daemon flag.Parse/--version/--help завершаются до config.Load, service.Listen и controller.Start; mountctl --help заканчивается до DefaultStatePath/client.Dial. DefaultSocket только формирует строку из uid. Package init, открывающий транспорт, в этих entry points не обнаружен.

Фактически выполнено только:

```sh
apps/mount-service/bin/mount-service --help
apps/mount-service/bin/mount-service --version
apps/mount-service/bin/mountctl --help
```

Все exit0. Daemon --version: `mount-service 0.1.0-dev`. У mountctl флаг --version не реализован и не проверялся; его build identity взята из go version -m и SHA256. Запуски выполнялись в отдельном пустом временном cwd/HOME/XDG_RUNTIME_DIR/XDG_STATE_HOME; файлы состояния не созданы. Реальный Serial и реальный API endpoint не открывались. CLI info/status не выполнялись этим audit; synthetic workflow — отдельная задача Галлея.

## Воспроизведение

```sh
sha256sum apps/mount-service/bin/mount-service apps/mount-service/bin/mountctl
file apps/mount-service/bin/mount-service apps/mount-service/bin/mountctl
readelf -W -l apps/mount-service/bin/mount-service
readelf -W -d apps/mount-service/bin/mount-service
readelf -W -V apps/mount-service/bin/mount-service
go version -m apps/mount-service/bin/mount-service
readelf -W -l apps/mount-service/bin/mountctl
readelf -W -d apps/mount-service/bin/mountctl
readelf -W -V apps/mount-service/bin/mountctl
go version -m apps/mount-service/bin/mountctl
```

Доступные build settings читаются из каждого binary, runtime version daemon подтверждена его --version; новых сборок, тестовых пакетов или downloads этот audit не выполнял. SHA256 повторно проверены после audit, файлы не изменились.

## Доказательства

- [Итоговый manifest](raw/toolchain-binary-runtime-manifest.json).
- [Полный mount-service audit](raw/toolchain-binary-mount-service-audit.json), [mountctl audit](raw/toolchain-binary-mountctl-audit.json).
- Отдельные file/readelf/buildinfo/help/version выводы: raw/toolchain-binary-mount-service-* и raw/toolchain-binary-mountctl-*.
- [Окружение](environment.md), [отложенный deployment и утренний runbook](deployment.md).
'''
(ROOT/'binaries.md').write_text(text)
with (ROOT/'environment.md').open('a') as f:f.write('\n## Готовые runtime-бинарники: локальный audit\n\n[Бинарные доказательства](binaries.md): mount-service15905303bytes/SHA256`6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68`;mountctl15499016bytes/SHA256`f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662`. ОбаGo1.24.4CGO0linux/amd64GOAMD64v1 trimpath,staticELF/noPT_INTERP/noDT_NEEDED/noGLIBCversions. Только локальные help/version exit0;daemon0.1.0-dev. Никакогоtargetrun/Serial/SSH или аппаратного подтверждения Mount Service.\n')
with (ROOT/'deployment.md').open('a') as f:f.write('\n## Готовые binaries — только local audit\n\n[Portable ELF preflight](binaries.md) завершён для frozen manifest raw/toolchain-binary-runtime-manifest.json: оба CGO0/static/noGLIBC requirements, help exit0;daemon --version0.1.0-dev. Эти файлы можно использовать как будущие кандидаты утреннего smoke после нового GO; ночью на jumper они не копировались/не запускались. Hardware validation Mount Service остаётся NOT PERFORMED.\n')
print(json.dumps(summary,indent=2))
