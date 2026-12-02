# WASD: итоговое окружение, сборка и ABI

**Готово:** production binary собран после общего freeze; local ABI и target loader/help/version PASS. Основное окно/API/Serial не запускались этим исполнителем. CGO GUI динамический, статичность не заявляется.

## Exact artifact

| Поле | Результат |
|---|---|
| Binary | `/home/codex/telescope/apps/wasd/bin/wasd` |
| Version | `eq3-wasd 0.1.0-dev` |
| Размер |38019280 bytes |
| SHA256 | `98938b116f8fa618cd9a8b4f2dc6e4b4a9c864f20c99972b2aeaf8abe0eca863` |
| Freeze label | `wasd-0.1.0-dev-fyne2.8.3-f366cb9dcd5c` |
| Production inputs |37 Go/mod/sum files WASD и local Mount Service replacement |
| Input aggregate | `f366cb9dcd5ce4f84d04cbbf182f621ecd857234f9904368c6e3a0e3337c4f39` |
| Build |02.12.2026 11:59:55–12:01:57 MSK, exit0, stdout/stderr пусты |

Source input hashes совпали до сборки, после сборки и после audit. Кассини владел manifests/backend, Хаббл GUI/main; этот исполнитель не менял source/go.mod/go.sum. Галлей отдельно подтвердил final tests/race/vet PASS с unchanged source; общий тестовый набор здесь не повторялся.

## Окружение и воспроизводимая команда

Уже подготовленные локально Go1.24.4/GCC14.2, CGO1, Fyne2.8.3 и OpenGL/X11 headers. pkg-config: gl1.2/x11 1.8.12/xcursor1.2.3/xrandr1.5.4/xinerama1.1.4/xi1.8.2/xxf86vm1.1.4. Для WASD новые пакеты/toolchains/sysroot/контейнеры не устанавливались.

Из apps/wasd выполнено:

```sh
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 GOTOOLCHAIN=local GOPROXY=off GOWORK=off \
 go build -trimpath -mod=readonly -tags x11 \
 -ldflags '-X main.version=0.1.0-dev' -o bin/wasd ./cmd/wasd
```

Это native GUI профиль, не headless/ci driver. Глобальные goenv/PATH/сеть не изменялись. Точные metadata: [build identity](raw/build-final-identity.json), [frozen inputs](raw/build-source-frozen-manifest.json).

## ABI и безопасный CLI

[Local ABI manifest](raw/build-current-manifest.json): PASS_HISTORICAL_ABI_PREFLIGHT. ELF64 x86-64 с interpreter `/lib64/ld-linux-x86-64.so.2`; DT_NEEDED libGL.so.1/libm.so.6/libc.so.6.112 GLIBC imports плюс glXGetProcAddress входят в ранее проверенный camera-split baseline, новых сильных imports нет. MaximumGLIBC2.38 ниже historical target2.39; прямых GLIBCXX/CXXABI требований нет. Исторический метод camera-split воспроизведён: обычная Debian native сборка с последующей проверкой exact ELF, без обещания статического GUI.

После чтения help/version branch до config/client/GUI выполнены только локальные --help и --version: exit0, version ровно eq3-wasd0.1.0-dev, отдельные HOME/XDG directories пусты. DISPLAY/WAYLAND_DISPLAY/XAUTHORITY удалены из environment этих процессов. Нормальный запуск окна/API/Serial не выполнялся.

После отдельного GO на target staging все15 GL/X11 SONAMEs разрешились, ldd и безопасные --help/--version прошли на jumper. Новые runtime/development пакеты на target не потребовались. Это loader/CLI startup, а не main GUI/физическое управление: [deployment.md](deployment.md).

## Виды evidence и ограничения

Fyne выбран по [отдельному real-Ubuntu/KWin X11 gate](toolkit-gate.md): восемь обязательных native cases прошли; общий harness rc1 на дополнительном modal-close fixture сохранён честно. Native modal close/restore и WM_DELETE не объявляются проверенными. Main UI synthetic regressions, backend/full-race-vet, local ABI и target CLI staging — отдельные виды доказательств, не заменяющие друг друга.

Физические движения, Arduino/camera операции, изменения target packages/systemd/udev/modules/network/autostart не выполнялись. GUI input gate ранее выполнял только Хаббл; этот build owner не управлял display/input.

## Исходные выводы

- [Identity-specific ABI](raw/build-98938b116f8f-manifest.json), raw/build-98938b116f8f-{file,header,program,dynamic,versions,symbols,buildinfo,help,version}.txt.
- [Evidence SHA manifest](raw/build-evidence-manifest.json).
- [Target result](raw/target-stage-result.json).
- [Локальный audit script](raw/wasd-elf-audit.py), [build procedure](raw/build-final.py).
- [История плана/HOLD](raw/environment-planning-history.md), [superseded pre-stream source snapshot](raw/build-source-prestreams-manifest.json). Ни один pre-stream candidate не собирался/не поставлялся.
