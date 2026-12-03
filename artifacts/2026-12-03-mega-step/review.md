# Mega hardware STEP: independent review

## Final scoped verdict

**PASS — local/synthetic STEP functional scope. Overall project-release readiness is not established; hardware/upload NOT PERFORMED.** The separate cached-telemetry issue remains unresolved:2PASS/1FAIL, not classified as fixture-only. No new test, build, hardware/SSH/Serial/GUI action or Git mutation was performed by reviewer.

Current firmware1.3.0/MEGA2560/proto1: ELF `0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980`, HEX `f3a0ac42a8f9fadb5b43fb6973ebe0f178b3abc2bbaf89762c17f2eae0dffdc6`. Preserved candidate copies and separate canonical build are byte-identical; current candidate source entries rehash without mismatch. Flash33014/staticSRAM1286. Host local binaries1.3.0/1.3.0/0.2.3 also match saved hashes; host focused/race/vet/SIM/build claims remain scoped and do not close cached telemetry or hardware readiness.

Read authoritative [functional report](testing/validation.md), [27-case bindings](testing/final-acceptance.json), [current candidate](firmware/candidate.json) and [CPU comparison](build/cpu-summary.md). All27 functional case results PASS; all14 executed-input/source/model/raw bindings independently rehashed with0missing/0mismatch. Seven bounded invocations cover21 baseline and6 additional cases; no redundant execution by reviewer. Raw original failures and compiler/model diagnoses remain historical, not rewritten as PASS.

Static review covered single SET→CLEAR ownership, no autonomous rising train, physical PIN-aware STOP reconciliation, finite DONE only after fall, LOW timestamps/future stamp guard, rapid-rearm EN readiness, revisions/atomic callbacks, D42/UART masks and reserved Timer4/ADC scope. Three local model corrections were independently checked against official source/datasheet and same-ELF controls. The real AVR LTO latency failure was fixed with required compiler-barrier operands, not a simulator workaround or reduced ceiling. Saved disassembly14271rows matched actual0843 ELF bytes; expensive64-bit arithmetic precedes the publish CLI. See historical audit trail for exact findings/closures.

### Resource and performance interpretation

- Default matched v3 comparison uses the same archived driver/helper/config and model,0.8s/12.8million cycles,8total requests spaced100ms,625Hz/−312.5Hz plusFocus200halfsteps/s. Saved input/model/driver/helper/config hashes verified. IRQ occupancy39.2538%→44.1750%, **+4.9212percentage points: no CPU improvement**. Foreground work is excluded; IRQ occupancy is not whole-MCU utilization or idle capacity.
- Default current Timer1 max1303cycles; ordinary ceiling case max1655/2048; injected TIMING-fault path peak1914/2048. These are different observed workloads, not a universal WCET. Default window stack426B/gap6479B; across27 cases observed stack443B/min gap6462B, not a formal/canary stack bound.
- Ceiling plateau901rises/axis measures about1597.444Hz; normal HIGH256.750–266.812us and minimum LOW358.875us in that case. These synthetic windows do not establish physical electrical timing or an all-workload jitter guarantee.

### Material coverage limits

STOP was observed20CPUcycles before a fall and25after while software stage was still Falling/OCF pending, with exact counters/no extra rising edge. Near-rise subcycle window remains partial. Model pin/flag callbacks and partial-prescaler fidelity do not reproduce all silicon timing. IRQ masking110ms produced one pending SET across3.357wraps; intentionally stretched fault HIGH is excluded from normal width claims.

Actual1mHz AVR run covers1.261s without premature/chunked edges, plus20short guide pulses producing2steps; full1000s period is separate native/helper arithmetic evidence. UART rearm observed12.299ms setup, not an ultra-fast<2ms wire race; native rapid-call coverage is separate. There is no physical motor/board/bootloader/FTDI/GPIO or deployment test in this STEP phase.

Final public-document consistency is checked separately below. None of these scoped PASS results supersedes the explicitly retained cached-telemetry failure or authorizes hardware actions.

## Historical audit trail

The working notes below preserve intermediate findings and bindings. Earlier PENDING/HOLD/version statements are historical and superseded only by the explicit current scoped verdict above.

Vera Rubin, 2026-12-03. **Preparation only — implementation/resource/final verdict PENDING.** User-approved scope is hardware STEP/new pins only; NTC/PWM remain reserved, not implemented. Reviewer reads local proposals/source/evidence and writes only this report. No runtime edits, tests, hardware/SSH/Serial/GUI actions or Git mutations.

