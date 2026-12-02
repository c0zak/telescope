# Mount Service

Headless Go daemon, единственный Serial owner; private Unix gRPC для WASD и mountctl. [Текущее STATE](../../artifacts/2026-12-03-mega-cleanup/STATE.md): candidate 1.2.1 незавершён, MCU application неизвестно, нашу firmware на Mega не загружали. Новый STEP 45/2/PWM/NTC plan не реализован. [История](../../artifacts/2026-12-03-mega-cleanup/history.md).

[API](docs/API.md), [CLI](docs/CLI.md), [требования](../../MOUNT_SERVICE.md), [wire](../../firmware/docs/PROTOCOL.md), [candidate](../../artifacts/2026-12-02-mega-pinmap/README.md).

## Только локальный synthetic запуск

Нужен подготовленный Go 1.24.x и module dependencies; Go/protoc/компиляторы не являются target runtime.

```sh
cd /home/codex/telescope/apps/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -ldflags '-X main.version=1.2.1' -o bin/mount-service ./cmd/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -ldflags '-X main.version=1.2.1' -o bin/mountctl ./cmd/mountctl
./bin/mount-service --simulate
```

При установленном XDG_RUNTIME_DIR, в другом терминале того же пользователя:

```sh
./bin/mountctl --socket "$XDG_RUNTIME_DIR/mount-service/sim-mount.sock" info
```

Без XDG_RUNTIME_DIR задать одинаковый абсолютный private socket daemon/client через --socket; проверить simulated marker. --simulate не имеет fallback к TTY. Ctrl+C завершает foreground daemon. User unit template не установлен и не enabled.

Target binaries Mount/mountctl — static CGO0, без shared GUI libraries/Go runtime packages. Для будущего Serial нужны существующие права пользователя и private socket directory; реальное устройство/firmware проверяются отдельно. FTDI by-id из STATE — адаптер, не подтверждение firmware. Runtime identity guard проверяет известную firmware; реальный FTDI/MCU не опрашивался на этапе очистки.

Все mutations используют service epoch/client request/dedup; old epoch не replay. Manual leases независимы, STOP MOUNT=RADEC, STOP FOCUS=FOCUS, STOP ALL/ESTOP/DISARM — общий scope. FOCUS halfsteps/ref/bound20/holding policy — в API. File DESIRED не применяется автоматически; unknown parser boundary прекращает весь TX без LF/PING. Никакого autoARM/config/движения при restart.
