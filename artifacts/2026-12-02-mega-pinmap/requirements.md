# Mega pinmap: критерии

Источник: [decisions.md](decisions.md). Новая таблица пользователя — нормативная; все current outcomes PENDING до actual 1.2.1 evidence.

| ID | Контракт | Подтверждение |
|---|---|---|
| P01 | RA D22/23/24=PA0/1/2, DEC D25/26/27=PA3/4/5 | Source/core mapping + actual current ELF GPIO SIM |
| P02 | FOCUS IN1..4 D37/36/35/34=PC0/1/2/3 | Phase/restore/count/stop tests |
| P03 | D13 и UART0 D0/D1 не motor outputs; D5/D6/A0–A5 свободны | Masked DDR/PORT audit + SIM traces |
| P04 | Firmware 1.2.1/proto1/INFO MEGA2560; closed Uno 1.0/1.1+Mega 1.2.1 | Serial profile/negative tests |
| P05 | Old Mega 1.2.0 rejected до PING, no hardware baseline reuse | Unknown/old electrical-profile guards |
| P06 | Logical outputs/leases/reference/units/stops/Timer1 contracts не изменены | Firmware + Go regressions |
| P07 | Host1.2.1/WASD 0.2.2 metadata и exact binaries/CLI | Frozen source/build/ELF audit |
| P08 | New current ELF Flash/SRAM/observed stack/ISR/UART metrics, не copy1.2.0 | Current AVR SIM/resource manifest |
| P09 | Baseline old Mega/FOCUS raw immutable; без SSH/device/upload/hardware | Source/evidence consistency, deployment NOT PERFORMED |
| P10 | D42/PL7 independent HIGH: latch до DDR, неизменен ARM/DISARM/ESTOP/fault/STOP, noAPI; D28 свободен | Init-order/runtime preservation current native/AVR SIM, reset/bootloader предел отдельно |

Source pin mapping и emulator GPIO не являются проверкой физических проводов. Нового actual Mega USB path нет; не подставлять Uno address. Scope только port mapping/profile patch, без новых функций UI/API/планировщика.
