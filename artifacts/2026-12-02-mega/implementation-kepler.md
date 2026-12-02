# Mega2560: firmware/HAL и синтетическая проверка

Кеплер,02.12.2026. **SOURCE FROZEN, native и actual Mega ELF:20/20 PASS.** Target подтверждён оператором: Mega2560R3/ATmega2560,16MHz. Все действия локальные; SSH/реальные устройства/Serial/reset/upload/flash/камера/движение не выполнялись.

## Перенос

Контракт: [decisions.md](decisions.md), [Mega profile в PROTOCOL](../../firmware/docs/PROTOCOL.md). Firmware1.2.0/proto1, точная INFO identity `board=MEGA2560`. BOOT/HELLO сохраняют прежнюю форму с fw1.2.0, board передаётся только INFO. CAPS и исполнительная семантика1.1 не изменены. Serial profiles/simulator — отдельная область Кассини, их aggregate tests публикуются независимо.

Внешние номера контактов сохранены:

| Канал | Arduino STEP/DIR/EN либо IN1..4 | MCU bits |
|---|---|---|
| RA |D8/D9/D10 |PH5/PH6/PB4 |
| DEC |D11/D12/D13 |PB5/PB6/PB7 |
| FOCUS |D2/D3/D4/D7 |PE4/PE5/PG5/PH4 |

Новый [BoardIO.h](../../firmware/EQ3Controller/BoardIO.h) отделяет физическую запись от логических generator/wire bits. Маски: B0xf0/H0x70/E0x30/G0x20. Другие биты, UART0 D0/D1, D5/D6 и аналоговые A0–A5 не затрагиваются. Безопасные latch values выставляются перед DDR. Enable port записывается первым, чтобы аварийное отключение RA не следовало за отдельно расположенным STEP. Общий emergency helper применяется в Timer1-overrun и USART RX-error paths; все coil bits снимаются, оба EN становятся HIGH.

FOCUS-фазы занимают три MCU порта: записи последовательные, whole-coil atomic write не заявляется. Их промежуточные электрические состояния аппаратно не измерялись. Логическое поле SYSTEM outputs остаётся шестибитным (36disabled), не raw PORTB Mega. Существующее логическое phase encoding сохранено.

UART0 handler выбирается как USART0_RX_vect; Timer1 CTC128мкс/делитель8 сохранён, Timer0 не изменён. Board/clock guards разрешают только подтверждённый ATmega2560/16MHz и сохранённую ветку ATmega328P/16MHz с прежней identity1.1.0/UNO; неизвестные AVR и иной clock отвергаются. Mega1280 не реализован. Блокировки, phase counting, ramp, FOCUS hold/readiness/reference/maxfinite20, STOP domains, heartbeat и cache policy не перерабатывались.

## Точный candidate и baseline

[Manifest](raw/firmware-release-manifest.json) связывает sources/tests/protocol с exact CLI command и бинарниками:

| Artifact | SHA256 |
|---|---|
| `firmware/.build/mega-uno-labels/EQ3Controller.ino.elf` |`8820579e86ff5789e1403d28153ef6f92005460ad93fb1fb8b0120854df6170d` |
| `firmware/.build/mega-uno-labels/EQ3Controller.ino.hex` |`fa89d27ff6c16bb576f3646b11fa6350b3cbef0f6538f60fc2b25f81d620c7ec` |

Имя build directory означает Mega с прежними Uno Arduino labels, не сборку для Uno. FQBN `arduino:avr:mega:cpu=atmega2560`; CLI1.6.0/core1.8.8/avr-g++7.3.0. [Final compile](raw/firmware-compile.log) повторён без изменения ELF SHA. Единственные warnings — прежние unused tag Arduino core new.cpp.

Uno FOCUS1.1 ELF71eb9df9…f79d/HEX0943692a…9db8 не перезаписывались, exact SHA повторно проверены manifest. Дополнительные immutable copies: [ELF](raw/uno-focus-1.1.0.elf), [HEX](raw/uno-focus-1.1.0.hex); исходный снимок [tar.gz](raw/uno-focus-source-baseline.tar.gz) и [hashes](raw/uno-focus-source-baseline-sha256.json). Исторические FOCUS artifacts не изменены.

## Native и guards

Точные выполненные compile/run commands: [native checks](raw/firmware-native-checks.json).

ASan/UBSan PASS: [полный RA/DEC suite](raw/firmware-native-native.log), [FOCUS suite](raw/firmware-native-focus.log), [exhaustive Mega mapping](raw/firmware-native-mega_board.log). Последний проверил64 логических mount patterns×9 coil patterns×256 исходных unrelated latch patterns, сверяя назначение физических D8..D13/D2/D3/D4/D7 и сохранение остальных bits.

