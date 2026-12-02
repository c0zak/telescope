
## Native entrypoint verification — Halley, 2026-12-03

Attempt 1 from `/home/codex/telescope`: `./firmware/test.sh`. **BLOCKED**, exit126: `zsh:1: permission denied: ./firmware/test.sh`. The script and native suites did not execute; no PASS is claimed. During attempt 1, no permission change, shell fallback, retry, sanitizer, Go/AVR test or hardware action was performed. Wrapper readiness had been confirmed by Kepler before the invocation.

Attempt 2: after Kepler confirmed the root-authorized executable-bit-only correction, repeated exactly `./firmware/test.sh` from the same directory. **PASS**, exit0. Output confirms all three host suites passed: `native` (motion/timing/protocol/history), `focus` (phase/finite/readiness/holding/reference/safety), and `mega_board` (pin mapping/masked-write patterns).

**Final entrypoint outcome: PASS for host-native tests.** The original exit126 is preserved above. No sanitizer, Go/full-WASD, AVR emulator, real hardware or SSH action was run; the existing WASD failure was not investigated or reclassified. Generated build outputs are left for Tycho’s agreed cleanup.
