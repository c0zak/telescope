# Timer spike and model calibration

Local synthetic execution only. No SSH, real Serial, reset, flash, or GPIO tests.

Primary controller reference: [Microchip ATmega640/1280/1281/2560/2561 datasheet](https://ww1.microchip.com/downloads/aemDocuments/documents/OTH/ProductDocuments/DataSheets/ATmega640-1280-1281-2560-2561-Datasheet-DS40002211A.pdf),
§13.2.4 (PIN synchronizer), §17.9.1 (Normal), §17.9.3 (Fast PWM), §17.11.1
and Tables17-3/17-4 (COM). Normal SET/CLEAR changes OC on compare, without
PWM BOTTOM action. PIN reads the pad independently of DDR. The specified
input synchronization delay is at most1.5 CPU cycles; STOP freezes the timer
then waits3 CPU cycles before reading PIN. These are source-based assumptions,
not measurements of physical hardware.

Source: `firmware/tests/avr/timer_hardware_spike.{c,cpp}`. Final isolated ELF
SHA256 `4172355d502cc354800702367bbad0ad2b5b4757df871a4585babc3f72c33826`,
1304bytes text,2bytes data. Final differential controls use this **same ELF**:

| Model objects | Raw result |
|---|---|
| Stock timer + calibrated PIN | [timer-spike-timer-stock-final.log](raw/timer-spike-timer-stock-final.log): FAIL, spurious BOTTOM clear and repeated rise every65536×8 CPU cycles |
| Calibrated timer + stock PIN | [timer-spike-pin-stock.log](raw/timer-spike-pin-stock.log): FAIL, pending physical rise hidden by PORT-latch read |
| Both calibrated | [timer-spike-pin-calibrated.log](raw/timer-spike-pin-calibrated.log): PASS |

Both patches, exact original sources, hashes, license and host-object build
instructions are in [model-support](../../../firmware/tests/avr/model-support/README.md).
They override model initialization only in the linked local executable. No
system library or firmware workaround was applied. Earlier spike iterations
and failures remain in `raw/`; their differently sized ELFs are historical and
are not the final differential pair.

The calibrated controls cover50 STOP offsets, deferred rising ISR,100ms masked
ISR with sticky/coalesced flags, pending-rise STOP accounting, late CLEAR
deadline handling,16-bit counter wrap, independent SET-only/CLEAR-only holds,
OCR writes, GPIO output0/1, PIN-toggle, pull-up and external input0/1.

Fast PWM was explored and rejected as the production architecture: continuous
periodic OC cannot enforce exact finite count if firmware misses its stopping
deadline. Production instead arms one SET, then CLEAR; another SET is forbidden
until falling completion. It still requires software and two interrupts per
STEP. Model callback ordering does not reproduce every possible silicon
compare/flag/synchronizer subcycle window; hardware confirmation remains open.

## Third calibration: clock stop/resume

The production candidate stays unchanged at3e1fa8ee. A high-rate run on the
two-patch model tripped its LOW guard; first-fail tracing found the call after
1244 Timer1 ISR cycles, not a steady-state2846-cycle overrun. Inspection showed
that the model reset TCNT on stopping/restarting its clock. This invalidated
counter-freeze reads and inserted artificial HIGH extension. The failing trace
is retained in independent `testing/targets-3e1f-ceiling.log`.

The bounded third patch preserves Normal/internal-clock TCNT when CS=0,
permits legal MAX, uses TOP+1 for count-to-cycle conversion, and resumes the
programmed count. Timer0 PWM and Timer1 CTC clock semantics are unchanged.
Primary reference: datasheet §17.5 and Table17-6; CS=0 stops counting while
the CPU can still access TCNT. No production workaround was added.

Final counter-control ELF SHA256
`6356519b1dfe78d06cb20bccb410b2f68b6e87bd0b142a87fa15e663333bbf4f`
(1528text/4data) is shared by:

- [clock-control-final-before.log](raw/clock-control-final-before.log): two-patch FAIL, running count436 becomes0 after stop.
- [clock-control-final-after.log](raw/clock-control-final-after.log): third-patch PASS; exact stopped/programmed/resumed counts0/1/1000/65534/65535, retained pending OCF, no OC while paused. Remaining compare occurs3209cycles after resume against3208 ideal, with one CPU cycle of trace quantization.
- [clock-control-final-regression.log](raw/clock-control-final-regression.log): all prior Normal/PIN/GPIO controls PASS with the same final ELF.

The calibrated timer source SHA is
`20de9d666b4c234207773e5680503bdb99e2013b628051c48c0994b00b6ee592`.
Earlier two-patch metrics and functional results are historical; production
acceptance and CPU comparison must be repeated with this model. This does not
prove shared-prescaler fractional phase or physical hardware behavior.
