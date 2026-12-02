# WASD focus-fix0.1.1-dev: отдельный CLI staging — PASS

Новый binary поставлен в новый private/tmp каталог. Проверены только SHA, libraries/ldd и --help/--version. Основное окно, Mount RPC, Serial/камера, очистка fault, ARM и движения не выполнялись.

## Exact artifact

- Local:`/home/codex/telescope/apps/wasd/bin/wasd`,38024040bytes.
- SHA256:`978e4e43c76e6a5bac04dccacfe793d8dda989c910420d4e08fa7a8d6ddd54a2`.
- Version:`eq3-wasd 0.1.1-dev`.
- Новый target:`/tmp/eq3-wasd-focus-fix-6m_kos4i`,mode0700.
- Target check:`2026-12-02T12:24:19.058251+03:00` — `2026-12-02T12:24:19.258102+03:00`.
- Build/freeze/ABI:[environment.md](environment.md), [build identity](raw/build-final-identity.json), [ABI manifest](raw/build-current-manifest.json).

После общего refreeze и HAL full green выполнено согласованное staging.15GL/X11 SONAMEs разрешаются; ldd exit0 без missing libs/versions, --help/--version exit0. DISPLAY/WAYLAND_DISPLAY/XAUTHORITY не передавались этим процессам; private HOME/XDG остался без настроек. Файл повторно проверен по SHA после проверок.

## Старый процесс и безопасный пример

Старый target release98938, старый файл и пользовательский PID3955416 не заменялись, не сигналились, не завершались и не перезапускались. Новый каталог другой. Actual PID/state не перечитывались этим staging: утверждается отсутствие воздействий, а не свежая проверка его жизнеспособности. Пользователь перезапустит GUI сам.

Target docs/config.safe-unreachable.json указывает на заведомо отсутствующий endpoint`/tmp/eq3-wasd-focus-fix-6m_kos4i/synthetic-only-NO-SERVER.sock`; identity file в отдельном private-client subpath. Пример не загружался, это не real-control config. SHA safe example`014a16a6973e7f8f70310133f4e249015b6e0764d34d065ac945dc2277dd2d5c`.

После самостоятельного закрытия старого WASD пользовательская команда из desktop-терминала jumper будет:

```sh
/tmp/eq3-wasd-focus-fix-6m_kos4i/wasd \
 --socket /tmp/eq3-mount-smoke.0ylrpKpj/runtime/mount.sock
```

Это только handoff-команда, **не исполнена** агентом. Real Mount Service должен уже работать. Staged safe-unreachable config для этого реального подключения не используется. Реальный ESTOP не очищается запуском: любые fault-clear/ARM — отдельное явное решение оператора, не автоматическая часть restart.

## Границы и evidence

Никаких GUI/focus/input действий, MountRPC/Serial/camera, firmware uploads, packages/systemd/autostart/udev/modules/сетевых изменений не было. Только уже разрешённая SSH-цепочка и private temporary non-repository files. Initial release artifacts сохранены; локальный apps/wasd/bin/wasd теперь новый0.1.1-dev output по поручению.

- [Полный target result с SHA файлов](raw/target-stage-result.json).
- [ldd](raw/target-stage-command-00.txt), [help](raw/target-stage-command-01.txt), [version](raw/target-stage-command-02.txt).
- [Safe example](raw/target-stage-config.safe-unreachable.json), [staging procedure](raw/target-stage-cli.py).
- [Evidence SHA manifest](raw/build-evidence-manifest.json).

/tmp временный; постоянной установки/autostart нет. Docs в target — snapshot при копировании. Дальнейшие локальные уточнения README владельца не меняют binary identity и не требуют нового runtime run. CLI startup PASS не подменяет native target проверку исправленных кнопок или электрические/механические измерения.
