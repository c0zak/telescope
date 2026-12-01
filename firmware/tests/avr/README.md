# Actual Uno ELF acceptance in simavr

This harness executes the compiled ATmega328P application ELF at 16 MHz using libsimavr. It observes PORTB pin IRQs and Timer1 interrupt entry/return cycles, and feeds the application UART0 protocol. It **never opens `/dev/tty*`, `/dev/serial/*`, SSH or any real Arduino**. ARM/MOVE/PULSE commands in this directory are simulator-only fixtures.

## Run

With the already prepared local toolchain (g++, libsimavr-dev, libelf-dev):

```sh
firmware/tests/avr/run.sh firmware/.build/uno/EQ3Controller.ino.elf artifacts/2026-12-01-firmware/raw/validation-avr-local all
```

A particular case can replace `all`: `smoke-bootstrap`, `finite`, `stress`, `stop`, `estop`, `heartbeat`, `negative`, `rx-error`, `reset`, `zero-move`, `finite-stress`, `numeric-status`, `session-dedup`, `short-pulses`. `smoke` deliberately uses the unmodified model and records its startup UART limitation. `uart-calibration` runs only the tiny UART model calibration ELF; it is not production firmware acceptance.

`run.sh` compiles the local C++ harness with `g++ -std=c++17 -O2 -Wall -Wextra -Werror -I/usr/include/simavr … -lsimavr -lelf`. It accepts a local `.elf` file, not a hardware endpoint. Timing constants are read from the adjacent production `Config.h`; use matching firmware/source versions. Final artifacts record hashes of both the ELF and harness.

## What the simulator measures

- D8..D13 correspond to PB0 STEP RA, PB1 DIR RA, PB2 ENABLE RA, PB3 STEP DEC, PB4 DIR DEC, PB5 ENABLE DEC; ENABLE is active LOW.
- Pin callbacks record actual simulated GPIO transitions, not assigned expected firmware counters. Signed counts use the observed DIR at each STEP rising edge; stable STATUS positions are compared with these counts.
- Timer1 COMPA vector11 pending/running IRQs give entry latency and ISR duration in AVR cycles. The selected128µs tick gives2048 cycles at16MHz. Observed maxima are not an all-path WCET proof.
- Pulse HIGH/LOW, DIR and ENABLE timing are calculated from pin transitions. A STOP test records actual production `Motion::stop(uint8_t)` function entry by ELF symbol/AVR PC while STEP is HIGH, then verifies the existing HIGH finishes and the other axis continues. A serial ACK occurs later during response formatting and is not treated as the stop execution time.
- SP is sampled after each emulated instruction starting after application boot. This is a conservative register low-water observation, not stack canaries or a formal maximum. Intermediate SPH/SPL updates can contribute to the sampled minimum.
- A single application reset test does not include or claim to test the Arduino bootloader. Hardware MCU watchdog is disabled by the firmware and reported honestly in CAPS.

## Explicit simavr1.6 UART bootstrap

The installed simavr1.6 model loses initial UDRE0 after a write of0 to UCSR0B (the Arduino core performs this before `setup`). A tiny independent calibration performs the same UART setup with and without that disable: direct setup transmits `MODEL_OK`; disable-first waits forever with UDRE0 clear and no TX. Both source variants/ELFs and raw outcomes are preserved.

Microchip's ATmega328P datasheet §19.10.2 p159 defines UDRE0 as read-only, set for an empty transmitter after reset: [official datasheet](https://ww1.microchip.com/downloads/en/DeviceDoc/Atmel-7810-Automotive-Microcontrollers-ATmega328P_Datasheet.pdf). The coordinator authorized exactly one simulator-only initialization correction: after TXEN is configured, before **any UDR access**, `avr->data[UCSR0A] |= UDRE0`. No firmware, Timer1, GPIO, RX data, later status transition or response is patched. The harness asserts bootstrap count1 and records natural subsequent UDRE set/clear transitions. The reset case does not force the flag again after reset and makes only GPIO claims for the second boot.

All UART acceptance results must therefore be labelled **SIM with documented one-shot simavr1.6 UDRE bootstrap**, never unmodified-model proof or physical UART proof. GPIO/Timer1 measurements in the original unpatched smoke remain available independently. The model reports1496 cycles/byte with the firmware8N1/UBRR16 settings; input injection is paced1400 cycles/byte and model queuing is retained. These traces are not serial wire waveforms or exact real-UART latency guarantees.

## Cases and limitations

The cases cover safe boot/queries; independent finite moves and reverse round trips; max default rates under stop-and-wait Serial traffic; STOP during HIGH; ESTOP/link-loss latching/recovery and no implicit ARM; malformed/overlong requests; modeled UART framing error entering RX_OVERFLOW; reset during operation; zero-distance MOVE; braking under Serial load; extreme signed64/status fields; cross-session numeric-ID reuse and dedup; and100 short negative DEC guiding pulses retaining fractional phase.

An initial100ms host observation window expired while receiving a STATUS during finite braking. Its trace is preserved. A focused bounded500ms measurement received the complete response at131.925ms on that earlier candidate, with correct GPIO targets and no fault. The harness now measures command latency with a500ms observation window, without relaxing motion/timing/fault assertions. This is an observed test window, not a firmware all-command deadline. The default heartbeat1000ms is intended to leave room for reply and host scheduling; shorter configured heartbeats must account for their command mix.

No physical movement, driver loading, bootloader transients, oscillator accuracy, actual motor steps, INDI/PHD2 integration or mechanical accuracy is established by this simulator. Long historical/wrap regressions live in the separate native suite owned by the firmware author; they are not replayed for hundreds of millions of AVR ticks here.
