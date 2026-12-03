# No-D42 scoped AVR acceptance

**7 scoped cases PASS**, application ELF `74d53f51829f6d868b8a3570977512cfbd1576425a13ab8082b04dfbfcf12344`, firmware1.3.0/MEGA2560 at16MHz. No hardware, real Serial/TTY, SSH, flash, bootloader or physical floating-pin voltage was tested.

[Exact executed inputs, harness binaries, source snapshots, model hashes and raw logs](final-acceptance.json). Current checks are separate from the historical0843/27-case STEP acceptance; that full matrix, CPU comparison, Go/UI tests and model calibrations were not repeated.

| Scoped case | Result | Raw |
|---|---|---|
|No former init3 hook; ordinary startup DDRL7=input/latch0; seeded latch0/1 preserved through finite STEP/STOP/Focus/DISARM |PASS|[D42 unused](d42-unused-attempt2.log)|
|Host-only foreign DDRL7=0/1 × latch0/1, all4 states preserved during STEP/STOP/ESTOP and Focus; exact counters |PASS|[foreign sentinel](d42-foreign-sentinel.log)|
|Basic boot, HELLO/INFO/CAPS/STATUS, no unarmed STEP |PASS|[boot](smoke-bootstrap.log)|
|Exact dual finite/reverse edges and reported positions |PASS|[finite](finite.log)|
|Both hardware STEP axes at1597.444Hz +Focus200/s +paced Serial queries |PASS|[ceiling stress](hardware-ceiling.log)|
|Physical HIGH STOP, no later RA edges, independent DEC continues |PASS|[STOP](stop.log)|
|RA/DEC/Focus concurrent finite motions and GPIO/phase counts |PASS|[triple](focus-triple.log)|

The constructor rejects the removed custom D42 init3 symbol. Every executed instruction checks DDRL7 and PORTL7 against the expected unrelated state. Startup and ordinary cases expect DDRL7=0; the separate foreign sentinel deliberately seeds DDRL7=1 only as synthetic state belonging to another hypothetical GPIO owner. This proves masked read/modify/write preservation, not firmware ownership of D42 and not a real HIGH/LOW voltage on a floating input.

Models are unchanged: reviewed local timer SHA `20de9d666b4c234207773e5680503bdb99e2013b628051c48c0994b00b6ee592`, ioport SHA `3a56b610f5f09f0827770015348c287881056ef9055cfed6c7f11ec2a1e0261a`, installed libsimavr untouched. UART uses the documented exactly-once UDRE bootstrap. Physical GPIO and OC IRQ matching, counter equality and existing STEP timing checks remain active.

Observed maximum Timer1 ISR across these7 scoped cases was1655/2048cycles; maximum observed stack443bytes, minimum observed stack-to-static margin6462bytes. [Per-case resource observations](resource-observations.json). These are workload observations, not formal WCET/stack bounds or a new CPU comparison. The earlier27-case0843 aggregate included an injected TIMING-fault maximum1914cycles; it must not be relabelled1655 overall.

The first new D42 test omitted PING across two subcases and correctly reached LINK_LOST: [preserved failure](d42-unused.log). Adding fixture heartbeat produced the passing attempt2, without changing firmware, model, timing or GPIO assertions. The subsequent foreign-DDR addition ran only its new targeted case; the other6 were not repeated.

Reproduce the targeted case with:

```sh
EQ3_AVR_EXPECT_ELF_SHA256=74d53f51829f6d868b8a3570977512cfbd1576425a13ab8082b04dfbfcf12344 \
 firmware/tests/avr/run-mega.sh \
 firmware/.build/mega-no-d42-1.3.0/EQ3Controller.ino.elf \
 artifacts/2026-12-03-mega-no-d42/testing/local-run d42-foreign-sentinel
```

The other6 used the private binary/snapshot under `firmware/.build/mega-step-avr/scoped-no-d42-attempt2/`; the added case used `.../foreign-4states/`. Binary hashes and transparent source-snapshot provenance are retained in the binding JSON.

Prior STEP acceptance limits carry forward: no silicon pin-before-flag proof, partial near-rise STOP coverage, representative1.261s at1mHz rather than a1000s AVR waveform, and UART rearm coverage rather than an ultra-rapid<2ms wire race. The separate WASD cached-telemetry failure remains unresolved. See [prior validation](../../2026-12-03-mega-step/testing/validation.md). No earlier raw or candidate artifact was rewritten.
