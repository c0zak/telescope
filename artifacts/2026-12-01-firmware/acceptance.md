# Приёмка прошивки EQ3 v1: требования и свидетельства

Создано: 01.12.2026. Финальная сверка: 02.12.2026. Владелец требований: Коперник. Источники: `../../FIRMWARE.md`, `decisions.md`, исторический `../../EQ3_drive_test_protocol_v1.5.md`. Файла `FULLFIRMWARE.md` в рабочем каталоге нет; актуальный документ называется `FIRMWARE.md`.

Этот документ связывает требования с подтверждёнными результатами владельцев кода, тестов, сборки и аппаратной загрузки. Финальный статус: **v1 скомпилирована, программные проверки пройдены, application загружено и верифицировано; stationary query-only smoke пройден. Физические движения новой прошивкой не выполнялись.** PASS относится только к явно указанному уровню свидетельств; физические гарантии из SIM не выводятся.

## Граница версии

В v1 входят рабочие каналы RA/DEC, непрерывные и конечные движения, условный MOVE_TO, изменение скорости, плавные разгон/торможение, временные коррекции, независимость осей, безопасные состояния, Serial-протокол и автоматические проверки. Обязательно различать STOP, снятие удержания, DISARM, ESTOP и потерю связи.

Фокусёр, нагреватели, AUX — архитектурный резерв, не фиктивные работающие устройства. Mount Service, WASD, INDI/PHD2-адаптер, обработка изображения, автофокус, астрономическое GoTo, парковка и EEPROM отложены. Нет обязательного Home, энкодеров, абсолютной привязки или исследования D13 осциллографом: оператор явно исключил эти блокировки v1. Программные счётчики не доказывают реальное положение и отсутствие пропущенных шагов.

## Уровни свидетельств

- `SIM`: автоматическая проверка вычислительной логики/протокола и сформированных фронтов на компьютере. Подмена счётчиков ожидаемыми значениями недопустима.
- `REVIEW`: чтение исходников, контрактов и аппаратной таблицы; не физическое измерение.
- `UNO-BUILD`: реальная сборка FQBN `arduino:avr:uno`, предупреждения, Flash/static SRAM. Нативная сборка не заменяет этот этап.
- `STATIONARY`: после отдельно разрешённой загрузки — ответы реальной Uno без ARM, ENABLE и движущих команд.
- `PHYSICAL`: отдельно согласованные короткие движения с оператором и оптической обратной связью. Автоматически не запускаются.

Прохождение SIM и UNO-BUILD означает готовность соответствующих функций к аппаратной проверке, но не прохождение PHYSICAL. Исторические испытания диагностических скетчей не являются аппаратными испытаниями новой прошивки.

## Матрица требований

