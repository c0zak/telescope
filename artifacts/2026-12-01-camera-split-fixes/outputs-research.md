# Подготовка до десяти постоянных virtual outputs

Read-only исследование: 01.12.2026, около23:11+03. Ни устройства, ни модуль, ни процессы пользователя не изменялись.

## Подтверждённое состояние target

`v4l2loopback` загружен, версия0.15.3. `/dev/video40`/`41` — существующие camera-split-1/2. `/dev/v4l2loopback` — root:root0600. Runtime parameter video_nr имеет восемь элементов40,41,-1,-1,-1,-1,-1,-1. Установленных исходников /usr/src/v4l2loopback* нет. `fuser` для40/41 в момент снимка пуст; это не разрешает завершать будущие пользовательские процессы.

Read-only ioctl VERSION(0x80047e00) подтвердил0.15.3, QUERY(0xc0487e03) подтвердил для40/41 labels, exclusive caps(announce_all_caps0), limits2..8192×1..8192, buffers2, openers10. Применялся только QUERY/VERSION, не ADD/REMOVE. Raw: outputs-target-readonly.jsonl и outputs-control-readonly.jsonl, точные команды рядом.

## Primary-source результат

[Исходникv0.15.3](https://raw.githubusercontent.com/v4l2loopback/v4l2loopback/v0.15.3/v4l2loopback.c): MAX_DEVICES8 применяется к initial module arrays/count. Dynamic ADD через v4l2_loopback_add использует idr_alloc без лимита8, поэтому modprobe devices10 неверен, а последовательное dynamic addition позволяет расширить существующий пул без module reload. Это вывод по исходнику; фактическое создание десяти пока не выполнялось.

[Заголовокv0.15.3](https://raw.githubusercontent.com/v4l2loopback/v4l2loopback/v0.15.3/v4l2loopback.h) задаёт control interface: config72bytes, 32-bit fields, label32; VERSION _IOR('~',0,u32), ADD _IOW('~',1,config), QUERY _IOWR('~',3,config). ДляLinuxamd64 это0x80047e00,0x40487e01,0xc0487e03. Layout: output_nr,unused,label[32],min_width,max_width,min_height,max_height,max_buffers,max_openers,debug,announce_all_caps. Дляexclusive caps последнее поле0. [Upstreamutility](https://raw.githubusercontent.com/v4l2loopback/v4l2loopback/v0.15.3/utils/v4l2loopback-ctl.c) использует этот жеADD и возвращаемый номерvideoN.

## Принятый дизайн после уточнения пользователя

Пользователь хочет создание при старте и сохранение устройств после выхода. GUI startup читает OutputPool(readonly, включает активныеCAPTURE nodes), если десять ужеесть—безadminprompt. Если не хватает, явная системная авторизацияpkexec запускает тотжеbinary `--prepare-outputs=10`. Privileged PrepareOutputs принимает только0..10, проверяетroot, фиксированныйcontrol path/version/ABI, сериализуетсяflock, повторноинвентаризируетowned labels camera-split-1..10, повторноиспользуетих и ADD толькоотсутствующих. НикакогоREMOVE/unload/изменениязанятыхузлов/прав/udev/polkitpolicy. Preferred minors40..49, foreign collision пропускается со свободнымmapping. Неоднозначные duplicate labels—ошибка. Если модуль вообще отсутствует, можно загрузить ужеустановленныймодуль сdevices0(control-only), затем ADD; неустанавливатьпакеты и неreloadexistingmodule. Stop/Close останавливаюттолькопотоки.

Linux backend API: `OutputPool(ctx)([]core.Device,error)` readonly; `PrepareOutputs(ctx,count)([]core.Device,error)` root-only. GUI/CLI orchestration отдельно уHubble/Cassini. Implementation и тесты идутлокально; измененияtargetдождутся review и отдельной командыкоординатора.

## Реализовано локально

Production provisioner: apps/camera-split/internal/linux/provision.go и provision_ioctl_linux.go. Обычный capture/discovery не создаётnodes; явныйroothelper—единственнаяmutationentry. Доступны OutputPool(allownedbusyCAPTURE+availableOUTPUT) и PrepareOutputs(count0..10). Count0строгийno-op. Helper требует real/effectiveUID0, fixedroot-ownedcharactercontrolnode сO_NOFOLLOW, verifiedVERSION0.15.3, config72bytes, exclusiveflock. НетREMOVEкомандывAPI/ioctlimplementation. Existingnodes неreconfigure; foreignoccupiedminorsпропускаются; exactduplicateownedlabelsотклоняютсяпередADD; failedpartialbatchсохраняетужеcreatednodesиотдаётявнуюошибку. Missingmodule загружаетсятолькоабсолютнымmodprobedevices0, безpackages/reload. НеподдерживаемыеABIошибкойотклоняются.

Fixture tests безустройств: создание10изсуществующих2, идемпотентность, сериализациядвуходновременныхprepare, foreignminorcollision, partialENOMEMбезудаления, UID/EUID/версия/layoutguards, locktimeout, control-onlymodulebootstrap, readonlypoolсCAPTUREbusyиduplicateguard. go test ./internal/linux PASS0.271s; go test -race ./internal/linux PASS32.439s. Машинныелогиoutputs-validation.json. Target ADD ещё неисполнялся: нужныreviewиотдельнаякомандакоординатора. Worker/GUIorchestrationнаходитсявобластяхCassini/Hubble ипереживаниеGUIзакрытиянеприписываетсяодномупровижионеру.
