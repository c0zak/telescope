# Текущий Mega STEP candidate — 03.12.2026

**Firmware 1.3.0: 27/27 функциональных AVR SIM + native/SAN PASS в указанном объёме. Общий проект не закрыт: cachedTelemetry остаётся unresolved.** Mount/mountctl 1.3.0, WASD 0.2.3. Только LOCAL/SYNTHETIC, firmware не загружалась и hardware не испытывался. Cleanup SECOND `0d1a86b` и его STATE остаются историческим snapshot.

## Реализация

RA STEP D45/OC5B Timer5, DIR D23/EN D24; DEC STEP D2/OC3B Timer3, DIR D26/EN D27. **NormalTimer**, не Fast PWM: SET→rise ISR/accounting/arm CLEAR→hardware fall→fall ISR/rearm,2IRQ/step. Timer1 DDS/ramp/PULSE128мкс и fixed256мкс lookahead от ideal crossing сохранены. Programmed HIGH257мкс, LOW/DIR design minimum256мкс, EN2048мкс.

FOCUS D37/36/35/34, independent D42/PL7 и два отдельных 4.7 кОм nFAULT pull-ups сохранены. NTC A0–A5/heaterPWM D6/D7/Timer4 — резерв, thermalAPI нет, caps0. Closed profiles: Uno1.0/1.1 +MEGA2560/fw1.3.0/proto1/focus1; Mega1.2.* rejected BOOT guard доTX. UI/API logic не менялась.

## Exact firmware и модель

[Canonical candidate/source binding](firmware/candidate.json): ELF `0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980`, HEX `f3a0ac42a8f9fadb5b43fb6973ebe0f178b3abc2bbaf89762c17f2eae0dffdc6`. Flash 33014байт, static SRAM 1286байт; Normal ceiling case Timer1 max 1655/2048cycles; injected timing-fault path 1914/2048. Across27 sampled stack max 443 B/min gap 6462 B — observations, не WCET/formal stack bound.

[Compiler-order fix](firmware/critical-section.md): AVR GCC/LTO перенёс64-bit modulo внутрь atomic section. Operand/memory barrier материализует вычисление до CLI; actual disassembly проверена. Arithmetic, guards/rates/phase semantics не менялись; обещания CPU improvement нет.

[Local model calibration](firmware/spike.md): libsimavr1.6 имеет три документированных correction — Normal/BOTTOM, PIN/pad, clock stop/read/write/resume. Controls и независимое review PASS; это **не stock model и не hardware proof**. Старые2-patch/v2 traces и CPU 39.25→44.05 исторические, не final.

## Scoped результаты и пределы

Текущий ELF прошёл21 baseline+6 new functional cases, включая dual 1597.444Hz+FOCUS 200/s+Serial и fall-boundary 700/650Hz. Native/SAN 4 suites PASS, source/actual-disassembly review PASS. Host focused/race/vet/build и9current standaloneSIM cases PASS отдельно: [host](host/implementation.md), [build/ABI/CLI](build/README.md).

STOP проверен 20 cycles до и 25 после falling boundary; near-rise subcycle coverage остаётся частичной. Healthy STOP сохраняет уже вооружённый CLEAR deadline, не начинает новые257мкс HIGH; поздняя ambiguity имеет bounded extension. Ultra-rapid rearm wire race не полностью воспроизведена.1мГц actual AVR run длился1.261с; full 1000с period доказан отдельной arithmetic/native проверкой, не 1000с AVR waveform.

Matched v3 CPU comparison,0.8с/8total queries,625/312.5/200 STEP-or-halfstep/s, faultNONE:

| Наблюдение | Baseline 1.2.1 | Current 0843 |
|---|---:|---:|
|IRQ cycle fraction|39.2538%|44.1750%|
|Timer1 mean/max cycles|790.47/1041|835.40/1303|
|Observed stack margin, bytes|6513|6479|

IRQ fraction выросла на 4.9212п.п.; это matched-window observation, не total-MCU WCET/CPU benchmark для всех условий. Max1303 в CPU window,1655 в ordinary ceiling и1914 в injected fault относятся к разным workloads; общий27-case sampled min stack gap 6462 B, не6479B default CPU window. [Final CPU comparison](build/cpu-summary.md), [v3 summary](build/cpu-v3-summary.md), [run bindings](build/cpu-v3-run-manifest.json).

**CachedTelemetry НЕ закрыта:**3bounded repeats дали 2 PASS/1 FAIL, не fixture-only и не resolved. [Trace](testing/cachedtelemetry/trace-three-runs.log). Новые firmware/host functional PASS не заменяют классификацию этого failure.

Реальная Mega ранее ответила signature1e9801 через FTDI; application неизвестно, нашу firmware туда не загружали. [Frozen factual cleanup STATE](../2026-12-03-mega-cleanup/STATE.md). На текущем STEP этапе hardware/reset/upload/flash не выполнялись.
