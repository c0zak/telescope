# EQ3 Serial protocol 1 — implementation contract

Current no-D42 patch сохраняет fw1.3.0/proto1/API/STEP pins, но меняет firmware hash. Старые 27-case 0843 timings относятся к historical HIGH variant, новый 7 scoped AVR gate PASS; [STATE](../../artifacts/2026-12-03-mega-no-d42/STATE.md).

**Current Mega profile: fw1.3.0/proto1/INFO board MEGA2560.** BOOT/HELLO по-прежнему proto/fw без board. Host принимает только Uno 1.0.0/UNO/focus0, Uno 1.1.0/UNO/focus1, Mega 1.3.0/MEGA2560/focus1. Mega 1.2.0/1.2.1 retired и отвергаются BOOT guard до protocol TX. [Current STATE](../../artifacts/2026-12-03-mega-no-d42/STATE.md). Previous version sections ниже — history, не accepted Mega electrical profile.

Transport: 115200 baud, 8N1, ASCII, LF; CRLF is accepted. Commands are case-sensitive. Maximum input is 95 bytes before LF (including optional CR), plus terminating NUL in a 96-byte buffer. Numbers are strict decimal; signed values may have one leading minus, unsigned values cannot. No floats, exponent notation, trailing junk, or implicit unit conversion.

Every command is `<session> <request> <verb> [arguments]`. Session and request are nonzero uint32 decimal. The host chooses a fresh session nonce and strictly increasing request IDs. Request 0 is reserved for unsolicited messages. Do not reuse a session nonce after reset or loss of the link. All speeds/corrections are signed STEP **mHz**, acceleration is positive mHz/second, positions/deltas are signed 64-bit STEP. Positive physical direction means DIR HIGH.

## Safe connection and identity

The boot banner is exactly `EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.0.0` followed by LF. It can be missed while opening USB, so HELLO/INFO are authoritative too. Outputs start disarmed, both drivers disabled, STEP LOW. No command below enables motion.

After the upload tool has successfully written **and verified** this firmware, a query-only host can send:

```text
12345 1 HELLO 1
12345 2 INFO
12345 3 CAPS
12345 4 STATUS
12345 5 STATUS RA
12345 6 STATUS DEC
12345 7 PING
```

Do not send these queries to an unidentified historical diagnostic sketch: for example PING contains G, which that sketch interprets as motion. The first HELLO exchange and INFO identity must succeed before sending PING. Opening the port can reset the Uno; the probe must never ARM or MOVE.

HELLO example response:

```text
ACK 12345 1
DONE 12345 1 HELLO proto=1 fw=1.0.0
```

INFO response:

```text
ACK 12345 2
DONE 12345 2 INFO proto=1 fw=1.0.0 board=UNO
```

CAPS response (only RA/DEC are implemented):

```text
ACK 12345 3
DONE 12345 3 CAPS axes=RA,DEC rate=1 move=1 move_to=1 pulse=1 ramp=1 stop=1 estop=1 focus=0 heaters=0 eeprom=0 hw_wdt=0 window=1
```

STATUS is terminal by itself after its ACK. At boot values other than ticks can be checked as follows:

```text
ACK 12345 4
STATUS 12345 4 SYSTEM armed=0 linked=1 fault=NONE outputs=36 ticks=1000 heartbeat_ms=1000 late_halfus=0
ACK 12345 5
STATUS 12345 5 RA en=0 mode=IDLE pos=0 base=0 corr=0 rate=0 target=0 left=0 pulse_ms=0 max=625000 acc=250000 limits=0
ACK 12345 6
STATUS 12345 6 DEC en=0 mode=IDLE pos=0 base=0 corr=0 rate=0 target=0 left=0 pulse_ms=0 max=312500 acc=250000 limits=0
ACK 12345 7
DONE 12345 7 PONG
```

`outputs` is the commanded low six PORTB bits (D8..D13); bits 2 and 5 are active-low ENABLE. Both disabled means `(outputs & 36) == 36`; initially STEP bits 0/3 are zero. `en` is the logical enable request, not an independent electrical measurement. `pos` counts emitted STEP rising edges relative to a software zero; it is not an encoder value. `ticks` is a wrapping uint32 clock at 128 us/tick, independent of Timer0/micros()/millis(). `late_halfus` is the maximum observed Timer1 interrupt entry counter in 0.5-us units, not an absolute clock accuracy measurement.

