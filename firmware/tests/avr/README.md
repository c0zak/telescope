# Mega pinmap: локальная AVR simulation

Текущий harness — `mega_pinmap_acceptance.cpp`, runner — `run-mega.sh`. Исполняется local ATmega2560 ELF через libsimavr, без реального Arduino/Serial/SSH. Зависимости: g++, libsimavr-dev, libelf-dev.

```sh
firmware/tests/avr/run-mega.sh artifacts/2026-12-03-mega-cleanup/candidate/EQ3Controller-1.2.1-MEGA2560-wip.elf /tmp/eq3-mega-sim
```

Параметры: local `.elf`, output prefix, optional case. Runner компилирует harness и записывает raw metrics/UART/GPIO. Сохранённый candidate — **WIP / NOT VALIDATED**; текущая source/harness/ELF binding и полный gate не считаются закрытыми только от запуска команды. [STATE](../../../artifacts/2026-12-03-mega-cleanup/STATE.md), [descriptor/SHA](../../../artifacts/2026-12-03-mega-cleanup/candidate/candidate.json).

Harness использует Mega geometry и текущие A/C motor mapping плюс D42/PL7 early HIGH. Raw per-port writes отличаются от stable phase accounting; observed ISR/stack/timing — не WCET/formal stack bound и не электрическая/механическая проверка. Bootloader и настоящие провода этим runner не проверяются.

Прежние Uno run.sh/калибровочные и old Mega harness proofs сохранены в [FIRST history](../../../artifacts/2026-12-03-mega-cleanup/history.md), не являются текущей инструкцией запуска. Новый D45/D2 hardware STEP/PWM/NTC plan ещё не реализован.
