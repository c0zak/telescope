# mountctl: клиент typed API

mountctl 1.3.0 metadata/profile, verbs/units/API unchanged. Mega 1.3.0 accepted, Mega 1.2.x retired beforeTX, Uno 1.0/1.1 compatibility retained. Hardware-timer backend firmware не добавляет CLI field или heater/NTC control. Current host evidence не закрывает unresolved cachedTelemetry; firmware current 0843 имеет27 functional calibrated-model PASS, не hardware proof. [Current STATE](../../../artifacts/2026-12-03-mega-no-d42/STATE.md).

Текущий source: [cmd/mountctl/main.go](../cmd/mountctl/main.go). CLI source frozen;13 scoped tests с race и vet прошли у владельца CLI. Полные tests/race/vet и native daemon/CLI synthetic workflow также PASS: [validation.md (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md). Это software evidence, не аппаратный результат. mountctl открывает только private Unix gRPC API, не Arduino Serial. Во время ночного этапа любой daemon-профиль/проверка должны быть **SYNTHETIC**, не target hardware.

## Порядок flags

Глобальные flags перед COMMAND: `--socket PATH`, `--timeout 2s`, `--state-file PATH`, `--retries 0`, `--wait`, `--service-instance UUID`, `--client-id ID`, `--request-id N`, `--lease-token TOKEN`, `--lease-generation N`, `--authorize-safety-config`. Значения subcommand идут после verb/axis.

Read-only примеры для заранее запущенного **синтетического** daemon с явно указанным socket:

```sh
mountctl --socket /absolute/private/synthetic-mount.sock info
mountctl --socket /absolute/private/synthetic-mount.sock status ra
mountctl --socket /absolute/private/synthetic-mount.sock config get
mountctl --socket /absolute/private/synthetic-mount.sock tracking status
```

Default socket — `/run/user/UID/mount-service/mount.sock`; путь не означает, что там обязательно работает synthetic daemon. Профиль проверяется по service Info/receipt `simulated`, не по одному имени файла.

## Command vocabulary

| Группа | Команды |
|---|---|
| Query |`info`, `caps`, `status [ra|dec|focus]`, `config get`, `tracking status`|
| Safety |`arm`, `disarm`, `estop`, `fault clear`, `stop ra|dec|focus|mount|all`|
| Axis |`enable|disable AXIS`; `rate AXIS --mhz SIGNED`; `move|move-to AXIS --steps SIGNED --mhz POSITIVE`; `pulse AXIS --mhz SIGNED --ms N`; `position AXIS --steps SIGNED`; `zero AXIS`|
| Tracking |`tracking start|stop`; `tracking rate SIGNED_MHZ` или `tracking rate --mhz SIGNED`|
| Manual lease |`lease acquire|renew AXIS --ttl-ms N`; `lease release AXIS` с global token/generation|
| Configuration |`config set AXIS` с `--max-rate-mhz`, `--accel-mhz-per-s`, `--limits`, `--low-steps`, `--high-steps`; `config set heartbeat|telemetry --ms N`|
| Operations/subscriptions |`operations get|wait ID`; `watch telemetry|events --after-sequence N`|

Пробелы/точные flags сверяются с `mountctl --help` финального бинарника; legacy positionalnumbers поддержаны как convenience. RA/DEC position/delta — STEP, rates/corrections — STEP mHz. FOCUS position/delta — HALF STEP, rate — halfstep mHz; duration — ms, FOCUS PULSE не поддерживается. Это vocabulary документации, не разрешение отправлять ARM/motion на реальную установку.

## Receipt, retry и ожидание

Read-only axis/config/tracking/operation/watch сначала печатают `kind=service` с Info/simulated; info/caps/status включают собственный simulated marker. Это отличает synthetic profile от оборудования. До Execute печатается JSONL receipt с service UUID/client ID/request ID/полнымtyped body/units/simulated. Если запись receipt не удалась, Execute не отправляется. Далее печатается typed protobufJSON response. Client state-file хранит стабильную identity/counter, не очередь автоматического восстановления движений. Default — `$XDG_STATE_HOME/mount-service/mountctl.json` либо `~/.local/state/mount-service/mountctl.json`; file 0600 / parent 0700, owner/no-symlink checks, flock/atomic fsync защищают счётчик. uint64 client_request_id печатается decimal string, чтобы не потерять точность.

Параллельные independent automation clients используют собственные IDs/statefiles; запросы одного namespace идут с монотонными IDs, retired/out-of-order ID не превращается в новую команду. Default retries 0. Explicit retry требует **все** `--client-id`, `--request-id`, `--service-instance` исходного receipt и **тот же body**, включая operator-authorized/lease/config flags. Опциональные transport retries 0..3 используют тот же envelope/epoch; UUID автоматически не обновляется, новый logicalID ради потерянного результата не выделяется.

Успешный RPC/exit0 при PENDING или RUNNING не означает завершённое движение: читать state / op ID. `--wait` ожидает operation отдельным RPC deadline. Timeout/cancel/RPC failure означает, что результат неизвестен **этому клиенту**; принятая server operation может оставаться RUNNING/COMPLETED. Клиент не меняет server state в UNKNOWN и не отправляет STOP автоматически. Используйте тот же op/service ID для Get/Wait либо тот же idempotency key. RPCerror не является подтверждением физической остановки.

SET_RATE требует manual lease token/generation; нормальный Release отличается от StopAxis(RA), который очищает tracking intent. MCU CONFIG writes требуют явный `--authorize-safety-config`/`operator_authorized` intent; это не authentication. PublicAPI/recovery/lease контракты: [API.md](API.md).

## FOCUS: точные дополнения

Существующие verbs status/enable/disable/rate/move/move-to/position/zero/stop/lease принимают `focus`. `pulse focus` отвергается. Invalidate reference: `reference clear focus`. `position focus --steps SIGNED` или `zero focus` задаёт conditional coordinate/reference в idle без lease; механическая позиция не измеряется.

FOCUS finite MOVE/MOVE_TO требует global `--lease-token TOKEN` и `--lease-generation N` текущего owner, как и RATE. Lease acquire/renew/release независимы от RA/DEC. Максимальный displacement по actual confirmed state по умолчанию20halfsteps; MOVE_TO требует reference и проверяет разность target-current, не само target value. Нет очереди stale finite, blind нового request ID или автоматического повышения bound ради пресета 100.

FOCUS configuration требует global `--authorize-safety-config`, DISARM и idle:

```text
mountctl --socket SYNTHETIC_SOCKET --authorize-safety-config config set focus --hold-mode AUTO_OFF --off-delay-ms 500 --settle-ms 20 --max-finite-steps 20
```

Это синтаксис для заранее запущенного synthetic endpoint, не выполнявшаяся hardware команда. Допустимы AUTO_OFF/HOLD; actual values проверять через `config get`/`status focus`. Existing `--max-rate-mhz`, `--accel-mhz-per-s`, `--limits`, `--low-steps`, `--high-steps` сохранены. File DESIRED не применяет настройки. FOCUS settings для RA/DEC, unknown hold и overflow отвергаются.

`stop mount` не затрагивает FOCUS; `stop focus` не затрагивает RA/DEC/tracking; `stop all`, `estop`, `disarm` имеют общий требуемый scope. Stop не равен DISABLE: обычные coils следуют AUTO_OFF/HOLD. Компонентные версии и actual CAPS проверяются перед управлением; firmware 1.0.0/focus0 не поддерживает FOCUS, новая firmware требует новый согласованный комплект binaries.