## Command set

| Command | Semantics |
|---|---|
| `HELLO 1` | Establish fresh session; disarm/cancel before adopting it. A duplicate HELLO in the same live session does not repeat those side effects. Does not clear a fault or ARM. |
| `INFO`, `CAPS`, `STATUS [RA\|DEC]`, `PING` | Query information/state; PING refreshes the communication watchdog. HELLO also refreshes it. Other traffic is not a heartbeat. |
| `ARM` | Allow execution in a live, fault-free session. Does not enable drivers or restore rates. |
| `DISARM` | Cancel both axes, stop new edges, disable drivers; no new fault. |
| `ENABLE RA`, `DISABLE RA` | Enable a driver after ARM, or cancel that axis and disable it. DEC is analogous. |
| `RATE RA <signed_mHz>` | Set continuous base rate, including during an active correction. Reject if a finite MOVE is active. Zero ramps rate to rest; explicit STOP is immediate. |
| `MOVE RA <signed_delta> <positive_mHz>` | Finite relative move; requires idle axis. ACK RUNNING then asynchronous DONE/CANCELLED. |
| `MOVE_TO RA <signed_position> <positive_mHz>` | Finite move in conditional software coordinates; no Home/encoder validity gate. |
| `PULSE RA <signed_correction_mHz> <duration_ms>` | Temporary addition to current base, 1..60000 ms. Requires the driver actually enabled and its settle interval finished; otherwise NOT_READY without starting a correction. No second pulse or MOVE on the same axis until complete. Resulting rate must fit configured limit; reject excess instead of silent clamping. |
| `STOP RA`, `STOP MOUNT`, `STOP ALL` | Cancel requested motion/correction and stop new edges immediately. Keep driver enabled if it was enabled. Finish an already HIGH STEP without shortening it. |
| `ESTOP` | Cancel all operations; disable all implemented drivers, latch fault, clear ARM. Healthy session can remain. |
| `FAULT CLEAR` | Explicitly clear a latched fault in a live disarmed session. ARM is separate. After link loss a fresh HELLO is required first. |
| `ZERO RA [signed_position]` | Set a conditional software zero/position while idle; omitted value means 0. Not a calibration or proof of mechanical position. |
| `CONFIG GET` | Read RAM defaults/current heartbeat and telemetry intervals. Axis limits/rate/acceleration are queried through STATUS RA/DEC. |
| `CONFIG SET HEARTBEAT <ms>` | 500..10000 ms, only disarmed; default 1000 ms. Values below500 are unsupported in v1 because valid response traffic under braking can exceed100 ms. |
| `CONFIG SET TELEMETRY <ms>` | 0 disables, or 250..60000 ms; default off. Optional global STATUS request 0 is skipped whenever mandatory traffic is pending. |
| `CONFIG SET MAX_RATE RA <mHz>` | Disarmed-only explicit operator override, positive up to 1597444 mHz. Defaults RA625000/DEC312500; higher rates are not validated under current load. |
| `CONFIG SET ACCEL RA <mHz_per_s>` | Disarmed-only 1..2000000; default250000. |
| `CONFIG SET LIMITS RA OFF` | Disarmed-only disable conditional software limits. |
| `CONFIG SET LIMITS RA <low> <high>` | Disarmed-only set inclusive signed64 software bounds, low<high; current software position must be within them. |

Unknown future channels FOCUS/HEATER_1/HEATER_2/AUX return UNSUPPORTED/NOT_CONFIGURED; no physical outputs or libraries for them exist in v1. A0–A5 are untouched. EEPROM is not used; reset restores compiled defaults.

## Responses, concurrency, retries

