# Final corrected-model default IRQ/stack comparison

**Both ELF workloads passed on the same corrected v3 model. IRQ occupancy increased: 39.2538% → 44.1750%, +4.9212 percentage points. This is not a CPU improvement.** The earlier two-patch 39.25%→44.05% result is historical and is retained under cpu-historical-two-patch/; it is not the final corrected-model comparison.

Each firmware used the same saved driver/helper and the same **0.8 s / 12,800,000-cycle window at 16 MHz**: RA 625 Hz, DEC −312.5 Hz, FOCUS 200 halfsteps/s. All three accelerations were explicitly 2,000,000 mHz/s; warmup preceded the measurement. Exactly **8 stop-and-wait PING/STATUS requests total**, scheduled one every 100 ms. Maximum request lateness was 0.0625 µs for baseline and 0 µs for current.

| Observation | Preserved 1.2.1 baseline b700 | Final 1.3.0 ELF 0843 |
|---|---:|---:|
| IRQ occupancy | 39.2538% | 44.1750% |
| Timer1 entries | 6250 | 6250 |
| Timer1 mean duration | 790.47 cycles | 835.40 cycles |
| Timer1 maximum | 1041 cycles / 65.0625 µs | 1303 cycles / 81.4375 µs |
| Maximum observed IRQ | 1041 cycles | 1303 cycles |
| Max pending→Timer1 entry | 840 cycles | 440 cycles |
| Observed RA / DEC | 625.0501 / 312.5000 Hz | 624.9998 / 312.5000 Hz |
| Observed FOCUS | 199.9980 halfsteps/s | 199.9923 halfsteps/s |
| Window stack peak observed | 418 B | 426 B |
| Window stack-to-static margin observed | 6513 B | 6479 B |
| Max STATUS from LF injection | 62.971 ms | 91.300 ms |
| Latched fault | NONE | NONE |

Both rates and FOCUS phase coherence passed. After measurement the synthetic controller was stopped/disarmed and STEP-low/EN-disabled/coils-off was checked. This is synthetic evidence, not proof about electrical outputs or a real board.

Current Timer1 maximum is 1303/2048 cycles for the 128 µs tick budget: an observed difference of745 cycles /46.5625 µs in this window. This does **not** establish physical WCET, worst stack, all-workload deadlines, whole-firmware CPU utilization or idle capacity. Foreground busy-loop/serial work is not included in IRQ occupancy and is not called idle. IRQ union equals sum in both windows (no overlap/double counting observed). Instrumented vectors:17,23,25,33,48; baseline activated17/23/25, current also activated hardware STEP33/48. Functional/ceiling coverage remains Halley's separate acceptance report; no extra CPU ceiling run was performed.

## Exact reproducibility bindings

- Baseline ELF: `b7001c36782e7294c42d9146e67229086a69636948ee9e41b20a396244dba3c5`; preserved WIP 1.2.1 with PA0/PA3. It was never rebuilt.
- Current ELF: `0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980`; PL4/PE4 hardware STEP, canonical byte-identical to Kepler's final image.
- v3 timer model: `20de9d666b4c234207773e5680503bdb99e2013b628051c48c0994b00b6ee592`, saved as [cpu-v3-timer-model.c.txt](cpu-v3-timer-model.c.txt).
- PIN model: `3a56b610f5f09f0827770015348c287881056ef9055cfed6c7f11ec2a1e0261a`, saved as [cpu-v3-ioport-model.c.txt](cpu-v3-ioport-model.c.txt).
- Compiled comparison runner: `0b377d856865e8f92e9014a2dac0033960e504e7c5a7db6770de362741273dec`.
- `firmware/tests/avr/step_cpu_comparison.cpp`: `aa6c1a9d47c2adc294e9b55ab2a76f7365f07cc14e35e381e6feadf2d7ea090d` from `artifacts/2026-12-03-mega-step/build/cpu-historical-two-patch/cpu-driver-source.cpp.txt`.
- `firmware/tests/avr/mega_pinmap_acceptance.cpp`: `45753d3b6121749318daf625b951d04f7fb4f4e8e60dc10d51067903384e6c88` from `artifacts/2026-12-03-mega-step/build/cpu-historical-two-patch/cpu-helper-source.cpp.txt`.
- `firmware/EQ3Controller/Config.h`: `0ae74bdda7c992e7ce71ac630c51bb52406c8a30d44a7840013f39d1dd1de36c` from `artifacts/2026-12-03-mega-step/build/cpu-historical-two-patch/cpu-config.h.txt`.

The archived helper/driver/config snapshots were copied into an isolated ignored source tree for the v3 build; the mutable later functional harness was **not** substituted. The source bytes and their SHA256 match the earlier accepted workload. Models changed to the reviewed v3 sources, so both baseline and current were repeated on the same new model.

[Final run manifest](cpu-v3-run-manifest.json), [baseline JSON](cpu-v3-default-baseline-cpu.json), [current JSON](cpu-v3-default-current-cpu.json), [build commands](cpu-v3-build-commands.json), [baseline log](cpu-v3-default-baseline.log), [current log](cpu-v3-default-current.log). Companion CSV files preserve GPIO/phase/IRQ events. The initial incomplete-warmup fixture attempt and older-model results remain historical only.

No SSH, real serial, GPIO, reset, firmware upload, radio, network configuration or host rebuild occurred. Current firmware resource identities are in [firmware-binaries.json](firmware-binaries.json) and [firmware-resources.json](firmware-resources.json). This report establishes a bounded synthetic resource comparison, not a global project release or hardware acceptance.
