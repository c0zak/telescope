# Independent Mega STEP acceptance

**Current synthetic functional result:27/27 PASS**, application ELF `0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980`, atmega2560/16MHz, firmware1.3.0. No hardware, real Serial/TTY, SSH, flash, bootloader or electrical measurements were performed. This result has the coverage limits below; it does not close the separate unresolved WASD cached-telemetry failure.

Exact executed harness, ELF, local model, source and raw-log SHA256 bindings are in [final-acceptance.json](final-acceptance.json). Every run used the same private ELF snapshot and compiled harness. Initial focused ceiling/fall cases were not repeated in the subsequent21-case matrix; the27-case result is the union of seven bounded invocations.

| Current group | Result | Raw log |
|---|---|---|
| Original21 startup, pin preservation/D42, finite/reverse, STOP, safety, Serial negative/dedup, guide and Focus cases |21PASS|[base21](v3-0843-base21.log)|
| Both axes1597.444Hz +Focus200/s +paced Serial queries |PASS|[ceiling](v3-0843-ceiling.log)|
| Physical falling edges near Timer1 reset,700/650Hz +Focus +Serial |PASS|[fall boundary](v3-0843-fall.log)|
|80 actual UART STOP requests with LF offsets in CPU-cycle increments |PASS|[STOP](v3-0843-stop.log)|
|Interrupt-mask fault across3.357 timer wraps, pending SET emits no autonomous rising train |PASS|[masked I](v3-0843-hardware-stall.log)|
|1mHz representative execution plus short guide corrections |PASS|[low rate](v3-0843-hardware-lowrate.log)|
|Physical enable sequence after DISARM/ARM/ENABLE |PASS|[rearm](v3-0843-hardware-rearm.log)|

The representative command is:

```sh
EQ3_AVR_EXPECT_ELF_SHA256=0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980 \
 firmware/tests/avr/run-mega.sh \
 firmware/.build/mega-step-1.3.0-materialized/EQ3Controller.ino.elf \
 artifacts/2026-12-03-mega-step/testing/local-run hardware-ceiling
```

The saved executed binary is under `firmware/.build/mega-step-avr/v3-0843-ceiling/avr-acceptance`. Other current groups invoked that same binary/snapshot with `base21`, `hardware-fall-boundary`, `hardware-stop-boundary`, `hardware-stall`, `hardware-lowrate` and `hardware-rearm`. Runner never opens a device.

## Measurements and interpretation

Current rising edges must match physical GPIO IRQ and hardware OC IRQ in the same simulated cycle; PIN/pad readings are checked independently of PORT latch. Reported signed positions match observed rising edges. Finite tests include exact targets, reverse return, no post-DONE edges, independent axes and Focus concurrent phases. D42 remained HIGH, logical startup outputs36, reserved D6/7 safeLOW/Timer4off and ADC ports unchanged.

In the ceiling plateau,901 rises per axis were observed across approximately0.564s including paced queries: RA1597.444621Hz, DEC1597.442495Hz. RA interval10008–10024cycles (1.000µs peak-to-peak); DEC10008–10026cycles (1.125µs peak-to-peak). [Selection and analysis](v3-0843-ceiling-plateau-analysis.json) pin the exact raw GPIO interval. This is a workload measurement, not a universal jitter bound or a real waveform.

Ceiling HIGH widths were256.750–266.812µs; minimum LOW358.875µs. DIR/EN setup and hold assertions pass. The ceiling Timer1 ISR observed maximum1655/2048cycles; Timer3/5 ISR maxima286/278cycles. Minimum observed SP8263 corresponds to440bytes observed stack depth and6465bytes between observed stack and static allocation in this case. These are observed values, not formal WCET or stack bounds; separate CPU comparison and static resource/build evidence belong to Tycho.

The fall-boundary workload sampled2122 physical falling edges, including one coincident with Timer1 reset in the model and12 with OCF1A pending. All minimum LOW/physical counter assertions passed.

The STOP sweep captured18 first-clock-freeze samples (13HIGH/5LOW). Actual model comparator deadlines and physical edges show a freeze20CPUcycles before a fall and25cycles after a physical fall while software stage was still Falling and OCF5B pending. No new rising edge was synthesized; counters remained exact and DEC continued. Near-rise coverage remains limited: the nearest observed freeze before SET was1504cycles and after a rise659cycles. Predicted-anchor metrics in the raw test are not substituted for these actual deadlines.

The masked-I test executes real firmware instructions with I gated at instruction boundaries; it does not force any GPIO/register trace. A pending SET produced one rising edge across110ms/3.357 timer wraps, followed by bounded CLEAR when service resumed. Its intentionally stretched HIGH is an explicit fault injection, excluded from normal HIGH maximum claims.

At1mHz actual AVR execution covered1.261s without premature/chunked edges;20×1ms100Hz guide corrections contributed exactly2 RA steps within the long base period. A full1000s AVR waveform was not executed. Kepler's native test of the shared production crossing helper covers7812500ticks and the complete mathematical1mHz period; this is separate evidence. Rearm UART measured12.299ms from enable to first edge and verifies the minimum2.048ms, not a<2ms source race. Kepler's native FSM test supplies that separate rapid-call coverage.

## Model adaptations and history

The installed simavr library is unchanged. Current runs link reviewed local timer SHA `20de9d666b4c234207773e5680503bdb99e2013b628051c48c0994b00b6ee592` and ioport SHA `3a56b610f5f09f0827770015348c287881056ef9055cfed6c7f11ec2a1e0261a`. Three separately calibrated changes correct Normal-mode BOTTOM output actions, physical OC PIN readback, and Normal internal-clock stop/read/restart TCNT preservation. Same-ELF positive/negative controls and independent review are Kepler/Vera evidence. Partial-prescaler fidelity and distinct silicon pin-before-flag windows are not claimed: model flags and OC transitions share one callback.

UART uses the documented exactly-once UDRE0 empty-register bootstrap before first TX; subsequent UDRE transitions are natural. Every summary labels this adaptation.

Original3e1f/two-patch runs and fixture failures remain preserved. A whole-image SBIS locator became ambiguous after additional timer code; bounding it by the actual Timer1 ISR symbol fixed the fixture without weakening the TIMING assertion. Synthetic sleeping with masked I was an invalid simavr fixture and was replaced by instruction execution with masked I. A2ms DEC continuity sample was shorter than its3.2ms period and was replaced with a bounded next-edge wait.

On the reviewed v3 model, unchanged3e1f still failed ceiling and fall loads. The3000-instruction trace proved a673-cycle foreground I-disabled interval: LTO moved64-bit modulo into the compiled Focus atomic section although the source expression was lexically before it. This delayed Timer1 service until its body crossed the next compare. [Trace binding](v3-entrytrace-binding.json) records the first failure and exact instruction addresses. Kepler's operand materialization fix produced current0843; both reproduced failures and the remaining matrix now pass. No firmware source was edited by the acceptance owner.

The separate cached-telemetry investigation remains **FAILED_UNCLASSIFIED**, not fixture-only:3 bounded runs gave2PASS/1FAIL, with manual/trusted still true at1331ms since the last trusted receipt and revoked by1552ms. Temporary instrumentation was restored byte-for-byte; see [restoration](cachedtelemetry/restored.json). It was not investigated further or rerun in this STEP acceptance.