## Required narrow checks (risks, not findings against unfinished code)

1. **Autonomous OC fail-safe.** Changing Motion state or a PORT latch does not stop a connected OC pin. Every normal/emergency/disarm/disable/session/heartbeat/foreground/TIMING/RX/TX-fault route must stop or safely gate actual Timer3/5 output; stale COM/clock/IRQ flags cannot restart it. Timer1/Timer0 preservation and common fault scope must be explicit.
2. **Finite overrun under masked/late IRQ.** Hardware may emit another edge before software observes the previous one. Require a real stop mechanism plus proved bounded latency, or fail-closed per-pulse gating. Multiple elapsed pulses cannot be reconciled by merely setting reported target/DONE. Actual OC rise counts for finite1/2/N, simultaneous axes and adversarial late/pending interrupts must agree with position/target, with no extra edge after DONE.
3. **STOP/position reconciliation.** Count actual commanded rising edges, including an edge pending at STOP entry. Ordinary STOP during HIGH preserves the in-flight full pulse and blocks the next rising edge; terminal results/position cannot get ahead of hardware. Reconcile pending IRQ/flag and overflow races atomically; ambiguous count must not become a fabricated exact position.
4. **GPIO↔OC transitions.** Enabling/disconnecting COM, TCNT reset, buffered TOP/OCR update and zero/slow/fast-mode switch must not introduce unintended rising edges. DIR change only after draining HIGH and with setup/hold; EN delay retained. Updating TOP below current TCNT must have a defined safe mechanism.
5. **1mHz/fractional scheduling.** Preserve supported nonzero low rates and phase accumulation;16-bit max TOP/prescaler cannot silently quantize to a much faster pulse train or zero forever. Extended-period/overflow counters, rate changes, zero rate, reversal and timestamp wrap require bounded arithmetic and honest evidence. A native arithmetic proof is not mislabeled as a measured1000s physical interval.
6. **Ramp/guide/finite semantics.** Hardware schedule follows current accelerated/summed rate; PULSE expiry restores current base on time, without stale buffered pulse later violating STOP/finite completion. Short pulses preserve fractional contribution; opposite-sign reversal, range/soft limits and position overflow remain fail closed. No unrelated Focus/RADEC operation is cancelled by an axis-local stop.
7. **PORTL/D42 and reserved pins.** RA STEP D45=PL4 shares PORTL with independent D42=PL7 HIGH. Every init/COM/GPIO/fault/mode-switch path must preserve PL7 and PL0..3/5..6. DEC D2=PE4 must preserve UART0 PE0/1 and other PE bits. Old PA0/PA3 STEP assignments must disappear from actuator code/readers; DIR/EN PA1/2/4/5 and Focus PC0..3 remain. Timer4/PF0..5 remain reserved; no ADC/PWM functionality is added.
8. **Current model/resource binding.** Actual ATmega2560 AVR6/3-bytePC/vector/register geometry, true OC pin traces and current source/ELF hashes required. Measure combined Timer1/3/5/UART/Timer0 latency/ISR/stack/resource at allowed rates, not copied prior GPIO metrics. IRQ coalescing/flag loss must be detected rather than hidden by observer sampling. No more than observed-path guarantees/WCET claims.
9. **Host closed profile.** New firmware1.3.0/MEGA2560 must match BOOT/HELLO/INFO before PING; retired incompatible pin profiles must not fallback. Metadata WASD0.2.3 and host1.3.0 do not authorize schema/UI/NTC/PWM additions or real hardware.

Kepler proposal path/readiness requested; no missing draft area is classified as a production defect. Parent specifically highlighted autonomous finite overrun; that risk has been forwarded to implementation owner before freeze.

## Selected architecture for later review

Coordinator selected Normal Timer compare SET(single rising) → ISR arms CLEAR → hardware falling edge → next SET only after fall. This removes continuous-PWM repeat-rise behavior when the rise ISR stalls. It remains mandatory to prove late CLEAR scheduling cannot miss the16-bit compare and wait a full wrap, STOP reconciles a pending physical rise/flag exactly once, minimum256us HIGH is preserved and no future SET survives finite completion/fault. These requirements were sent directly to Kepler. This is architectural risk assessment, not an implementation PASS; source/harness readiness still pending.

## Independent Normal-SET simulator discrepancy assessment

