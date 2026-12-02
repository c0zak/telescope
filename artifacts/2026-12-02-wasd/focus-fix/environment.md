# WASD focus-fix0.1.1-dev: build и ABI — PASS

Новый production ELF собран после explicit backend/UI refreeze и authoritative HAL full/race/vet PASS. Initial0.1.0-dev release98938 и его evidence не изменены; новый отчёт находится только в focus-fix/.

| Поле | Результат |
|---|---|
| Binary | `/home/codex/telescope/apps/wasd/bin/wasd` |
| Version | `eq3-wasd 0.1.1-dev` |
| Размер |38024040bytes |
| SHA256 | `978e4e43c76e6a5bac04dccacfe793d8dda989c910420d4e08fa7a8d6ddd54a2` |
| Freeze label | `wasd-0.1.1-dev-focus-fix-30859b423b64` |
| Production inputs |37 Go/mod/sum files WASD и local Mount Service replacement |
| Input aggregate | `30859b423b64aea028153fb8b786bb79de563dfa5671cf0081b7587a078676a7` |
| Build |02.12.2026 12:23:44–12:23:47 MSK,exit0,2.12с |

Source input hashes совпали до сборки, после сборки и после audit. Кассини/Хаббл владеют production source/manifests; этот исполнитель не менял код. Галлей отдельно подтвердил full tests/race/vet13.931/14.805/0.368с, unchanged source. Общий тестовый набор повторно не запускался build owner.

## Команда и окружение

Ранее установленные Go1.24.4/GCC14/Fyne2.8.3 и X11/OpenGL headers. Новые packages, sysroot или toolchain не требовались. Из apps/wasd:

```sh
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 GOTOOLCHAIN=local GOPROXY=off GOWORK=off \
 go build -trimpath -mod=readonly -tags x11 \
 -ldflags '-X main.version=0.1.1-dev' -o bin/wasd ./cmd/wasd
```

[Build identity](raw/build-final-identity.json), [source inputs](raw/build-source-frozen-manifest.json). stdout/stderr сборки пусты.

## Exact ABI и CLI

[ABI manifest](raw/build-current-manifest.json): PASS_HISTORICAL_ABI_PREFLIGHT against previous WASD98938. ELF64 x86-64, CGO1/native dynamic GUI; interpreter/libGL/libm/libc сохранены.112 GLIBC imports плюс glXGetProcAddress не добавили новых сильных imports относительно previous release. MaximumGLIBC2.38 ниже target2.39; прямых GLIBCXX/CXXABI требований нет. GUI не статический.

Локальные --help и --version exit0; version ровно eq3-wasd0.1.1-dev. DISPLAY/WAYLAND_DISPLAY/XAUTHORITY удалены из environment этих процессов, private HOME/XDG directories остались пустыми. Entry point выходит до config/API/GUI; main window/API не запускались.

После build/ABI выполнен отдельно разрешённый новый target staging: [deployment.md](deployment.md).15GL/X11 SONAMEs и ldd/help/version PASS на jumper без установки пакетов. Это loader/CLI startup, не реальная проверка исправленных кнопок или физического управления. Реальный ESTOP оставлен нетронутым.

## Доказательства

- raw/build-978e4e43c76e-{file,header,program,dynamic,versions,symbols,buildinfo,help,version}.txt и [identity manifest](raw/build-978e4e43c76e-manifest.json).
- [Evidence SHA manifest](raw/build-evidence-manifest.json).
- [Target result](raw/target-stage-result.json).
- Функциональные focused/full tests и GUI regressions — отдельные отчёты Галлея/Хаббла. Новый binary не запускался как основное окно и не подменял пользовательский старый процесс.
