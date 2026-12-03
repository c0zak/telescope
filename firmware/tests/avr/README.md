# Actual Mega ELF acceptance, local simulation

`run-mega.sh` loads an ATmega2560 application ELF into libsimavr at16MHz. It never opens Arduino/Serial/SSH or flashes a board. Required local dependencies are g++, cc, libsimavr and libelf. No make or package installation is performed.

```sh
EQ3_AVR_EXPECT_ELF_SHA256=<reviewed-sha256> \
 firmware/tests/avr/run-mega.sh \
 firmware/.build/mega-no-d42-1.3.0/EQ3Controller.ino.elf \
 artifacts/2026-12-03-mega-no-d42/testing/local-run d42-unused
```

The optional final argument selects one case; `all` selects all registered cases. The runner snapshots the ELF and local calibrated model sources into a unique ignored `.build/mega-step-avr/<prefix-name>` directory, prints their SHA256, builds the harness, and executes the snapshot. Product binaries elsewhere are not used. Preserve the runner/harness hashes with a result: subsequent test edits do not change an already-built executable.

Current1.3.0 mapping is RA STEP D45/PL4/OC5B, DEC STEP D2/PE4/OC3B; DIR/EN D23/24 and D26/27. Focus remains PC0..3. D42/PL7 is unused: its former early-HIGH init3 hook must be absent, startup DDRL7 remains input and the unused latch must survive masked STEP writes with both seeded0/1 values. No physical LOW/HIGH voltage is asserted for an unused/floating input. `Sim(...,true)` is a limited1.2.1 baseline facility for the separate resource comparison; it uses PA0/PA3 STEP and does not change current acceptance pin expectations.

Physical GPIO IRQs, hardware OC IRQs, PIN/pad state, UART frames, Timer1/3/5 and UART/Timer0 IRQs, stack observations and instruction traces are recorded. Current rising edges must match hardware OC events, not PORT shadow writes. D6/7 are reserved safe LOW outputs; Timer4 remains off. Bootloader/reset electrical levels, real UART, oscilloscope waveforms and mechanical motion are not tested.

## Explicit simulator adaptations

The installed simavr1.6 library is unchanged. The runner links local calibrated timer and ioport objects before libsimavr. Model sources/patches and independent same-ELF controls live under `model-support/` and the mega-step firmware artifacts. The timer correction restricts PWM BOTTOM actions to PWM modes; the ioport correction reads the physical OC pad instead of the PORT latch. A third timer correction preserves Normal/internal-clock TCNT when stopping, reading and restarting, including TCNTMAX conversion. Its source SHA is20de9d666b4c234207773e5680503bdb99e2013b628051c48c0994b00b6ee592; same-ELF counter/paused-output/deadline/flag controls were independently reviewed. Results on the preceding model remain historical. Partial-prescaler phase fidelity and silicon subcycle behavior are not claimed. Current workload acceptance still determines whether the firmware passes.

UART cases use the documented exactly-once UDRE0 empty-register bootstrap before first TX; subsequent UDRE transitions are natural. This is labelled in every summary. It does not patch firmware, timer state, RX contents or GPIO traces. The model raises compare flags and OC transitions within one callback: it does not prove a distinct silicon pin-before-flag subcycle window.

## Scope and limits

The21 base cases cover startup/unused-D42, pin preservation, faults, finite/reverse counts, STOP, guide pulses, sessions/deduplication, malformed/RX-overflow handling and Focus behavior. New hardware cases add ceiling load, masked interrupts across timer wraps, low-rate representative execution, rearm and UART STOP phase sweeps. A failed fixture or model-dependent run remains in raw history and is not reported as a passed production gate.

The masked-interrupt case executes actual firmware instructions while gating I off at instruction boundaries. It changes no output register or GPIO edge. It tests that a pending hardware SET cannot autonomously generate a train of rising edges while service is withheld, then tests bounded CLEAR after service resumes; intentionally stretched HIGH is explicitly allowed only in this injected fault case.

At1mHz the complete period is1000s. Actual AVR execution covers a short stated no-edge interval across many Timer1 ticks plus short guide corrections inside that long period. Full-period arithmetic/crossing coverage belongs to Kepler's native shared-helper tests. No1000s AVR waveform is claimed. Observed maximum ISR and stack usage are workload observations, not formal WCET or stack bounds.

The no-D42 change has a separate scoped acceptance under `artifacts/2026-12-03-mega-no-d42/testing/`; it does not rerun or replace the earlier27-case0843 acceptance. All prior raw/candidates remain historical.

`d42-foreign-sentinel` separately seeds host-only DDRL7=0/1 × latch0/1 through STEP/STOP/ESTOP. Ordinary startup still requires input/latch0. A host-seeded output is only an unrelated-state preservation test, not firmware D42 ownership or a real voltage guarantee.
