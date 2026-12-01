# EQ3Controller v1 — независимое ревью до загрузки

Вера Рубин, 02.12.2026. Статус: **PASS — code/SIM gate закрыт; фактическая application WRITE+VERIFY и stationary NO ARM проверка подтверждены deployment raw.** Физическое движение и электрические уровни не измерялись.

Прочитаны AGENTS.md, актуальный FIRMWARE.md (FULLFIRMWARE.md отсутствует), decisions/acceptance, Motion/SerialProtocol/sketch/config/board code, PROTOCOL/ARCHITECTURE, query-only firmware-probe и доступные build/SIM артефакты. Reviewer не выполняет SSH, Serial, установку пакетов, flash или физические испытания; изменяет только этот отчёт.

## Находки до допуска

### F1 — critical: нулевое конечное перемещение запускает движение

Первоначальный `Motion::move` при `target == position` выставлял Done/Idle, но безусловно оставлял `base = +speed`. Последующий `control()` рассчитывал положительный wanted даже для Idle, записывал increment, а `tickAxis` генерировал STEP вне конечного MOVE. Триггер: ARM + ENABLE + MOVE RA 0 speed либо MOVE_TO текущей позиции. Хост получал DONE до непредвиденного непрерывного движения. Передано Кеплеру/координатору немедленно; требуется zero-base/idle guard и regression с продвижением времени и нулём фактических rising edges.

### F2 — stale operation ID после смены сессии

Первоначальный hello/disarm сохранял axis moveId/pulseId/results. Protocol::sync связывал новый Record с любой осью только по request ID. Переиспользование ID в новой сессии могло пометить новую текущую операцию DONE/CANCELLED по старому результату другой оси/типа, пока движение продолжалось. Передано владельцу. Кеплер сообщил исправление: сброс axis ledger после фиксации старых отменённых ответов и cross-session regression; окончательный код/проверки ещё сверяются.

### F3 — нормальный запрос конфликтует с асинхронным TX

Первоначальная `line()` считала любой txReady нарушением admission window и аварийно отключала motion. Но optional telemetry или асинхронный DONE/CANCELLED могут передаваться, когда хост законно присылает следующий запрос после ACK RUNNING/предыдущего terminal. Таким образом нормальный stop-and-wait host мог получить TX_OVERFLOW fault без настоящего pipeline violation. Особенно явно это при TELEMETRY250 + обычных PING. Требуется bounded транспортная обработка без вытеснения critical сообщений и regression с частично переданными optional/terminal frames. Передано Кеплеру и координатору.

### Дополнительный риск — ramp при опоздании foreground planner

Первоначальный control обновлял lastPlan текущим временем, но величину acceleration step считал по постоянным PlanTicks, теряя фактическое прошедшее время. При Serial formatting/parser нагрузке замедление могло стать меньше использованного braking envelope, приводя к жёсткому последнему STEP-stop. Передано владельцу для bounded elapsed-time update/проверки finite braking под реальной AVR Serial нагрузкой. Этот риск не выдаётся за измеренное физическое поведение.

## Проверенное по оставшемуся коду

- Распиновка Uno PORTB0..5=D8..13, ENABLE LOW, latch до DDR, Timer1 OC disconnected, PORTC/A0..5 не настраивается. Initial ARM false/enabled false, дополнительные каналы отсутствуют/CAPSfalse, EEPROM не используется. D13 по явному решению пользователя не блокирует v1 и не требует аппаратной переделки.
- STOP сохраняет удержание и завершает уже HIGH импульс; DISARM/fault/ESTOP/link loss отменяют операции, снимают ARM и disable драйверы. LINK_LOST требует новую session, CLEAR и отдельный ARM; healthy-session ESTOP не требует лишней смены session. Позиции условные signed64 emitted-STEP counters, обязательного Home/encoder gate нет.
- DDS increment abs(mHz)*128 modulo1e9 bounded hardware ceiling; signed64 position guards проверяются перед rising edge. Относительные targets и remaining distance используют безопасные overflow guards/unsigned differences; sqrt braking вычисляется в foreground. ISR не парсит/форматирует Serial и не выполняет64-bit division.
- Atomic sections защищают многобайтные shared fields/snapshots. UART RX ring64 фиксирован, DOR/FE/UPE/full ring fail closed; main RX8/TX16 budgets, protocol RX96/TX256/cache4. Нет String/malloc/readString/delay. TX foreground formatter с фиксированными buffers; отсутствие блокирующего TX не заменяет проверку F3.
- Pulse deadline вычисляется на MCU и ISR возвращает актуальную base; heartbeat/foreground deadlines используют wrap-safe signed difference при коротких bounded интервалах. Finite target считается по rising edges; independent axes не делят один global operation slot. Выбор128us/256us импульсов описан честно; не требовать провалившийся32us вариант.
- Запросы со строгими числами/числом аргументов, unknown channels не получают фиктивный успех; active cache records не вытесняются, high-watermark запрещает повторное движение после eviction. Fault/backpressure policies должны быть окончательно сверены после F3.

