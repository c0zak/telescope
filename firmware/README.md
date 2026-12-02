# EQ3 firmware: Mega, текущий candidate

Авторитетное состояние — [STATE](../artifacts/2026-12-03-mega-cleanup/STATE.md). Source firmware 1.2.1/protocol1/MEGA2560 использует RA22/23/24, DEC25/26/27, FOCUS37/36/35/34 и independent D42 HIGH через early `.init3`. Candidate не прошёл полный release gate и не загружался на реальную Mega; MCU application неизвестно.

Новый [pin/PWM/NTC plan](../artifacts/2026-12-03-mega-pinplan/pinout.md) с STEP 45/2 не реализован. [Preserved ELF/HEX и SHA](../artifacts/2026-12-03-mega-cleanup/candidate/candidate.json) имеют статус WIP/NOT VALIDATED. На этапе очистки upload не выполнялся.

- [PROTOCOL.md](docs/PROTOCOL.md): exact profile/units/session/dedup/STOP/FOCUS.
- [ARCHITECTURE.md](docs/ARCHITECTURE.md), [требования](../FIRMWARE.md).
- [Текущий pinmap/evidence](../artifacts/2026-12-02-mega-pinmap/README.md), включая незавершённые проверки.
- [Исторический baseline и восстановление](../artifacts/2026-12-03-mega-cleanup/history.md): прежние Uno/Mega releases, прошивки и измерения не являются current 1.2.1 PASS.

Локальные native checks: `./firmware/test.sh`; sanitizer-профиль: `./firmware/test.sh --sanitize`. Wrapper standalone, make не нужен; требуется C++ compiler, `EQ3_TEST_CXX` позволяет задать его явно. Эти команды не запускают Go/AVR/hardware. AVR compile требует отдельно подготовленный Arduino CLI/core и FQBN `arduino:avr:mega:cpu=atmega2560`; private toolchain paths не являются частью repository snapshot.

Это не выполненная сейчас сборка и не flash-команда. Текущий unresolved WASD failure и firmware gate должны быть отдельно закрыты до подготовки нового release. Плата через FTDI прошла только signature/bootloader check; На этапе очистки ARM/motion/прошивка не выполнялись. Совместимость Uno profiles остаётся в протоколе, старые Uno upload/probe команды доступны только в FIRST history.

Локальная AVR simulation (не hardware), dependencies: g++, libsimavr-dev, libelf-dev:

```sh
firmware/tests/avr/run-mega.sh artifacts/2026-12-03-mega-cleanup/candidate/EQ3Controller-1.2.1-MEGA2560-wip.elf /tmp/eq3-mega-sim
```

Сохранённый ELF — WIP/NOT VALIDATED; запуск harness сам по себе не закрывает gate. Параметры: local ELF, output prefix, optional case. Сопоставлять firmware/harness/source hashes; observed timing/stack не являются WCET/physical proof. [Последняя native проверка](../artifacts/2026-12-03-mega-cleanup/verification.md).
