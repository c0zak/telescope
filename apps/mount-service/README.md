# EQ3 Mount Service

Headless Go daemon для Ubuntu24.04 amd64: единственный владелец Arduino Serial, типизированный gRPC через приватный Unix socket. mountctl и WASD работают через API, не через Serial.

**Текущий pinmap patch — firmware/Mount/mountctl 1.2.1, Mega2560Rev3; WASD 0.2.2.** RA D22/23/24, DEC D25/26/27, FOCUS D37/36/35/34; D42 — independent logical HIGH после early firmware init, не ENABLE/питание. Контракты и focused profile/race PASS; current final firmware/resources/full-suite/build/review ещё ожидаются. Только LOCAL/SYNTHETIC, no SSH/Serial/reset/upload/target. [Канон и current mapping](../../artifacts/2026-12-02-mega-pinmap/README.md).

Mega 1.2.0 с прежними pins никогда не загружался и теперь отвергается до PING. [Предыдущие Mega artifacts](../../artifacts/2026-12-02-mega/README.md) и [Uno FOCUS](../../artifacts/2026-12-02-focus/README.md) — immutable history, не новый pinmap PASS.

- [FOCUS decisions/API и результаты](../../artifacts/2026-12-02-focus/README.md), [точный wire](../../firmware/docs/PROTOCOL.md).
- [API](docs/API.md), [mountctl](docs/CLI.md), [исходные требования](../../MOUNT_SERVICE.md).
- [История1.0](../../artifacts/2026-12-02-mount-service/README.md), [INDI mapping](docs/INDI_MAPPING.md).

## Совместимость и FOCUS

Новый комплект поддерживает три точных protocol 1 profiles: Uno 1.0.0/UNO/focus0, Uno 1.1.0/UNO/focus1, Mega 1.2.1/MEGA2560/focus1. BOOT/HELLO проверяют proto/fw без board field; exact board из INFO подтверждается до PING, pinned CAPS до Ready. На profile 1.0.0/UNO/focus0 FOCUS недоступен, RA/DEC работают. Старые выпущенные binaries с новой firmware не поддерживаются; компоненты обновляются согласованно. Protobuf field IDs/enum values RA/DEC сохранены.

FOCUS — независимая lease/operation, electrical halfsteps, rate halfstep mHz. MOVE/MOVE_TO требуют token/generation своего FOCUS owner. Default finite bound 20 проверяет абсолютный displacement; MOVE_TO дополнительно требует idle operator position-set/reference. Пресет 100 не разрешает повысить actual bound автоматически. Никаких мм, Home, encoder feedback или fake 45 мм limits.

STOP MOUNT воздействует только на RA/DEC, STOP FOCUS — только FOCUS, STOP ALL/ESTOP/DISARM — на весь требуемый scope. Штатный STOP FOCUS немедленно прекращает phase transitions, сохраняя AUTO_OFF 500 мс/HOLD policy. Logical enabled отдельно от energized coils. Normal auto-off сохраняет software counter/reference без гарантии механической позиции; после известного ручного вмешательства требуется explicit reference clear.

## Гарантии API

Все mutations содержат stable client ID, монотонный request ID и expected service UUID. Accepted duplicate возвращает ту же operation/current state без нового Serial ID; stale epoch/retired ID/body conflict не переисполняются. Bounded cache pins active operations и сохраняет client high-watermark до конца epoch, без DB.

Manual lease generation проверяется перед Serial dispatch. Нормальный release RA восстанавливает только здоровый неотменённый tracking intent; FOCUS не вмешивается в RA tracking. StopAxis(RA) очищает intent, StopAxis(DEC/FOCUS) — нет. StartTracking требует явный ARM; auto ARM нет.

RPC timeout клиента не равен server UNKNOWN или физическому STOP. При неизвестной границе MCU parser прекращается весь TX, включая PING/STOP, без добавления LF. Recovery требует гарантированного parser reset/new session/identity, без replay ARM/tracking/config. Failed safety latch с закрытым adapter требует restart. DESIRED file не подменяет CONFIRMED/UNKNOWN; dangerous config применяется только явным operator-authorized действием.

## Локальная сборка и synthetic запуск

Команды соответствуют текущим entry points; точные новые binary identities будут опубликованы в [pinmap artifacts](../../artifacts/2026-12-02-mega-pinmap/README.md) после build. Go1.24.4, CGO_ENABLED=0 Linux/amd64:

```sh
cd /home/codex/telescope/apps/mount-service
sh api/generate.sh
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -trimpath -mod=readonly \
  -ldflags '-X main.version=1.2.1' -o bin/mount-service ./cmd/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -trimpath -mod=readonly -ldflags '-X main.version=1.2.1' -o bin/mountctl ./cmd/mountctl
./bin/mount-service --simulate
```

В другом терминале того же пользователя при установленном XDG_RUNTIME_DIR:

```sh
./bin/mountctl --socket "$XDG_RUNTIME_DIR/mount-service/sim-mount.sock" info
./bin/mountctl --socket "$XDG_RUNTIME_DIR/mount-service/sim-mount.sock" status focus
```

Без XDG_RUNTIME_DIR выбрать абсолютный private 0700 socket с обеих сторон. Проверить `simulated`; simulator не обращается к TTY. Ctrl+C завершает foreground daemon. Root запуск отвергается.

--confirmed-firmware подтверждает compatible firmware, но не отключает exact identity guard. Mega port/by-id пока UNKNOWN; hardware template не является обнаруженным устройством. Default --simulate теперь Mega 1.2.1, без реального TTY.

Flags daemon: `--config`, `--simulate`, `--socket`, `--port`, `--confirmed-firmware`, `--trace-serial`, `--version`. [SIM config](docs/config.simulated.json) и [hardware template](docs/config.hardware.example.json) описывают DESIRED; hardware template намеренно имеет пустой port/confirmed=false. Настройки FOCUS max/acc200000, AUTO_OFF/off500/settle20/maxfinite 20 не записываются автоматически. [User unit](docs/mount-service.service) — только template, не install/enable.

Target получает готовые static CGO0 binaries, без Go/protoc/компиляторов. **Сейчас копирование/target запуск/Serial/reset/flash запрещены до нового явного GO.** Текущие build/deployment статусы: [pinmap artifacts](../../artifacts/2026-12-02-mega-pinmap/README.md). Новый физический тест 10–20 полушагов — отдельный этап после разрешения, не продолжение synthetic команд.