| ID | Требование и источник | Проверка / ожидаемый результат | Уровень | Статус / свидетельство |
|---|---|---|---|---|
| R01 | Фиксированная распиновка, полярность и начальные пределы (§3) | RA D8/D9/D10, DEC D11/D12/D13; ENABLE LOW активен; положительный знак DIR HIGH; пределы RA 625 Гц, DEC 312,5 Гц. Повышение только явно, аппаратные VREF/микрошаг не изменяются | REVIEW, SIM | PASS — REVIEW/SIM: K, A, V; 625000/312500 мГц defaults, pinout неизменен |
| R02 | Безопасный старт/reset/открытие Serial (§14) | ARM false; STEP отсутствуют; после программной инициализации ENABLE HIGH; активные операции/коррекции не восстанавливаются | SIM, REVIEW, STATIONARY | PASS — SIM/REVIEW/STATIONARY: V smoke/reset, R, D; только commanded state после application init, без loader waveform guarantee |
| R03 | Явное разрешение исполнительных операций (§9,14) | Команды движения/включения до ARM отклоняются; новая сессия не означает ARM | SIM | PASS — SIM/REVIEW: K, V negative/smoke; на target ARM не отправлялся |
| R04 | Независимые каналы (§5–6) | RA/DEC одновременно работают с различными частотами; изменение/остановка одной оси не сбрасывает фазу другой | SIM | PASS — SIM: K history/independent phases; V finite/stress/stop |
| R05 | Непрерывная знаковая скорость в мГц STEP (§6) | Положительная/отрицательная/нулевая скорость; 139046 означает 139,046 Гц, ноль не генерирует STEP | SIM, REVIEW | PASS — SIM/REVIEW: K fractional/sign/zero; V stress/zero-move; P |
| R06 | Конечное относительное движение и MOVE_TO (§6) | Оба знака, нулевое перемещение, достижение заданной условной позиции; точное количество rising edges, включая ramp; абсолютная привязка/Home не требуются | SIM | PASS — SIM: K exact history edges, V finite/zero-move/finite-stress; условный MOVE_TO без Home gate |
| R07 | Плавные разгон/торможение и live speed change (§6) | Настраиваемое ускорение, bounded скорость, корректное завершение конечного движения; документирована семантика остановки и реверса | SIM, REVIEW | PASS — SIM/REVIEW: K ramp/elapsed regression; V finite-stress; A/P описывают reverse/stop |
| R08 | Дробная частота и сохранение фазы (§6–7) | За длительный интервал отсутствует систематическая ошибка округления; изменения штатной скорости и начало/конец коррекции не сбрасывают дробный остаток | SIM | PASS — native SIM: K fractional phase/wrap/1000 short pulses; V short-pulses на AVR ELF |
| R09 | Временные коррекции (§7) | effective = latest base + correction; окончание по таймеру MCU; после изменения base во время коррекции восстанавливается новая base; RA ±69523 от 139046 не меняет направление | SIM | PASS — SIM/REVIEW: K corrections/latest-base/expiry; V short-pulses; P |
| R10 | Параллельные/повторные коррекции (§7,9) | DEC при base 0 в обоих направлениях; RA/DEC одновременно с разными длительностями; повторная коррекция имеет явную bounded политику, превышение effective rate явно отклоняется/ограничивается | SIM, REVIEW | PASS — SIM/REVIEW: K simultaneous/negative/repeated corrections and bounds; V short-pulses; P BUSY/NOT_READY/reversal caveat |
| R11 | STOP/hold/DISABLE/DISARM различаются (§6,9,14) | STOP оси и STOP MOUNT прекращают соответствующее движение; удержание отдельно от STEP; DISARM снимает разрешение и отключает выходы; нет автоматического рестарта | SIM, REVIEW | PASS — SIM/REVIEW: V stop/estop, K; R; STOP держит ENABLE, DISARM выключает |
| R12 | Watchdog потери связи (§14, decisions) | По timeout: STEP stop, active/correction cancel, все реализованные драйверы disable, fault latch; нужны session restore + explicit CLEAR + новый ARM | SIM | PASS — SIM: V heartbeat, K fault/wrap; fresh session + CLEAR + ARM; физическая потеря связи при движении не испытывалась |
| R13 | ESTOP (§9,14, decisions) | Все реализованные исполнительные выходы выключены, операции отменены, fault latch; CLEAR + новый ARM; при исправной связи не требуется искусственно новая session | SIM | PASS — SIM/REVIEW: V estop, K/R; нет implicit ARM/restart; аппаратный ESTOP при движении не выполнялся |
| R14 | Условные signed64 позиции (§6,14) | Atomic snapshot/update на AVR; позиция меняется по фактическим выданным rising edges; ZERO/переопределение только в допустимом неподвижном состоянии, без encoder/Home gate | REVIEW, SIM | PASS — REVIEW/SIM: R atomic/signed64, K limits, V numeric-status/finite/session-dedup; D stationary pos=0 |
| R15 | Программные лимиты и арифметика (§6,14,16) | Независимые пределы условных координат, скорости/ускорения/длительности; signed64 extrema и промежуточные расчёты не вызывают undefined overflow/обход лимитов | SIM, REVIEW | PASS — SIM/REVIEW: K signed/unsigned extrema/limits, V numeric-status; R |
| R16 | Нет очереди будущих движений (§9, decisions) | Конфликт возвращает BUSY и никогда не запускается позднее; независимая команда другой оси и разрешённые изменения текущей операции работают | SIM | PASS — SIM/REVIEW: K BUSY/noqueue/concurrency; R, P; transport buffering отдельно от очереди движений |
| R17 | Current-session bounded dedup (§9, decisions) | Same ID+body возвращает известный статус/результат без повторного движения; different body ERR; размер/вытеснение/срок гарантии описаны; eviction/reset не обещают exactly-once | SIM, REVIEW | PASS — SIM/REVIEW: K/R, V session-dedup; 4 records + high-watermark STALE, active records не evict |
| R18 | Версионируемый ASCII Serial (§9) | 115200 8N1; LF/CRLF, session, request ID, firmware/protocol versions; heartbeat; INFO/CAPS/STATUS; структурированные ошибки | SIM, STATIONARY, REVIEW | PASS — SIM/REVIEW/STATIONARY: P, V smoke/negative, D exact real identity/queries |
| R19 | Жизненный цикл конечной операции (§7,9) | Идентифицируемые ACK, DONE, CANCELLED либо ERR; отмена и завершение correction видимы хосту; retry известного запроса не повторяет движение | SIM | PASS — SIM/REVIEW: K lifecycle/terminal retries, V finite/estop/session-dedup; P |
| R20 | Bounded RX/TX и повреждённые команды (§9,13) | Unknown/malformed/overflow/too-long line; восстановление на границе строки; фиксированные буферы; bounded обработка; Serial flood не блокирует генератор/STOP | SIM, REVIEW | PASS — SIM/REVIEW: K parser/buffer regressions, V negative/rx-error/stress; R; fixed window1 |
| R21 | Полная и честная телеметрия (§9) | Driver/mode/conditional position/base/correction/effective/target/remaining steps+time/diagnostics/fault; расчётная частота не называется измеренной скоростью | SIM, REVIEW, STATIONARY | PASS — REVIEW/SIM/STATIONARY: P fields/meaning, V numeric-status, D system/axis STATUS; частота и позиция условные |
| R22 | Nonblocking TX overload policy (§9,13) | Частота телеметрии ограничена, необязательный поток не вытесняет critical replies/errors; переполнение явно обработано/диагностируется | SIM, REVIEW | PASS — SIM/REVIEW: K async-TX/pending-line regressions, V finite-stress; R F3 CLOSED; P overload policy |
| R23 | Отсутствующие каналы (§5,10–12) | CAPS показывает FOCUS/HEATER/AUX unavailable; команды UNSUPPORTED/NOT_CONFIGURED; выводы не активируются; нет фиктивного успешного оборудования | SIM, REVIEW, STATIONARY | PASS — REVIEW/SIM/STATIONARY: V negative/smoke, R/P, D CAPS focus=0 heaters=0; hw_wdt=0 |
| R24 | Аппаратные ресурсы (§12) | A0–A5 полностью свободны; Timer0/micros/millis не нарушены; Timer1 не переключает D9/D10 аппаратно; SPI на занятых выводах не активен | REVIEW | PASS — REVIEW: R/A pin and timer audit; no A0–A5/SPI extra activation; D13 research waived by operator |
| R25 | RT ядро (§6,13) | Fixed-point/integer critical path, no heap/String/readString/delay/blocking move waits; no Serial I/O ISR; атомарность многобайтных данных; ограниченные critical sections | REVIEW, SIM | PASS — REVIEW/SIM: R integer/atomic/fixed-buffer audit; K no heap symbols; V compiled ISR/GPIO stress |
| R26 | DRV8825 timing, overload (§6,13) | Численно документированы HIGH/LOW, DIR setup/hold, ENABLE delay; симуляция проверяет интервалы; нет catch-up пачек; lateness/resync/overload диагностируются | SIM, REVIEW | PASS — SIM/REVIEW: P/A driver timing choices, V interval assertions/ISR max798cycles; аппаратные jitter/WCET не измерены |
| R27 | Переполнения времени (§13,16) | micros и millis через wrap, многократные wrap, fractional RA через wrap, коррекции/watchdog/длительности пересекают wrap; допустимый горизонт signed differences документирован | SIM | PASS — native SIM/REVIEW: K multiple clock wraps/fractional/correction/watchdog; P/A bounded wrap-safe uint32 tick clock, Timer0 не изменён |
| R28 | Исторические регрессии (§16) | 166400 RA edges с fractional sidereal period, DEC reverse sequence; RA 2995200 при 1600 мкс и DEC 1497600 при 3200 мкс; совместный wrap; ± возврат counters | SIM | PASS — native SIM: K historical forward+reverse 8985600 emitted edges, return0; fractional166400 and DEC199680/net133120; не физический повтор90° |
| R29 | RAM-only configuration, no EEPROM (§15, decisions) | CONFIG GET/SET разрешённых полей; defaults после reset, без восстановления motion; EEPROM не читается/не пишется | SIM, REVIEW | PASS — REVIEW/SIM: R/K RAM config/reset, P; EEPROM кодом не используется; deployment EEPROM read/write не выполнял |
| R30 | Reset при активных операциях (§14,16) | Модель reset отменяет motion/correction/session/ARM и восстанавливает defaults; WDT MCU описан с учётом loader либо явно обосновано ограничение | SIM, REVIEW | PASS — SIM/REVIEW: V reset, K defaults/session cancellation; аппаратный MCU WDT отложен и CAPS hw_wdt=0, Timer1 link/foreground guards действуют |
| R31 | Реальный Uno build и ресурсы (§13,17) | FQBN arduino:avr:uno; сохранены команда, tool/core/compiler versions, warnings, Flash/static SRAM; отдельно оценён stack margin, static free не объявлен измеренным runtime запасом | UNO-BUILD, REVIEW | PASS — UNO-BUILD/REVIEW: K final22770Flash/1302static SRAM,746raw remainder; V observed SP-gap235bytes без гарантии worst-case stack |
| R32 | Документация и доставка (§17) | Protocol, state machines, resource map, INDI operations mapping, CLI build/upload, примеры safe/motion команд, тесты, numeric RT limits и известные ограничения | REVIEW | PASS — REVIEW: firmware README + P/A + artifacts README/K/V/R/D; INDI mapping концептуальный, драйвер/совместимость PHD2 не испытаны |
| R33 | Post-upload stationary smoke | Фактическая allowlist HELLO/INFO/CAPS/STATUS/PING; fresh HELLO disarms; обе оси disabled/disarmed, positions 0 и стабильны; DISARM отдельно не отправлялся | STATIONARY | PASS — STATIONARY: D write+verify exit0, probe exit0; 32TX/66RX/100JSONL,5.295572s, identity confirmed; no ARM/ENABLE/движущих команд; DISARM не отправлялся |
| R34 | Аппаратные короткие движения (§16) | Отдельный операторский сценарий с видео: single/both axes, finite, speed change/reverse/corrections/ESTOP; без автоматических больших прогонов | PHYSICAL | NOT PERFORMED — PHYSICAL: новая прошивка не двигала монтировку; короткие движения только будущий операторски согласованный этап с видео |