- ACK means admission; immediate operations then return DONE, queries may return terminal STATUS. Errors are `ERR <session> <request> <CODE>` without ACK if rejected.
- Finite motion/pulse: `ACK s r RUNNING`, later `DONE s r` or `CANCELLED s r`. Zero-distance MOVE may finish immediately. A fault cancels running operations and independently emits `EVENT s 0 FAULT <CODE>`.
- Four fixed dedup records store complete request bytes and state; active finite operations are never evicted. Same ID plus same bytes returns known state/result without restarting motion. Same ID plus different bytes returns ID_CONFLICT. IDs at/below the session high-watermark but no longer cached return STALE, never execute again. There is no time-based cache expiry, only bounded eviction of completed, reported records. No exactly-once claim across reset/new session.
- Stop-and-wait admission window is **1**: wait for the full initial response (ACK RUNNING, or terminal DONE/STATUS/ERR) before sending the next request. An accepted finite operation can continue while another axis runs or queries arrive. There is no queue of future motion; conflicts return BUSY.
- Mandatory messages are rendered into one fixed 256-byte frame and drained at most 16 bytes per main iteration without blocking. Terminal operation state remains in fixed records until emitted. Optional telemetry never displaces mandatory messages.
- A valid next request can overlap an asynchronous DONE/EVENT or optional telemetry frame even when the host obeys stop-and-wait. Exactly one complete unadmitted RX line is retained in the existing96-byte buffer while that frame finishes, then admitted before another asynchronous frame is started. This is bounded transport buffering, not a future motion queue; admission never waits for a busy axis to finish, and operation conflicts are evaluated at admission. A second unadmitted request or input beyond bounded capacity triggers a latched RX overload fault and disables motion. A deferred FAULT event reports overflow; no new motion is admitted. Recover/query state instead of blindly resending an uncertain MOVE. Valid fresh-ID STOP/DISARM/ESTOP in the live session apply their safety action immediately on completion of the line, even with TX busy; their ACK/DONE can wait for that frame, and the action is not repeated at deferred dispatch. Reused/duplicate IDs do not repeat an old STOP against a newer operation. Hardware UART overrun and RX ring pressure are fail-closed. No finite amount of RAM guarantees delivery if the host never reads; this policy makes failure explicit rather than silently dropping a critical result.

## Timing and safety choices

