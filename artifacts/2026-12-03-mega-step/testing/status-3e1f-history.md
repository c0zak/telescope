# Independent acceptance status

Current functional ELF: `3e1fa8ee92c6fdcbd1d24446f1ba0722a6e319b89ea517a87f276a388dcaa575`. Local synthetic simulation only; no hardware/SSH/TTY/flash.

**HOLD: current firmware fails two loaded hardware timing cases on the reviewed v3 model.**

Current v3 model timer SHA20de9d666b4c234207773e5680503bdb99e2013b628051c48c0994b00b6ee592, ioport SHA3a56b610f5f09f0827770015348c287881056ef9055cfed6c7f11ec2a1e0261a. Installed libraries unchanged. Native, resource and calibration controls remain separately owned evidence.

## Current v3 results

27 cases executed in bounded groups: **25PASS / 2FAIL**. This is not a release PASS.

- Original21 cases:21PASS, `v3-3e1f-base21.log`; the symbol-bounded timing-fault locator is included.
- Hardware STOP:80 real emulated-UART requests, physical/reported counters agree, no later RA edges, independent DEC continues; `v3-3e1f-stop.log`. LF offsets use1CPU-cycle increments. Only3 first-clock-freeze samples were captured (2HIGH/1LOW): nearest predicted fall19CPUcycles, rise2023cycles. This does not close exact near-rise/flag silicon-window coverage. Model callback flag/pin ordering remains a limitation.
- Masked I over110ms:PASS, pending hardware SET emits one rising edge across3.357 timer wraps, no autonomous repeat; service resumes with bounded CLEAR. `v3-3e1f-hardware-stall.log`. Intentionally stretched HIGH belongs only to this injected interrupt-mask fault.
- Low-rate representative:PASS,1.261s actual AVR no-edge interval at1mHz,20 short guide corrections contribute exactly2RA rises; `v3-3e1f-hardware-lowrate.log`. Full1000s AVR waveform not executed; native shared-helper full-period arithmetic is separate owner evidence.
- Rearm:PASS minimum physical EN setup, observed12.299ms; `v3-3e1f-hardware-rearm.log`. This does not exercise a<2ms wire-input race.
- Ceiling RA/DEC1597.444Hz +Focus200/s +queries:FAIL firmware TIMING, first failure cycle13663603, Timer1ISR elapsed1438cycles, call0x6154 into Motion::fail (end-ISR pending flag check). `v3-3e1f-ceiling.log` and `...hardware-ceiling-first-fail.txt` preserve the first-call/PC/register trace. Max2524cycles includes failure cleanup and is not ordinary-path WCET.
- Fall-boundary load RA700Hz/DEC650Hz +Focus200/s +queries:FAIL same TIMING call0x6154 atcycle22723979, ISR elapsed1443cycles. It sampled1334physical falls, one1CPUcycle from Timer1 reset and28withOCF1A pending, but overall workload fails. `v3-3e1f-fall.log` and first-fail trace.

Executed binary/model/ELF SHA bindings and source snapshots: `v3-run-binding.json`. No firmware or production source was changed by this acceptance owner.

## Preserved earlier attempts


- Frozen original21-case run:20PASS/1fixtureFAIL, `base21-3e1f.log` and `base21-frozen-inputs.json`. The fixture searched the whole image for a formerly unique SBIS; hardware timer code introduced two additional copies outside Timer1 ISR. Exact symbol-bounded ISR search preserved the fault assertion. Focused corrected case PASS: `locator-3e1f.log`.
- New ceiling triple-load case reaches genuine firmware `fault=TIMING` in the current two-correction model. First failure is at cycle16179756, call0x6090 into Motion::fail, Timer1 entry elapsed1244cycles. Max2846 includes fault cleanup and is not ordinary-path WCET. `ceiling-firstfail-3e1f-attempt2*` preserves instruction/register/pulse-state evidence. A newly identified simulator stop/read/restart counter discrepancy is being calibrated; do not classify this as a firmware defect or a passing gate yet.
- Provisional two-correction model PASS: masked-I110ms across>3timer wraps with one pending SET, rearm physical EN setup, representative1mHz no premature edges plus20 short guides producing2 RA edges. Logs `masked-3e1f.log`, `rearm-3e1f.log`, `targets-3e1f-lowrate.log`. Relevant hardware cases must be checked on the final calibrated model.
- Failed standalone masked-sleep fixture caused simavr CPUdone; replaced by actual-instruction I-gating, with the original failure preserved. STOP-boundary fixture initially sampled DEC over2ms (<3.2ms period), so its continuity assertion was invalid; replaced with bounded5ms next-edge wait. No corrected STOP sweep result is claimed yet. The rearm wire case observed12.299ms from EN to first STEP; it checks the minimum but does not reproduce an ultra-rapid<2ms input race. The actual1mHz no-edge interval was1.261s, not1000s.
- Cached telemetry investigation is closed without a fix:3 bounded instrumented runs,2PASS/1FAIL; at1331ms since last trusted receipt manual/trusted remained true, revoked by1552ms. This is **FAILED_UNCLASSIFIED, not fixture-only**. Temporary instrumentation was restored byte-for-byte (`cachedtelemetry/restored.json`). No further investigation or rerun is authorized in this STEP scope.

Kepler owns native/helper and calibration controls; Tycho owns separate CPU comparison. Their results are separate owner evidence, not tests duplicated here. No final release PASS is claimed.