## Query-only host probe

CLI требует одновременно явный `--port` и `--confirmed-flash` до open; подтверждение означает успешные uploader WRITE+VERIFY. Probe не autodetect-ит порт и не имеет arbitrary command/ARM/MOVE/CONFIG интерфейса. Boot wait receive-only. До валидных HELLO и INFO exact identity запрещён PING (буква G опасна для старого диагностического скетча); HELLO/INFO не содержат G/X. Session nonce random nonzero, IDs bounded/монотонны; ACK+terminal/session/id/identity/capability/status checks строгие, malformed/missing/duplicate fields не превращаются в defaults.

TTY1152008N1/nonblocking/deadlines/TIOCEXCL/restore-on-close просмотрены; наличие TIOCEXCL не доказывает отсутствие ранее открытого владельца — uploader должен сверить это отдельно. Transcript bounded256KiB/2048events, lines255, запросы≤512; нет retry движения или восстановления после BOOT. STATUS проверяет disarmed/disabled/STEP-low и стабильные нулевые условные позиции; это commanded state, не осциллограмма. Probe исходники не заменяют фактический stationary smoke.

## Свидетельства и границы

Первые32us ELF превышали AVR IRQ budget и не допущены к flash; рассматривается128us/2048cycles profile. Доступный промежуточный Uno build SRAM1298/2048 оставляет750 bytes до стека, это **не физический измеренный запас**. Финальный Flash/hash/stack/ISR worst paths, native+sanitizer, AVR dual/Serial/watchdog/wrap и parser overload результаты будут добавлены после исправлений. UART simavr runs с одноразовым emulator-only UDRE bootstrap должны быть так и обозначены; это не physical UART/bootloader test.

## Повторное ревью исправлений

Финальный кандидат Кеплера: ELF SHA256 `6e487f9e0635ff82d0f008d056689d897e7febeaa4d761ad733f1eeb28765ae9`, application HEX SHA256 `73366db8d1416cf834beab710b5c3284f0db5d0764eb6fbab2c3f9d9f67ffe64`. Исходники и тесты этого кандидата повторно прочитаны.

