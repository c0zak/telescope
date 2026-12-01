# EQ3 firmware v1: результаты и артефакты

Задание начато 01.12.2026, финальные проверки/развёртывание выполнены 02.12.2026 MSK; каталог сохраняет дату начала. Требования: [FIRMWARE.md](../../FIRMWARE.md), инструкция: [firmware/README.md](../../firmware/README.md). FULLFIRMWARE.md не предоставлен.

**Итог: прошивка реально записана на Uno через jumper, AVRDUDE write+readback verify и stationary query-only smoke — PASS.** Native/ASAN/UBSAN,14/14 настоящего AVR ELF в simavr и независимый release-review — PASS. PHYSICAL движения/осциллограммы/оптическая калибровка не проводились; ARM/ENABLE/motion на реальную плату не отправлялись.

| Артефакт | Содержание / владелец |
|---|---|
| [decisions.md](decisions.md) | Решения оператора по ESTOP/link disable, conditional position, BUSY/dedup, no EEPROM/D13 scope |
| [acceptance.md](acceptance.md) | Copernicus:34-row traceability SIM/REVIEW/UNO-BUILD/STATIONARY/PHYSICAL |
| [implementation-kepler.md](implementation-kepler.md) | Kepler: реализация, native/sanitizer, historical regressions и история исправлений |
| [validation.md](validation.md) | Halley:14/14 AVR-SIM, timing/memory/UART-model оговорки и история отвергнутых кандидатов |
| [review.md](review.md) | Vera Rubin: независимый review и закрытые F1/F2/F3/planner находки |
| [toolchain.md](toolchain.md) | Tycho Brahe: версии/checksums/локальные загрузки, AVR/native/simavr |
| [artifact manifest](raw/deployment-artifact-manifest.json) | Фактические пути/размеры/digests deployment-артефактов |
| [deployment.md](deployment.md) | Tycho Brahe: идентичность Uno, backup, rollback, actual write+verify, stationary и cleanup |
| [probe.md](probe.md) | Cassini: query-only guard/probe, PTY/race tests, статический Linux binary |
| [firmware-probe](firmware-probe) | Готовый query-only Linux amd64 executable, не контроллер движения |
| [PROTOCOL.md](../../firmware/docs/PROTOCOL.md) | Точный wire/units/lifecycle/dedup/overload/safety |
| [ARCHITECTURE.md](../../firmware/docs/ARCHITECTURE.md) | Модули, состояния, аппаратные ресурсы/RT |

## Точный прошитый образ

- [Application HEX](raw/deployment-candidate-app.hex): SHA256 `9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506`.22770 data bytes, max 0x58f1<application boundary 0x7e00; with_bootloader не использован.
- [Release ELF](raw/validation-uno-release.elf): SHA256 `300485f350f643270fb61ff584a1006e05605d96aac492846a815da714d0e754`.
- [Query-only probe](firmware-probe): SHA256 `2217239a13715b0dfb0c708a1fc0de72a900b880f07122f692d3a70e9c1d5b4c`.
- Реальный Uno build:22770 bytes Flash,1302 bytes static SRAM,746 bytes raw remaining; это не гарантированный stack reserve.

## Аппаратная последовательность — выполнено

Устройство:Uno VID:PID 2341:0043, serial 557353232353515050C1, by-id `usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00`, target `/dev/ttyACM0`, jumper через gate. Подпись MCU 1e950f.

1. До записи дважды прочитаны все 32768 байт Flash в одном соединении. [A](raw/deployment-flash-before-a.bin)/[B](raw/deployment-flash-before-b.bin) совпали: SHA256 `524ddb00b729cb069d89f0a8485d17ffa7fdc1fa1e102cbf1eb49268eed08dbd`. Копии сохранены локально **до** перезаписи.502 известных bootloader bytes совпали с reference как informational provenance, не чтение fuse.
2. Сохранён [application-only rollback HEX](raw/deployment-rollback-application-only.hex), SHA256 `5d8b3f3270661567bea174330a25c22fe9b5bdfd78129de49d8a063116141f1b`, только 0..0x7dff. Автоматического rollback не выполняли, полный dump не использовали для записи.
3. EEPROM-read осознанно пропущен из-за flash-only READ_PAGE стандартного Uno Optiboot; EEPROM/fuse/lock/bootloader не записывались. Upload с `-D`, без `-e`/`-V`, штатная verify включена.
4. 02.12.2026 **00:33:07 MSK**: AVRDUDE записал/проверил 22770 байт нового application HEX, exit0. [stdout](raw/deployment-upload.stdout), [stderr](raw/deployment-upload.stderr), [phase2 summary](raw/deployment-phase2-summary.json).
5. **00:33:12 MSK**: [probe transcript](raw/deployment-probe.jsonl) — PASS,100 JSONL events/32 TX/66 RX,5.296 s (boot wait 3 s + observe 2 s). Identity подтверждена; оба канала stationary/disarmed/disabled по командному STATUS, позиции 0. Это не измерение электрических GPIO или положения монтировки. После HELLO reset не наблюдался; boot-данные были только receive-only bootstrap.
6. Probe закрыл порт, fuser не показал владельцев. В доступном kernel journal за 00:31:44–00:33:13MSK —No entries. Новых remote packages, сетевых/USB/udev изменений и команд движения не было.

Фактические argv/raw/временный target-каталог и ограничения описаны в deployment. Исторические preflight/candidate состояния сохранены там с маркировкой; они не являются текущим статусом.

## Уровни доказательств и ограничения

Native/SIM проверяют код/модель; UNO-BUILD — реальный FQBN/resources; STATIONARY — реальные UART-ответы новой прошивки безARM; PHYSICAL — отдельный этап с оператором и оптической обратной связью. Программные STEP-счётчики не являются энкодерами. Движения старых диагностических скетчей не приписываются новой прошивке. Матрица R01–R33 имеет scoped PASS по разным уровням доказательств, R34 PHYSICAL — NOT PERFORMED.

[AVR summary](raw/validation-avr-release-summary.json):14/14PASS для точного release ELF. Tick128us/2048cycles; observed ISR max 798 cycles / 49.875 us, pending-entry836cycles/52.25us, HIGH 214…274.438 us, ESTOP disable 1.152 ms, HB500 msdisable501.082ms, fullSTATUSfinite173.524 ms. Номинальные HIGH/DIR256us, EN2.048ms, planner 1.024 ms — design; SIM-измерения не являются hardware-таймингами/WCET. Sampled SP 1793 / gap 235 bytes — не canary/гарантия свободного стека.

UART simavr 1.6 имеет один документированный UDRE0 startup-bootstrap после независимой A/B калибровки; GPIO/Timer/firmware не подменены. Это SIM с оговоркой. Реальный UART отдельно подтверждён только stationary smoke. Общий hostwait ≥500 ms/default heartbeat1000 ms не смешивается со строгим probe stationary cap150ms, который физически прошёл в этом zero/idle профиле.

Начальные limits RA625 Hz/DEC312.5 Hz, wire STEP mHz; STOP сохраняет holding пока сессия жива. DISARM/ESTOP/LINK_LOST отключают драйверы. A0–A5 свободны, future focus/heaters false, EEPROM не используется, hardware MCU watchdog отключён/CAPS 0. После прекращенияPING по протоколу ожидаетсяLINK_LOST, дополнительные команды после завершения smoke не отправляли.

Дальше — только отдельно координируемые короткие движения с видео/измерением и последующая host-интеграция. D13-scope/Home/энкодеры/EEPROM не добавлены как новые разрешительные ворота. Другие owner-артефакты документация не переписывает.