## Связанные свидетельства текущего release

В строках матрицы использованы ссылки: **K** — [implementation-kepler.md](implementation-kepler.md), **V** — [validation.md](validation.md) и [14-case release summary](raw/validation-avr-release-summary.json), **R** — [review.md](review.md), **D** — [deployment.md](deployment.md), [write/probe summary](raw/deployment-phase2-summary.json) и [stationary transcript](raw/deployment-probe.jsonl), **A** — [ARCHITECTURE.md](../../firmware/docs/ARCHITECTURE.md), **P** — [PROTOCOL.md](../../firmware/docs/PROTOCOL.md).

Зафиксирован единственный загруженный release:

```text
Application HEX SHA256 9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506
ELF SHA256             300485f350f643270fb61ff584a1006e05605d96aac492846a815da714d0e754
Flash 22770 / 32256 bytes; static SRAM 1302 / 2048 bytes; raw remainder 746 bytes.
```

K сообщает финальные native и ASan/UBSan PASS, в том числе реальные модельные rising edges обоих исторических прогонов и1000 short-pulse retained-phase regression. V исполняет именно указанный AVR ELF:14/14 PASS. Один начальный emulator-only UDRE bootstrap раскрыт; loader не исполняется, UART timing model имеет описанные ограничения. Это не физические измерения.

