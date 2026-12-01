# EQ3 firmware: independent AVR ELF validation

Owner: Halley. Run date: 02.12.2026 (workspace artifacts retain the agreed `2026-12-01-firmware` path). **Final result: PASS, 14/14 actual-AVR simulator cases**, with the explicitly documented simavr1.6 startup UART correction below. This is SIM evidence, not physical movement, real UART or oscilloscope evidence.

## Exact release input and reproducibility

- Application ELF: [validation-uno-release.elf](raw/validation-uno-release.elf), SHA256 **`300485f350f643270fb61ff584a1006e05605d96aac492846a815da714d0e754`**.
- Corresponding HEX reported by the build owner: `9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506`.
- [Input manifest](raw/validation-avr-build-input.json) records ELF and source/harness hashes. The native harness executes this ELF in the ATmega328P model at16MHz; it does not replace the scheduler with a host implementation.
- Harness: [acceptance.cpp](../../firmware/tests/avr/acceptance.cpp), [runner](../../firmware/tests/avr/run.sh), [method/limitations](../../firmware/tests/avr/README.md).
- [Complete release log](raw/validation-avr-release.log): `SUMMARY cases=14 failures=0`, exit0; host wall time5.098s.
- [Machine-readable summary](raw/validation-avr-release-summary.json), [dual-edge ISR association](raw/validation-avr-release-dual-edge-budget.json).

Reproduce from `/home/codex/telescope` using the already installed local g++, libsimavr and libelf:

```sh
firmware/tests/avr/run.sh artifacts/2026-12-01-firmware/raw/validation-uno-release.elf artifacts/2026-12-01-firmware/raw/validation-avr-local all
python3 firmware/tests/avr/summarize.py artifacts/2026-12-01-firmware/raw
```

The first command generates new local simulator results. The summary command reads the preserved release artifacts only; it performs no firmware execution or device access. Header constants must match the ELF, as recorded by the manifest.

## Cases

Every case starts a fresh simulated application and records actual PORTB pin transitions, UART transcript/frames and Timer1 ISR cycles. The release raw prefix is `validation-avr-release-<case>`; `-edges.csv`, `-irq.csv`, `-uart.log`, `-uart-frames.csv`, `-tx.log` and `-metrics.txt` are retained.

| Case | Result and observed evidence |
|---|---|
| `smoke-bootstrap` | Safe initialized STEP LOW/ENABLE HIGH; HELLO/INFO/CAPS/STATUS identity; armed0/faultNONE; no edges from queries; unsupported hardware honestly absent |
| `finite` | Simultaneous RA+25/DEC−19, then MOVE_TO0: exactly50/38 rising edges, signed GPIO counts return0; STATUS counters match observed GPIO |
| `stress` | Both default maximum rates while12 stop-and-wait queries run; measured plateau RA625.148Hz/DEC312.499Hz, no fault; STOP and counter readback succeed |
| `stop` | Compiled `Motion::stop(uint8_t)` function entry observed by ELF symbol/AVR PC while RA STEP HIGH; in-flight HIGH finishes at243.125µs; RA stops, DEC continues, hold remains until explicit DISARM |
| `estop` | Both ENABLEs HIGH, all motion cancelled and fault latched; no implicit restart after CLEAR; new ARM required; explicit new operation then works |
| `heartbeat` | CONFIG100ms rejected with RANGE; CONFIG500ms accepted. Loss of PING disables both axes; fresh session + CLEAR + new ARM required, old operations never resume |
| `negative` | Unarmed MOVE, unknown verb and future channel rejected; paced overlong line causes INPUT LINE_LONG / latched RX_OVERFLOW and safe outputs |
| `rx-error` | Modeled UART framing error enters RX_OVERFLOW and disables outputs; LF explicitly resynchronizes the discard state before STATUS. Bootstrap does not conceal error handling |
| `reset` | Actual simulated MCU reset during motion returns the application to safe outputs and no resumed edges; no second UART bootstrap/query claim after this reset |
| `zero-move` | Zero-distance MOVE/MOVE_TO followed by100ms advancement emits no delayed/unbounded edges |
| `finite-stress` | Braking/planning under13 queries reaches exactly120 RA/80 DEC edges, no target overshoot, no fault; counters match GPIO |
| `numeric-status` | Signed64 extrema, maximal IDs/rate/acceleration and software-limit fields serialize correctly without enabling motion |
| `session-dedup` | Old-session operation IDs do not cancel a new-session operation using the same numeric ID; same-body duplicate does not replay; different body gives ID_CONFLICT |
| `short-pulses` | 100 negative DEC pulses at100000mHz, requested1ms each: ceil(1000/128)=8 ticks per pulse, accumulated10.24 STEP phase, exactly10 observed rising edges and reported position−10 |

## Cycle and GPIO observations

Release design choices are TickUs128, HIGH2 ticks (nominal256µs), DIR settle2 ticks (nominal256µs), ENABLE16 ticks (2.048ms), planner8 ticks (1.024ms). Tick32µs is historical, not the current configuration.

| Measurement | Release observation |
|---|---:|
| Timer1 tick budget at16MHz | 2048cycles /128µs |
| Maximum observed Timer1 ISR duration | **798cycles /49.875µs** |
| Actual simultaneous RA/DEC rising edges | 2; associated ISR maximum798cycles |
| Actual simultaneous RA/DEC falling edges | 2; associated ISR maximum684cycles |
| Maximum observed pending→Timer1 entry delay | 836cycles /52.25µs |
| Observed completed STEP HIGH range across cases | **214.000..274.438µs** |
| STOP in-flight completed HIGH | 243.125µs |
| ESTOP, LF injection→both ENABLE HIGH | 1.15238ms |
| Heartbeat500ms, last PING LF injection→both ENABLE HIGH | 501.082ms |

