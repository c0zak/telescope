# Mega1.3.0 without D42 source HIGH

Local synthetic change only. No SSH, real Serial, reset, upload or hardware test.

The Mega-only `.init3` D42/PL7 HIGH hook and the `MegaLogicHighPin`/
`megaLogicHigh` reservation helpers are removed. Native board tests no longer
assert a dedicated HIGH pin. Production source has no remaining D42 HIGH
initialization; the compiled ELF has no `eq3EarlyLogicalHigh` symbol.

PL7 is unused by this firmware. Existing masked PL4 STEP operations and DDR
initialization preserve the original PORTL7/DDRL7 values, rather than forcing
either HIGH or LOW. D42 is not a fault input or an ENABLE control. Each DRV8825
nFAULT pull-up now connects through its own4.7kΩ resistor to the board5V rail,
as specified by the operator. This wiring statement is not a hardware test.

STEP pins, protocol and version remain1.3.0: RA D45/OC5B, DEC D2/OC3B;
DIR/EN D23/24 and D26/27; FOCUS D37/36/35/34. Timer, motion, ramp, guide,
STOP and compiled-order materialization logic are unchanged.

Fresh build: Flash32994bytes, static SRAM1286bytes. The standalone board-map
native test passes: [native-board.log](raw/native-board.log). Build output is
[compile.log](raw/compile.log); startup symbol check is
[startup-symbols.log](raw/startup-symbols.log). Independent scoped actual-ELF
validation passes7checks: D42 unused with seededPORTL7 0/1 whileDDRL7 remains
input, all four independent PORTL7/DDRL7 foreign-sentinel states, boot handshake,
finite motion, high-rate ceiling, STOP and concurrent FOCUS. The independent
[final acceptance report](../testing/final-acceptance.json) binds these runs.
Exact raw log links, current source hashes and binary bindings are in
[candidate.json](candidate.json); the initial failed fixture log is retained.
No physical floating voltage is asserted. Older0843 reports, raw traces,
snapshots and `.build` outputs are retained unchanged; their measurements and
full27-case status are not relabeled current.

Fresh ELF/HEX snapshots and [SHA256SUMS](candidate/SHA256SUMS) are retained in
[candidate/](candidate/). Only these two exact snapshot filenames are excepted
from artifact binary ignore rules. [ignore-exceptions.json](raw/ignore-exceptions.json)
records read-only ignore checks; no Git staging or commit was performed.
