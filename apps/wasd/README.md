# EQ3 WASD

Current firmware no-D42 patch: D42/PL7 unused, nFAULT pull-ups через два отдельных 4.7 кОм к штатному 5V. Versions/API/STEP unchanged; новый ELF 74d5/7 scoped SIM PASS. Старый 0843/27-case PASS — historical with-D42 baseline. [Current STATE](../../artifacts/2026-12-03-mega-no-d42/STATE.md).

Нативный Fyne/X11 Go-клиент Mount Service. [Current STATE](../../artifacts/2026-12-03-mega-no-d42/STATE.md): metadata 0.2.3, host 1.3.0, firmware 1.3.0 NormalTimer STEP candidate. UI/API/control logic не меняются; NTC/PWM reserve only.

Host focused/race/vet/build/standaloneSIM 9 cases PASS в своём объёме. Cachedtelemetry из 3 повторов 2 PASS/1 FAIL остаётся unresolved, не считается fixture-only; historical with-D42 0843 firmware functional AVR/native/SAN/disassembly PASS scoped, coverage limits в STATE. [Current artifacts](../../artifacts/2026-12-03-mega-step/README.md). На этом этапе hardware/target GUI/Serial/flash не выполнялись.

[Controls](docs/controls.md), [client/config](docs/client.md), [пример](docs/config.example.json), [runtime dependencies](docs/jumper-runtime.md), [Mount API](../mount-service/docs/API.md).

## Локальная сборка и SIM

Development: Go 1.24.x, C compiler/pkg-config и Fyne 2.8.3 GL/X11 development dependencies. Готовый target binary не требует этого build toolchain.

```sh
cd /home/codex/telescope/apps/wasd
CGO_ENABLED=1 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -buildvcs=false -trimpath -tags x11 -mod=readonly -ldflags '-X main.version=0.2.3' -o bin/wasd ./cmd/wasd
./bin/wasd --socket "$XDG_RUNTIME_DIR/mount-service/sim-mount.sock"
```

Сначала отдельно запустить Mount Service --simulate. XDG_RUNTIME_DIR должен быть задан; иначе выбрать одинаковый absolute private socket явно. Проверить SIMULATED marker. Flags --config/--socket/--version; default preferences userconfig/eq3-wasd/preferences.json. WASD не запускает/останавливает службу и не открывает Serial. Текущий unresolved test не позволяет выдавать эту инструкцию за hardware readiness.

ARM — явный операторский action; затем выбрать RA/DEC и «Разрешить управление» либо отдельно «Разрешить FOCUS». Новое движение только свежей клавишей/допустимым finite action. W/S DEC, A/D RA, Q/E FOCUS; обе Shift независимы. Space/STOP MOUNT только RADEC, STOP FOCUS только FOCUS, STOP ALL/ESTOP/DISARM — все необходимые каналы. Finite ±1/10/100 и QE используют один FOCUS lease; 100 disabled при bound 20, reference нужен для MOVE_TO. Continuous mouse hold не реализован.

Focus/minimize/dialog/text input отзывает manual permission; возврат фокуса не replay. Закрытие освобождает свои manual/finite operations, не останавливая Mount Service и штатное RA tracking. ESTOP не штатный выход; ClearFault не выполняется автоматически и UI-кнопки для него нет. На этапе очистки реальные GUI/Serial/ARM/motion/flash не выполнялись.