- **F1 source CLOSED:** zero-distance — отдельная true-NOP ветка с Done ledger, без установки base/mode/increment. Дополнительные planner Idle wanted0 и ISR Idle/fault/enabled guards не позволяют создавать rising edges в неподвижном/аварийном состоянии. Regression продвигает100000ticks (12.8s) на обеих осях для relative0 и MOVE_TO текущей позиции: ожидает0edges и сохранённый hold; не ограничивается немедленным Done.
- **F2 source CLOSED:** fresh HELLO фиксирует старые активные Record как Cancelled, выдаёт unreported старые terminal под прежней session, затем сбрасывает cache и per-axis move/pulse IDs/results. Условные позиции сохраняются. Mirror regressions проверяют old DEC MOVE→new RA PULSE и old RA PULSE→new DEC MOVE с переиспользованным id7, ненулевыми сохранёнными positions и отсутствием ложных terminal новой операции.
- **F3 source CLOSED:** один unadmitted complete line удерживается в уже существующем RX96, пока заканчивается async frame; следующий RX сверх этого bounded window fail closed. Pending line рассматривается до новых async frames, без ожидания завершения занятой оси; conflict проверяется в момент admission, transport buffering прямо описан в protocol. STOP/DISARM/ESTOP с допустимой live session и fresh ID применяют safety сразу после полной строки, без повторного воздействия при позднем dispatch. Exact word/argument guards и id/high-water проверены. Regressions охватывают partial telemetry/PING, DONE/PING, immediate STOP с лишними допустимыми пробелами и сохранение hold.
- **Ramp risk source CLOSED:** planner один раз интегрирует фактический elapsed, capped100ms, без catch-up loop. Fast32-bit path имеет multiplication guard; fallback64-bit divide расположен в interruptible foreground. Focused regression пропускает200ticks (25.6ms) между control: ожидает6400mHz, затем12800mHz при250000mHz/s; скорость не рассчитывается как один8-tick interval.
- Дополнены200000 randomFSM/tick steps с assert armed/enabled/fault-free/non-Idle на каждом rising edge, worst STATUS при максимальных uint32 IDs/signed64 position/target, large correction и fixed256-byte frame. Это значимые regressions; фактические passed runs должны быть связаны с финальным hash.

По чтению исправленного кода новых обязательных source-исправлений не найдено. Окончательный допуск ожидает native/sanitizer и независимый AVR matrix/stack/timing на указанном ELF. Даже после допуска речь только о write+verify и stationary NO ARM identity/status readback; физическое движение/большие90° прогоны не входят в этот первоначальный smoke.

## Независимая AVR matrix кандидата6e487 и уточнение latency

Лично прочитаны тогдашний build input (теперь заменён release manifest ниже), [первый полный13-case log](raw/validation-avr-final.log), final metrics и [focused finite-stress](raw/validation-avr-finite-stress-focused.log). Reviewer независимо перечитал ELF/application HEX SHA256 и подтвердил указанные выше hashes. Build input содержит source/harness hashes и фиксирует именно6e487, прежний46e9 candidate отделён.

Первый полный прогон дал12/13 PASS и один **FAIL** `finite-stress: no response to STATUS RA` при100ms fixture deadline. Этот исходный FAIL не перезаписан. На том же ELF единственный focused finite-stress с инструментированным500ms measurement window завершился PASS: фактический максимум полного STATUS от LF injection **131925us**, GPIO точно RA120/DEC80, fault NONE,13queries во время finite braking. UART модель не изменялась. Поэтому100ms query-response bound не подтверждён; измеренная задержка должна быть указана честно. Это не ошибка STEP и не основание объявлять ответ мгновенным. Query-only probe150ms применяется к stationary smoke, не обещает такой deadline для движущегося контроллера.

Проверенные SIM значения6e487: max Timer1 ISR **748/2048cycles**, minSP1792/observed stack511bytes/static SRAM1300, observed margin **236bytes** до statics. STOP actual function-entry при RA HIGH проверен по PC (не по позднему ACK): задержка от LF injection1004.75us, остаточный HIGH243.062us. ESTOP disable1190.94us от LF injection; heartbeat100ms disable около101038us от LF injection PING. В stress plateau RA625Hz/DEC312.491Hz; smoke/zero-MOVE имеют0rising edges, session alias/dedup actual AVR PASS. Это ограниченные simulation measurements, не абсолютные physical guarantees или exhaustive stack proof.

Во всех UART cases применяется ровно один simavr1.6 emulator-only UDRE bootstrap до первого UDR; далее logged natural UDRE set/clear подтверждает работу модели без force-ready на каждом байте. Reset case не включает bootloader/physicalUSB.

## Short-PULSE edge case, обнаруженный владельцем до freeze

Кеплер отдельно обнаружил: accepted PULSE1ms может истечь к следующему planner1.024ms, прежде чем correction вообще попадёт в increment. Это потеря всего fractional contribution, отличная от допустимых0целых STEP короткого pulse. Reviewer поддержал same-direction/zero-current immediate admission rate policy без сброса phase, с сохранением ramp/DIR safety для реального sign reversal. До применения/проверки согласованного решения и нового freeze окончательный flash verdict остаётся HOLD.