Timer1 CTC runs at 128-us intervals, hardware OC1A/OC1B disconnected. Timer0 is untouched. HIGH STEP is two ticks (nominal256 us), LOW and DIR settle use at least two ticks; enabling waits16 ticks (2.048 ms). TI DRV8825 RevF §7.6 specifies HIGH/LOW minimum1.9 us and DIR setup/hold and ENABLE setup650 ns: [official datasheet](https://www.ti.com/lit/ds/symlink/drv8825.pdf). The wider pulse replaces the previously recommended20 us to leave interrupt-latency margin without busy waiting. A first32-us implementation exceeded its512-cycle interrupt budget in AVR simulation and was replaced by the2048-cycle128-us slot. This retains exact fractional mean rates while increasing edge quantization. nSLEEP/nRESET are not driven by this firmware.

Rates use an integer phase accumulator modulo1e9 with increment `abs(mHz)*128`, so fixed fractional rates have no systematic period-rounding error. Same-direction rate changes preserve phase; STOP clears phase, physical reversal clears it after deceleration through zero and waits DIR settle. Finite slews use a foreground acceleration planner no more often than every1.024 ms, integrating actual elapsed time in one bounded update with a square-root braking envelope; exact target completion is enforced by counting actual ISR rising edges. A zero-distance MOVE/MOVE_TO is a true no-op apart from reporting its lifecycle. The ISR explicitly prohibits rising edges in IDLE or while disarmed/disabled/faulted. Same-direction/zero-current PULSE changes update the generator increment atomically at admission, without waiting for the slew planner, so a1-ms pulse can accumulate fractional phase. Expiry integrates the interval just elapsed at the old rate, then restores the **current** base for subsequent intervals. No catch-up edge bursts are generated.

A PULSE that reverses a nonzero current rate uses the existing deceleration-through-zero policy. A new physical direction still requires DIR settling and resets reversal phase. A very short pulse may therefore expire before reversal completes or spend part of its interval settling DIR; ACK is not a guarantee of steps or opposite motion. This limitation differs from the EN startup case, which is rejected with NOT_READY. Same-direction pulses on an enabled, settled axis retain their fractional phase across expiry; native regression1000×1-ms pulses at−100STEP/s with128-us gaps emits102edges for102.4 integrated STEP.

Host request-response timeout should be at least500 ms; this is a v1 host budget, not a proven worst-case bound. AVR simulation observed a full STATUS during two-axis finite braking taking173.524 ms on the release ELF (131.925 ms on an earlier candidate), while STEP generation and urgent STOP remained independent of TX. Default heartbeat1000 ms is recommended; heartbeat500 ms is the minimum configurable value. Keep PING traffic timely and obey window1 instead of interpreting100-ms response silence as a wedged controller.

The link timeout disables both drivers inside Timer1, cancels operations, clears ARM, latches LINK_LOST and invalidates the session. A foreground stall while armed similarly faults after100 ms even if Timer1 still runs. Hardware MCU watchdog is disabled in this build until bootloader compatibility is established; CAPS reports hw_wdt=0. ISR overrun detected by a pending Timer1 compare at ISR exit latches TIMING. Actual ISR cycles, Serial-load timing, memory/stack headroom and physical timing verification are reported separately; chosen tick/pulse widths are not a claim of measured hardware jitter.

## Additive FOCUS profile — firmware 1.1.0, protocol 1

The new release reports `fw=1.1.0` in the exact BOOT/HELLO/INFO identities.
CAPS changes only `axes=RA,DEC,FOCUS` and `focus=1`. The updated host explicitly
supports both pinned profiles 1.0.0/focus0 and 1.1.0/focus1; old binaries with new
firmware are not supported. RA/DEC syntax, units, IDs and behavior remain intact.

FOCUS operations: ENABLE/DISABLE/RATE/MOVE/MOVE_TO/STOP/ZERO/STATUS FOCUS use
the existing syntax. Units are **electrical halfsteps**, rate halfstep mHz,
acceleration halfstep mHz/s; no mechanical mm/encoder claim. PULSE FOCUS returns
UNSUPPORTED. STOP MOUNT affects RA/DEC only; STOP ALL includes FOCUS.

`REFERENCE FOCUS CLEAR` explicitly invalidates the operator reference only while
idle (BUSY while moving). `ZERO FOCUS [signed64]` sets the conditional position and
reference while idle. MOVE_TO before position-set returns NOT_CONFIGURED. Reset
and link loss clear reference; normal coil auto-off preserves both counter and
software reference, without proving mechanical position. There is no homing.

FOCUS terminal STATUS uses the existing common fields **except corr/pulse_ms**,
and adds `energized=0|1 phase=0..7 ref=0|1 ready=0|1`. Example:

```text
STATUS 12345 9 FOCUS en=0 mode=IDLE pos=0 base=0 rate=0 target=0 left=0 max=200000 acc=200000 limits=0 energized=0 phase=0 ref=0 ready=0
```

Settings have a separate query to keep each response bounded to255 bytes:

```text
12345 10 CONFIG GET FOCUS
ACK 12345 10
DONE 12345 10 FOCUS_CONFIG hold=AUTO_OFF off_ms=500 settle_ms=20 max_move=20
```

`CONFIG SET HOLD FOCUS AUTO_OFF|HOLD`, `CONFIG SET OFF_DELAY FOCUS <0..60000ms>`,
`CONFIG SET SETTLE FOCUS <1..60000ms>`, `CONFIG SET MAX_MOVE FOCUS <1..4294967295>`
are allowed only disarmed, as are existing MAX_RATE/ACCEL/LIMITS setters.
Max finite default20 limits **absolute displacement** for MOVE and MOVE_TO, not
the coordinate value. Preset100 requires an explicit confirmed bound increase.
All configuration is RAM-only, reset restores defaults.

Defaults100 normal /20 fine /200 maximum halfsteps/s and acceleration200
halfsteps/s² are provisional, not measured motor limits. Normal/fine UI speeds
are host preferences; actual controller max/acc are200000 mHz and200000 mHz/s.
Accepted nonzero motion restores the last phase, waits20ms readiness, then
ramps. Restore itself is not counted. ENABLE only grants logical permission;
queries, duplicate requests and zero-distance moves never energize coils or
restart the idle timer. Each adjacent applied phase transition counts exactly
one signed halfstep. No steps are emitted after finite DONE. Reversal ramps
through zero, preserving the electrical phase index.

Ordinary STOP immediately cancels phase generation and uses the configured idle
coil policy: AUTO_OFF500ms or HOLD. `enabled` remains true after ordinary idle
auto-off while `energized` becomes false; a new accepted motion cancels the old
timer. DISABLE/DISARM/ESTOP/all faults/link loss force all four FOCUS outputs LOW,
independently of hold policy. Safety applies despite busy TX using the same
bounded pending transport line; no future motion queue is introduced.

Legacy Uno1.1 hardware: IN1=D2, IN2=D3, IN3=D4, IN4=D7, output mask0x9c. Current Mega wiring is listed below. Every PORTD write must
preserve D0/D1/D5/D6; A0–A5 remain untouched. Timer1 remains128us; coil outputs
use the specified eight-phase sequence in WASD_FOCUS.md. Resource/timing bounds
for this new release require new local native/AVR validation, not reuse of old
RA/DEC numbers. All work in this phase is SYNTHETIC; no physical upload/test GO.

## Retired Mega electrical profiles

Mega1.2.0/1.2.1 pin tables и implementation history находятся в [FIRST snapshot](../../artifacts/2026-12-03-mega-cleanup/history.md). Они не accepted current profile и не wiring instruction1.3.0. Общие wire/session/safety/FOCUS contracts и legacy Uno1.0/1.1 остаются в разделах выше.

## Mega STEP 1.3.0 current backend contract (historical with-D42 SIM 27 PASS; no-D42 scoped 7 PASS)

| Current Mega signal | Arduino label | Function/MCU bit |
|---|---|---|
|RA STEP / DIR / EN|D45 / D23 / D24|OC5B / PA1 / PA2|
|DEC STEP / DIR / EN|D2 / D26 / D27|OC3B / PA4 / PA5|
|FOCUS IN1/2/3/4|D37/36/35/34|PC0/1/2/3|
|Unused GPIO|D42|PL7, no startup HIGH|

Прежнее требование D42 HIGH отменено пользователем: startup hook/constant удалены, D42/PL7 unused. STEP PL4 masked RMW сохраняет unrelated PL7, но не поднимает его. nFAULT каждого DRV8825 имеет отдельный4.7кОм pull-up к штатному 5V, не ENABLE или новый API readback. Никакой startup GPIO42 guarantee теперь не заявляется.

Wire grammar/protobuf fields/units/CAPS не меняются: RA/DEC STEP, FOCUS electrical halfsteps, heater/NTC capability flags 0. New current pins: RA STEP D45/OC5B Timer5, DIR D23, EN D24; DEC STEP D2/OC3B Timer3, DIR D26, EN D27. FOCUS D37/36/35/34, D42/PL7 unused; D6/D7 safe-LOW reservation, A0–A5 reserved без ADC/thermal control.

Mega timers работают в Normal mode: hardware SET→rise ISR/accounting/arm CLEAR→hardware fall→fall ISR/DONE/rearm, prescaler 8(0.5us),2 IRQ/step. Это не Fast PWM. Timer1 DDS/ramp/PULSE 128us и interpolation сохраняются, nominal schedule crossing+fixed 256us lookahead. Programmed HIGH 257us, LOW≥256us, DIR 256us/EN 2048us — design values, currentELF 0843 прошёл27 functional SIM cases; измерения имеют scope/limits, не silicon/WCET guarantee. ACK не означает waveform completion; no extra STEP after terminal DONE проверено в current actualAVR matrix.

FOCUS lease/ref/bound20/holding и STOP domains сохраняются. Historical with-D42 ELF 0843 pin-aware STOP/rise/fall прошли scoped acceptance на independently reviewed calibrated v3-model (Normal/BOTTOM, PIN/pad, clock stop/resume), не stock simavr. Healthy STOP сохраняет existing CLEAR deadline; 20 cycles beforefall/25 afterfall проверены, near-rise subcycle coverage частична. Representative 1mHz actual AVR 1.261s и separate long-period arithmetic не 1000s waveform. Host SIM не OC waveform proof. [Final firmware/bindings/limits](../../artifacts/2026-12-03-mega-no-d42/STATE.md); hardware/flash не выполнялись.
