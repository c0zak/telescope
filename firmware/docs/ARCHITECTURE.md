# Firmware 1.3.0: STEP backend и текущая no-D42 правка

**No-D42 source update:** новый candidate без GPIO42 HIGH прошёл 7 scoped independent SIM cases на fresh 74d5. Ниже backend/0843 metrics описывают unchanged STEP design и historical with-D42 baseline; их нельзя переносить на новый hash как fresh PASS.

[Current STATE](../../artifacts/2026-12-03-mega-no-d42/STATE.md), [wire](PROTOCOL.md), [согласованные требования](../../FIRMWARE.md). Только STEP+pins; NTC/heater PWM остаются резервом. Hardware/flash на этом этапе не выполнялись; historical with-D42 ELF 0843 прошёл27 functional SIM cases с указанными ниже ограничениями.

## Modules, ownership и контексты

Firmware/board/OC backend ведёт Kepler; independent current-ELF acceptance — Halley. Motion/Focus хранят planner/phase/operation state, BoardIO — masked GPIO; D42 startup hook удалён, SerialProtocol — bounded parse/dedup/replies, .ino — startup/Timer1/UART0. Host Serial/API принадлежат отдельному Mount Service, не MCU.

Timer/edge ISR учитывают STEP и timing flags; UART RX ISR кладёт байты/ошибки в 64-byte ring. Parser/response formatting и TX polling остаются foreground, не edge ISR. RX line 96 байт(95 до LF), TX frame 256 байт и 4 request cache slots — прежние wire bounds; per-loop RX/TX budgets ограничены. No dynamic allocation/String/blocking delay в исполнительном пути. Новые ISR nesting/atomic/STOP reconciliation свойства требуют actualELF acceptance, не вывода из общей структуры модулей.

## Mega pins и backend

RA STEP D45/OC5B, Timer5; DIR D23/PA1, EN D24/PA2. DEC STEP D2/OC3B, Timer3; DIR D26/PA4, EN D27/PA5. ENABLE active LOW. FOCUS IN1..4 D37/36/35/34 на PC0..3, Timer1 FOCUS/timebase сохраняется. D42/PL7 unused, startup HIGH/.init3 удалён. Два отдельных 4.7 кОм nFAULT pull-ups идут к штатному 5V, не к GPIO/ENABLE/readback.

Mega STEP использует **Normal timer mode, не Fast PWM**. Prescaler 8 даёт 0.5мкс tick. Compare action SET создаёт аппаратный rising edge; rise ISR учитывает его и вооружает CLEAR. Следующий hardware compare опускает STEP; fall ISR разрешает rearm и terminal/DONE. Это2 IRQ/step, не zero-CPU output. Один STEP не должен учитываться дважды из-за pending compare/PIN reconciliation.

Timer1 CTC 128мкс сохраняет fractional DDS, ramp, reversal и PULSE/base restoration. Eight-iteration interpolation уточняет DDS crossing; номинальный hardware schedule имеет fixed 256мкс lookahead от ideal crossing, а не произвольное откладывание каждой RPC. Register skew/реальные HIGH/LOW/latency требуют измерения current Mega ELF.

Programmed HIGH 257мкс выбран против прежнего design minimum 256мкс; LOW≥256мкс, DIR settle256мкс, EN settle2048мкс остаются design constraints. Это design values;27 functional SIM cases не являются общей silicon/WCET guarantee. Очень низкие fractional rates по-прежнему задаёт DDS, а не бесконечно длинный hardware period. Current27-case acceptance проверяет exact finite/DONE, hardware edges и STOP:20 cycles beforefall/25 afterfall покрыты, near-rise subcycle windows остаются частично исследованными. Healthy STOP сохраняет existing CLEAR deadline, не начинает новые257us HIGH; late ambiguity имеет bounded extension.

## Сохраняемые contracts

RADEC counters — STEP; FOCUS — electrical halfsteps, int64 conditional coordinate/ref. Finite/ramp/PULSE/session/dedup/leases и bounded UART semantics не меняются. ACK не completion; actual terminal DONE/CANCELLED отслеживается отдельно. STOP MOUNT только RADEC, STOP FOCUS только FOCUS; STOP ALL/ESTOP/DISARM — общий scope. Normal coil AUTO_OFF/HOLD отдельно от enabled; faults снимают исполнительные каналы, D42 не является исполнительным/служебным HIGH выходом.

Logical SYSTEM outputs остаются wire bitfield, не raw PORTA/PORTE/PORTL. Начальный disabled36 не единственное disabled значение: DIR bits могут сохраняться после движения. Masked GPIO/OC переключение должно сохранять unrelated bits, включая прежнее состояние unused PL7.

## Historical with-D42 ELF 0843 compiler/full27/CPU baseline

AVR GCC/LTO перенёс source-level modulo внутрь atomic section. Narrow operand/memory barrier материализует FOCUS modulo/increment до CLI; actual 0843 disassembly показывает арифметику снаружи critical section. Math, guards, rates и phase semantics не менялись. [Critical-section proof](../../artifacts/2026-12-03-mega-step/firmware/critical-section.md).

Actual Mega ELF 0843 —27/27 functional PASS на reviewed calibrated local v3-model: Normal/BOTTOM, PIN/pad и clock stop/read/write/resume corrections. Это не stock simavr и не physical proof. Native/SAN 4 suites PASS отдельно; host --simulate — логическая модель, не OC waveform proof. [Calibration](../../artifacts/2026-12-03-mega-step/firmware/spike.md), [acceptance](../../artifacts/2026-12-03-mega-step/testing/validation.md).

Flash 33014/static SRAM 1286. Ordinary ceiling observed Timer1 max 1655/2048, injected timing-fault path 1914/2048; sampled27-case stack max 443B/min gap 6462 B. matchedCPU 0.8s/8queries at 625/312.5/200 дала IRQ 39.2538→44.1750%(+4.9212п.п.), T1 mean 790.47→835.40/max 1041→1303, stack margin 6513→6479B. Это разные workloads, не WCET/formal stack guarantee и не CPU improvement. [Final CPU evidence](../../artifacts/2026-12-03-mega-step/build/cpu-summary.md). V2 CPU figures исторические.

1mHz actualAVR interval1.261s плюс separate full-period arithmetic не является1000s AVR waveform. Near-rise subcycle/ultra-rapid rearm coverage частичны. CachedTelemetry2 PASS/1 FAIL остаётся unresolved/not fixture-only. Hardware/flash не выполнялись. [STATE](../../artifacts/2026-12-03-mega-no-d42/STATE.md).