ISR durations include the compiled interrupt prologue/body/return observed by simavr's running IRQ. Pending→entry delay includes interference from current instructions/critical sections/other interrupts. These two maxima are independent observed samples, not a proven combined WCET bound. GPIO timing varies with ISR entry/path timing; the selected256µs HIGH is nominal, not a claim that every pulse is exactly256µs. DIR/ENABLE/LOW intervals and assertions are preserved per case in metrics; observed serialization before first movement makes ENABLE intervals longer than the configured2.048ms minimum.

The STOP test does **not** use ACK arrival as the stop execution time: response formatting/transmission happens later. It observes the actual ELF function entry while GPIO is HIGH, then the real falling edge and absence of later RA rises. UART LF injection timings are simulator receive-side references, not host/network latency measurements.

## Memory and response throughput

Build owner reports current Uno build22770bytes Flash and1302bytes static SRAM; raw static-free SRAM is746bytes. Post-boot per-instruction SP sampling reached1793 (0x701). Relative to SRAM end0x8FF this gives a conservative510byte stack-register excursion and **235bytes sampled SP-to-static gap**. This is **not** a canary measurement, guaranteed free stack or all-path stack proof: intermediate SPH/SPL updates can contribute to the sampled low water, and untested call/interrupt combinations remain possible. No stack memory is modified by the harness.

During finite braking with Serial queries, a complete STATUS response was observed at **173.524ms** from final-LF injection on this release. The harness requires a complete response within an explicit500ms observation window, with GPIO/fault assertions unchanged. This measured maximum is not an all-command formal deadline. The default heartbeat1000ms leaves room for replies and host scheduling; choose heartbeat/polling against the actual command workload. Pipelining or blindly retrying uncertain motion is not a remedy for a slow response.

## Documented simavr1.6 UART correction

Independent tiny AVR calibration is in [uart_model_calibration.c](../../firmware/tests/avr/uart_model_calibration.c). With direct UART setup it emits `MODEL_OK`; adding the Arduino core's initial `UCSR0B=0` leaves the installed model's initial UDRE0 clear and blocks transmission. Preserved binaries: [direct](../../firmware/tests/avr/uart-model-direct.elf), [disable-first](../../firmware/tests/avr/uart-model-disable-first.elf), with raw `validation-avr-uart-model-*` outcomes.

Microchip's ATmega328P datasheet §19.10.2 p159 specifies an empty transmit buffer with UDRE0 set after reset, and UDRE0 is read-only: [official datasheet](https://ww1.microchip.com/downloads/en/DeviceDoc/Atmel-7810-Automotive-Microcontrollers-ATmega328P_Datasheet.pdf). After the A/B calibration and source check, the coordinator authorized a **single simulator-only initial UDRE0=1** correction after TXEN setup and before any UDR access. The harness verifies that precondition through an I/O observer and records bootstrap_count1.

No firmware instruction, Timer1, GPIO, RX data, later status flag or returned response is patched. Hundreds/thousands of natural subsequent UDRE set/clear transitions are recorded. The negative malformed/overlong/framing-error cases still fail closed. All UART results above are therefore **SIM with documented one-shot simavr1.6 UDRE bootstrap**, not unmodified-model proof or physical UART proof.

The model reports1496cycles per UART byte with the firmware8N1/UBRR16 settings; injected bytes are paced1400cycles apart and model queuing is retained. No serial-timing model patch was added. This is another reason to avoid treating simulator command latency as a real wire guarantee. Application boot starts at the application reset vector; the Arduino bootloader is not included.

## Preserved earlier findings

- First32µs implementation: ISR493..822cycles against a512cycle tick. The later unrolled32µs idle probe measured270..599cycles. These are historical budget failures, not release measurements; GPIO stayed disabled. Missing BOOT/HELLO in unmodified-model probes was separately localized to the UART initialization-model issue and is not attributed solely to ISR load.
- On earlier46e9 candidate, legal stop-and-wait recovery after FAULT CLEAR collided with asynchronous EVENT FAULT NONE and triggered TX_OVERFLOW. Source owner corrected pending RX admission; ESTOP/link recovery pass on the release.
- Earlier6e4 full13-case run retained an initial100ms fixture timeout during a partially received STATUS under braking: [original failing log](raw/validation-avr-final.log). A focused bounded measurement on that same candidate received the complete response at131.925ms, with exact GPIO targets and no fault: [focused log](raw/validation-avr-finite-stress-focused.log). Neither original failure nor candidate metadata was overwritten. Current release's full14-case run uses the explicit500ms observation window and passes without a focused exception.
- Early STOP fixture revisions tried to infer execution from ACK timing; this was invalid because ACK formatting comes later. The final fixture uses actual function-entry/GPIO evidence. After modeled RX error, a discard-until-LF state also required explicit fixture resynchronization.

## Scope and next gate

No SSH, physical Serial open, upload, real ARM/MOVE, network configuration or package installation was performed by this validation task. Hardware UART, electrical waveforms, DRV8825 loading, mechanical motion, bootloader/D13 transients and oscillator accuracy are **not tested here**. Hardware MCU watchdog remains disabled as CAPS declares. Long historical/wrap regressions are the separate native suite's evidence; hundreds of millions of AVR ticks were not replayed here.

The final ELF has independent SIM evidence suitable for the coordinator/reviewer to assess the next authorized gate. It does not replace verified upload plus a query-only stationary smoke, and it does not authorize physical movements.
