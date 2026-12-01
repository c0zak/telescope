# EQ3 Serial protocol 1 — implementation contract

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
