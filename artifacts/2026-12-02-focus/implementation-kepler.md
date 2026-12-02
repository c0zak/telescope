# FOCUS firmware и Serial — реализация и локальная проверка

Owner: Кеплер. **SOURCE FROZEN; firmware/native/AVR и scoped Serial PASS**,02.12.2026. Только SYNTHETIC: SSH, реальные TTY/USB/reset/upload, камера и физическое движение не выполнялись. Этот отчёт не разрешает аппаратное испытание.

## Реализованный контракт

Канон: [decisions.md](decisions.md), включая implementation decisions v2. Точный wire: [PROTOCOL.md](../../firmware/docs/PROTOCOL.md), раздел additive FOCUS. Firmware1.1.0/proto1; обновлённый Serial host явно поддерживает1.0.0/focus0 и1.1.0/focus1, без ослабления BOOT→HELLO→INFO identity guard. Старые host binaries с новой firmware не поддерживаются.

FOCUS — отдельная компактная структура и phase engine, без PULSE-полей RA/DEC. IN1..4=D2/D3/D4/D7; маскированный PORTD сохраняет D0/D1/D5/D6, PORTC не конфигурируется. Timer1 остаётся128мкс, Timer0 не изменён. В ISR нет Serial/parser/allocation/64-bit division; счётчик меняется только при соседнем переходе применяемой электрической фазы. Восстановление последней фазы не считается полушагом. Отдельная Atomic view сохраняет signed64 counters.

Defaults: max200полушагов/с, acceleration200полушагов/с²; AUTO_OFF500мс, readiness20мс, maximum finite displacement20полушагов. Normal100/fine20 — настройки клиента, не две особые скорости MCU. Все числа предварительные, не физические измерения двигателя. RA/DEC planner не заменён; FOCUS использует отдельный неблокирующий ramp, торможение через ноль перед реверсом, finite completion по фактическим phase transitions. После DONE новых полушагов нет.

`enabled` отделён от `energized`. ENABLE предоставляет разрешение, не включает обмотки. Только новая принятая ненулевая motion восстанавливает фазу, отменяет старый idle timer и ждёт readiness; rejected/duplicate/query/нулевой MOVE/RATE0 в idle/ZERO/reference/config не создают энергию. Штатные STOP немедленно прекращают transitions, coils следуют AUTO_OFF/HOLD. DISABLE/DISARM/ESTOP/любой fault/link loss принудительно дают LOW. UART-error и timing-overrun GPIO paths также снимают FOCUS outputs.

MOVE_TO требует explicit idle ZERO/position-set; `REFERENCE FOCUS CLEAR` явно сбрасывает reference после известного оператору механического изменения. Reset/link loss сбрасывают reference. Обычный auto-off сохраняет counter/reference, но не гарантирует механическую позицию. Home/энкодеров/миллиметров нет. Maximum finite20 проверяется как displacement для MOVE и MOVE_TO;100 требует явного повышения подтверждённого bound.

STOP MOUNT воздействует только на RA/DEC; STOP FOCUS — только FOCUS; STOP ALL включает три канала. Cache4 сохраняет три одновременно активных asynchronous операции плюс transport/query slot; очередь будущих движений не добавлена. Проверена комбинация RA tracking + DEC manual + оба guide PULSE + finite FOCUS.

FOCUS STATUS исключает ненужные corr/pulse_ms, добавляет energized/phase/ref/ready; hold/off/settle/max_move читаются отдельным CONFIG GET FOCUS, сохраняя256-байтный MCU TX frame вместе с ACK. Host переносит config provenance между STATUS snapshots, не выдумывает low/high limits; новая session очищает старый axis snapshot. PING имеет приоритет перед обычными запросами; polling cycle расширен до трёх осей. FOCUS запрещён на старом profile, включая противоречащую CAPS unsolicited telemetry.

## Точный AVR candidate

[Manifest](raw/firmware-serial-release-manifest.json) связывает hash всех firmware/Serial sources, tests и protocol с ELF/HEX и exact compile command:

| Artifact | SHA256 |
|---|---|
| `firmware/.build/focus-uno/EQ3Controller.ino.elf` | `71eb9df9c958c6437d67a237bd71f2870416734c85aa302b11b06cd82d52f79d` |
| `firmware/.build/focus-uno/EQ3Controller.ino.hex` | `0943692afb5dbb366627d00320991ca292b7d735231684174d1acebe7da09db8` |

[Arduino compile](raw/firmware-compile.log): Flash30484/32256байт (1772байта остаток), static SRAM1260/2048байт (788байт до учёта стека). Ранний draft до переноса foreground token comparisons в PROGMEM занимал30262Flash/1448SRAM; перенос изменяет parser timing, сохраняя wire/RADEC semantics. Final compile30484/1260 привязан к current ELF. [Symbol audit](raw/firmware-symbol-audit.json): malloc/calloc/realloc/operator new/analogRead/Wire не найдены.

