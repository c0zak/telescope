# CPU/resource comparison contract — pending calibration

No CPU/IRQ/stack measurements have been executed by this build task. Baseline identity is verified in [baseline-cpu-identity.json](baseline-cpu-identity.json). Use that exact preserved ELF, not a reconstruction from the current source tree. Candidate 1.2.1 was WIP and is a workload baseline, not a completed release. Current 1.3.0 remains draft until Kepler freezes it.

Halley is the sole harness writer and runner. Wait for his second-model I/O-port calibration and explicit command/output contract. Baseline mode must observe old PA0/PA3 software STEP edges, while current mode observes PL4/PE4 timer STEP and its actual ISR vectors. A model that only recognizes the new pins would produce an invalid baseline comparison. Do not infer success from absent GPIO edges before peripheral/output calibration.

Suggested reported fields, subject to Halley's confirmed implementation: exact ELF/harness/model SHA; identical named workload and simulated clock/window; actual IRQ vector counts; measured ISR occupied cycles without nested double counting; step edges/timing observed by the validated model; static data/BSS; observed minimum SRAM/stack gap and peak stack. ISR cycles/window cycles describe IRQ occupancy only, not whole-firmware CPU utilization (main-loop/serial work remains separate). Label simulation observations as such, never physical WCET or scope measurements.

Build/inspection commands use the preserved AVR toolchain from README.md. For each frozen ELF: avr-size -A/-C; avr-objdump -h -t -d -S; avr-nm --size-sort --print-size --radix=d; SHA256 ELF/HEX. Supplementary non-LTO stack-usage diagnostic objects, if requested, use a separate output path and cannot replace measurements on the final optimized ELF. No firmware rebuild is authorized by this comparison plan yet.

Current draft resource numbers are intentionally not promoted here. Final side-by-side resource/IRQ/stack evidence will reference Halley's completed runs and Kepler's final identity after those gates are ready. No SSH, real hardware, UART, reset or firmware upload belongs to this task.

## Completed default comparison

The bounded default workload is now complete. See [cpu-summary.md](cpu-summary.md) and its exact bindings. IRQ occupancy increased by4.7924percentage points; no CPU improvement or physical WCET is claimed. Root explicitly made a ceiling CPU repeat optional; none was run.

## Corrected-model hold

The previous completion applies only to the historical two-patch model. A third Normal-mode clock/reset calibration is pending. Root requires final baseline **and** current repeat on the same corrected model after calibration review and ceiling PASS. No rerun now; baseline firmware is never rebuilt.

## Final corrected-model completion

Both baseline and current have now passed the accepted default0.8sworkload on the same reviewed v3 model. See cpu-summary.md. Earlier pending/hold entries describe previous stages. No ceiling CPU phase or additional functional run was performed.
