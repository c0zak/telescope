# Mega STEP+pins: scope после SECOND

Пользователь одобрил реализацию **STEP+pins ONLY на синтетике**. SECOND commit `0d1a86b` завершил отдельную cleanup-фазу; её STATE описывает момент до новой реализации и не переписывается задним числом.

## Текущая реализация

- Arduino Mega 2560R3 / ATmega2560, firmware 1.3.0, protocol 1.
- RA STEP D45/OC5B, hardware Timer5; DIR D23, active-LOW EN D24.
- DEC STEP D2/OC3B, hardware Timer3; DIR D26, active-LOW EN D27.
- FOCUS D37/36/35/34, существующий Timer1 timebase/FOCUS и safety semantics сохраняются.
- D42/PL7 independent logical HIGH сохраняется; схема двух отдельных 4.7 кОм nFAULT pull-ups не превращается в управление ENABLE или fault readback.
- Mount Service/mountctl 1.3.0, WASD 0.2.3 — согласованные новые component versions. Closed profiles source: Uno 1.0.0/focus0, Uno 1.1.0/focus1, Mega 1.3.0/MEGA2560/focus1. Mega 1.2.0/1.2.1 отвергаются BOOT guard до protocol TX; BOOT/HELLO proto/fw, board только INFO до PING.

## Вне этого этапа

NTC A0–A5 и два heater PWM D6/D7/Timer4 — **только резерв**, не реализация датчиков/нагревателей. Нет Autofocus/INDI driver/нового GUI scope. Перенос STEP не должен менять existing RADEC/FOCUS units, finite count/DONE, ramp/reversal/PULSE, DIR setup/hold, STOP-high, session/dedup/leases/reference semantics. Конкретный timer backend подтверждается current source и actual Mega ELF, не предположением zero-CPU или старыми metrics.

Вся текущая работа LOCAL/SYNTHETIC. Hardware/Serial/reset/upload/flash/реальные GPIO/моторы на этом этапе не выполняются. Физическая разводка и MCU application не выводятся из нового кода; известный UART/signature результат остаётся отдельной историей.

## Ответственность и milestones

| Этап | Владелец | Сейчас |
|---|---|---|
| Pin/timer/firmware contract и implementation 1.3.0 |Kepler|Canonical0843 source frozen;27 functional AVR/native/SAN/disassembly PASS scoped|
| Serial profile, Mount/mountctl 1.3.0, WASD 0.2.3 metadata |Cassini|Frozen; focused/race/vet и standaloneSIM PASS|
| Current Mega ELF independent AVR/GPIO/UART/timing acceptance |Halley|27 functional currentELF cases PASS; coverage limits в STATE|
| Source-consistent Go tests/race/vet, local builds/ELF/CLI и review |Назначенные владельцы координируются root|PENDING|
| Root/app/firmware docs, pinplan status и public profile/version mapping |Henrietta Leavitt, source-only handoff Cassini/Kepler|Initial currentcandidate docs синхронизированы; Current scopedSIM evidence обновлён; cachedTelemetry unresolved|

Новые PASS публикуются только с exact source/ELF/binary/evidence bindings. Неклассифицированный cached-telemetry failure прошлого candidate не закрывается новым version label; статус требует отдельного test evidence. Никаких git mutations в этой docs-задаче.

## Actual contract milestone: NormalTimer

Kepler подтвердил source contract: prescaler 8, tick 0.5мкс; SET→rise ISR/accounting+arm CLEAR→hardware fall→fall ISR/DONE/rearm permission,2 IRQ/step. Это NormalTimer, не Fast PWM. Timer1 DDS/ramp/PULSE 128мкс не заменён;8-iteration interpolation crossing +fixed 256мкс lookahead задаёт ideal schedule, register skew/actual bounds требуют currentELF measurement. Chosen programmed HIGH 257мкс сохраняет design minimum 256; LOW≥256, DIR 256/EN 2048мкс — прежние design constraints. Current calibrated-v3 actualELF27-case functional PASS; design values не становятся physical/WCET guarantee.

Host profile/metadata source frozen, scoped/race/vet и standaloneSIM 9 cases PASS; local 3 binary build/CLI/ABI PASS. Canonical0843 firmware source frozen после narrow compiler operand barrier;27 functional actualAVR cases/native/SAN/disassembly PASS. Cached telemetry3 runs 2 PASS/1 FAIL остаётся unresolved/not fixture-only. [Current STATE](STATE.md).

## Scoped final milestone

Operand/memory barrier materializes FOCUS modulo/increment до CLI; actual compiler ordering подтверждён disassembly, arithmetic/guards/rates не менялись. Calibrated local v3 model включает Normal/BOTTOM, PIN/pad и clock stop/resume controls; не stock/hardware proof. Final CPU v3 baseline39.2538→current44.1750%IRQ(+4.9212п.п.), не improvement. Старые v2 CPU figures исторические. [STATE](STATE.md) связывает canonical 0843/HEX,27-cases, build/CPU evidence и remaining limits. CachedTelemetry2 PASS/1 FAIL остаётся отдельным unresolved gate.