Исправление повторно прочитано: pulse admission требует actual enabled/settled, иначе возвращает явный NOT_READY; same-direction/zero-current rate и increment применяются атомарно сразу. На expiry ISR сначала сохраняет rate/increment только что прошедшего интервала, восстанавливает актуальную base для будущих интервалов, но интегрирует последний старый интервал, не теряя один tick на каждый короткий pulse. DIR/ENABLE/STEP timing, Idle/fault guards и отсутствие64-bit divide в ISR сохранены. Native regression1000×PULSE DEC−100000 на1ms даёт102edges (tick-quantized integrated phase102.4), сохраняет дробный остаток и проверяет early NOT_READY.

Новый freeze: ELF `300485f350f643270fb61ff584a1006e05605d96aac492846a815da714d0e754`, application HEX `9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506`;22770bytes Flash/1302static SRAM,746raw arithmetic remainder. Minimum heartbeat поднят до500ms по согласованному решению координатора после измеренной длительности131.925ms STATUS; default1000ms и host probe identity не изменены. Старые6e487 metrics не выдаются за результаты нового image. Source blockers для нового300485 не обнаружены; финальный допуск остаётся привязан к его фактическому SIM/native/build proof.


## Финальный release gate:300485 — PASS

Лично прочитаны [release manifest](raw/validation-avr-build-input.json), [полный14-case raw log](raw/validation-avr-release.log), [summary/индивидуальные metrics](raw/validation-avr-release-summary.json), [actual dual-edge IRQ evidence](raw/validation-avr-release-dual-edge-budget.json), short-pulse metrics и UART trace. SHA256 каждого указанного manifest source/harness файла независимо совпал с текущим файлом. Независимый SHA256 текущих build ELF/application HEX и сохранённого [SIM ELF](raw/validation-uno-release.elf) подтвердил:

```text
ELF 300485f350f643270fb61ff584a1006e05605d96aac492846a815da714d0e754
HEX 9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506
Flash 22770 bytes; static SRAM 1302; raw arithmetic remainder 746.
```

Release raw содержит14 отдельных RESULT PASS, SUMMARY cases=14 failures=0, EXIT0: smoke, finite, dual stress, STOP, ESTOP, heartbeat, malformed/negative input, RX error, reset, zero-MOVE, finite braking/Serial stress, worst numeric STATUS, session/dedup и short pulses. Финальный native и ASan/UBSan PASS на этом коде зафиксированы владельцем в [implementation journal](implementation-kepler.md), включая1000 short-pulse/retained-phase regression. Reviewer эти тесты повторно не запускал.

Из текущих raw, без переноса старых результатов:

- Максимальный наблюдаемый Timer1 ISR798/2048cycles (49.875us); две dual-rise ISR по798 и две dual-fall до684 подтверждены связью GPIO/IRQ cycles. Максимальное наблюдаемое ожидание входа836cycles. Это покрытие конкретных путей, не all-path WCET.
- HIGH214..274.438us; номинальный256us не выдан за точную физическую ширину. STOP принят при actual function entry RA HIGH=1, LF→entry997.5us; уже начатый HIGH243.125us завершён. ESTOP снимает ENABLE обеих осей через1152.38us от LF. Heartbeat500ms снимает обе ENABLE через501082us от PING LF; значение100ms отвергается RANGE.
- Zero-MOVE даёт0rising edges, finite-stress точноRA120/DEC80, session/dedup PASS.100 запросов DEC−100000mHz/1ms дали ровно10actual GPIO edges и условную позицию−10; early readiness/phase policies не подменены округлением каждого pulse до целого шага.
- Наиболее долгий наблюдаемый полный STATUS при finite braking173524us.500ms observation window — бюджет испытания, не универсальная гарантированная задержка. Stationary host-probe deadline150ms не обещает такую задержку при движении.
- Минимальный sampled SP1793, conservative observed stack510bytes, gap235bytes до statics. Это instruction-sampled simulation evidence, не physical watermark/canary и не формальная верхняя граница стека.

