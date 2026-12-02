# Mount Service: stationary hardware smoke

**PASS — только стационарная интеграция**, 02.12.2026, 10:51:19–10:51:41 MSK. Исполнитель: Кеплер, единственный владелец SSH/Serial этого этапа. Основание: новое указание оператора «Периферия подключена, приступай» и ограниченное поручение координатора по JUMPER_RUNBOOK.md. Ночное ограничение hardware отменено этим конкретным GO только для stationary этапа.

## Проверенный результат

Реальный mount-service linux/amd64 CGO0 работал на jumper/motchenko-nix через существующий gate. API `simulated=false`, service UUID `0021ae50-a7d1-4447-85f0-0d6846c01227`. Fresh-session `3056773205` сохранилась на всём интервале наблюдения20.116с. Serial trace подтверждает HELLO→подтверждённый INFO fw1.0.0/proto1/UNO→первый PING. Startup использует существующий explicit DTR reset и fresh BOOT guard адаптера; сам receive-only BOOT marker не включён в текущий trace logger, поэтому его отдельной строки в transcript нет.

Все наблюдавшиеся READY STATUS: `armed=false`, `linked=true`, `fault=NONE`, outputs36, RA/DEC disabled/IDLE, base/correction/rate/remaining/pulse0, условные позиции RA0/DEC0 неизменны, active operation отсутствует, tracking intent=false, leases=[]; состояния не stale. Это программная телеметрия, не энкодеры и не электрическое измерение STEP/DIR/EN.

CAPS подтвердили только RA/DEC, focus/heaters/EEPROM/hardware watchdog=false. CONFIG GET: heartbeat1000мс, telemetry0. STATUS readback: RA max625000мГц, DEC312500мГц, acceleration250000мГц/с, limits=false. В API значения max/acc/heartbeat имеют provenance CONFIRMED для текущей session, low/high bounds SOURCE_UNKNOWN/bounds_known=false. Желаемая конфигурация не применялась к Arduino.

185 TX frames: HELLO1, INFO1, CAPS1, PING100, CONFIG GET20, STATUS20, STATUS RA20, STATUS DEC20 и **два штатных DISARM при shutdown**. ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO/CONFIG SET/FAULT CLEAR/ESTOP не отправлялись. Следовательно, этап no-motion, но wire не был исключительно read-only: HELLO/session и DISARM изменяют управляющее состояние безопасным образом.

Максимальный наблюдавшийся интервал между TX PING225.379мс при actual watchdog1000мс. 43 API вызова завершились без ошибок, максимальное время7.738мс относится к обслуживанию API из cached snapshot, а не к Serial roundtrip и не является WCET. В trace нет ERR, reconnect или смены session. Числа этого короткого прогона не гарантируют timing под движением/нагрузкой.

## Preflight и точные бинарники

Свежая inventory подтвердила `/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00`→`/dev/ttyACM0`, VID:PID2341:0043, unique serial557353232353515050C1, cdc_acm, mode0660 root:dialout; vmotchenko входит в dialout. Видимых владельцев fuser/lsof и процессов mount-service/mountctl/serial-monitor перед запуском не было. lsof предупредил о недоступных Docker mounts/tracefs, поэтому это ограниченный доступными процессами снимок.

Frozen manifest совпал с локальными файлами и повторной SHA-проверкой после копирования в приватный `/tmp/eq3-mount-smoke.0ylrpKpj`:

| Binary | SHA256 |
|---|---|
| mount-service | `6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68` |
| mountctl | `f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662` |

Использованы default heartbeat200мс/request timeout500мс/poll1000мс, explicit verified by-id и confirmed_firmware=true, simulate=false. Private Unix socket `/tmp/eq3-mount-smoke.0ylrpKpj/runtime/mount.sock`; TCP listeners/tunnels не создавались. Переданный config имел пустой socket, runner заполнил его своим приватным путём: окончательный config отдельно сохранён как hardware-target-config.json.

## Cleanup и ограничения

Runner отправил SIGTERM только своему daemon, дождался exit0 без kill. Первый shutdown DISARM имеет ACK/DONE в Serial transcript; второй DISARM также виден как TX, а его ответ не успел попасть в bounded trace worker перед отменой actor. Итог daemon `disarm_error=null`, `audit_dropped=0`; не выдаём отсутствующие строки trace за сохранённые. Программный shutdown успешен; это не физическое доказательство состояния моторов.

После выхода socket удалён, daemon/mountctl в process scan отсутствуют, fuser/lsof не показывают владельцев Arduino (с указанными выше предупреждениями). В приватном runtime-dir остался обычный пустой `mount.sock.lock`, не удерживаемый процессом. Временный каталог с бинарниками/config/logs оставлен для воспроизводимости; service не установлен и не работает постоянно. Доступный kernel journal за10:49:50–10:52:00 MSK: `-- No entries --`.

Не выполнялись: физические движения, ведение/гидирование, механическая/оптическая оценка, GPIO измерения, fault injection отключением кабеля, камера, новая прошивка, target package installs, systemd install/enable/start, udev/modules, сетевые изменения, remote git. Следующее аппаратное действие требует отдельного задания координатора/оператора.

## Evidence и воспроизводимость

Команды ниже сохраняют точные SSH options и scripts; **это журнал, не разрешение повторного hardware запуска**. SSH: BatchMode=yes, StrictHostKeyChecking=yes, UpdateHostKeys=no, ForwardAgent=no, ControlMaster=no, ControlPath=none, ConnectTimeout10; chain gate→jumper.

- [Inventory и exact remote command](raw/hardware-inventory.json), [inventory orchestrator](raw/hardware-inventory-command.py).
- [Transfer/hash/config manifest](raw/hardware-transfer.json), [transfer orchestrator](raw/hardware-stage-command.py), [initial config](raw/hardware-config.json), [actual target config](raw/hardware-target-config.json).
- [Execution command/timestamps/exit](raw/hardware-execution.json), [execution orchestrator](raw/hardware-execution-command.py), [remote bounded runner](raw/hardware-runner.py).
- [API outputs43 calls](raw/hardware-api.jsonl), [Serial+daemon transcript](raw/hardware-daemon.log), [machine summary](raw/hardware-summary.json).
- [Cleanup/owners/kernel window](raw/hardware-cleanup.log), [collection orchestrator](raw/hardware-collect-command.py), [evidence SHA256](raw/hardware-evidence-sha256.json).

Предыдущие frozen synthetic validation/source manifests не изменялись. Stationary hardware результат не заменяет будущие тесты движений.
