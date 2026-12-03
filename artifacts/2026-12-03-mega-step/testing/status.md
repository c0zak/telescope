# Current independent acceptance status

**Current synthetic functional gate:27/27 PASS**, ELF `0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980`, firmware1.3.0/MEGA2560 at16MHz. No hardware/SSH/realTTY/flash/bootloader test was performed.

Authoritative [validation report](validation.md), [exact binary/source/model/log bindings](final-acceptance.json), [ceiling plateau analysis](v3-0843-ceiling-plateau-analysis.json). Executed current timer model SHA `20de9d666b4c234207773e5680503bdb99e2013b628051c48c0994b00b6ee592`, ioport SHA `3a56b610f5f09f0827770015348c287881056ef9055cfed6c7f11ec2a1e0261a`; installed libraries unchanged. Local clock model sources are separately calibrated owner evidence, not a physical clock measurement.

Current21 baseline +6 added cases passed. Ceiling waveform mean RA1597.444621Hz/DEC1597.442495Hz, observed plateau interval peak-to-peak1.000/1.125µs. Maximum observed Timer1 ISR1655/2048cycles in the loaded ceiling/fall cases; observed values are not formal WCET. CPU comparison belongs to Tycho.

Coverage limits remain explicit: STOP80UARTtrials captured20cycles before fall and25after physical fall with pending flag, but near-rise subcycle window is not closed; model flag/pin share one callback. The1mHz actual no-edge interval was1.261s plus exact short-guide density, not a1000s waveform. Rapid rearm UART measured12.299ms EN setup, not an ultra-fast<2ms call race (native FSM evidence separate). Exactly-once UART UDRE bootstrap and3local model corrections are used.

Previous3e1f failures and fixture attempts remain immutable raw history; prior status is [preserved](status-3e1f-history.md). The compiled64-bit modulo/atomic delay was reproduced, traced, fixed by Kepler, and both failing loads pass on0843. No firmware production source was edited by this test owner.

Separate WASD cached telemetry remains **FAILED_UNCLASSIFIED**, not fixture-only, and was not repaired or rerun:3 bounded instrumented runs gave2PASS/1FAIL; instrumentation was restored byte-for-byte. This functional firmware gate does not close that application failure.
