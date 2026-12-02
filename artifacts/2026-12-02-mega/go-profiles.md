# Mega2560 Go identity profiles

Cassini owns this phase's `apps/mount-service/internal/serial/**` Go changes. Kepler owns firmware/AVR. Target confirmed by operator: Arduino Mega2560 R3 / ATmega2560. No Mega1280 support is added.

## Exact supported tuples

| Firmware | Protocol | INFO board | Focus |
|---|---:|---|---|
|1.0.0|1|UNO|0|
|1.1.0|1|UNO|1|
|1.2.0|1|MEGA2560|1|

Each BOOT marker selects one closed profile. HELLO must match its exact firmware/protocol, INFO must match its exact firmware/protocol/board before PING is allowed. CAPS must match the pinned schema before Ready. Unknown versions, protocol values, board names and mismatched tuples are rejected; there is no generic AVR acceptance. Existing firmware acknowledgement and verified parser-reset safeguards remain intact.

`NewSimulator()` and `NewMegaSimulator()` model Mega2560/firmware1.2.0. `NewUnoFocusSimulator()` retains Uno1.1.0 and `NewLegacySimulator()` retains Uno1.0.0. These constructors supply an explicit in-memory transport, mark identity SIMULATED and never open a device or fall back to physical Serial. `--simulate` therefore defaults to the confirmed Mega model. It does not assert that physical Mega hardware is connected.

The existing gRPC API propagates the actual verified board/firmware strings. Protobuf IDs, leases, deduplication, stop domains, RA/DEC/FOCUS behavior and UI logic are unchanged. Mount Service/mountctl release metadata is1.2.0; WASD is0.2.1. Mount help now describes compatible verified firmware rather than naming only1.0.0.

## Evidence

Focused serial profiles plus retained simulator/FOCUS tests PASS, including `-race` (2.320s): [raw log](raw/serial-profiles-race.log). New cases cover four constructors, idle/unarmed/deenergized startup, mismatched MEGA1280/NANO/UNO boards, wrong Uno-firmware/Mega-board tuples, and unpinned BOOT protocol/version. Negative wire tests verify no PING/ARM/motion before INFO identity succeeds. The existing startup test's old1.1.0 default expectation was updated to the newly approved Mega default; the initial mismatch was a fixture expectation, not a physical or behavioral failure.

Independent cross-layer aggregate validation and immutable builds are pending their owners' reports. No SSH, target copy, Serial hardware access, reset, flash, motor movement or network settings changes were performed. Mega device path/USB serial/by-id remains UNKNOWN until a separately authorized inventory; no Uno path is reused as a Mega fact.