[Preprocessor guards](raw/firmware-board-guards.json): Mega16MHz разрешён, неизвестный AVR/8MHz отвергнуты. [Symbol audit](raw/firmware-symbol-audit.json): malloc/calloc/realloc/operator new/analogRead/Wire отсутствуют. Makefile дополнен board regression; [run-mega.sh](../../firmware/tests/avr/run-mega.sh) запускает только local ELF simulation.

## Actual Mega ELF / simavr

[Full20-case log](raw/firmware-avr-instruction.log), [summary/per-case metrics](raw/firmware-avr-release-summary.json), [harness](../../firmware/tests/avr/mega_acceptance.cpp). Это новый actual ATmega2560 model, не Uno ELF/model с большим memory limit:

- Проверены ELF AVR6 architecture, model address_size3 (трёхбайтовый return PC), SRAM_START512/RAMEND8703/Flash end262143; SRAM geometry взята из MCU. Timer1 IRQ17/UART0 RX25 сверены с AVR headers и действующей моделью. Векторы actual ELF также видны в [objdump](raw/firmware-avr-objdump.txt).
- `run_cycle_limit=1`: SP/PC наблюдаются на instruction boundaries. GPIO hooks соответствуют реальным H/B/E/G и внешним Arduino labels. Stable FOCUS phases считываются после полного Timer1/UART0 ISR update; отдельные PORT writes сохраняются в raw-ports.csv, не подменяются «одновременным» переключением.
-18 исходных regression cases плюс Mega preservation и timing-fault: трёхканальные finite, RA tracking+DEC manual+оба guide+FOCUS, exact adjacent phases, reversal, hold/readiness/auto-off/ref/maxfinite, numeric fields, STOP/ESTOP/link loss/reset, UART errors, cache/session, short PULSE и loaded Serial. Сохранены raw phase/STEP/IRQ/SP/UART traces для каждого case.
- Preservation case инжектирует sentinel bits в unrelated PORT/DDR только в эмуляторе и проверяет их сохранность при движении/ESTOP/RX fault. TIMING case поднимает настоящий model Timer1 compare interrupt строго перед уникальной compiled SBIS TIFR1,OCF1A instruction; проверены latched TIMING и LOW всех coil outputs. Это fault-path injection, не измерение естественного overrun.

| Результат covered traces | Значение |
|---|---:|
| Flash/application maximum |30848/253952байт |
| Static SRAM/total |1260/8192байт |
| SRAM до учёта стека |6932байта |
| Максимальный observed stack |421байт |
| Минимальный observed stack-to-static gap |6510байт |
| Максимальный Timer1 ISR, включая injected fault path |1477/2048cycles =92.3125мкс |
| Максимальный pending-to-IRQ entry |872cycles =54.5мкс |
| Максимальный STATUS response от LF injection |406.613мс |
| RA/DEC HIGH envelope |198.625..303.625мкс |
| STOP entry действительно при HIGH |подтверждено PC hook; HIGH243.188мкс сохранён |

Более крупная память увеличила запас; CPU остаётся16MHz. Дополнительные GPIO port writes/трёхбайтовые call/interrupt frames требуют собственного timing budget. Current traces проходят128мкс slot и host500мс reply budget; это не formal all-path WCET/stack bound и не физическая гарантия jitter/электрических уровней. Максимумы независимых путей не суммируются в новую гарантию.

Сохраняется известный one-shot simavr1.6 UDRE bootstrap до первого UDR access, далее UART работает естественно. Production firmware такого патча не содержит; bootloader не исполняется в harness.

## Сохранённые промежуточные попытки

Первый [20-case draft](raw/firmware-avr-draft-all.log) имел18PASS/2FAIL: старый empirical STOP-LF offset не попадал в HIGH, а первый synthetic TIMING flag injection не доходил до нужного model check. [Повторная fault attempt](raw/firmware-avr-fault-inject2.log) показала ту же fixture проблему. [PC debug](raw/firmware-avr-fault-debug.log) вместе с objdump установил, что sampled PC уже прошёл pending check. Fixture исправлен на instruction-boundary stepping и vector raise перед compiled check; [focused proof](raw/firmware-avr-pc-fault.log) PASS. STOP offset уточнён без ослабления PC-HIGH/pulse-width criterion. Затем выполнен полный current20/20 PASS; failed attempts не удалялись и не выдаются за PASS.

## Граница готовности

Firmware source/candidate заморожены для общего review и согласованной сборки ПО. Новые hardware by-id/VID:PID/serial неизвестны. Разводка Mega, USB/DTR bootloader, реальные STEP/coils, направление, нагрузка и механика не проверены. Этот этап не разрешает подключение/прошивку/движение; для hardware требуется новое явное указание оператора.
