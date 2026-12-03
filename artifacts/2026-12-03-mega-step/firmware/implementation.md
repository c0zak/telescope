# Firmware1.3.0 — local synthetic27/27 PASS, not uploaded

Target Mega2560R3, ATmega2560 at16MHz, protocol1. No hardware upload or testing.
Host/profile identity changes to1.3.0; command schema and capabilities remain
unchanged. Native Motion tests explicitly exercise the preserved DDS reference;
the production crossing helper is shared with native tests. Physical OC behavior
is validated separately by the actual compiled AVR ELF suite.

## Applied scope

- RA STEP D45/PL4/OC5B, DEC STEP D2/PE4/OC3B. Normal mode, prescaler8.
- DIR/EN D23/24 and D26/27, FOCUS D37/36/35/34 unchanged.
- D42/PL7 startup HIGH and independent runtime invariant retained; all PORTL
  modifications preserve its bit.
- Timer1 keeps128us DDS, FOCUS, link/foreground watchdogs. Timer0 untouched.
- Timer4 clock/interrupt/COM defaults explicitly disabled after Arduino init;
  D6/D7 heater outputs reserved LOW only. A0–A5 reserved, no ADC acquisition,
  NTC model, temperature regulation or heater commands added.

The old fractional DDS/ramp/base+temporary-correction integration is retained.
Each sample crossing is interpolated in half-microsecond timer units using8
bounded binary iterations, without division in ISR. OC rising is scheduled with
nominal256us lookahead relative to the interpolated crossing; register-copy skew
and occasional pending-event reconciliation add measurable latency. This is not
a promise of exactly256us physical latency or reduced CPU usage.

Only a physical rising callback increments signed position. Falling completion
clears the in-flight pulse and publishes finite DONE. Before arming, overflow,
limits, mode, enable and direction/setup guards are checked. STOP freezes OC,
waits3 CPU cycles and samples synchronized PIN; it cancels an unissued SET or
accounts an issued rising once. Existing HIGH drains via CLEAR-only compare,
without permitting a future SET. An already armed valid CLEAR deadline is preserved by STOP, rather than adding
another full HIGH interval. GPIO latch is set to the current level before
disconnect and LOW before falling disconnect, avoiding software-created edges.

Chosen HIGH257us exceeds the inherited minimum256us. Minimum LOW256us, DIR
guard256us and EN setup2.048ms are preserved. A late rising ISR extends HIGH
instead of programming an expired CLEAR deadline. HardwareRateCeiling remains
1597444mHz. The current actual-ELF ceiling and fall-boundary workloads pass;
observed timing is a simulator result, not a hard silicon WCET guarantee.

Ordinary read reconciliation freezes only when an OC flag is pending; STOP
always freezes. A read may linearize before a newly pending compare. Falling
service timestamps include a pending Timer1 tick conservatively. DISARM resets
actual-enabled readiness even if ARM/ENABLE arrive before the next Timer1 tick.

At1mHz the long waiting interval stays in the wrapping32-bit DDS clock/fraction,
with OC disconnected; the hardware timer is only armed around an actual pulse.
No periodic output is left running for1000seconds. Native proof covers that full
mathematical period; short actual-ELF traces are not a full wall-time1mHz proof.

## Current evidence

Current frozen ELF0843ef2d uses Flash33014bytes, static SRAM1286bytes. These
sizes alone do not prove all timing bounds. [native-materialized.log](raw/native-materialized.log) and
[native-materialized-sanitize.log](raw/native-materialized-sanitize.log) pass the native/reference, FOCUS,
board-map and crossing arithmetic suites. The latter tests1million random
fractions against exact64-bit reference arithmetic and full mathematical1mHz
integration. ASan/UBSan apply to native Motion/FOCUS/crossing; board map runs
normally.

Independent current actual-ELF acceptance passes27/27 cases on the documented
three-patch model. This includes exact finite counters, STOP, guiding, FOCUS,
1597.444Hz on both mount axes, Timer1 fall-boundary load, Serial traffic and
fail-closed behavior. Exact dynamic paths and source/binary hashes are in
[candidate.json](candidate.json); the complete report is owned by testing.

The compiled-order defect and fix are documented in
[critical-section.md](critical-section.md). Earlier failed candidates and the
two-patch-model traces remain preserved. Final corrected-model CPU/stack comparison
is published in [cpu-v3-run-manifest.json](../build/cpu-v3-run-manifest.json),
[baseline](../build/cpu-v3-default-baseline-cpu.json) and
[current](../build/cpu-v3-default-current-cpu.json). Both same-load runs pass:
RA625Hz, DEC312.5Hz, FOCUS200/s,0.8seconds and8total queries. IRQ occupancy
increases39.2538%→44.1750% (+4.9212percentage points); this is the measured CPU
cost of hardware edges, not an improvement. Foreground work is excluded from
that occupancy metric. Current default Timer1 maximum is1303cycles; the wider
functional matrix observed1655/2048cycles. Default observed stack-to-static gap
is6479bytes. These observations are not WCET or universal stack guarantees.

[Canonical build/resources](../build/firmware-resources.json) reproduce the
owner ELF/HEX byte for byte. [Final27-case acceptance](../testing/final-acceptance.json)
and [coverage report](../testing/validation.md) bind actual GPIO/OC/counter traces
and explicitly preserve STOP rise-boundary, prescaler phase and physical-test
limitations. Historical two-patch numbers are retained separately.

Preserved small ELF/HEX snapshots and hashes are in [candidate/](candidate/).
The `.build` originals were retained. This status is **local synthetic only**:
no upload or hardware test occurred; rising-boundary subcycle coverage remains
partial and the full physical1000second1mHz period was not emulated. Old cached
project/WASD FAIL results are not reclassified by this firmware validation.
