# Mount Service

Current firmware no-D42 patch: D42/PL7 unused, nFAULT pull-ups через два отдельных 4.7 кОм к штатному 5V. Versions/API/STEP unchanged; новый ELF 74d5/7 scoped SIM PASS. Старый 0843/27-case PASS — historical with-D42 baseline. [Current STATE](../../artifacts/2026-12-03-mega-no-d42/STATE.md).

Headless Go daemon, единственный Serial owner; private Unix gRPC для WASD/mountctl. [Current STATE](../../artifacts/2026-12-03-mega-no-d42/STATE.md): source/host 1.3.0 поддерживает Mega 1.3.0/MEGA2560 и legacy Uno 1.0/1.1. Mega 1.2.0/1.2.1 rejected BOOT guard до protocol TX. Typed API/units/capabilities unchanged; NTC/heaterflags 0. Firmware backend WIP NormalTimer на D45/D2; historical with-D42 0843 firmware прошла27 functional AVR SIM/native/SAN/disassembly PASS, с опубликованными model/coverage limits.

Focused/race/vet и 9 standalone WASD→Mount --simulate cases PASS; local host builds/CLI/ABI PASS. Это protocol/motor model, не OC wave proof; cachedtelemetry3 runs 2 PASS/1 FAIL остаётся unresolved/not fixture-only. [Host evidence](../../artifacts/2026-12-03-mega-step/host/implementation.md), [build](../../artifacts/2026-12-03-mega-step/build/README.md). На этом этапе аппаратные операции не выполнялись.

[API](docs/API.md), [CLI](docs/CLI.md), [требования](../../MOUNT_SERVICE.md), [wire](../../firmware/docs/PROTOCOL.md), [current candidate](../../artifacts/2026-12-03-mega-step/README.md).

## Только локальный synthetic запуск

Нужен подготовленный Go 1.24.x и module dependencies; Go/protoc/компиляторы не являются target runtime.

```sh
cd /home/codex/telescope/apps/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -buildvcs=false -trimpath -mod=readonly -ldflags '-X main.version=1.3.0' -o bin/mount-service ./cmd/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -buildvcs=false -trimpath -mod=readonly -ldflags '-X main.version=1.3.0' -o bin/mountctl ./cmd/mountctl
./bin/mount-service --simulate
```

При установленном XDG_RUNTIME_DIR, в другом терминале того же пользователя:

```sh
./bin/mountctl --socket "$XDG_RUNTIME_DIR/mount-service/sim-mount.sock" info
```

Без XDG_RUNTIME_DIR задать одинаковый абсолютный private socket daemon/client через --socket; проверить simulated marker. --simulate не имеет fallback к TTY. Ctrl+C завершает foreground daemon. User unit template не установлен и не enabled.

Target binaries Mount/mountctl — static CGO0, без shared GUI libraries/Go runtime packages. Для будущего Serial нужны существующие права пользователя и private socket directory; реальное устройство/firmware проверяются отдельно. FTDI by-id из STATE — адаптер, не подтверждение firmware. Runtime identity guard проверяет известную firmware; реальный FTDI/MCU не опрашивался на этапе очистки.

Все mutations используют service epoch/client request/dedup; old epoch не replay. Manual leases независимы, STOP MOUNT=RADEC, STOP FOCUS=FOCUS, STOP ALL/ESTOP/DISARM — общий scope. FOCUS halfsteps/ref/bound20/holding policy — в API. File DESIRED не применяется автоматически; unknown parser boundary прекращает весь TX без LF/PING. Никакого autoARM/config/движения при restart.
