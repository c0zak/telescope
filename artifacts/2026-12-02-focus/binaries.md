# FOCUS: локальные binaries — BUILD/ELF/CLI PASS

Все три host binary собраны после explicit owner freeze. Только LOCAL build/readelf/help/version; **новые binaries не поставлялись и не запускались на jumper**. Общий HAL Go aggregate — отдельный отчёт, не подменяется этим build PASS.

| Binary | Версия | Размер, bytes | SHA256 |
|---|---|---:|---|
| mount-service | 1.1.0 | 15965436 | `b99b1a3f617e1b0fab072ddb197469a63e389a8460b94eed193e65b7732a640b` |
| mountctl | 1.1.0 | 15514164 | `83b8cfa69980fc48f0a56534a3501f80965ab33dd0972ff3fbe3ff137d43cc20` |
| wasd | 0.2.0 | 38201752 | `39bf50f01da201bfcfd5021b50e91e43990b639844832c66deb6580b6a636ac0` |

Пути: `/home/codex/telescope/apps/mount-service/bin/mount-service`, `/home/codex/telescope/apps/mount-service/bin/mountctl`, `/home/codex/telescope/apps/wasd/bin/wasd`. Локальные bin outputs обновлены по поручению; старые release artifacts/raw и target files/processes не изменялись.

## Build identity

Freeze `focus-fw1.1.0-mount1.1.0-wasd0.2.0-ab47732cd300`;43production Go/proto/mod/sum inputs, aggregate`ab47732cd300cccc10f95b843a01f61f32aa9bfa695c72b324addb560e5c7751`. SHA inputs совпали до сборок, после каждой сборки/audit и после всех трёх. Build interval02.12.2026 15:52:41–15:52:46MSK, все exit0; stdout/stderr пусты. Go1.24.4, linux/amd64, GOAMD64v1, trimpath/modreadonly, существующие pinned dependencies. Никаких новых пакетов/downloads.

## ELF и безопасный CLI

- mount-service/mountctl: CGO_ENABLED=0, static ELF64 x86-64, нет PT_INTERP/DT_NEEDED/GLIBC symbol versions. Runtime Go/protoc/CGO libraries не требуются при дальнейшем разрешённом target запуске; сам запуск здесь не проверялся.
- WASD: CGO_ENABLED=1, Fyne2.8.3/X11, dynamic ELF64 x86-64. [ABI manifest](raw/build-current-manifest.json) — PASS_HISTORICAL_ABI_PREFLIGHT against previous978e4 WASD; maximumGLIBC2.38, historical target2.39; новых сильных imports/SONAMEs нет, прямых GLIBCXX/CXXABI требований нет. Это не статический GUI и не текущий target proof.
- Все6локальных запусков --help/--version вернули exit0. Runtime outputs: `mount-service 1.1.0`, `mountctl 1.1.0`, `eq3-wasd 0.2.0`. Branches прочитаны до config/state/client/window; DISPLAY/WAYLAND_DISPLAY/XAUTHORITY удалены из environment этих процессов, private HOME/XDG directories остались пустыми. Обычный daemon, GUI или реальный socket/Serial не открывались.

## Firmware: ссылка на работу Кеплера, без повторной сборки

FW1.1.0/proto1: `firmware/.build/focus-uno/EQ3Controller.ino.elf` SHA256`71eb9df9c958c6437d67a237bd71f2870416734c85aa302b11b06cd82d52f79d`; application HEX SHA256`0943692afb5dbb366627d00320991ca292b7d735231684174d1acebe7da09db8`.

Кеплер сообщил18/18simavr PASS на этом ELF, Flash30484/staticSRAM1260, observed ISR1208/2048cycles и stack-to-static gap374байта, STATUS340.552мс. Это его simulated measurements, не физический runtime/WCET. Первичные [отчёт](implementation-kepler.md) и [release manifest](raw/firmware-serial-release-manifest.json). Этот build owner AVR/native/simavr не запускал и firmware не прошивал.

## Evidence

- [Все три exact build/CLI identities](raw/build-final-binaries.json), [source manifest](raw/build-source-frozen-manifest.json).
- raw/build-mount-service-b99b1a3f617e-*, raw/build-mountctl-83b8cfa69980-* и raw/build-wasd-39bf50f01da2-* — file/readelf/buildinfo/help/version и full manifests.
- [WASD ABI identity](raw/build-39bf50f01da2-manifest.json), [evidence SHA manifest](raw/build-evidence-manifest.json).
- [Окружение и команды](environment.md), [deployment NOT PERFORMED](deployment.md).
