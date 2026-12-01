# firmware-probe

Small **post-flash, query-only** Linux/amd64 verification tool for Arduino Uno running `EQ3Controller` firmware 1.0.0, protocol 1. Standard library only, no pyserial, CGo or downloaded Go modules. It is not the telescope control application.

## Safety gate

Do not run this against the historical G/X diagnostic sketch: it can interpret the `G` in `PING` as a large movement. **An operator must first confirm that the intended Arduino has been successfully written and verified with the new firmware.** The tool does not perform or independently prove that flash operation.

Both `--port` and `--confirmed-flash` are mandatory before any port open. The port is never auto-discovered. After opening it, the tool waits receive-only for the Uno auto-reset, sends only `HELLO 1` and `INFO`, and checks their matching ACK plus exact terminal firmware/protocol/board identities. These initial commands and their numeric headers contain neither `G` nor `X`. Only then can it send `PING`.

No ARM, ENABLE, RATE, MOVE, MOVE_TO, PULSE, ZERO, ESTOP, configuration, arbitrary-command passthrough or interactive input exists. DISARM is also deliberately absent; the fresh HELLO establishes the new session and the firmware itself disarms it. Run the tool only after explicit operator approval and flash verification, with other serial clients stopped. `TIOCEXCL` prevents subsequent opens but cannot evict a client that already held the port.

Opening the Uno may reset it. The tool does not manually toggle DTR. It preserves the original HUPCL bit during raw mode and restores the original termios on normal close; the driver's normal open/close reset behavior is not suppressed or claimed to be measured.

## Build and host tests

From this directory:

```sh
GOTOOLCHAIN=local GOPROXY=off go test -race -count=1 -v ./...
GOTOOLCHAIN=local GOPROXY=off go vet ./...
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -trimpath \
  -o ../../../artifacts/2026-12-01-firmware/firmware-probe .
```

Tests create local pseudo terminals through `/dev/ptmx`; they never open Arduino or another physical serial device. Linux termios/select are used directly. The resulting executable is statically linked Linux amd64.

## Authorized post-flash invocation

The following is an invocation template, **not an instruction to run it before write+verify and the operator's go-ahead**:

```sh
./firmware-probe \
  --port /dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00 \
  --confirmed-flash --boot-wait=3s --observe=2s > probe.jsonl
```

Stdout is JSONL; stderr and the exit code report failure. Each JSONL record has UTC time and monotonic elapsed microseconds. `tx` records the attempted complete outbound line; a subsequent write failure may mean it was only partially transmitted. `rx` records complete bounded incoming lines, including their original CRLF/LF. The final summary includes TX/RX line counts and PASS/FAIL; exhaustion of the global transcript budget itself causes failure and may prevent the last summary from fitting.

The successful bootstrap order is `HELLO 1`, `INFO`, `PING`, `CAPS`, `STATUS`, `STATUS RA`, `STATUS DEC`. Observation sends PING and rotates system/RA/DEC status, then reads all three final states. Requests use a cryptographically random nonzero uint32 session and strictly increasing uint32 request IDs. Admission window is one: the full terminal DONE/STATUS is consumed after ACK before another command is written. Requests are never automatically retried.

Only PING is treated as heartbeat. The observation policy schedules it about every 200 ms; a non-PING request can first inject a PING when needed. After identity, individual request deadlines are capped at 150 ms. This policy is not a real-time guarantee under an arbitrarily stalled host. Timeout or session/identity ambiguity aborts rather than guessing or continuing. The firmware remains responsible for watchdog safety.

## Strict acceptance and bounds

- Identity: exact HELLO/INFO version 1.0.0, protocol 1, board UNO; CAPS only RA/DEC, future focus/heaters disabled, EEPROM disabled, hardware watchdog reported disabled, window one.
- System: disarmed, linked, fault NONE, commanded RA/DEC ENABLE bits HIGH, STEP bits LOW, compiled heartbeat 1000 ms.
- Axes: logical enable off, IDLE, position **zero after confirmed flash**, no base/correction/rate/target/remaining steps/pulse, default rate/acceleration/limits. A nonzero or changing emitted-step position fails. These are commanded state/counters, not electrical or encoder measurements.
- BOOT/reset, asynchronous fault, wrong session/request, missing/duplicate ACK, malformed identity, oversize response and unsafe state all fail closed. Pending BOOT data is checked before sending another command, including PING.
- Outbound request payload: **95 bytes max before LF**. Firmware response: **255 bytes max, plus CRLF/LF**. These limits differ because RX request storage is 96 bytes including NUL, while firmware mandatory TX frames are bounded to 256 bytes. CAPS and axis STATUS legitimately exceed 96 characters.
- At most 512 requests, 2048 transcript events, 256 KiB global transcript, and eight skipped stale/malformed/unsolicited lines in a response. Read/write use nonblocking syscalls and absolute select deadlines; no unbounded readline or command queue.
- Default boot wait 3 s, request timeout 250 ms (10–750 ms configurable, capped after identity), observation 2 s (0–30 s allowed). A read-only Ctrl-C/SIGTERM cancellation is checked between bounded I/O intervals and closes/restores the port.

Physical readback is a separate operator-authorized step. Host tests and an ELF binary do not prove that the correct firmware has been flashed, electrical outputs are safe, or mechanical movement/timing has been measured.