В текущем V ISR max798/2048cycles (49,875мкс), observed pending→entry max836cycles; HIGH214..274,438мкс при nominal256мкс. STOP принят на HIGH и завершил начатый импульс; ESTOP LF→both ENABLE HIGH1,15238мс; heartbeat500мс LF→disable501,082мс. STATUS under braking observed173,524мс; host budget500мс — проектный бюджет, не универсальный deadline. Sampled SP gap235bytes/observed stack510bytes не гарантирует all-path stack reserve или аппаратный watermark.

D подтверждает подпись1E950F, два совпавших full-FLASH backup по32768байт и локальный application-only rollback до записи; EEPROM не читалась ввиду неподтверждённой поддержки и не записывалась. WRITE+readback VERIFY22770байт завершены с exit0. Затем stationary probe exit0:32TX/66RX/100JSONL за5,295572с (boot wait3с, observe2с); обе оси disarmed/disabled, условные позиции0 и стабильны, ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO не передавались. Наблюдались ответы состояния, а не физические GPIO или механическое положение. Kernel window содержит No entries; аппаратная сторона сохранена без двигательных тестов.

## Численные решения проектирования

Ниже — выбор исполнителя с документированием и проверкой, а не повод повторно спрашивать оператора о уже принятых scope/EEPROM/Home/D13 решениях. Новые измеренные аппаратные гарантии нельзя получить одним выбором константы.

