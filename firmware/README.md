# EQ3Controller: прошивка Uno v1

Низкоуровневый контроллер RA/DEC для Arduino Uno/ATmega328P,16 MHz. **02.12.2026 прошивка записана на Uno через jumper, readback verify и query-only stationary smoke прошли.** Native/ASAN/UBSAN,14/14 настоящего AVR ELF в simavr и независимое ревью также PASS. Команды ARM/ENABLE/движения на реальном телескопе не отправлялись; механика и реальные электрические тайминги новой прошивки не испытаны.

Требования: [FIRMWARE.md](../FIRMWARE.md), [решения оператора](../artifacts/2026-12-01-firmware/decisions.md), [все результаты](../artifacts/2026-12-01-firmware/README.md). Mount Service/INDI/PHD2/WASD и оптические алгоритмы не реализованы этим этапом.

## Аппаратная граница

| Параметр | RA | DEC |
|---|---:|---:|
| STEP/DIR/ENABLE |D8/D9/D10|D11/D12/D13|
| ENABLE |LOW включён, HIGH выключен|LOW включён, HIGH выключен|
| Начальный предел |625 Hz|312.5 Hz|
| Скорость в протоколе |625000 STEP mHz|312500 STEP mHz|

Положительное механическое направление — DIR HIGH. Позиции signed64 STEP считают выданные rising edges; энкодеров/Home/обязательной абсолютной привязки нет. Программные лимиты работают в условных координатах, не измеряют столкновения/пропуски шагов. A0–A5 свободны; FOCUS/heaters/AUX не активированы, CAPS сообщает недоступность. EEPROM не используется, RAM-настройки сбрасываются после reset. VREF/проводка/микрошаг не меняются.

## Сборка и тесты

Локальные инструменты: Arduino CLI 1.6.0, arduino:avr 1.8.8, avr-g++ 7.3.0; PATH не менялся. Версии/checksums/установка: [toolchain.md](../artifacts/2026-12-01-firmware/toolchain.md). Из корня проекта:

```sh
mkdir -p firmware/.build/uno
/home/codex/telescope/.local-tools/arduino/bin/arduino-cli \
  --config-file /home/codex/telescope/.local-tools/arduino/arduino-cli.yaml \
  compile --fqbn arduino:avr:uno --warnings all \
  --build-path /home/codex/telescope/firmware/.build/uno \
  /home/codex/telescope/firmware/EQ3Controller
sh firmware/test.sh
sh firmware/test.sh --sanitize
```

`test.sh` не требует make; опциональный [Makefile](Makefile) имеет аналогичные test/sanitize targets. Автоматические host-тесты не открывают Arduino. Реальный AVR-симулятор: [runner](tests/avr/run.sh), [методика](tests/avr/README.md), [результаты](../artifacts/2026-12-01-firmware/validation.md).

Для обычного upload нужен **application `EQ3Controller.ino.hex`**, не `with_bootloader` image. Зафиксированная копия прошитого образа: [deployment-candidate-app.hex](../artifacts/2026-12-01-firmware/raw/deployment-candidate-app.hex), SHA256 `9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506`. ELF SHA256 `300485f350f643270fb61ff584a1006e05605d96aac492846a815da714d0e754`. Flash 22770 bytes, static SRAM 1302 bytes; raw remainder 746 bytes не равен гарантированному запасу стека.

## Контракты и состояние

[PROTOCOL.md](docs/PROTOCOL.md) — точный wire, units, lifecycle/dedup; [ARCHITECTURE.md](docs/ARCHITECTURE.md) — модули, состояния и аппаратные ресурсы. Transport 115200 8N1 ASCII LF/CRLF, session/request IDs, admission window 1. Скорости/corrections — signed STEP mHz, acceleration — mHz/s; позиции/дельты — signed64 STEP. Requests ≤95 bytes до LF, responses ≤255 bytes плюс конец строки.

Следующий запрос — после полного initial response: ACK RUNNING либо terminal DONE/STATUS/ERR. ACK означает допуск, finite operation завершается DONE/CANCELLED. Конфликт получает BUSY без очереди будущих движений. Один bounded transport-буфер ожидающей строки при async TX не является motion queue. Dedup действует в документированном cache текущей сессии, не через reset.

Живую сессию поддерживает PING; HELLO первоначально устанавливает/обновляет её. INFO/STATUS не заменяют heartbeat. Default 1000 ms, CONFIG 500..10000 ms;100 ms отвергается после проверки Serial-нагрузки. Для обычного host-интегратора используйте request wait ≥500 ms: observed full STATUS при finite нагрузке 173.524 ms не является формальным worst-case всех команд.

- STOP прекращает новые STEP/коррекции и сохраняет текущее driver-enable/удержание. HIGH STEP завершается без раннего обрезания. Удержание остаётся под действием heartbeat.
- DISABLE/DISARM отключают соответствующий/all driver. ESTOP/LINK_LOST отменяют операции, отключают драйверы и latch fault, без авто-ARM/рестарта. После LINK_LOST нужны fresh HELLO, явный FAULT CLEAR и новый ARM для будущей разрешённой работы.
- Same-direction PULSE применяется немедленно с сохранённой фазой; неготовый ENABLE/settle даёт NOT_READY, не фиктивный успех. Длительность квантована вверх по 128us:1 ms → 8 ticks / 1.024 ms. Opposite-sign имеет ramp/DIR ограничения из протокола.
- Hardware MCU watchdog отключён, CAPS hw_wdt=0. Timer1 контролирует link/foreground stall100 ms; полный interrupt lockup этим не покрывается.

