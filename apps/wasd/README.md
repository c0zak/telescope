# EQ3 WASD

Нативный Fyne/X11 Go-клиент существующего Mount Service: WASD для RA/DEC и Q/E для FOCUS. Только generated private Unix gRPC API, без Serial, Arduino heartbeat, видео или запуска/остановки службы.

**Текущий pinmap release: WASD 0.2.2, Mount/mountctl 1.2.1, firmware 1.2.1/MEGA2560/protocol 1.** UI/API/lease/reference/motion logic не меняются. Firmware перенесена на пользовательскую PA/PC pinmap и independent logical D42; final current build/tests/resources/review ещё ожидаются. Только LOCAL/SYNTHETIC. [Current contract](../../artifacts/2026-12-02-mega-pinmap/API.md).

Old Mega 1.2.0 со старыми pins отвергается новым host до PING; он никогда не загружался. [Прежние Mega artifacts](../../artifacts/2026-12-02-mega/README.md) и [Uno FOCUS](../../artifacts/2026-12-02-focus/README.md) — immutable history. No target/Serial/upload/hardware до нового GO.

- [FOCUS decisions/API/tests](../../artifacts/2026-12-02-focus/README.md), [требования](../../WASD_FOCUS.md).
- [Клавиатура и UI](docs/controls.md), [client/config](docs/client.md), [JSON example](docs/config.example.json).
- [Mount API](../mount-service/docs/API.md), [runtime на jumper](docs/jumper-runtime.md).

## Основной порядок

Запуск не делает ARM/ENABLE/движение. Проверить подключение и actual CAPS; ARM — явное действие оператора. «Разрешить управление» подготавливает выбранные RA/DEC. Отдельная «Разрешить FOCUS» подготавливает FOCUS; обе функции ждут readiness, не начинают RATE сами. Новое движение — только свежая клавиша или допустимое finite действие.

W/S — DEC±, A/D — RA∓; Q/E — FOCUS∓, инверсия независима. Shift учитывает обе клавиши независимо. RA/DEC precision использует client factor, FOCUS — отдельную preference 20000 halfstep mHz при normal 100000. Finite кнопки ±1/10/100 используют одну FOCUS lease с Q/E; continuous mouse hold не реализован, безопасный MouseUp outside не доказан.

Space/STOP MOUNT останавливает только RA/DEC и отменяет tracking intent; STOP FOCUS — только FOCUS; STOP ALL — все три канала. ESTOP/DISARM — общий safety scope. Normal release не DISABLE и оставляет сервису восстановление RA tracking. Focus loss/minimize/dialog/Entry/ошибка/stale state отзывает manual permission; возврат фокуса/связи не возобновляет motion. Закрытие освобождает собственные ручные/finite FOCUS operations, но не останавливает Mount Service/штатное RA tracking и не отменяет чужой FOCUS owner.

## FOCUS без механических предположений

Только electrical halfsteps, без мм и гарантированного «внутрь/наружу». Actual bound default20 ограничивает displacement MOVE/MOVE_TO;±100 visible disabled до operator-authorized confirmed raise ≥100, без auto raise. Новое Q/E прерывает свой finite через подтверждённый STOP FOCUS; release до ответа исключает RATE. Finite при QE held/другом finite BUSY, очереди нет.

MOVE_TO требует explicit idle SetPosition/ZERO/reference; после ручного вмешательства — «Сбросить привязку». Reboot/link loss инвалидируют reference, normal coil auto-off её условно сохраняет. Enabled и energized показаны отдельно; AUTO_OFF 500 мс не гарантирует сохранённую механику. Настройки hold/off/settle/max finite — явное DISARM+operator authorization+применение/readback, не preferences replay. На firmware1.0.0/UNO/focus0 блок недоступен, RA/DEC работают. Сервис также поддерживает Uno 1.1.0/focus1 и Mega 1.2.1/focus1; arbitrary board/version не принимается. Старые binaries с новой firmware не поддерживаются.

## Локальная сборка и synthetic запуск

Команды соответствуют текущему entry point; exact новые hashes будут опубликованы владельцем build в [pinmap artifacts](../../artifacts/2026-12-02-mega-pinmap/README.md). Existing local Go1.24.4/CGO1/Fyne2.8.3, X11:

```sh
cd /home/codex/telescope/apps/wasd
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=local GOPROXY=off GOWORK=off \
  go build -trimpath -tags x11 -mod=readonly -ldflags '-X main.version=0.2.2' -o bin/wasd ./cmd/wasd
./bin/wasd --version
```

Сначала отдельно запустить новый Mount Service **только с `--simulate`**, затем:

```sh
./bin/wasd --socket "$XDG_RUNTIME_DIR/mount-service/sim-mount.sock"
```

XDG_RUNTIME_DIR должен быть задан; иначе выбрать одинаковый absolute private socket явно с обеих сторон. Проверить SIMULATED marker. Flags WASD: `--config PATH`, `--socket PATH`, `--version`; default config userconfig/eq3-wasd/preferences.json. Socket override не запускает службу и не даёт fallback к Serial. Требуется X11/XWayland GUI; pure Wayland этим build не заявляется.

GUI dynamic CGO1, не static. На target не нужны Go/protoc/headers ради готового binary, но новые runtime/ABI факты определяет [текущий bundle](../../artifacts/2026-12-02-mega-pinmap/README.md), не старый WASD hash. [Deployment status](../../artifacts/2026-12-02-mega-pinmap/README.md) — NOT PERFORMED. **SSH, staging, target GUI/Serial, flash и реальные движения запрещены до нового явного GO.** Первый физический тест 10–20 полушагов — отдельное разрешение после проверки ресурсов.