| Параметр | Что зафиксировано | Что требуется от реализации/отчёта |
|---|---|---|
| Initial rate limits | RA 625000 мГц, DEC 312500 мГц | Значения по умолчанию и явный путь изменения в RAM |
| STEP HIGH | Рекомендованы 20 мкс; изменение обосновано | Выбраны128мкс tick, HIGH/LOW/DIR2ticks nominal256мкс, ENABLE16ticks2,048мс; TI minima1,9мкс/650нс; SIM intervals в V, физически не измерены |
| Jitter/lateness | Выбор128мкс tick/2048cycles | Compare-pending overrun → TIMING disable; late_halfus diagnostic; V max ISR798 и pending836cycles, наблюдения не all-path WCET |
| STOP/ESTOP | Отсчёт от полной команды, urgent action независимо от TX | RX8bytes/TX16bytes per main iteration; V LF→STOP entry997,5мкс, ESTOP disable1152,38мкс; границы модели раскрыты, аппаратный deadline не измерен |
| Heartbeat/watchdog | Default1000мс, диапазон500..10000мс | Timer1 timeout и foreground-stall100мс; V heartbeat500мс → disable501,082мс от PING LF; MCU hardware WDT off/CAPS0 |
| Parser/dedup/TX | Fixed RX96/TX256, UART ring64 effective63 | Line95bytes before LF,4records/high-watermark, window1, main budgets8RX/16TX, optional telemetry off/default либо250..60000мс; overload fail closed |
| Ramp/correction | Accel default250000мГц/с,1..2000000; pulse1..60000мс | Foreground planner8ticks1,024мс, elapsed capped100мс; reverse ramps through0; repeated PULSE BUSY; not-settled NOT_READY; short reverse pulse может не дать opposite motion |
| Background/critical sections | Bounded parsing/TX, atomic sections и ISR budget заданы | V latency/ISR/stack coverage; универсальные WCET критических секций/всех foreground путей не доказаны и не выдаются за аппаратные гарантии |
| SRAM/stack | Uno2048, static1302, raw746bytes | V sampledSP1793/observed stack510/gap235bytes; не worst-case гарантия и не физический watermark; A/K/R документируют ограничение |

## Без движения: первая проверка после загрузки

Загрузка разрешена оператором в основной сессии, но её выполняет назначенный владелец hardware/toolchain, а не этот документ. Открытие serial/reset не используется как разрешение движения. После загрузки:

1. Открыть единственным владельцем Serial с согласованными 115200/8N1 и timeout. Сохранить boot banner, если он имеется; не трактовать отсутствие banner как успешную загрузку.
2. По реальному синтаксису протокола выполнить HELLO, запросы INFO/CAPS и STATUS. Fresh HELLO сам disarms. Проверить firmware/protocol version, принятую session, RA/DEC disarmed/disabled и отсутствие активных finite/correction. PING разрешён только после успешных HELLO+INFO exact identity, поскольку G опасен в старом диагностическом скетче.
3. В фактически выполненном frozen probe DISARM отсутствует: после fresh HELLO повторяются STATUS/PING и проверяется стабильность условных позиций. DISARM не приписывается транскрипту. Не выполнять ARM, ENABLE, RATE, MOVE, MOVE_TO, PULSE или ZERO.
4. Сохранить точные TX/RX и временные метки, результаты загрузки и любые ошибки. Вывод ограничить тем, что реально наблюдалось: ответы STATUS не являются осциллограммой выходов или доказательством отсутствия loader transient.

Следующий PHYSICAL этап требует операторской координации и оптической обратной связи. По решению пользователя D13 scope, новые энкодеры и обязательная Home не являются воротами этого этапа. Автоматический повтор исторических 90° не требуется.

## Итог финальной сверки

R01–R33: PASS на указанных уровнях SIM/REVIEW/UNO-BUILD/STATIONARY. R34: PHYSICAL NOT PERFORMED. Статус v1: скомпилирована, протестирована native+sanitizer+actual-ELF SIM, прошла независимое ревью, загружена на реальную Uno с verify и проверена query-only stationary probe. Следующий этап — короткие физические движения только с операторской координацией и оптической обратной связью.

Hardware MCU watchdog выключен/CAPS0; loader/D13 waveform не исследованы по согласованному исключению; физические STEP timing, механическое движение, oscillator accuracy и качество ведения ещё не измерены. INDI/PHD2 driver не реализован и совместимость не подтверждена. Коперник выполнил только локальное чтение свидетельств и обновление этого файла: новые тесты, SSH/Serial, flash и исходники не выполнял/не менял.