## Развёртывание через jumper и stationary probe

[deployment.md](../artifacts/2026-12-01-firmware/deployment.md) — канонический журнал фактических команд/идентичности/backup/write+verify и readback. Использован уже установленный AVRDUDE 8.0-arduino.1:

```text
/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude
/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/etc/avrdude.conf
```

Последовательность выполнена назначенным владельцем serial: сверка Uno 2341:0043/serial/by-id/holders → два чтения полного Flash в одном соединении → совпавшие backup локально до записи → отдельный application write с autoverify → query-only probe. Использовались явный config/`-N`/arduino programmer/m328p/115200/`-D`; без `-F`, `-e`, `-V`, EEPROM/fuse/lock/bootloader writes. Новых удалённых пакетов/сетевых настроек не потребовалось.

Локально сохранены [Flash A](../artifacts/2026-12-01-firmware/raw/deployment-flash-before-a.bin), [Flash B](../artifacts/2026-12-01-firmware/raw/deployment-flash-before-b.bin) и [application-only rollback HEX](../artifacts/2026-12-01-firmware/raw/deployment-rollback-application-only.hex). Полный Flash dump не является обычным upload-образом. Rollback автоматически не выполнялся. EEPROM-read осознанно пропущен: standard Uno Optiboot READ_PAGE не даёт достоверного EEPROM backup; EEPROM не записывалась/не стиралась.

**Не посылайте PING неизвестному старому G/X diagnostic sketch:** G может запустить крупное движение. [firmware-probe](tools/firmware-probe/README.md) требует явные by-id/`--confirmed-flash`, сначала receive-only ждёт reset и проверяет HELLO+INFO, только затем допускает PING/CAPS/STATUS. ARM/ENABLE/MOVE/RATE/PULSE/ZERO и arbitrary passthrough в нём отсутствуют.

Выполненный post-flash stationary профиль на jumper:

```sh
/tmp/eq3-firmware-phase1-1ldxg8qe/firmware-probe \
  --port /dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00 \
  --confirmed-flash --boot-wait=3s --observe=2s
```

[Transcript](../artifacts/2026-12-01-firmware/raw/deployment-probe.jsonl): PASS,100 JSONL events/32 TX/66 RX,5.296 s. Identity подтверждена, system/RA/DEC показали stationary/disarmed/disabled командные состояния и нулевые условные позиции. Это не электрическое измерение GPIO. Post-identity deadline ≤150 ms проверен только в этом post-flash zero/idle профиле; это не general-controller budget и увеличение общего timeout не снимает cap. После закрытия probe PING прекращается: по протоколу ожидается LINK_LOST, дополнительных проверочных команд после этого не отправляли.

Открытие serial/reset не является разрешением движения. Повторный upload/probe и тем более движения выполняются в согласованном операторском контексте; автоматических retries/rollback нет.

## Тайминги, память и границы доказательств

Timer1 CTC tick 128 us / 2048 cycles при 16 MHz, OC1A/B отключены от D9/D10, Timer0 не изменяется. Nominal HIGH 256 us, minimum-design LOW/DIR settle 256 us, EN wait 2.048 ms, planner 1.024 ms. Целочисленный phase accumulator сохраняет дробную среднюю частоту, rising edges считаются ISR. Первоначальный 32 us вариант превысил 512 cycle slot в AVR simulation и не прошивался.

Для финального ELF в 14 AVR-SIM cases: observed ISR max 798 cycles / 49.875 us, pending→entry max 836 cycles / 52.25 us, HIGH 214…274.438 us, ESTOP disable 1.152 ms отLF injection, HB500 msdisable501.082ms. Это независимые наблюдённые максимумы, не доказанный WCET или hardware-jitter. Sampled SP 1793 даёт 235 byte gap до static region, не canary/формальную гарантию стека.100 × 1 ms DEC PULSE −100 Hz дали 10 наблюдённых GPIO rising edges/position −10 в модели.

UART simavr 1.6 использует **один документированный UDRE0 startup-bootstrap** после независимой tiny A/B калибровки модели; дальнейшие UART flags/GPIO/Timer/firmware instructions не подменены. Это SIM с оговоркой, не наблюдение bootloader/физических фронтов. Реальное UART-общение отдельно подтверждено только stationary smoke. Подробные raw/условия: [validation.md](../artifacts/2026-12-01-firmware/validation.md).

## Соответствие будущему host/INDI-адаптеру

Это концептуальная карта, не реализация INDI wire/properties и не проверенная совместимость с INDI/PHD2. Адаптер на компьютере пересчитывает астрономические единицы в STEP/mHz по отдельно калиброванной конфигурации.

| Операция host | Механизм firmware |
|---|---|
| Ручное движение/ведение |RATE, PING; STOP сохраняет удержание|
| Конечное позиционирование |MOVE/MOVE_TO, ACK и DONE/CANCELLED|
| Временная поправка |PULSE поверх актуальной base, локальное истечение|
| Условная позиция |STATUS/ZERO, не Home/абсолютная калибровка|
| Штатная/аварийная остановка |STOP против ESTOP; disable/ARM/recovery различаются|
| Ограничения/конфигурация |CONFIG/STATUS в RAM, без EEPROM|

Короткие движения, коррекции, реальные электрические тайминги и оптическая калибровка — следующий отдельно координируемый этап. Автоматический ARM и повтор 90° не проводились. По решению пользователя D13-scope/энкодеры/Home/EEPROM не добавляются как новые блокировки v1.
