# Local simavr1.6 calibration

These two **host-only** model objects override `avr_timer_init` and
`avr_ioport_init` when linked before the installed `-lsimavr`. They do not
change the system library, AVR firmware, physical pins, or captured trace.
Only `normal-top.patch`, `normal-clock-stop.patch`, and `pin-pad.patch`
distinguish the calibrated and original files. The `.proposed.patch` is retained
as an unapplied historical proposal, not part of the reproducible patch chain.
Upstream licensing is GPLv3-or-later; original notices and COPYING are retained.

Original references:

- https://raw.githubusercontent.com/buserror/simavr/v1.6/simavr/sim/avr_timer.c
  SHA256 `ed0459754de943565aa3688d1b2c2416b748dde236993fa669f5b8fab836b87f`
- https://raw.githubusercontent.com/buserror/simavr/v1.6/simavr/sim/avr_ioport.c
  SHA256 `586aaf22e405923c8ef2dcc6569d14a55b32dd4fdd5351d9aab602a83c5d1345`

`normal-top.patch` prevents PWM TOP actions in Normal/CTC modes. In the stock
model, Normal SET incorrectly clears OC on wrap; subsequent compares generate
extra rising edges. `pin-pad.patch` makes PIN reads use the modeled pad state;
the stock expression returned the PORT latch for outputs and hid OC changes.
`normal-clock-stop.patch` limits its changes to Normal/internal-clock counter
hold/read/write/resume semantics, including legal TCNT=MAX and the TOP+1 count
conversion. Timer0 PWM and Timer1 CTC clock paths keep their upstream behavior.
The model still does not establish exact shared-prescaler fractional phase on
silicon; this correction is not a general timer-model rewrite.

Build locally (from repository root, no hardware required):

```sh
cc -std=c99 -O2 -I/usr/include/simavr -c firmware/tests/avr/model-support/avr_timer_calibrated.c -o firmware/.build/timer-hardware-spike/calibrated-timer.o
cc -std=c99 -O2 -I/usr/include/simavr -c firmware/tests/avr/model-support/avr_ioport_calibrated.c -o firmware/.build/timer-hardware-spike/calibrated-ioport.o
```

Link both objects before `-lsimavr -lelf`. The isolated spike tests Normal
SET/CLEAR across wrap and OCR writes, pending-rise STOP, delayed ISR, GPIO
output/input, pull-up and PIN-toggle controls. Stock failures and calibrated
results are preserved separately in the firmware artifact report. Passing this
calibration validates only these model behaviors, not silicon timing or a
general proof that all simavr behavior matches hardware. The separate `clock`
spike mode checks exact stopped/programmed counts0/1/1000/FFFE/FFFF, remaining OCR
deadline across wrap, no OC event while paused, and pending OCF retention.