**Model defect confirmed; not a production firmware finding.** [Microchip datasheet](https://ww1.microchip.com/downloads/aemDocuments/documents/OTH/ProductDocuments/DataSheets/ATmega640-1280-1281-2560-2561-Datasheet-DS40002211A.pdf),§17.9.1/Table17-3 distinguishes Normal compare SET from the PWM BOTTOM action in Table17-4. [Upstream simavr v1.6 avr_timer.c](https://raw.githubusercontent.com/buserror/simavr/v1.6/simavr/sim/avr_timer.c), helper104–125 and caller290–294, applies that PWM reset without a waveform-mode guard.

Reviewed spike command4 assigns WGM0/COM5B=3/prescaler8; command5 masks interrupts without changing timer mode. Stock trace rises23260→547548→1071836: interval524288cycles=65536×8, matching wrap-induced model clearing followed by SET compare. Existing installed packages are1.6+dfsg-3+b3. No new experiment executed by reviewer.

Read local timer_hardware_spike_simavr.c: guard returns from comp_on_tov in non-PWM modes, retaining normal compare dispatch, flags and scheduling. It addresses both overflow callers without fabricating a desired GPIO waveform. Exact baseline/diff/hashes and same-ELF stock-failure/calibrated controls remain necessary provenance. Existing calibrated log has STOP50offsets/masked100ms/pending-rise reconciliation/latefall/wrap/PWM controls PASS; binding review pending owner readiness. System library and production firmware are outside the correction.

Coordinator accepted independent diagnosis and authorized Kepler to proceed after documented local calibration PASS; no additional hardware permission or production PASS implied.

### Calibration evidence binding gap

Current saved stock-normal-failure log reports1082 text bytes, while the evolving calibrated log reports1202 (earlier1108). Therefore those existing files alone do not prove a same-ELF differential control. Owner/root informed immediately: freeze one spike ELF and preserve both stock failure and calibrated controls with its hash plus exact local source diff. Datasheet/source diagnosis remains confirmed; this is evidence binding, not a claim that the isolated correction is wrong. Reviewer runs no duplicate test.

### Local model calibration review: PASS; binding gap CLOSED

Authoritative pair is now timer-spike-stock-current.log vs timer-spike-calibrated.log, both1202 text bytes; earlier1082 is preserved historical evidence. Current spike ELF SHA `e9e0b137bfc58b1cff91a579a44d5fc120ea7f21820f6e14a2c0288e7e9e459b` independently matches file. Stock-current records expected failure; calibrated SUMMARY PASS includes independent Normal SET and CLEAR acrosswrap/OCR-write controls plus PWM, STOP and masked-IRQ cases.

Saved model-support/avr_timer_v1.6.original.c is byte-for-byte identical to official v1.6 URL (27411bytes/SHA `ed0459754de943565aa3688d1b2c2416b748dde236993fa669f5b8fab836b87f`). model-support/avr_timer_calibrated.c SHA `46495bc8e056e3a588c476e1d30325174bf5e42c940ede87c131f843a548b1f9`; normal-top.patch has exactly one hunk adding only the waveform-mode guard. Earlier temporary shim filename was replaced by this explicit model-support layout. No system-library patch or hidden stock-failure removal is claimed.

**PASS applies only to the isolated, documented simulator correction/controls.** Production implementation/finite/latency/position/resource acceptance remains pending; no hardware conclusion or upload permission follows. Owner and coordinator notified; reviewer did not execute experiments.

## First production source pass (draft, not freeze)

Read StepHardware.h/.cpp and Motion/BoardIO/ino integration. Single SET stage prevents autonomous repeat rising; next arm requires Idle, falling callback clears in-flight state and finite DONE. STEP position advances in stepRisen, snapshots/control/STOP reconcile pending events under AVR atomic guards. Direction changes remain blocked while highLeft/in-flight; GPIO masks preserve D42/PL7 and UART PE0/1. This is source assessment, not measured timing/resource PASS.

Known coordinator finding: falling timestamp owner.now() then TCNT1 can straddle CTC reset while Timer1 IRQ is pending, making elapsed LOW appear128us longer. Owner already notified; final source/proof pending.

New narrow STOP finding/risk sent immediately: reconcile(Falling/Draining) uses only OCF, while stop() unconditionally latches HIGH/disconnects/drains for any remaining non-Rising stage. If hardware fall has already made OC LOW but OCF is not yet visible, STOP introduces a new rising edge. Rising reconciliation itself acknowledges the compare-to-flag interval, but Falling has no physical PIN/count fallback (PIN macro currently unused). Requires PIN-aware fallback or proof this interval cannot expose LOW before flag, plus targeted edge-before-flag fixture. Owner/root/Halley notified; not mislabeled as reproduced by reviewer.

No duplicate test/build executed on changing production source. Final firmware and resource gate remains PENDING.

## PIN read model discrepancy and STOP source correction

Second isolated model defect independently confirmed from [official avr_ioport.c v1.6](https://raw.githubusercontent.com/buserror/simavr/v1.6/simavr/sim/avr_ioport.c), read31 and irq_notify134–136, versus [datasheet §13.2.4](https://ww1.microchip.com/downloads/aemDocuments/documents/OTH/ProductDocuments/DataSheets/ATmega640-1280-1281-2560-2561-Datasheet-DS40002211A.pdf#page=69). Model callbacks maintain physical r_pin, but output-direction reads substitute PORT latch; PIN should remain readable independently of DDR. A local read-expression correction is justified, subject to same-ELF OC and normal GPIO controls/provenance.

Datasheet synchronizer delay maximum1.5CPUcycles supports freeze→3NOP→PIN for a now-stable stopped output. This is source reasoning, not measured silicon subcycle behavior. simavr sets OCF before pin update in one callback and may not expose the hypothesized hardware window; tests must state that coverage limit.

Current StepHardware source uses physical PIN after freeze/3NOP and removes count fallback. LOW is no longer unconditionally converted into HIGH during STOP. Prior STOP finding CLOSED in source, targeted evidence pending. Coordinator timestamp correction also rounds a pending Timer1 reset forward, conservatively lengthening LOW guard. No new firmware/runtime/model test executed by reviewer.

The existing timer-spike-pin-calibrated.log currently shows pending-stop failure under the timer-only correction; it must remain historical evidence rather than a second-model PASS. Same frozen ELF stock/timer-only vs timer+PIN read controls are required before calibration closure. System libraries remain untouched.

### Second local model calibration: PASS

Saved official ioport source SHA `586aaf22e405923c8ef2dcc6569d14a55b32dd4fdd5351d9aab602a83c5d1345` independently matches upstream bytes. Calibrated source SHA `3a56b610f5f09f0827770015348c287881056ef9055cfed6c7f11ec2a1e0261a`; pin-pad.patch has one hunk changing only read expression/removing unused DDR local.

Same frozen isolated ELF `4172355d502cc354800702367bbad0ad2b5b4757df871a4585babc3f72c33826` matches file. timer-spike-pin-stock.log and timer-spike-pin-calibrated.log both report1304 text bytes: timer-only model fails pending-stop reconciliation, two local corrections reach SUMMARY PASS. Independent PIO output0/1/PIN-toggle/pullup/external0/1 controls are present. No duplicate test was run by reviewer.

Second-model calibration gap CLOSED. PIN-aware STOP source risk is CLOSED; silicon one-clock synchronization window remains a stated coverage limitation. This isolated model PASS does not close actual firmware finite/rate/latency/stack/ISR or prior cached-telemetry failure gates.

## Frozen production static review: PASS (dynamic acceptance pending)

Reviewed the source superseding draft ELF239382c2 with reported candidate7e720dfe. Static binding: StepHardware.cpp SHA `62d8f9b581b4de2e9930f20ac8e0e93fa66c1b14015e873704790d1f8583d207`; StepHardware.h `0df1c5e7d47a43f178db9ee072a3bedb3f04fb0c710b0f0ec5b8e9c7cd4c7606`; Motion.cpp `20d3dd0d3bd341d70218d27686496ea29d9164450935c5070f42e9136c8d96ab`; BoardIO.h `15e31bcfa5bfdaf39ede7c750acec170c83c327ee4504d09c5500dc67ace0e7e`.

Source ledger: only one SET is armed, repeated SET/CLEAR during stalled IRQ cannot introduce alternating edges. OCF gates routine snapshots; forced STOP freezes then samples synchronized physical PIN regardless flag. Pending rising is counted once, pending LOW is reconciled without resurrecting HIGH. Final finite DONE occurs only after physical falling and increments revision; stale foreground control commit is rejected. All callbacks/state-critical callers remain nonnested ISR/atomic. Position/limits are checked before arm, and ZERO/MOVE admission blocks in-flight highLeft.

Two timestamp concerns closed in source: pending Timer1 OCF rereads TCNT1 after rounding tick forward; arm rejects fallTick==time+1 before unsigned elapsed can masquerade as long idle. Disable/disarm resets actualEnabled/settle, so rapid rearm cannot skip EN readiness. DIR reversal remains blocked until in-flight pulse falls. Bounded8-bit crossing division does not introduce64-bit division/formatting into timer ISR; arithmetic inputs remain below checked ceiling.

GPIO ownership: PA1/2/4/5 only DIR/EN, true OC PL4/PE4 owns STEP, PC0..3 Focus; D42/PL7 preserved. Timer4 explicitly disabled after Arduino defaults, reserved heater GPIO held LOW, no PWM/ADC feature added; Timer0/Timer1 roles retained. Native Motion suites use the retained reference generator and do not by themselves validate the AVR hardware backend.

No new mandatory static blocker remains. **Overall release verdict still PENDING actual current-ELF OC edge/finite/STOP/timestamp boundary/latency/ISR/stack/resource acceptance and aggregate evidence.** Reviewer did not compile or execute changing/frozen source. Prior cached-telemetry failure is not closed by this static assessment.

## Current STOP-drain refinement: static PASS (3e1f candidate)

Narrow delta adds p.clear, assigned by rise() before any valid HIGH drain. STOP keeps an already valid remaining CLEAR deadline; only late/ambiguous modulo distance extends HIGH conservatively. It never schedules a new SET, and repeated STOP does not repeatedly restart a healthy full HIGH interval. Idle/cancelled-before-rise paths do not read uninitialized p.clear. No new static blocker found.

Read candidate.json and independently rehashed all27 source entries: mismatches0. Actual ELF matches `3e1fa8ee92c6fdcbd1d24446f1ba0722a6e319b89ea517a87f276a388dcaa575`; HEX matches `3685cd5f012e26b9a551237f332bd7abf0b01dfb69c278f9ac2747b7400a5ba0`. Current StepHardware.cpp binding is `f7bd678434e4d03a5353b5d0d16e4d451039e55ef6a2f206c516f656dc778575`, superseding the earlier static snapshot. Compile metadata32906 Flash/1286 static SRAM is not a measured runtime resource bound.

Static review PASS is current for this source/ELF binding. Actual finite50/38 reported by test owner is preliminary separate evidence; full STOP/ceiling/load/boundary/stack/ISR acceptance remains pending. Reviewer executed no build/test/hardware action.

## Third model candidate: clock-stop/TCNT preservation

**Stock model mismatch independently confirmed; release HOLD remains.** [Datasheet §17.5/Table17-6](https://ww1.microchip.com/downloads/aemDocuments/documents/OTH/ProductDocuments/DataSheets/ATmega640-1280-1281-2560-2561-Datasheet-DS40002211A.pdf#page=139) keeps TCNT CPU-accessible when CS=0 stops the clock. Saved official timer source instead clears tov_cycles, derives stopped reads as0, and resumes via reset-phase configure. Production STOP needs genuine hold/read/resume semantics; its TCNT observation can therefore be invalidated by this model.

Only a documented bounded local correction is justified, with same-ELF hold/read/stopped-write/resume and compare/flag controls, including boundary0/FFFE/FFFF. Existing ceiling failure is neither promoted to firmware diagnosis nor dismissed without rerun on calibrated model. Counter capture must precede overwriting clock selection; resume must not silently normalize a valid Normal-mode FFFF value to0. System libraries/production3e1f stay untouched, and reviewer runs no tests. Correction/provenance/calibration still pending owner readiness.

### Third-correction proposed diff assessment

Read clock-stop-resume.proposed.patch and raw/clock-control-before.log: isolated stock control reports before436→stopped0/again0/written0/resumed0. Proposed capture-before-CS-write/stored stopped read/same-mode restore are consistent with the identified path. Root constrained new behavior to Normal/internal clock; unrelated CTC/PWM behavior must remain untouched. Independently confirmed additional boundary arithmetic: write conversion divided byTOP while read usesTOP+1; Normal FFFF would become a whole period/zero. Normal/internal-gated TOP+1 conversion and explicit0/FFFE/FFFF controls are needed. Final applied diff/provenance/calibration still pending, not a simulator or release PASS.

Previously saved CPU occupancy comparison is historical under its recorded model snapshot, not automatically a current corrected-backend runtime result. It remains source-bound evidence and does not establish CPU improvement.

Applied normal-clock-stop.patch read: new branches and MAX/TOP+1 arithmetic are gated to Normal/internal clock; CTC/PWM retain prior configuration behavior. First corrected hold/write/resume control reports436→437/437→1000/1000 (one count before the actual stop write is allowed), not yet the complete boundary/flag calibration. This does not claim shared-prescaler phase fidelity: datasheet§18.2 describes the prescaler as independent of CS, while v1.6 reconfigure still establishes its own cycle phase. Document this residual modeling limit rather than expanding into a broad simulator rewrite.

### Third local calibration: PASS; actual firmware rerun still required

Current timer model SHA `20de9d666b4c234207773e5680503bdb99e2013b628051c48c0994b00b6ee592` is byte-exact official baseline plus approved normal-top and normal-clock-stop patches, independently composed in memory. Third patch SHA `978e5b38a36747ed4eb04b437e360aeeca14935b55ced7e27220d4b19f4737ee`. New counter hold/resume/MAX conversion behavior is gated Normal/internal; CTC/PWM configuration remains unchanged. PIN patch is unchanged.

Frozen clock-control ELF SHA `6356519b1dfe78d06cb20bccb410b2f68b6e87bd0b142a87fa15e663333bbf4f` matches file. Final before/after logs both1528text/4data: two-patch model FAIL vs three-patch SUMMARY CLOCK PASS for0/1/1000/FFFE/FFFF stopped-write/read/resume. Control source checks no paused OC edge, OCF retained across stop/resume and exactly one remaining compare at3209cycles against3208±1. Prior GPIO/Normal/PWM/STOP controls SUMMARY PASS. Reviewer read logs/source only and executed no control.

Coordinator and Halley notified immediately: conditional GO for actual acceptance rerun on this calibrated model, production3e1f unchanged. The earlier ceiling failure remains historical pending reclassification from that rerun; model calibration PASS is not a firmware/release/hardware PASS. Prescaler fractional-phase limitation remains explicit.

## Real LTO latency finding and operand materialization: static PASS

Actual3e1f PC/I trace exposed a genuine production codegen issue: lexical C++ placement before F_ATOMIC did not stop LTO from scheduling64-bit remainder work inside CLI. This was not dismissed as another simulator discrepancy. Owner added only nextIncrement precomputation and an AVR volatile empty-asm barrier with required +r operands for remainder/nextIncrement; admission/revision/ceil/guard semantics unchanged.

Fresh Focus.cpp SHA `24f29ec80e4e16a02cf3d4633588ac4cb02b2d8b100f3435786751efe518dae1`. Actual materialized ELF SHA `0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980` matches file. Saved firmware-materialized-disassembly.txt was independently compared to ELF .text bytes:14271 decoded rows, mismatches0, no target code executed.

Control-flow review: division helper at76b8 and increment shifts776c..7776 occur before CLI7784. Reachable publish/abort exits restore SREG at7814/78b4; no64-bit division/modulo helper is reachable inside that publish critical section. Nonlinear address layout after a restore is not misclassified as disabled-IRQ execution. Optional idleFocus retains its existing bounded32-bit helper/seven-shift loop, so this is not a claim that every atomic branch contains no arithmetic.

Barrier/source/disassembly gate PASS; actual27-case functional/resource/CPU evidence remains separately owned and must be read before overall release verdict. Reviewer performed no new build/test/hardware operation.

## Final documentation closure

The single final content pass read current STATE/STEP README/functional/CPU/host/build summaries and found two stale introductory paragraphs (root README and firmware README), plus an ambiguous historical1.2.1 WIP label. These exact fragments were returned to the documentation owner. Owner and coordinator confirmed their narrow correction: current0843 scoped27SIM PASS is separate from unresolved cached telemetry/project readiness and untested hardware; historical1.2.1 is explicitly labeled. No further scan/retest was requested or performed. Owner reports19 Markdown link checks passed; this report does not relabel that as an independent full-tree link audit.

**Final outcome: PASS for this local/synthetic STEP functional/evidence scope, with the explicit coverage/model/resource limitations above. Overall project-release readiness remains unconfirmed because cachedTelemetry is unresolved. Firmware not uploaded; hardware not tested. No open mandatory finding remains within the reviewed STEP scope.**