Старый1.0 release ELF/HEX в `firmware/.build/uno` не перезаписывались; manifest отдельно подтвердил прежний ELF SHA. Source baseline: [tar.gz](raw/firmware-serial-baseline.tar.gz) и [SHA256](raw/firmware-serial-baseline-sha256.json). Исторические binaries/raw/hardware evidence предыдущих этапов не изменялись.

## Native и Serial

- Старый полный native suite: phase/ramp/STEP timing, wrap, bounds/overflow, STOP/faults, dedup/session, short PULSE,200000FSM/tick sequences, многомиллионные реальные simulated rising edges — PASS. [ASan/UBSan log](raw/firmware-native-sanitize.log), [команды](raw/firmware-native-checks.json).
- Новый FOCUS native suite: adjacent phase masks/counts, restore readiness, exact20/+reverse10,500ms auto-off/HOLD, reference/maxfinite/overflow/wrap, mount+guide concurrency, duplicate не energize, немедленный STOP FOCUS при занятом TX, longest valid numeric frame и100000FSM/tick steps — PASS под ASan/UBSan. [Log](raw/firmware-focus-sanitize.log), source `firmware/tests/focus.cpp`. Native pulse/phase counts получены из переходов, не назначены виртуально.
- Final scoped Serial:22 unit/PTY cases плюс seed corpus, race detector PASS5.782с. [Final race](raw/serial-final-race.log). Существующие partial-write/unknown-boundary/negative-read/caller-cancel/oldG-X guard regressions сохранены.
- Scoped vet PASS до последнего маленького profile-consistency guard; окончательный module vet выполняет общий tester на frozen source. [Scoped vet](raw/serial-vet.log).
- Genuine bounded parser fuzz3с/2workers:206001inputs PASS. [Fuzz](raw/serial-fuzz.log). Первоначальный ошибочный selector не нашёл fuzz function; его no-fuzz output сохранён отдельно, не считается fuzz evidence. [Checks](raw/serial-checks.json).

`NewSimulator()` — новый1.1 synthetic wire controller; `NewLegacySimulator()` — supported1.0/focus0. Оба без TTY fallback, публикуют simulated=true. Модель воспроизводит protocol/lifecycle/hold/readiness/reference/finite semantics, но не физику двигателя и не AVR-cycle timing; их доказательства отделены ниже.

## Actual ELF в simavr

[Summary](raw/firmware-avr-release-summary.json), [полный log](raw/firmware-avr-release.log): **18/18 PASS** на указанном ELF. Четыре новых FOCUS scenarios: phase GPIO concurrent(+20/−10), triple finite RA120/DEC−80/FOCUS20 under Serial, HOLD/reference/bound/ESTOP/link loss, максимальные signed64/uint32 STATUS/config fields и reserved DDR. Плюс14 исходных RA/DEC regressions, включая short guide pulses, session/dedup, pulse-high STOP, UART errors, reset, loaded finite/rate timing. Каждый case сохраняет PORTB edges, FOCUS PORTD phase masks, ISR cycles, UART TX/RX и sampled SP в raw/firmware-avr-release-*.

| Измеренная величина, covered traces | Результат |
|---|---:|
| Максимальная длительность Timer1 ISR |1208/2048cycles =75.5мкс |
| Максимальное наблюдавшееся ожидание входа Timer1 IRQ |886cycles =55.375мкс |
| Максимальный наблюдавшийся stack |413байт |
| Минимальный observed stack-to-static gap |374байта |
| Максимальный STATUS response после LF injection |340.552мс |
| RA/DEC HIGH envelope |200.75..302.062мкс |
| RA/DEC observed plateau в max-rate UART stress |624.851/312.5Гц |
| STOP с доказанным входом функции при HIGH |HIGH250.062мкс сохранён |

Максимумы разных путей не суммируются в формальную WCET. Нет заявления о гарантированном запасе во всех состояниях или физическом джиттере. Host reply budget500мс/default watchdog1000мс оставлены; current traces уложились, однако это не универсальный response deadline.

Используется ранее документированный simavr1.6 one-shot UDRE bootstrap до первого UDR access, затем естественная UART-модель; патч отсутствует в production firmware. Bootloader эмулятор не исполняет.

Первый полный17-case прогон имел16PASS/1FAIL: прежнее эмпирическое выравнивание LF больше не попадало входом Motion::stop в HIGH после изменения foreground parser. Сохранены [initial log](raw/firmware-avr-final.log) и промежуточный [alignment attempt](raw/firmware-avr-stop-fixed.log). Критерий не ослаблялся: уточнён только synthetic LF offset; PC hook в final harness доказал фактический stop entry при HIGH и полный pulse. Отдельный [aligned proof](raw/firmware-avr-stop-aligned.log), затем полный18/18 на final harness.

## Граница готовности

Исходники и firmware/Serial candidate заморожены для общего review и согласованной сборки остальных компонентов. Аппаратный rollout запрещён текущим указанием пользователя. Направление/момент/редуктор/люфт/шаги на мм/45мм ход/силовое питание и реальные outputs не проверялись. Первое физическое испытание — только после нового явного GO, с короткими10–20полушаговыми движениями по отдельному runbook.
