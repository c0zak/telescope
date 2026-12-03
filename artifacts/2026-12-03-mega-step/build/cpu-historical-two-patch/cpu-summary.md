# Historical two-patch model: IRQ/stack comparison — corrected-model result pending

**FINAL COMPARISON PENDING CORRECTED MODEL.** The third simavr calibration for Normal-mode CS=0/reset-gap is being reviewed. All numbers below are historical observations from the earlier two-patch model, not final results under the corrected runtime model. Firmware ELF 3e1fa8ee remains unchanged. After the third calibration review and ceiling gate PASS, both the preserved b700 baseline and current 3e1f must run the same 0.8 s window using one new corrected model. The earlier current-only rerun plan is cancelled. Nothing is running now. Existing model/helper/driver snapshots and raw observations remain unchanged.

**Both historical workloads passed; IRQ occupancy increased, not improved:** 39.2538% → 44.0462%, **+4.7924 percentage points**. This measures observed interrupt occupancy, not whole-firmware CPU load or idle capacity. The foreground busy loop is not counted as idle.

Each firmware ran the same bounded **0.8 s / 12,800,000-cycle** window at 16 MHz, after warmup: RA 625 Hz, DEC −312.5 Hz, FOCUS 200 halfsteps/s; all three accelerations explicitly 2,000,000 mHz/s; 8 stop-and-wait PING/STATUS requests scheduled 100 ms apart. Maximum scheduling lateness was 0.0625 µs in each run. Both reported fault=NONE, coherent FOCUS phases and post-run STEP-low/EN-disabled/coils-off cleanup. These are synthetic observations, not electrical or physical hardware proof.

| Observation | Preserved 1.2.1 baseline | 1.3.0 draft |
|---|---:|---:|
| IRQ occupancy | 39.2538% | 44.0462% |
| Timer1 entries | 6250 | 6250 |
| Timer1 mean duration | 790.47 cycles | 841.39 cycles |
| Timer1 maximum duration | 1041 cycles / 65.0625 µs | 1298 cycles / 81.1250 µs |
| Maximum observed IRQ duration | 1041 cycles | 1298 cycles |
| Max pending→Timer1 entry | 840 cycles | 842 cycles |
| Observed RA / DEC | 625.0501 / 312.5000 Hz | 624.9998 / 312.4942 Hz |
| Observed FOCUS | 199.9980 halfsteps/s | 200.0036 halfsteps/s |
| Window stack peak observed | 418 B | 423 B |
| Window stack-to-static margin observed | 6513 B | 6482 B |
| Max STATUS from LF injection | 62.971 ms | 83.109 ms |

Current Timer1 maximum is 1298/2048 cycles for the 128 µs tick budget, leaving an observed 750-cycle / 46.875 µs difference in this workload. This does **not** establish WCET, worst nested stack, deadline safety for every workload or physical interrupt timing. Foreground command work is excluded from IRQ occupancy. IRQ interval union equals the sum in both windows: no overlap/double counting was observed. Instrumented vectors are 17, 23, 25, 33 and 48; baseline activated 17/23/25, current also activated hardware STEP 33/48. The new STEP vectors used 295152 window cycles, while Timer1 window occupied cycles also increased. This is measured CPU cost, not a CPU optimization result.

## Exact bindings and evidence

- Baseline ELF: `b7001c36782e7294c42d9146e67229086a69636948ee9e41b20a396244dba3c5`, preserved WIP 1.2.1, PA0/PA3; no old source rebuild.
- Current ELF: `3e1fa8ee92c6fdcbd1d24446f1ba0722a6e319b89ea517a87f276a388dcaa575`, PL4/PE4 hardware STEP; canonical image matches Kepler.
- Compiled comparison runner SHA256: `b9e6a67a5c420372af4e6a8196cecd84b562e56c0137bf5714cf6b4abd801041`.
- `firmware/tests/avr/mega_pinmap_acceptance.cpp`: `45753d3b6121749318daf625b951d04f7fb4f4e8e60dc10d51067903384e6c88`.
- `firmware/tests/avr/step_cpu_comparison.cpp`: `aa6c1a9d47c2adc294e9b55ab2a76f7365f07cc14e35e381e6feadf2d7ea090d`.
- `firmware/EQ3Controller/Config.h`: `0ae74bdda7c992e7ce71ac630c51bb52406c8a30d44a7840013f39d1dd1de36c`.
- `firmware/tests/avr/model-support/avr_timer_calibrated.c`: `46495bc8e056e3a588c476e1d30325174bf5e42c940ede87c131f843a548b1f9`.
- `firmware/tests/avr/model-support/avr_ioport_calibrated.c`: `3a56b610f5f09f0827770015348c287881056ef9055cfed6c7f11ec2a1e0261a`.

[Run manifest with commands, model hashes and metrics](cpu-run-manifest.json), [baseline JSON](cpu-default-baseline-cpu.json), [current JSON](cpu-default-current-cpu.json), [build commands](cpu-build-commands.json), [baseline log](cpu-default-baseline.log), [current log](cpu-default-current.log). The companion CSV files preserve GPIO/phase/IRQ observations. Helper and driver source snapshots taken for the actual build are retained as [cpu-helper-source.cpp.txt](cpu-helper-source.cpp.txt) and [cpu-driver-source.cpp.txt](cpu-driver-source.cpp.txt). Their complete bytes were checked against the run manifest hashes; no later mutable helper was substituted. The exact build-time model sources are retained as cpu-timer-model.c.txt and cpu-ioport-model.c.txt, with cpu-config.h.txt for the included compile-time constants; their hashes also match the manifest.

An earlier baseline attempt did not reach the intended FOCUS plateau because its default 200,000 mHz/s acceleration needed about 1 s while warmup was shorter. That failed fixture preparation is retained under cpu-attempt1-warmup/ and was not promoted to a production failure or a valid comparison. The repeated comparison explicitly used the same faster acceleration for FOCUS in both profiles. No ceiling CPU phase or additional functional test was run; Halley owns functional/ceiling acceptance. No production source/helper/model change, SSH, serial, reset, firmware upload, radio or real GPIO operation occurred.