Во всех UART cases ровно один явно раскрытый emulator-only UDRE bootstrap, далее естественные UDRE set/clear; UART byte-model caveat сохранён в summary. Bootloader, физические STEP/EN уровни, actual serial timing, драйверы и моторы этим SIM не проверены. Hardware MCU watchdog не включён; heartbeat/foreground fault — программные механизмы. Старый6e487 FAIL100ms и его focused measurement сохранены отдельно, не исправлены задним числом.

**Обязательных source/security/requirement blockers не осталось для указанного stationary gate.** Перед реальным probe uploader обязан завершить application-only WRITE+VERIFY именно указанного HEX, проверить отсутствие чужого serial owner и сохранить deployment evidence. До валидных HELLO+INFO query-only probe не шлёт PING/G/X. Ни ARM, ни ENABLE/MOVE/PULSE/RATE, ни90° прогоны не входят в этот первоначальный stationary smoke. Подтверждение фактической загрузки/identity читать в отдельном deployment/probe отчёте после выполнения; данный review этого события не утверждает.


## Завершённая загрузка и stationary hardware evidence — PASS

После выполнения владельцем deployment лично прочитаны [AVRDUDE raw stderr](raw/deployment-upload.stderr), [команда flash-only upload](raw/deployment-phase2-command-04.txt), [полный probe JSONL](raw/deployment-probe.jsonl), phase1/phase2 summary и финальные fuser/lsof/journal raw. Reviewer новых SSH/serial/тестовых действий не выполнял; локально только разобрал и сверил сохранённые данные.

Независимый локальный SHA256 двух32768-byte Flash backups совпал: `524ddb00b729cb069d89f0a8485d17ffa7fdc1fa1e102cbf1eb49268eed08dbd`. Phase1 evidence фиксирует сохранение обеих локальных копий до записи; application-only rollback SHA256 `5d8b3f3270661567bea174330a25c22fe9b5bdfd78129de49d8a063116141f1b`, адреса0..0x7dff. Сравнение502известных bootloader bytes с reference — информационное свидетельство; EEPROM не читалась, её сохранение не выдаётся за независимо проверенный readback.

Текущий deployment HEX независимо совпал с `9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506`. AVRDUDE raw подтверждает подпись1E950F, запись22770bytes0..0x58f1 и **22770bytes verified**, returncode0; verified timestamp02.12.2026 00:33:07+03. Команда содержит application flash write/`-D`, без chip erase, отключения verification и EEPROM/fuse/lock/bootloader write.

Независимый разбор100JSONL records дал32TX/66RX. Команды: HELLO1×1, INFO×1, PING×13, CAPS×1, STATUS×6, STATUS RA×5, STATUS DEC×5. Точный allowlist подтверждён: ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO не передавались. INFO `proto=1 fw=1.0.0 board=UNO` принят до первого PING. Две BOOT receive-only строки (одна buffered partial, затем полная) были до HELLO; после начала запросов BOOT/reset отсутствуют. Все10axis STATUS имеют en0/IDLE/pos0 и нулевые motion fields, все6SYSTEM — armed0/faultNONE/outputs36. CAPS явно сообщает `hw_wdt=0`, focus/heaters/eeprom0. Probe завершился PASS/exit0 за5.295572s в00:33:12+03.

Это подтверждает **идентичность новой прошивки и неподвижные/disarmed/driver-disabled commanded состояния**. STATUS не является физическим измерением STEP/EN или механики; физический motion smoke не выполнялся. Аппаратный watchdog отсутствует и не приписывается программному heartbeat. Приведённые выше IRQ/stack/latency значения остаются ограниченными SIM measurements.

Финальные fuser/lsof raw пусты (exit1 без owners), probe завершён и FD закрыт. В сохранённом kernel window02.12.2026 00:31:44–00:33:13+03 — `-- No entries --`; вывод не расширяется за пределы этого окна. Итоговый hardware evidence audit — **PASS**, дополнительных обязательных исправлений по этому узкому объёму нет.
