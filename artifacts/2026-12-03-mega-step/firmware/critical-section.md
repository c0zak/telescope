# Reproduced compiler scheduling issue and narrow fix

Production candidate3e1fa8ee failed on the corrected three-patch model. The
first fault was the Timer1 pending-compare check, after1438 ISR cycles; the
2524-cycle maximum included fault cleanup and was not a steady-state WCET.

Independent entry tracing found IRQs disabled for673cycles before Timer1:
CLI at0x76ca, pending compare at0x7704, a call at0x7762 to `__umoddi3`, and SREG
restore at0x77a8. Timer1 was blocked for646cycles. Evidence is retained in
`../testing/v3-ceiling-entry-block.txt` and the corresponding first-fail trace.

The source already placed `work % 1000000` before `F_ATOMIC`. AVR GCC7.3.0 with
LTO deferred this pure register computation to its eventual volatile store
inside the atomic block. Merely moving the source expression was insufficient.

The fix materializes remainder and nextIncrement before CLI with explicit
read/write register operands on an empty volatile AVR asm memory barrier.
Arithmetic, revision checks, rates, guards and phase semantics are unchanged.
No speculative view/control atomic splitting or frequency reduction was made.

Current ELF0843ef2d disassembly is saved in
[firmware-materialized-disassembly.txt](raw/firmware-materialized-disassembly.txt).
The FOCUS publish block is CLI0x7784 through SREG restore0x7814; it contains
checks/stores and the existing idle transition, with no division/modulo or
increment-shift loop. The division at0x76b8 and shift0x776c–0x7776 precede CLI.
This establishes compiled ordering for this exact toolchain/build, not an
unchecked claim about future compiler versions.

Independent focused ceiling1597.444Hz on both axes with FOCUS200/s and Serial,
and700/650Hz fall-boundary load, both pass with this candidate. Observed Timer1
body maximum1655/2048cycles is not a hard WCET guarantee; interrupt entry delay
and all tested workload limitations must accompany final timing results. The
full current functional matrix and corrected-model CPU comparison remain
separate final gates.
