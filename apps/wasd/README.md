# EQ3 WASD

Нативный Fyne/X11 Go-клиент Mount Service. [STATE](../../artifacts/2026-12-03-mega-cleanup/STATE.md) — текущая точка входа: 0.2.2/candidate 1.2.1 не завершены, cached-telemetry test failure неклассифицирован. Новый Mega STEP 45/2/PWM/NTC plan не реализован. [История FIRST](../../artifacts/2026-12-03-mega-cleanup/history.md).

[Controls](docs/controls.md), [client/config](docs/client.md), [пример](docs/config.example.json), [runtime dependencies](docs/jumper-runtime.md), [Mount API](../mount-service/docs/API.md).

## Локальная сборка и SIM

Development: Go 1.24.x, C compiler/pkg-config и Fyne 2.8.3 GL/X11 development dependencies. Готовый target binary не требует этого build toolchain.

```sh
cd /home/codex/telescope/apps/wasd
CGO_ENABLED=1 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -tags x11 -mod=readonly -ldflags '-X main.version=0.2.2' -o bin/wasd ./cmd/wasd
./bin/wasd --socket "$XDG_RUNTIME_DIR/mount-service/sim-mount.sock"
```

Сначала отдельно запустить Mount Service --simulate. XDG_RUNTIME_DIR должен быть задан; иначе выбрать одинаковый absolute private socket явно. Проверить SIMULATED marker. Flags --config/--socket/--version; default preferences userconfig/eq3-wasd/preferences.json. WASD не запускает/останавливает службу и не открывает Serial. Текущий unresolved test не позволяет выдавать эту инструкцию за hardware readiness.

ARM — явный операторский action; затем выбрать RA/DEC и «Разрешить управление» либо отдельно «Разрешить FOCUS». Новое движение только свежей клавишей/допустимым finite action. W/S DEC, A/D RA, Q/E FOCUS; обе Shift независимы. Space/STOP MOUNT только RADEC, STOP FOCUS только FOCUS, STOP ALL/ESTOP/DISARM — все необходимые каналы. Finite ±1/10/100 и QE используют один FOCUS lease; 100 disabled при bound 20, reference нужен для MOVE_TO. Continuous mouse hold не реализован.

Focus/minimize/dialog/text input отзывает manual permission; возврат фокуса не replay. Закрытие освобождает свои manual/finite operations, не останавливая Mount Service и штатное RA tracking. ESTOP не штатный выход; ClearFault не выполняется автоматически и UI-кнопки для него нет. На этапе очистки реальные GUI/Serial/ARM/motion/flash не выполнялись.
